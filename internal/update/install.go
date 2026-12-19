package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// maxDownload caps any single download (the archives are ~10 MB).
const maxDownload = 256 << 20

// Install downloads the release described by res, verifies it against the
// release's SHA256SUMS.txt, and swaps it in for the running executable. The
// new version runs after the process restarts.
func Install(ctx context.Context, opts Options, res *Result) error {
	opts.defaults()
	if err := requireSecureTransport(opts.APIBase, opts.Mirror); err != nil {
		return err
	}
	if res == nil || !res.Installable {
		reason := "no installable update"
		if res != nil && res.Reason != "" {
			reason = res.Reason
		}
		return fmt.Errorf("update: %s", reason)
	}
	exe, err := executablePath(opts.ExePath)
	if err != nil {
		return err
	}

	tmp, err := os.MkdirTemp("", "meowflix-update-*")
	if err != nil {
		return fmt.Errorf("update: temp dir: %w", err)
	}
	defer os.RemoveAll(tmp)

	sums, rawSums, err := fetchChecksums(ctx, opts, MirrorURL(opts.Mirror, res.checksumsURL))
	if err != nil {
		return err
	}
	// A checksum file from the same mirror is not trustworthy on its own;
	// when a signing key is embedded, its signature must match.
	if TrustedPublicKeyHex != "" {
		if res.signatureURL == "" {
			return fmt.Errorf("update: release %s has no %s: %w", res.Latest, SignatureAsset, ErrSignature)
		}
		if err := verifySignature(ctx, opts, res.signatureURL, rawSums); err != nil {
			return err
		}
	}
	want, ok := sums[res.AssetName]
	if !ok {
		return fmt.Errorf("update: %s does not list %s", ChecksumsAsset, res.AssetName)
	}

	archive := filepath.Join(tmp, "archive")
	got, err := download(ctx, opts.Client, MirrorURL(opts.Mirror, res.assetURL), archive)
	if err != nil {
		return err
	}
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("update: %w for %s (got %s, want %s)", ErrChecksum, res.AssetName, got, want)
	}

	binName := "meowflix"
	if opts.GOOS == "windows" {
		binName += ".exe"
	}
	newBin := filepath.Join(tmp, binName)
	if strings.HasSuffix(res.AssetName, ".zip") {
		err = extractZip(archive, binName, newBin)
	} else {
		err = extractTarGz(archive, binName, newBin)
	}
	if err != nil {
		return err
	}
	// The Flutter shell ships in the same archive, in ui-<tag>/ (6.1).
	// Releases made before the shell existed have no such directory; the
	// browser fallback still works, so a missing directory is not an error.
	staged := filepath.Join(tmp, "staged")
	hasShell, err := extractShell(archive, res.AssetName, res.Latest, staged)
	if err != nil {
		return err
	}
	if opts.GOOS == runtime.GOOS && opts.GOARCH == runtime.GOARCH {
		if err := smokeTestFn(ctx, newBin); err != nil {
			return err
		}
	}
	if hasShell {
		if err := installShellDir(staged, res.Latest, filepath.Dir(exe)); err != nil {
			return err
		}
	}
	return replaceExecutable(exe, newBin)
}

// CleanupOld removes the backup left by a previous update. On Windows the old
// binary cannot be deleted while it runs, so this happens on the next start.
func CleanupOld() {
	if exe, err := executablePath(""); err == nil {
		_ = os.Remove(exe + ".old")
	}
}

func executablePath(p string) (string, error) {
	if p == "" {
		var err error
		if p, err = os.Executable(); err != nil {
			return "", fmt.Errorf("update: locate executable: %w", err)
		}
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		p = resolved
	}
	return filepath.Abs(p)
}

func fetchChecksums(ctx context.Context, opts Options, u string) (map[string]string, []byte, error) {
	body, err := get(ctx, opts.Client, u)
	if err != nil {
		return nil, nil, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, 1<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("update: read %s: %w", ChecksumsAsset, err)
	}
	sums := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) != 2 || len(fields[0]) != sha256.Size*2 {
			continue
		}
		sums[strings.TrimPrefix(fields[1], "*")] = fields[0] // "*name" = sha256sum binary mode
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("update: read %s: %w", ChecksumsAsset, err)
	}
	return sums, raw, nil
}

