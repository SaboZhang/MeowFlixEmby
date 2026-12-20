package daemon

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/EasyTidy/MeowFlix/internal/ui"
	"github.com/EasyTidy/MeowFlix/pkg/scrape"
)

var (
	managedOpenListMu    sync.Mutex
	managedOpenListCmd   *exec.Cmd
	managedOpenListPass  string
	managedPassMu        sync.RWMutex
	managedRunningAtomic atomic.Bool
)

func getManagedPass() string {
	managedPassMu.RLock()
	defer managedPassMu.RUnlock()
	return managedOpenListPass
}

func setManagedPass(v string) {
	managedPassMu.Lock()
	managedOpenListPass = v
	managedPassMu.Unlock()
}

const openListPort = 5244
const managedOpenListSetting = "managed_openlist_enabled"
const managedOpenListPasswordSetting = "managed_openlist_password"

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}
type releaseInfo struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

func managedOpenListDir(d *Daemon) string {
	base := filepath.Dir(d.opts.ConfigPath)
	if base == "" || base == "." {
		base = "."
	}
	return filepath.Join(base, "managed", "openlist")
}

func openListAssetName(goos, goarch string) string {
	switch goos {
	case "windows":
		return "openlist-windows-" + goarch + ".zip"
	case "darwin":
		return "openlist-darwin-" + goarch + ".tar.gz"
	default:
		return "openlist-linux-" + goarch + ".tar.gz"
	}
}

func openListBinaryName(goos string) string {
	if goos == "windows" {
		return "openlist.exe"
	}
	return "openlist"
}

func (d *Daemon) managedOpenListBinary() string {
	return filepath.Join(managedOpenListDir(d), openListBinaryName(runtime.GOOS))
}

func (d *Daemon) managedOpenListData() string {
	return filepath.Join(managedOpenListDir(d), "data")
}

func (d *Daemon) managedOpenListRunning() bool {
	return managedOpenListCmd != nil && managedOpenListCmd.Process != nil && managedOpenListCmd.ProcessState == nil
}

// ManagedOpenListStatus reports the managed OpenList sidecar state.
func (d *Daemon) ManagedOpenListStatus() ui.ManagedOpenListStatus {
	bin := d.managedOpenListBinary()
	_, err := os.Stat(bin)
	pass := getManagedPass()
	if pass == "" {
		if st := d.local.Load(); st != nil {
			if kv, kerr := st.Settings(); kerr == nil {
				pass = kv[managedOpenListPasswordSetting]
			}
		}
	}
	return ui.ManagedOpenListStatus{
		Installed:   err == nil,
		Running:     managedRunningAtomic.Load(),
		Downloading: openListDownloadActive.Load(),
		Percent:     int(openListDownloadPercent.Load()),
		URL:         fmt.Sprintf("http://127.0.0.1:%d", openListPort),
		Password:    pass,
		DataDir:     d.managedOpenListData(),
	}
}

func randomPassword() string {
	var b [9]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func downloadFile(ctx context.Context, url, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "MeowFlix")
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func extractOpenList(archive, destBin string) error {
	switch strings.ToLower(filepath.Ext(archive)) {
	case ".zip":
		zr, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer zr.Close()
		for _, f := range zr.File {
			name := strings.ToLower(filepath.Base(f.Name))
			if name != "openlist" && name != "openlist.exe" {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			out, err := os.OpenFile(destBin, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
			if err != nil {
				rc.Close()
				return err
			}
			_, err = io.Copy(out, rc)
			out.Close()
			rc.Close()
			return err
		}
		return errors.New("openlist binary not found in archive")
	default:
		f, err := os.Open(archive)
		if err != nil {
			return err
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			name := strings.ToLower(filepath.Base(h.Name))
			if name != "openlist" && name != "openlist.exe" {
				continue
			}
			out, err := os.OpenFile(destBin, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, tr)
			out.Close()
			return err
		}
		return errors.New("openlist binary not found in archive")
	}
}

func (d *Daemon) installOpenListLocked(ctx context.Context) error {
	bin := d.managedOpenListBinary()
	if _, err := os.Stat(bin); err == nil {
		return nil
	}
	dir := managedOpenListDir(d)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	want := openListAssetName(runtime.GOOS, runtime.GOARCH)
	// Fallback pinned release: the unauthenticated GitHub API is rate-limited
	// (HTTP 403) on shared proxies, so the installer still works without it.
	const fallbackTag = "v4.2.10"
	url := fmt.Sprintf("https://github.com/OpenListTeam/OpenList/releases/download/%s/%s", fallbackTag, want)
	if req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/OpenListTeam/OpenList/releases/latest", nil); rerr == nil {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "MeowFlix")
		if resp, derr := openListClient(30 * time.Second).Do(req); derr == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				var rel releaseInfo
				if json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rel) == nil {
					for _, a := range rel.Assets {
						if strings.EqualFold(a.Name, want) {
							url = a.BrowserDownloadURL
							break
						}
					}
				}
			}
		}
	}
	archive := filepath.Join(dir, want)
	mirror := ""
	if cfg := d.config(); cfg != nil {
		mirror = cfg.Update.Mirror
	}
	if err := downloadFileFast(ctx, url, archive, mirror); err != nil {
		return err
	}
	defer os.Remove(archive)
	if err := extractOpenList(archive, bin); err != nil {
		return err
	}
	_ = os.MkdirAll(d.managedOpenListData(), 0o755)
	// OpenList v4 no longer auto-creates an admin user without the
	// OPENLIST_ADMIN_PASSWORD env var on first start. Generate the password
	// here; StartManagedOpenList passes it to the first server launch.
	pass := randomPassword()
	setManagedPass(pass)
	if st := d.local.Load(); st != nil {
		_ = st.SetSettings(map[string]string{managedOpenListPasswordSetting: pass})
	}
	return nil
}

