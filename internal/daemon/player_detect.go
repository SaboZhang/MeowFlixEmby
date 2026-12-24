package daemon

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// playerDetectEnv makes the lookup injectable for tests.
type playerDetectEnv struct {
	goos     string
	getenv   func(string) string
	lookPath func(string) (string, error)
	stat     func(string) (os.FileInfo, error)
	extra    func() map[string][]string
}

func realPlayerDetectEnv() playerDetectEnv {
	return playerDetectEnv{
		goos: runtime.GOOS, getenv: os.Getenv, lookPath: exec.LookPath,
		stat: os.Stat, extra: platformPlayerCandidates,
	}
}

func fileExists(env playerDetectEnv, path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	fi, err := env.stat(path)
	return err == nil && fi != nil && !fi.IsDir()
}

func firstExisting(env playerDetectEnv, candidates []string) string {
	for _, c := range candidates {
		if fileExists(env, c) {
			return c
		}
	}
	return ""
}

// joinPath joins path segments with the separator of the target OS, not the
// host OS (unit tests run on Linux with goos=windows fixtures).
func joinPath(goos string, elems ...string) string {
	sep := "/"
	if goos == "windows" {
		sep = `\`
	}
	var clean []string
	for _, e := range elems {
		if strings.TrimSpace(e) != "" {
			clean = append(clean, strings.TrimRight(e, `/\`))
		}
	}
	return strings.Join(clean, sep)
}

// splitPathList splits PATH-like env values; Windows uses ';'.
func splitPathList(raw, goos string) []string {
	sep := ":"
	if goos == "windows" {
		sep = ";"
	}
	var out []string
	for _, p := range strings.Split(raw, sep) {
		if p = strings.TrimSpace(strings.Trim(p, `"`)); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// detectPlayerPaths finds installed external players from PATH and common
// install locations. The returned keys match players.exe: mpv, vlc, mpc-hc,
// potplayer.
func detectPlayerPaths(env playerDetectEnv) map[string]string {
	out := map[string]string{}
	names := map[string][]string{
		"mpv":       {"mpv"},
		"vlc":       {"vlc"},
		"mpc-hc":    {"mpc-hc64", "mpc-hc"},
		"potplayer": {"PotPlayerMini64", "PotPlayerMini"},
	}
	if env.goos == "windows" {
		names = map[string][]string{
			"mpv":       {"mpv.exe", "mpv"},
			"vlc":       {"vlc.exe", "vlc"},
			"mpc-hc":    {"mpc-hc64.exe", "mpc-hc.exe"},
			"potplayer": {"PotPlayerMini64.exe", "PotPlayerMini.exe", "PotPlayer64.exe", "PotPlayer.exe"},
		}
	}
	for name, list := range names {
		for _, cand := range list {
			if p, err := env.lookPath(cand); err == nil && fileExists(env, p) {
				out[name] = p
				break
			}
		}
	}

	if env.extra != nil && env.goos == "windows" {
		for name, cands := range env.extra() {
			if out[name] != "" {
				continue
			}
			if p := firstExisting(env, cands); p != "" {
				out[name] = p
			}
		}
	}

	var static = map[string][]string{}
	if env.goos == "windows" {
		pf := env.getenv("ProgramFiles")
		pf86 := env.getenv("ProgramFiles(x86)")
		local := env.getenv("LOCALAPPDATA")
		join := func(parts ...string) string { return joinPath("windows", parts...) }
		static["mpv"] = []string{
			join(pf, "mpv", "mpv.exe"), join(pf86, "mpv", "mpv.exe"),
			join(local, "Programs", "mpv", "mpv.exe"),
		}
		static["vlc"] = []string{
			join(pf, "VideoLAN", "VLC", "vlc.exe"), join(pf86, "VideoLAN", "VLC", "vlc.exe"),
		}
		static["mpc-hc"] = []string{
			join(pf, "MPC-HC", "mpc-hc64.exe"), join(pf86, "MPC-HC", "mpc-hc.exe"),
			join(pf, "MPC-HC64", "mpc-hc64.exe"), join(pf86, "MPC-HC64", "mpc-hc64.exe"),
			join(pf, "K-Lite Codec Pack", "MPC-HC64", "mpc-hc64.exe"),
			join(pf86, "K-Lite Codec Pack", "MPC-HC64", "mpc-hc64.exe"),
			join(local, "Programs", "MPC-HC", "mpc-hc64.exe"),
		}
		static["potplayer"] = []string{
			join(pf, "DAUM", "PotPlayer", "PotPlayerMini64.exe"),
			join(pf86, "DAUM", "PotPlayer", "PotPlayerMini.exe"),
			join(pf, "PotPlayer", "PotPlayerMini64.exe"),
			join(pf86, "PotPlayer", "PotPlayerMini.exe"),
		}
	} else if env.goos == "darwin" {
		static["vlc"] = []string{"/Applications/VLC.app/Contents/MacOS/VLC"}
		static["mpv"] = []string{"/Applications/mpv.app/Contents/MacOS/mpv"}
	}

	for name, cands := range static {
		if out[name] != "" {
			continue
		}
		for _, c := range cands {
			if p := firstExisting(env, []string{c}); p != "" {
				out[name] = p
				break
			}
		}
	}
	return out
}

// DetectPlayers implements the settings page auto-detect action. Keys match
// players.exe; missing players are omitted.
func (d *Daemon) DetectPlayers() map[string]string {
	return detectPlayerPaths(realPlayerDetectEnv())
}
