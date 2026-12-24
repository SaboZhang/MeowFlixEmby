//go:build windows

package daemon

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/sys/windows/registry"
)

var playerExeNames = map[string][]string{
	"mpv":       {"mpv.exe"},
	"vlc":       {"vlc.exe"},
	"mpc-hc":    {"mpc-hc64.exe", "mpc-hc.exe"},
	"potplayer": {"PotPlayerMini64.exe", "PotPlayerMini.exe", "PotPlayer64.exe", "PotPlayer.exe"},
}

func playerFromName(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.Contains(l, "potplayer"):
		return "potplayer"
	case strings.Contains(l, "mpc-hc") || strings.Contains(l, "mpc-hc64"):
		return "mpc-hc"
	case strings.Contains(l, "vlc"):
		return "vlc"
	case strings.Contains(l, "mpv"):
		return "mpv"
	}
	return ""
}

func addDirCandidates(out map[string][]string, player, dir string) {
	if player == "" || dir == "" {
		return
	}
	dir = strings.Trim(strings.TrimSpace(dir), `"`)
	if dir == "" {
		return
	}
	for _, exe := range playerExeNames[player] {
		out[player] = append(out[player], filepath.Join(dir, exe))
	}
}

// scanCommonPlayerDirs looks for portable installs under Program Files on
// every fixed drive (for example E:\Program Files (x86)\mpv.net).
func scanCommonPlayerDirs(out map[string][]string) {
	for _, drive := range "CDEFGHIJKLMNOPQRSTUVWXYZ" {
		root := string(drive) + `:\`
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		for _, pf := range []string{"Program Files", "Program Files (x86)"} {
			base := filepath.Join(root, pf)
			entries, err := os.ReadDir(base)
			if err != nil {
				continue
			}
			names := make([]string, 0, len(entries))
			for _, e := range entries {
				if e.IsDir() {
					names = append(names, e.Name())
				}
			}
			sort.Strings(names)
			for _, name := range names {
				player := playerFromName(name)
				if player == "" {
					continue
				}
				addDirCandidates(out, player, filepath.Join(base, name))
			}
		}
	}
}

// platformPlayerCandidates reads Windows App Paths and Uninstall registry
// entries so players installed outside Program Files / PATH are still found.
func platformPlayerCandidates() map[string][]string {
	out := map[string][]string{}
	roots := []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER}
	appPathKeys := []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\App Paths`,
	}
	for _, root := range roots {
		for _, keyPath := range appPathKeys {
			k, err := registry.OpenKey(root, keyPath, registry.READ)
			if err != nil {
				continue
			}
			names, _ := k.ReadSubKeyNames(-1)
			for _, sub := range names {
				sk, err := registry.OpenKey(root, keyPath+`\`+sub, registry.READ)
				if err != nil {
					continue
				}
				val, _, _ := sk.GetStringValue("")
				sk.Close()
				cleanVal := strings.Trim(strings.TrimSpace(val), `"`)
				player := playerFromName(sub)
				if player == "" {
					player = playerFromName(cleanVal)
				}
				if player != "" && cleanVal != "" {
					out[player] = append(out[player], cleanVal)
					addDirCandidates(out, player, filepath.Dir(cleanVal))
				}
			}
			k.Close()
		}
	}

	uninstallKeys := []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	}
	for _, root := range roots {
		for _, keyPath := range uninstallKeys {
			k, err := registry.OpenKey(root, keyPath, registry.READ)
			if err != nil {
				continue
			}
			names, _ := k.ReadSubKeyNames(-1)
			for _, sub := range names {
				sk, err := registry.OpenKey(root, keyPath+`\`+sub, registry.READ)
				if err != nil {
					continue
				}
				display, _, _ := sk.GetStringValue("DisplayName")
				player := playerFromName(display)
				if player == "" {
					sk.Close()
					continue
				}
				if dir, _, err := sk.GetStringValue("InstallLocation"); err == nil && dir != "" {
					addDirCandidates(out, player, dir)
				}
				if icon, _, err := sk.GetStringValue("DisplayIcon"); err == nil && icon != "" {
					icon = strings.Trim(strings.TrimSpace(icon), `"`)
					if i := strings.IndexByte(icon, ','); i >= 0 {
						icon = strings.Trim(icon[:i], `"`)
					}
					if exe := filepath.Base(icon); strings.HasSuffix(strings.ToLower(exe), ".exe") {
						out[player] = append(out[player], icon)
					}
					addDirCandidates(out, player, filepath.Dir(icon))
				}
				sk.Close()
			}
			k.Close()
		}
	}
	scanCommonPlayerDirs(out)
	return out
}