// verifySignature checks an Ed25519 signature over the raw checksum file. The
// signature is accepted as base64 or hex text.
func verifySignature(ctx context.Context, opts Options, u string, data []byte) error {
	key, err := hex.DecodeString(strings.TrimSpace(TrustedPublicKeyHex))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("update: embedded signing key is invalid")
	}
	body, err := get(ctx, opts.Client, MirrorURL(opts.Mirror, u))
	if err != nil {
		return err
	}
	defer body.Close()
	text, err := io.ReadAll(io.LimitReader(body, 4096))
	if err != nil {
		return fmt.Errorf("update: read %s: %w", SignatureAsset, err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(text)))
	if err != nil {
		sig, err = hex.DecodeString(strings.TrimSpace(string(text)))
	}
	if err != nil || len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("update: %s is not a valid ed25519 signature: %w", SignatureAsset, ErrSignature)
	}
	if !ed25519.Verify(ed25519.PublicKey(key), data, sig) {
		return fmt.Errorf("update: signature of %s does not match: %w", ChecksumsAsset, ErrSignature)
	}
	return nil
}

func get(ctx context.Context, client *http.Client, u string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("update: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: download %s: %w", u, err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, newHTTPStatusError(fmt.Sprintf("update: download %s: %s", u, resp.Status), resp.StatusCode)
	}
	return resp.Body, nil
}

// download saves u to dst and returns the hex SHA-256 of the content.
func download(ctx context.Context, client *http.Client, u, dst string) (string, error) {
	body, err := get(ctx, client, u)
	if err != nil {
		return "", err
	}
	defer body.Close()
	f, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, maxDownload+1))
	if err != nil {
		return "", fmt.Errorf("update: download %s: %w", u, err)
	}
	if n > maxDownload {
		return "", fmt.Errorf("update: download %s: larger than %d bytes", u, maxDownload)
	}
	return hex.EncodeToString(h.Sum(nil)), f.Close()
}

func extractZip(archive, binName, dst string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return fmt.Errorf("update: open zip: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || path.Base(f.Name) != binName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("update: open %s: %w", f.Name, err)
		}
		defer rc.Close()
		return writeBinary(rc, dst)
	}
	return fmt.Errorf("update: %s not found in archive", binName)
}

func extractTarGz(archive, binName, dst string) error {
	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("update: open tar.gz: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("update: %s not found in archive", binName)
		}
		if err != nil {
			return fmt.Errorf("update: read tar: %w", err)
		}
		if hdr.Typeflag == tar.TypeReg && path.Base(hdr.Name) == binName {
			return writeBinary(tr, dst)
		}
	}
}

func writeBinary(r io.Reader, dst string) error {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	n, err := io.Copy(out, io.LimitReader(r, maxDownload+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("update: extract: %w", err)
	}
	if n > maxDownload {
		return errors.New("update: extracted binary too large")
	}
	return nil
}

// smokeTestFn is swapped out by tests, whose fake binaries cannot run.
var smokeTestFn = smokeTest

// smokeTest runs `<bin> -version` to make sure the download executes here.
func smokeTest(ctx context.Context, bin string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "-version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("update: new binary failed to run: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if !strings.HasPrefix(string(out), "meowflix ") {
		return fmt.Errorf("update: new binary printed unexpected version output %q", strings.TrimSpace(string(out)))
	}
	return nil
}

// replaceExecutable moves exe aside to exe.old and puts src in its place.
// Renaming a running executable is allowed on Windows (deleting is not).
func replaceExecutable(exe, src string) error {
	staged := exe + ".new"
	if err := copyFile(src, staged); err != nil {
		return fmt.Errorf("update: stage new binary: %w", err)
	}
	old := exe + ".old"
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		_ = os.Remove(staged)
		return fmt.Errorf("update: move current binary aside: %w", err)
	}
	if err := os.Rename(staged, exe); err != nil {
		if rerr := os.Rename(old, exe); rerr != nil {
			return fmt.Errorf("update: install new binary: %w (restore failed: %v; previous binary is at %s)", err, rerr, old)
		}
		_ = os.Remove(staged)
		return fmt.Errorf("update: install new binary: %w", err)
	}
	if runtime.GOOS != "windows" {
		_ = os.Remove(old)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}