func (d *Daemon) openListToken(ctx context.Context, bin string) string {
	tctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	tokenCmd := exec.CommandContext(tctx, bin, "--data", d.managedOpenListData(), "admin", "token")
	hideProcessWindow(tokenCmd)
	out, err := tokenCmd.CombinedOutput()
	if err != nil {
		return ""
	}
	m := regexp.MustCompile(`Admin token:\s*(\S+)`).FindStringSubmatch(string(out))
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

// StartManagedOpenList downloads (if needed), starts the OpenList sidecar and
// registers it as a media source.
func (d *Daemon) StartManagedOpenList(ctx context.Context) (ui.ManagedOpenListStatus, error) {
	managedOpenListMu.Lock()
	defer managedOpenListMu.Unlock()
	if d.managedOpenListRunning() {
		return ui.ManagedOpenListStatus{
			Installed: true, Running: true,
			URL:      fmt.Sprintf("http://127.0.0.1:%d", openListPort),
			Password: getManagedPass(), DataDir: d.managedOpenListData(),
		}, nil
	}
	if getManagedPass() == "" {
		if st := d.local.Load(); st != nil {
			if kv, kerr := st.Settings(); kerr == nil && kv[managedOpenListPasswordSetting] != "" {
				setManagedPass(kv[managedOpenListPasswordSetting])
			}
		}
	}
	if err := d.installOpenListLocked(ctx); err != nil {
		return ui.ManagedOpenListStatus{}, err
	}
	bin := d.managedOpenListBinary()
	cmd := exec.Command(bin, "--data", d.managedOpenListData(), "server", "--log-std")
	hideProcessWindow(cmd)
	if pass := getManagedPass(); pass != "" {
		cmd.Env = append(os.Environ(), "OPENLIST_ADMIN_PASSWORD="+pass)
	}
	logPath := filepath.Join(managedOpenListDir(d), "openlist.log")
	logFile, _ := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	if err := cmd.Start(); err != nil {
		if logFile != nil {
			logFile.Close()
		}
		return ui.ManagedOpenListStatus{}, err
	}
	managedOpenListCmd = cmd
	managedRunningAtomic.Store(true)
	go func() {
		_ = cmd.Wait()
		if logFile != nil {
			logFile.Close()
		}
		managedOpenListMu.Lock()
		if managedOpenListCmd == cmd {
			managedOpenListCmd = nil
		}
		managedRunningAtomic.Store(false)
		managedOpenListMu.Unlock()
	}()
	deadline := time.Now().Add(15 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/ping", openListPort), nil)
		if resp, err := openListClient(time.Second).Do(req); err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				ready = true
				break
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	if !ready {
		return ui.ManagedOpenListStatus{}, errors.New("OpenList started but did not answer on port 5244")
	}
	token := d.openListToken(ctx, bin)
	if st := d.local.Load(); st != nil {
		cfgJSON, _ := json.Marshal(map[string]any{
			"kind": "openlist", "url": fmt.Sprintf("http://127.0.0.1:%d", openListPort), "root": "/",
		})
		secret := "{}"
		if token != "" {
			raw, _ := json.Marshal(map[string]string{"token": token})
			secret = string(raw)
		}
		rows, _ := st.MediaSources()
		var found int64
		for _, r := range rows {
			if r.Name == "OpenList (托管)" && r.Kind == "openlist" {
				found = r.ID
			}
		}
		_, _ = st.SaveMediaSource(scrape.MediaSourceRow{
			ID: found, Kind: "openlist", Name: "OpenList (托管)",
			ConfigJSON: string(cfgJSON), SecretJSON: secret, Enabled: true,
		})
	}
	if st := d.local.Load(); st != nil {
		_ = st.SetSettings(map[string]string{
			managedOpenListSetting:         "1",
			managedOpenListPasswordSetting: getManagedPass(),
		})
	}
	return ui.ManagedOpenListStatus{
		Installed: true, Running: true,
		URL:      fmt.Sprintf("http://127.0.0.1:%d", openListPort),
		Password: getManagedPass(), DataDir: d.managedOpenListData(),
	}, nil
}

// StopManagedOpenList stops the sidecar process and remembers that the user
// turned it off (so it is not resumed on the next daemon start).
func (d *Daemon) StopManagedOpenList() {
	d.stopManagedOpenList(true)
}

func (d *Daemon) stopManagedOpenList(markDisabled bool) {
	managedOpenListMu.Lock()
	defer managedOpenListMu.Unlock()
	if managedOpenListCmd != nil && managedOpenListCmd.Process != nil {
		_ = managedOpenListCmd.Process.Kill()
		managedOpenListCmd = nil
		managedRunningAtomic.Store(false)
	}
	if markDisabled {
		if st := d.local.Load(); st != nil {
			_ = st.SetSettings(map[string]string{managedOpenListSetting: "0"})
		}
	}
}

// resumeManagedOpenList starts the managed OpenList on daemon startup when it
// was left enabled. It therefore follows the daemon's own startup mode
// (Windows service / autostart / manual launch).
func (d *Daemon) resumeManagedOpenList() {
	st := d.local.Load()
	if st == nil {
		return
	}
	settings, err := st.Settings()
	if err != nil || settings[managedOpenListSetting] != "1" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if _, err := d.StartManagedOpenList(ctx); err != nil {
		if d.log != nil {
			d.log.Warn("managed OpenList resume failed", "err", err.Error())
		}
	}
}
