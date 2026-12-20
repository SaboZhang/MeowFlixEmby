// Package daemon supervises the MeowFlix app in console and service mode.
//
// It owns everything around the cast session itself: watching the config file
// and applying changes without a restart, the local settings page, the tray
// icon, and update checks. Config changes that affect casting restart the app
// instance, deferred while something is playing so a save never kills a movie.
package daemon

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/EasyTidy/MeowFlix/internal/agentclient"
	"github.com/EasyTidy/MeowFlix/internal/app"
	"github.com/EasyTidy/MeowFlix/internal/config"
	"github.com/EasyTidy/MeowFlix/internal/i18n"
	"github.com/EasyTidy/MeowFlix/internal/install"
	"github.com/EasyTidy/MeowFlix/internal/instance"
	"github.com/EasyTidy/MeowFlix/internal/trakt"
	"github.com/EasyTidy/MeowFlix/internal/traktsync"
	"github.com/EasyTidy/MeowFlix/internal/tray"
	"github.com/EasyTidy/MeowFlix/internal/ui"
	"github.com/EasyTidy/MeowFlix/internal/update"
	"github.com/EasyTidy/MeowFlix/pkg/mediaserver"
	"github.com/EasyTidy/MeowFlix/pkg/playback"
	"github.com/EasyTidy/MeowFlix/pkg/remote"
	"github.com/EasyTidy/MeowFlix/pkg/scrape"
)

// Mode is how the process was launched.
type Mode int

const (
	// ModeConsole is a foreground / autostart process in the user's session.
	ModeConsole Mode = iota
	// ModeService runs under the Windows Service Control Manager (session 0:
	// no desktop, so no tray).
	ModeService
)

// BuildInfo is the version metadata injected at build time.
type BuildInfo struct {
	Version, Commit, Date string
}

// Options configures a Daemon.
type Options struct {
	ConfigPath string // absolute path of the config file
	// Exe is the running binary, shown to the settings page so an MCP client
	// config can name this exact file (the install directory is not fixed).
	Exe   string
	Mode  Mode
	Build BuildInfo
	// OpenSettings opens the settings page in the browser once it is up
	// (meowflix.exe was double-clicked and no daemon was running yet).
	OpenSettings bool
}

// ErrRestart is returned by Run after an update was installed: the caller
// should start the (new) executable again.
var ErrRestart = errors.New("daemon: restart requested")

const (
	pollInterval      = time.Second
	stopTimeout       = 15 * time.Second
	firstUpdateDelay  = time.Minute
	minRetryDelay     = 10 * time.Second
	maxRetryDelay     = 5 * time.Minute
	healthyRunResetAt = time.Minute
)

// appRun is one running app instance.
type appRun struct {
	app     *app.App
	cancel  context.CancelFunc
	done    chan error
	started time.Time
}

type fileStamp struct {
	mod  time.Time
	size int64
	ok   bool
}

// Daemon is the supervisor. Create with New, then call Run once.
type Daemon struct {
	opts  Options
	log   *slog.Logger
	level *slog.LevelVar
	sink  *logSink
	ctx   context.Context // valid during Run

	auth      *ui.Auth
	started   time.Time
	reloadCh  chan chan struct{}
	quitCh    chan struct{}
	quitOnce  sync.Once
	installMu sync.Mutex
	curApp    atomic.Pointer[app.App]
	restartCh chan struct{}
	// currentServer is a runtime-only Emby server choice (side nav switch);
	// 0 means the config file's server. It resets when the daemon restarts.
	currentServer   atomic.Int64
	local           atomic.Pointer[scrape.Store] // local scraped library (nil when disabled)
	agentTraktCache *agentTraktCache             // 5-minute single-flight cache for agent reads
	scrapeDBPath    string                       // database currently open in local
	imageBase       atomic.Value                 // string: TMDB image base for the image proxy
	libCfg          atomic.Value                 // config.LibraryConfig for the UI
	scrapeCfg       atomic.Value                 // config.ScrapeConfig for the scraper UI

	localPlayMu   sync.Mutex
	localPlaySess *localPlaySession

	builtinMu   sync.Mutex
	builtinSess *builtinSession
	builtinSeen map[string]struct{}
	builtinDone map[string]struct{}

	managedResumeOnce sync.Once

	scrapeMu      sync.Mutex
	scrapeRunning bool
	scrapePhase   string
	scrapeTotal   int
	scrapeDone    int
	scrapeMatched int
	scrapeFailed  int
	scrapeCurrent string
	scrapeErr     string
	scrapeDirs    int
	scrapeEmpty   int
	scrapeCancel  context.CancelFunc
	logoOnce      sync.Once

	// Background manual identification (see enqueueIdentify).
	identifyMu       sync.Mutex
	identifyQueue    chan identifyTask
	identifyRunning  bool
	identifyCurrent  string
	identifyDone     int
	identifyTotal    int
	identifyErr      string
	identifyFinished int

	// Background "repair missing metadata" pass.
	repairMu       sync.Mutex
	repairRunning  bool
	repairCurrent  string
	repairDone     int
	repairTotal    int
	repairFixed    int
	repairErr      string
	repairFinished int

	// Trakt integration state.
	traktMu       sync.Mutex
	traktErr      string
	traktCurrent  *traktScrobble
	traktPresence *traktPresence
	// Entities whose remote playback progress came from our own active/recent
	// Trakt Check-in. The sync engine ignores their remote progress snapshot
	// until the next successful round pushes the authoritative local progress.
	traktPlaybackEcho       map[string]bool
	traktPlaybackEchoActive string
	traktDevice             *trakt.DeviceCode // pending OAuth device challenge
	traktPending            *pendingAuth      // pending PKCE authorization
	traktAPIBase            string            // test override for the Trakt API base
	traktAuthBase           string            // test override for the Trakt OAuth base
	// Auto-backfilled episodes that could not be mapped to Trakt (no TMDB id)
	// and were only marked locally since the daemon started.
	backfillSkipped atomic.Int64

	// Two-way Trakt sync scheduler and engine (see internal/daemon/traktsync.go).
	traktSyncOpsMu         sync.Mutex // serializes configure / reconnect / reset
	traktSyncMu            sync.Mutex // guards the fields below
	traktSyncEngine        *traktsync.Engine
	traktSyncEngineStore   *scrape.Store
	traktSyncSched         *traktSyncScheduler
	traktSyncSchedEngine   *traktsync.Engine
	traktSyncSchedInterval time.Duration
	// Test seams for the scheduler and engine (nil in production).
	traktSyncRemote   func(*scrape.Store) traktsync.Remote
	traktSyncNow      func() time.Time
	traktSyncTimerFn  func(time.Duration) (<-chan time.Time, func())
	traktSyncTickerFn func(time.Duration) (<-chan time.Time, func())
	traktSyncAfterRun func(traktsync.Summary, error)
	traktSyncDebounce time.Duration // 0 = defaultTraktSyncDebounce

	// Owned by the Run goroutine.
	cfg        *config.Config                // last valid config (env applied)
	cfgAtomic  atomic.Pointer[config.Config] // same value, readable from HTTP handlers
	shell      *config.Config                // last config whose log/ui/tray/update parts were applied
	exeOnce    sync.Once
	exePath    string // executable path resolved once, before any in-place update
	run        *appRun
	stamp      fileStamp
	seen       fileStamp
	hash       [sha256.Size]byte
	retryDelay time.Duration
	retry      *time.Timer
	updTimer   *time.Timer
	lastCheck  time.Time
	uiSrv      *ui.Server
	uiListen   string
	lanSrv     *http.Server
	lanListen  string
	lanCaller  *agentclient.Caller

	// events fans state changes out to the desktop shell (ui.EventPublisher).
	events *ui.EventHub

	mu           sync.Mutex // guards trayT, trayStarting, st and libraryRev
	trayT        tray.Tray
	trayStarting bool  // a background tray.Start is in flight
	libraryRev   int64 // bumped on library changes; part of the event snapshot

	windowJobMu sync.Mutex
	windowJob   *killJob
	st          struct {
		state          string
		err            i18n.Msg
		pendingReload  bool
		pendingRestart bool
		notes          map[string]i18n.Msg
		update         *update.Result
		updateErr      i18n.Msg
		updating       bool
		ui             *ui.Server // mirror of uiSrv for other goroutines
		logFile        string
		icon           string
		theme          string
		lang           string // ui.language as configured
		nav            string // nav.position: top | side
		navStart       string // nav.start: expanded | collapsed
		navSearch      bool   // nav.search: rail keeps its search field
		navGenres      []string
		navItems       []config.NavItemConfig
		topFade        bool   // library.top_fade: header melts into the artwork
		ambient        string // library.ambient: follow | theme
		backdrop       string // ui.backdrop: off | mica
		font           string // ui.font: "" (bundled) | system family
		imageCache     bool   // ui.image_cache
		imageCacheDays int    // ui.image_cache_days
		updateCfg      config.UpdateConfig
	}
}

// New creates a daemon. Logging goes to stderr until the config names a file.
func New(opts Options) *Daemon {
	d := &Daemon{
		opts:            opts,
		level:           new(slog.LevelVar),
		sink:            newLogSink(),
		auth:            ui.NewAuth(),
		events:          ui.NewEventHub(),
		started:         time.Now(),
		agentTraktCache: newAgentTraktCache(),
		reloadCh:        make(chan chan struct{}),
		quitCh:          make(chan struct{}),
	}
	d.log = slog.New(slog.NewTextHandler(d.sink, &slog.HandlerOptions{Level: d.level}))
	d.st.state = "starting"
	d.st.notes = map[string]i18n.Msg{}
	return d
}

// Logger is the daemon's logger (its output follows log.* in the config).
func (d *Daemon) Logger() *slog.Logger { return d.log }

// Run supervises until ctx is cancelled or Quit is called (returns nil), or
// an installed update needs a restart (returns ErrRestart).
func (d *Daemon) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	d.ctx = ctx
	d.restartCh = make(chan struct{}, 1)
	defer d.sink.close()

	update.CleanupOld()
	d.log.Info("MeowFlix supervisor starting",
		slog.String("version", d.opts.Build.Version), slog.String("config", d.opts.ConfigPath))
	// The instance lock is the atomic half of the single-instance check: two
	// starts racing through the PID record (autostart and a shortcut) would
	// both pass it and run two daemons with the same device id.
	release, locked := instance.Lock(d.opts.ConfigPath)
	if !locked {
		if d.opts.Mode == ModeConsole {
			d.log.Error("already running; double-click meowflix.exe to open its settings")
			return ErrAlreadyRunning
		}
		d.log.Info("waiting for the running instance to exit")
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for !locked {
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
			}
			release, locked = instance.Lock(d.opts.ConfigPath)
		}
	}
	defer release()
	if err := d.awaitSingleInstance(ctx); err != nil {
		return err
	}
	defer instance.Remove(d.opts.ConfigPath, os.Getpid())
	// Create the named kill-on-close job before any settings window is
	// spawned, so both the daemon and the -settings process can put the
	// window into the same job.
	d.windowJobMu.Lock()
	if d.windowJob == nil {
		d.windowJob = newKillJob(instance.WindowJobName(d.opts.ConfigPath))
	}
	d.windowJobMu.Unlock()
	// A first install has no config file yet. Write the defaults so the app
	// starts in a normal state instead of config_error, and so the settings
	// page has a file to save into. A read-only install directory falls back
	// to the built-in defaults, which the native shell can still repair.
	ensure := config.EnsureFile
	if install.Dev() {
		ensure = config.EnsureDevFile
	}
	if err := ensure(d.opts.ConfigPath); err != nil {
		d.log.Warn("cannot write the default config", slog.String("err", err.Error()))
	}
	d.reload(true)
	d.cleanupShellDirs()
	d.maybeHealShell()
	if d.opts.OpenSettings {
		d.openSettings()
	}

	poll := time.NewTicker(pollInterval)
	defer poll.Stop()
	for {
		select {
		case <-ctx.Done():
			d.shutdown()
			return nil
		case <-d.quitCh:
			d.shutdown()
			return nil
		case ack := <-d.reloadCh:
			d.reload(true)
			close(ack)
		case <-d.restartCh:
			d.restartApp()
		case <-poll.C:
			d.pollConfig()
			if d.applyPending() {
				d.shutdown()
				return ErrRestart
			}
		case err := <-d.appDone():
			d.onAppExit(err)
		case <-timerC(d.retry):
			d.retry = nil
			if d.cfg != nil && d.run == nil {
				d.startApp()
			}
		case <-timerC(d.updTimer):
			d.updTimer = nil
			d.scheduledUpdateCheck()
		}
	}
}

// ErrAlreadyRunning means another instance serves the same config.
var ErrAlreadyRunning = errors.New("MeowFlix is already running with this config")

// awaitSingleInstance keeps one daemon per config file: two would both
// answer every cast with the same device id. A console start gives up; the
// service waits, which is how a console instance hands over to it.
func (d *Daemon) awaitSingleInstance(ctx context.Context) error {
	rec := instance.Running(d.opts.ConfigPath)
	if rec == nil {
		return nil
	}
	if d.opts.Mode == ModeConsole {
		d.log.Error("already running; double-click meowflix.exe to open its settings", slog.Int("pid", rec.PID))
		return fmt.Errorf("%w (PID %d)", ErrAlreadyRunning, rec.PID)
	}
	d.log.Info("waiting for the running instance to exit", slog.Int("pid", rec.PID))
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for instance.Running(d.opts.ConfigPath) != nil {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
	return nil
}

func timerC(t *time.Timer) <-chan time.Time {
	if t == nil {
		return nil
	}
	return t.C
}

func (d *Daemon) appDone() <-chan error {
	if d.run == nil {
		return nil
	}
	return d.run.done
}

// ---- config -----------------------------------------------------------------

func statFile(path string) fileStamp {
	fi, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{mod: fi.ModTime(), size: fi.Size(), ok: true}
}

// pollConfig reloads once the file has changed and then stayed unchanged for
// one poll, so an editor's truncate-then-write is not read half-way.
func (d *Daemon) pollConfig() {
	st := statFile(d.opts.ConfigPath)
	if st == d.stamp {
		d.seen = st
		return
	}
	if st != d.seen {
		d.seen = st
		return
	}
	d.reload(false)
}

// reload reads the config file and applies it. force re-applies even when
// the content is unchanged (explicit reload requests).
func (d *Daemon) reload(force bool) {
	path := d.opts.ConfigPath
	d.stamp = statFile(path)
	d.seen = d.stamp
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = i18n.Errorf(i18n.KeyDaemonConfigMissing, path)
		}
		d.configError(err, nil)
		return
	}
	sum := sha256.Sum256(raw)
	if !force && sum == d.hash {
		return
	}
	d.hash = sum

	cfg, err := config.ParseBytes(raw, path, true)
	if err != nil {
		d.configError(err, nil)
		return
	}
	if install.Dev() {
		cfg.ApplyDevDefaults()
	}
	if err := cfg.Validate(); err != nil {
		d.configError(fmt.Errorf("invalid config: %w", err), cfg)
		return
	}
	d.apply(cfg)
}

// configError records a bad config. The running app keeps its old config;
// if nothing runs yet, the parts of cfg that do validate on their own (ui,
// tray, update, log) are still applied so the settings page can fix it.
func (d *Daemon) configError(err error, cfg *config.Config) {
	if d.cfg != nil {
		d.log.Error("config reload failed; keeping the previous config", slog.String("err", err.Error()))
		d.setStatus(func() { d.st.err = i18n.M(i18n.KeyDaemonConfigInvalid, err) })
		return
	}
	d.log.Error("config not usable", slog.String("err", err.Error()))
	if cfg == nil {
		cfg = config.Default()
		if install.Dev() {
			cfg.ApplyDevDefaults()
		}
	}
	d.applyShell(sanitizeShell(cfg))
	d.setStatus(func() {
		d.st.state = "config_error"
		d.st.err = i18n.M("%s", err)
	})
	if d.uiSrv != nil {
		d.log.Info("double-click meowflix.exe (or use the tray menu) to open the settings page and fix the config")
	}
}

// sanitizeShell replaces invalid ui/update settings with defaults so a broken
// config cannot also disable the page needed to repair it.
func sanitizeShell(cfg *config.Config) *config.Config {
	cp := cfg.Clone()
	def := config.Default()
	if install.Dev() {
		def.ApplyDevDefaults()
	}
	if cp.UI.Validate() != nil {
		cp.UI = def.UI
	}
	if cp.Update.Validate() != nil {
		cp.Update = def.Update
	}
	if cp.Tray.Validate() != nil {
		cp.Tray.Icon = def.Tray.Icon
	}
	return cp
}

func (d *Daemon) apply(cfg *config.Config) {
	old := d.cfg
	d.cfg = cfg
	d.cfgAtomic.Store(cfg)
	d.applyShell(cfg)
	d.publishConfig()
	d.setStatus(func() { d.st.err = i18n.Msg{} })

	switch {
	case d.run == nil:
		if old == nil || !coreEqual(old, cfg) || d.retry == nil {
			d.stopRetry()
			d.retryDelay = 0
			d.startApp()
		}
	case old != nil && coreEqual(old, cfg):
		d.log.Info("config reloaded (no change to casting settings)")
	case d.run.app.Playing():
		d.log.Info("config changed; restart deferred until playback ends")
		d.setStatus(func() { d.st.pendingReload = true })
	default:
		d.log.Info("config changed; restarting cast session")
		d.restartApp()
	}
}

// coreEqual reports whether a and b agree on everything the app instance
// uses (all sections except log, ui, tray and update).
func coreEqual(a, b *config.Config) bool {
	strip := func(c *config.Config) string {
		cp := c.Clone()
		cp.Log, cp.UI, cp.Tray, cp.Update = config.LogConfig{}, config.UIConfig{}, config.TrayConfig{}, config.UpdateConfig{}
		// Scrape and library settings are applied live (configureScrape /
		// libCfg), not by the app instance, so changing them must not restart
		// the cast session or kill local playback. The nav section is shell
		// chrome and is applied live too.
		cp.Scrape, cp.Library = config.ScrapeConfig{}, config.LibraryConfig{}
		cp.Nav = config.NavConfig{}
		// Agent (playback switch + LAN listener) is applied live too, so
		// toggling it must not restart the cast session.
		cp.Agent = config.AgentConfig{}
		// Skip settings hold *bool pointers; compared separately below.
		cp.Playback.Skip = config.SkipConfig{}
		return fmt.Sprintf("%+v", *cp)
	}
	if strip(a) != strip(b) {
		return false
	}
	sa, sb := a.Playback.Skip, b.Playback.Skip
	return sa.AutoIntroOn() == sb.AutoIntroOn() &&
		sa.AutoOutroOn() == sb.AutoOutroOn() &&
		sa.ExternalLookupOn() == sb.ExternalLookupOn() &&
		sa.ExternalURL == sb.ExternalURL
}

func (d *Daemon) applyShell(cfg *config.Config) {
	old := d.shell
	d.shell = cfg
	d.configureLog(cfg.Log)
	i18n.SetDefault(cfg.UI.Language)
	d.setStatus(func() {
		d.st.theme, d.st.lang = cfg.UI.Theme, cfg.UI.Language
		d.st.nav = cfg.NavPosition()
		d.st.navStart = cfg.Nav.Start
		if d.st.navStart == "" {
			d.st.navStart = "expanded"
		}
		d.st.navSearch = cfg.Nav.SearchShown()
		d.st.navGenres = cfg.Nav.Genres
		d.st.navItems = cfg.Nav.NavItems()
		d.st.topFade, d.st.ambient = cfg.Library.TopFade, cfg.Library.Ambient
		d.st.backdrop = cfg.UI.Backdrop
		d.st.font = cfg.UI.Font
		d.st.imageCache = cfg.UI.ImageCache
		d.st.imageCacheDays = cfg.UI.ImageCacheDays
		if d.st.imageCacheDays <= 0 {
			d.st.imageCacheDays = config.DefaultImageCacheDays
		}
	})
	d.relabelTray()
	if old == nil || old.UI != cfg.UI {
		d.configureUI(cfg.UI)
	}
	if old == nil || !reflect.DeepEqual(old.Agent.LAN, cfg.Agent.LAN) {
		d.configureLAN(cfg.Agent.LAN)
	}
	if old == nil || old.Tray != cfg.Tray {
		d.setStatus(func() { d.st.icon = cfg.Tray.IconStyle() })
		d.configureTray(cfg.Tray)
	}
	if old == nil || old.Update != cfg.Update {
		d.configureUpdate(cfg.Update)
	}
	if old == nil || !reflect.DeepEqual(old.Scrape, cfg.Scrape) {
		d.configureScrape(cfg.Scrape)
	}
	if old == nil || !reflect.DeepEqual(old.Library, cfg.Library) {
		d.libCfg.Store(cfg.Library)
	}
	d.configureTraktSync()
}

func (d *Daemon) configureLog(c config.LogConfig) {
	d.level.Set(ParseLevel(c.Level))
	d.sink.setMask(c.MaskSensitive)
	file := c.File
	if file != "" {
		// Relative to the config file, not the working directory: the
		// autostart launcher (wscript) starts us from a different folder,
		// which used to send the log somewhere unexpected or nowhere.
		if !filepath.IsAbs(file) {
			file = filepath.Join(filepath.Dir(d.opts.ConfigPath), file)
		}
		if abs, err := filepath.Abs(file); err == nil {
			file = abs
		}
	}
	if err := d.sink.setFile(file); err != nil {
		d.log.Error("cannot open log file; logging to stderr", slog.String("file", file), slog.String("err", err.Error()))
		file = ""
	}
	d.setStatus(func() { d.st.logFile = file })
}

// safeGo runs fn in a goroutine with a recover, so a panic in a background
// task (scan, backfill, update check) logs instead of killing the daemon.
func (d *Daemon) safeGo(task string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				d.log.Error("background task panicked", slog.String("task", task),
					slog.Any("panic", r), slog.String("stack", string(debug.Stack())))
			}
		}()
		fn()
	}()
}

// executable returns the path of this binary, resolved once at startup.
// After an in-place update os.Executable can resolve to the renamed/deleted
// ".old" file on Linux.
func (d *Daemon) executable() string {
	d.exeOnce.Do(func() {
		if p, err := os.Executable(); err == nil {
			if resolved, err := filepath.EvalSymlinks(p); err == nil {
				p = resolved
			}
			d.exePath = p
		}
	})
	return d.exePath
}

// config returns the current config for goroutines outside the supervisor
// loop (HTTP handlers), or nil before the first valid config was loaded.
func (d *Daemon) config() *config.Config { return d.cfgAtomic.Load() }

// LogTail implements ui.Backend: the last lines of the log file, reading at
// most the trailing 256 KiB so a rotated-away giant file cannot be loaded
// into the shell.
func (d *Daemon) LogTail(lines int) (string, error) {
	d.mu.Lock()
	file := d.st.logFile
	d.mu.Unlock()
	if file == "" {
		return "", errors.New("no log file configured (set log.file)")
	}
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	const maxBytes = 256 << 10
	fi, err := f.Stat()
	if err != nil {
		return "", err
	}
	start := fi.Size() - maxBytes
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return "", err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	text := string(data)
	if start > 0 {
		// The window may begin mid-line; drop the partial first line.
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			text = text[i+1:]
		}
	}
	all := strings.Split(strings.TrimRight(text, "\r\n"), "\n")
	if lines > 0 && len(all) > lines {
		all = all[len(all)-lines:]
	}
	return strings.Join(all, "\n"), nil
}

// ---- app lifecycle ------------------------------------------------------------

func (d *Daemon) startApp() {
	// A runtime switch from the side navigation overrides the config for this
	// app instance only; the config file is never rewritten by it.
	cfg := *d.cfg
	if id := d.currentServer.Load(); id > 0 {
		if st := d.local.Load(); st != nil {
			if srv, err := st.EmbyServerByID(id); err == nil && srv != nil {
				cfg.Server.Type = config.ServerType(srv.Type)
				cfg.Server.Address = srv.Address
				cfg.Server.Username = srv.Username
				cfg.Server.Password = srv.Password
				cfg.Server.APIKey = srv.APIKey
				if srv.DeviceName != "" {
					cfg.Server.DeviceName = srv.DeviceName
				}
				cfg.Server.SkipTLSVerify = srv.SkipTLSVerify
			}
		}
	}
	a := app.New(&cfg, d.log, filepath.Dir(d.opts.ConfigPath))
	a.SetSkipResolver(daemonSkipResolver{d})
	ctx, cancel := context.WithCancel(d.ctx)
	r := &appRun{app: a, cancel: cancel, done: make(chan error, 1), started: time.Now()}
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				d.log.Error("app panicked", slog.Any("panic", rec), slog.String("stack", string(debug.Stack())))
				r.done <- fmt.Errorf("app panic: %v", rec)
			}
		}()
		r.done <- a.Run(ctx)
	}()
	d.run = r
	d.curApp.Store(a)
	d.setStatus(func() {
		d.st.state = "running"
		d.st.pendingReload = false
	})
	d.refreshTray()
}

func (d *Daemon) stopApp() {
	r := d.run
	if r == nil {
		return
	}
	d.run = nil
	d.curApp.Store(nil)
	r.cancel()
	select {
	case <-r.done:
	case <-time.After(stopTimeout):
		d.log.Warn("cast session did not stop in time")
	}
}

func (d *Daemon) restartApp() {
	d.stopApp()
	d.startApp()
}

func (d *Daemon) onAppExit(err error) {
	r := d.run
	d.run = nil
	d.curApp.Store(nil)
	r.cancel()
	if err == nil {
		err = errors.New("cast session ended unexpectedly")
	}
	if time.Since(r.started) > healthyRunResetAt {
		d.retryDelay = 0
	}
	d.retryDelay = min(max(minRetryDelay, d.retryDelay*2), maxRetryDelay)
	d.log.Error("cast session failed; retrying", slog.String("err", err.Error()), slog.Duration("in", d.retryDelay))
	d.stopRetry()
	d.retry = time.NewTimer(d.retryDelay)
	d.setStatus(func() {
		d.st.state = "retrying"
		d.st.err = i18n.M(i18n.KeyDaemonRetryIn, err, d.retryDelay)
	})
	d.refreshTray()
}

func (d *Daemon) stopRetry() {
	if d.retry != nil {
		d.retry.Stop()
		d.retry = nil
	}
}

// applyPending runs deferred work once nothing is playing. It returns true
// when the process should restart into a newly installed version.
func (d *Daemon) applyPending() bool {
	if d.run != nil && d.run.app.Playing() {
		return false
	}
	d.mu.Lock()
	reload, restart := d.st.pendingReload, d.st.pendingRestart
	d.mu.Unlock()
	if restart {
		d.log.Info("restarting into the installed update")
		return true
	}
	if reload && d.run != nil {
		d.log.Info("playback ended; applying the deferred config change")
		d.restartApp()
	}
	return false
}

func (d *Daemon) shutdown() {
	d.stopRetry()
	if d.updTimer != nil {
		d.updTimer.Stop()
		d.updTimer = nil
	}
	d.cancelTraktSyncScheduler()
	d.stopApp()
	if d.uiSrv != nil {
		d.uiSrv.Close()
		d.setUIServer(nil)
	}
	d.stopLAN()
	d.cancelScrape()
	d.stopManagedOpenList(false)
	d.closeTray()
	d.windowJobMu.Lock()
	if d.windowJob != nil {
		d.windowJob.close()
		d.windowJob = nil
	}
	d.windowJobMu.Unlock()
	if st := d.local.Swap(nil); st != nil {
		_ = st.Close()
	}
	d.setStatus(func() { d.st.state = "stopped" })
	d.log.Info("MeowFlix stopped")
}

// Quit asks Run to stop (used by the tray menu).
func (d *Daemon) Quit() {
	d.quitOnce.Do(func() { close(d.quitCh) })
}

// ---- status (ui.Backend) ------------------------------------------------------

func (d *Daemon) setStatus(fn func()) {
	d.mu.Lock()
	fn()
	d.mu.Unlock()
	d.publishStatus()
}

// publishStatus pushes a full status snapshot to the desktop shell. It runs
// after the lock is released, so Status can take it again.
func (d *Daemon) publishStatus() {
	if d.events == nil || d.events.Len() == 0 {
		return
	}
	st := d.Status(d.st.lang)
	d.events.Publish(ui.EventStatus, st)
	d.events.Publish(ui.EventNowPlaying, st.NowPlaying)
}

// publishScrape pushes the scrape progress. The scrape engine calls it from
// its progress callback, so it must stay cheap.
func (d *Daemon) publishScrape() {
	if d.events == nil || d.events.Len() == 0 {
		return
	}
	d.events.Publish(ui.EventScrape, d.ScrapeStatus())
}

// publishTrakt pushes the Trakt authorization state.
func (d *Daemon) publishTrakt() {
	if d.events == nil || d.events.Len() == 0 {
		return
	}
	d.events.Publish(ui.EventTrakt, d.TraktStatus())
}

// publishNowPlaying pushes the current local/cast playback state. Local
// progress ticks call it a few times a second at most, so the bar follows the
// player without polling.
func (d *Daemon) publishNowPlaying() {
	if d.events == nil || d.events.Len() == 0 {
		return
	}
	d.events.Publish(ui.EventNowPlaying, d.nowPlaying(d.curApp.Load()))
}

// publishLibrary tells the shell that the local library changed. ids lists the
// affected items; an empty list means "reload everything" (a scan, a repair
// pass, or a library being added/removed).
func (d *Daemon) publishLibrary(ids ...int64) {
	// The revision advances even with no subscribers, so the reconnect
	// snapshot is always newer than anything a client saw before.
	d.mu.Lock()
	d.libraryRev++
	rev := d.libraryRev
	d.mu.Unlock()
	if d.events == nil || d.events.Len() == 0 {
		return
	}
	if ids == nil {
		ids = []int64{}
	}
	d.events.Publish(ui.EventLibrary, ui.LibrarySnapshot{Revision: rev, IDs: ids})
}

// LibraryRevision implements ui.LibraryRevisioner for the reconnect snapshot.
func (d *Daemon) LibraryRevision() int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.libraryRev
}

// publishConfig tells the shell that the config file was reloaded. The shell
// refetches GET /api/config; the event carries no data.
func (d *Daemon) publishConfig() {
	if d.events == nil || d.events.Len() == 0 {
		return
	}
	d.events.Publish(ui.EventConfig, map[string]any{})
}

// SubscribeEvents implements ui.EventPublisher.
func (d *Daemon) SubscribeEvents(fn func(ui.Event)) (cancel func()) {
	if d.events == nil {
		return func() {}
	}
	return d.events.SubscribeFunc(fn)
}

func (d *Daemon) setNote(key string, msg i18n.Msg) {
	d.setStatus(func() {
		if msg.Empty() {
			delete(d.st.notes, key)
		} else {
			d.st.notes[key] = msg
		}
	})
}

// setUIServer sets the settings server (Run goroutine) and its mirror.
func (d *Daemon) setUIServer(srv *ui.Server) {
	d.uiSrv = srv
	d.setStatus(func() { d.st.ui = srv })
}

// embyStatus returns the optional casting plugin state for the settings page.
func embyStatus(a *app.App) *ui.EmbyStatus {
	if a == nil {
		return &ui.EmbyStatus{Enabled: true, State: "starting"}
	}
	enabled, state, msg := a.PluginStatus()
	return &ui.EmbyStatus{Enabled: enabled, State: state, Error: msg}
}

// nowPlaying merges both sessions for the shell's now-playing bar: a cast
// session wins, and local-library playback (which the cast controller does not
// track) fills in when nothing is cast. This merge must stay out of
// ui.Player.NowPlaying: that façade drives transport commands, and reporting a
// local session as cast sends them to the wrong controller.
func (d *Daemon) nowPlaying(a *app.App) *playback.NowPlaying {
	if np := d.builtinNowPlaying(); np != nil {
		return np
	}
	if a == nil {
		return nil
	}
	if np := a.NowPlaying(); np != nil {
		return np
	}
	return a.LocalNowPlaying()
}

// configureScrape opens (or closes) the local scraped-library database.
func (d *Daemon) configureScrape(c config.ScrapeConfig) {
	d.setNote("scrape", i18n.Msg{})
	if !c.Enabled {
		if old := d.local.Swap(nil); old != nil {
			_ = old.Close()
		}
		d.scrapeDBPath = ""
		if c.TMDB.ImageBase == "" {
			c.TMDB.ImageBase = config.DefaultTMDBImages
		}
		d.imageBase.Store(c.TMDB.ImageBase)
		d.scrapeCfg.Store(c)
		return
	}
	db := c.DB
	if db == "" {
		db = config.DefaultScrapeDB
	}
	if !filepath.IsAbs(db) {
		db = filepath.Join(filepath.Dir(d.opts.ConfigPath), db)
	}
	// Same database already open: this is a settings-only change. Closing and
	// reopening it made a running scan (and the page's own reads) use a closed
	// handle, and restarted the cast session for no reason.
	if st := d.local.Load(); st != nil && db == d.scrapeDBPath {
		c = d.mergeScrapeSettings(st, c)
		d.imageBase.Store(orDefaultStr(c.TMDB.ImageBase, config.DefaultTMDBImages))
		d.scrapeCfg.Store(c)
		d.normalizeStoredGenres(st, c.TMDB.Language)
		return
	}
	if old := d.local.Swap(nil); old != nil {
		_ = old.Close()
	}
	st, err := scrape.Open(db)
	if err != nil {
		d.log.Error("local library unavailable", slog.String("path", db), slog.String("err", err.Error()))
		d.setNote("scrape", i18n.M(i18n.KeyLibraryUnavailable, err))
		return
	}
	d.scrapeDBPath = db
	d.local.Store(st)
	c = d.mergeScrapeSettings(st, c)
	d.imageBase.Store(orDefaultStr(c.TMDB.ImageBase, config.DefaultTMDBImages))
	d.scrapeCfg.Store(c)
	// Join rows that the per-root scanner split across libraries (the same
	// movie on two disks, a show whose seasons live in two roots).
	d.safeGo("emby server names", d.refreshEmbyServerNames)
	d.safeGo("merge duplicate items", func() {
		if n, err := st.MergeDuplicates(); err != nil {
			d.log.Warn("duplicate merge failed", slog.String("err", err.Error()))
		} else if n > 0 {
			d.log.Info("merged duplicate library items", slog.Int("keys", n))
			d.publishLibrary()
		}
	})
	d.log.Info("local library ready", slog.String("db", db))
	d.normalizeStoredGenres(st, c.TMDB.Language)
	d.managedResumeOnce.Do(func() {
		d.safeGo("managed openlist resume", func() {
			d.resumeManagedOpenList()
		})
	})
	if c.TMDB.APIKey != "" {
		d.logoOnce.Do(func() { d.safeGo("artwork backfill", func() { d.backfillLogos(st) }) })
	}
}

// normalizeStoredGenres canonicalizes existing genre names (e.g. English NFO
// genres vs localized TMDB names) and publishes an update so shelves and
// filters stop showing the same genre twice.
func (d *Daemon) normalizeStoredGenres(st *scrape.Store, lang string) {
	if st == nil {
		return
	}
	if lang == "" {
		lang = "zh-CN"
	}
	n, err := st.NormalizeGenres(lang)
	if err != nil {
		d.log.Warn("genre normalization failed", slog.String("err", err.Error()))
		return
	}
	if n > 0 {
		d.log.Info("normalized stored genres", slog.Int("items", n), slog.String("language", lang))
		d.publishLibrary()
	}
}

// backfillLogos fills missing artwork (posters, backdrops, logos) and other
// metadata for items indexed before those fields were stored. Any change is
// published so open pages refresh their images without a manual identify.
func (d *Daemon) backfillLogos(st *scrape.Store) {
	m, err := d.newMatcher()
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	changed := 0
	n, err := scrape.BackfillArtwork(ctx, st, m, 400)
	if n > 0 {
		changed += n
		d.log.Info("artwork backfill finished", slog.Int("items", n))
	}
	if err != nil && ctx.Err() == nil {
		d.log.Warn("artwork backfill stopped", slog.String("err", err.Error()))
	}
	if nc, cerr := scrape.BackfillCertifications(ctx, st, m, 400); nc > 0 {
		changed += nc
		d.log.Info("certification backfill finished", slog.Int("items", nc))
	} else if cerr != nil && ctx.Err() == nil {
		d.log.Warn("certification backfill stopped", slog.String("err", cerr.Error()))
	}
	ny, yerr := scrape.BackfillYears(ctx, st, m, 400)
	if ny > 0 {
		changed += ny
		d.log.Info("year backfill finished", slog.Int("items", ny))
	}
	if yerr != nil && ctx.Err() == nil {
		d.log.Warn("year backfill stopped", slog.String("err", yerr.Error()))
	}
	np, perr := scrape.BackfillPeople(ctx, st, m, 400)
	if np > 0 {
		changed += np
		d.log.Info("people backfill finished", slog.Int("items", np))
	}
	if perr != nil && ctx.Err() == nil {
		d.log.Warn("people backfill stopped", slog.String("err", perr.Error()))
	}
	nc, cerr := scrape.BackfillCollections(ctx, st, m, 400)
	if nc > 0 {
		changed += nc
		d.log.Info("collection backfill finished", slog.Int("items", nc))
	}
	if cerr != nil && ctx.Err() == nil {
		d.log.Warn("collection backfill stopped", slog.String("err", cerr.Error()))
	}
	if changed > 0 {
		d.publishLibrary()
	}
}

func orDefaultStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// LocalLibrary implements ui.Backend.
func (d *Daemon) LocalLibrary() ui.LocalLibrary {
	if st := d.local.Load(); st != nil {
		return st
	}
	return nil
}

// localPlaySession is one local playback queue: the item ids to play in order
// (playlist entries or the episodes from a "play from here") and the cursor.
type localPlaySession struct {
	ids        []int64
	startIndex int
	index      int
	opts       ui.LocalPlayOptions
	stopped    bool
}

// localPlayQueue resolves which ordered item ids LocalPlay should run. A
// playlist context wins; otherwise "play from here" queues a series' following
// episodes, and a plain play follows the latest playlist that contains the
// item (or plays just the item).
func (d *Daemon) localPlayQueue(st *scrape.Store, itemID int64, opts ui.LocalPlayOptions) ([]int64, int, error) {
	if opts.PlaylistID > 0 {
		return localPlaylistQueue(st, opts.PlaylistID, itemID)
	}
	if opts.FromHere {
		ids, err := localFromHereQueue(st, itemID)
		return ids, 0, err
	}
	pid, err := st.LatestPlaylistContaining(itemID)
	if err != nil {
		return nil, 0, err
	}
	if pid > 0 {
		if ids, start, qerr := localPlaylistQueue(st, pid, itemID); qerr == nil && start >= 0 {
			return ids, start, nil
		}
	}
	return []int64{itemID}, 0, nil
}

func localPlaylistQueue(st *scrape.Store, playlistID, itemID int64) ([]int64, int, error) {
	p, err := st.Playlist(playlistID)
	if err != nil {
		return nil, 0, err
	}
	if p == nil {
		return nil, 0, i18n.Errorf(i18n.KeyLibraryPlaylistNotFound)
	}
	items, err := st.PlaylistItems(playlistID)
	if err != nil {
		return nil, 0, err
	}
	if len(items) == 0 {
		return nil, 0, i18n.Errorf(i18n.KeyLibraryPlaylistEmpty)
	}
	ids := make([]int64, 0, len(items))
	start := -1
	for _, it := range items {
		ids = append(ids, it.ID)
		if it.ID == itemID {
			start = len(ids) - 1
		}
	}
	if start < 0 {
		return nil, 0, i18n.Errorf(i18n.KeyLibraryNotFound)
	}
	return ids, start, nil
}

func localFromHereQueue(st *scrape.Store, itemID int64) ([]int64, error) {
	it, err := st.GetItem(itemID)
	if err != nil {
		return nil, err
	}
	switch it.Kind {
	case scrape.KindEpisode:
		eps, _, err := st.ListItems(scrape.Query{
			Kind: scrape.KindEpisode, SeriesKey: it.SeriesKey, Sort: scrape.SortSeasonEp, Limit: 500,
		})
		if err != nil {
			return nil, err
		}
		for i := range eps {
			if eps[i].ID == it.ID {
				ids := make([]int64, 0, len(eps)-i)
				for _, ep := range eps[i:] {
					ids = append(ids, ep.ID)
				}
				return ids, nil
			}
		}
		return []int64{it.ID}, nil
	case scrape.KindSeries:
		eps, _, err := st.ListItems(scrape.Query{
			Kind: scrape.KindEpisode, LibraryID: it.LibraryID, SeriesKey: it.Key, Sort: scrape.SortSeasonEp, Limit: 500,
		})
		if err != nil {
			return nil, err
		}
		if len(eps) == 0 {
			return nil, i18n.Errorf(i18n.KeyLibrarySeriesNoEpisodes)
		}
		start := 0
		if ep, _, _, ok, err := st.ResumeEpisode(it.LibraryID, it.Key); err == nil && ok {
			for i := range eps {
				if eps[i].ID == ep.ID {
					start = i
					break
				}
			}
		}
		ids := make([]int64, 0, len(eps)-start)
		for _, ep := range eps[start:] {
			ids = append(ids, ep.ID)
		}
		return ids, nil
	default:
		return []int64{it.ID}, nil
	}
}

// resolveLocalPlayTarget turns a library row into the concrete item/file to
// play: a series resolves to its resume episode (or first episode), while a
// movie or episode plays itself.
func resolveLocalPlayTarget(st *scrape.Store, itemID int64) (target *scrape.Item, title string, err error) {
	it, err := st.GetItem(itemID)
	if err != nil {
		return nil, "", err
	}
	target, title = it, it.Title
	if it.Kind == scrape.KindSeries {
		eps, _, err := st.ListItems(scrape.Query{
			Kind: scrape.KindEpisode, LibraryID: it.LibraryID, SeriesKey: it.Key, Sort: scrape.SortSeasonEp, Limit: 5000,
		})
		if err != nil {
			return nil, "", err
		}
		if len(eps) == 0 {
			return nil, "", i18n.Errorf(i18n.KeyLibrarySeriesNoEpisodes)
		}
		target = &eps[0]
		if ep, _, _, ok, err := st.ResumeEpisode(it.LibraryID, it.Key); err == nil && ok {
			target = &ep
		}
		if target.Title != "" {
			title = it.Title + " · " + target.Title
		}
	}
	return target, title, nil
}

func (d *Daemon) startLocalQueueItem(sess *localPlaySession, index int) error {
	if index < 0 || index >= len(sess.ids) {
		return i18n.Errorf(i18n.KeyLibraryNoFile)
	}
	st := d.local.Load()
	if st == nil {
		return i18n.Errorf(i18n.KeyLibraryLocalDisabled)
	}
	first := index == sess.startIndex
	prep, err := d.prepareLocalItem(st, sess.ids[index], first, sess.opts)
	if err != nil {
		return err
	}
	target, title, paths, start, audio := prep.target, prep.title, prep.paths, prep.start, prep.audio
	a := d.curApp.Load()
	if a == nil {
		return app.ErrNotConnected
	}
	scr := d.startTraktScrobble(st, target, start)
	d.setScrobble(scr)
	pres := d.startTraktPresence(st, target)
	d.setPresence(pres)
	playOpts := app.PlayOptions{Tracker: prep.tracker}
	last := time.Now()
	progressPublished := false
	// An explicit "play from start" records a reset intent that the first
	// saved progress below the watched threshold writes as reset_progress.
	syncState := &progressSyncState{resetPending: first && sess.opts.FromStart}
	err = a.PlayLocalWithOptions(fmt.Sprint(target.ID), paths, title, start, audio, playOpts, func(pos, dur float64) {
		if scr != nil {
			scr.progress(pos, dur)
		}
		if pres != nil {
			pres.progress(pos, dur)
		}
		if time.Since(last) >= 3*time.Second || (dur > 0 && pos >= dur-1) {
			if d.saveLocalProgress(st, target, pos, dur, syncState, false, time.Now()) {
				last = time.Now()
				if !progressPublished {
					progressPublished = true
					d.publishLibrary(target.ID)
				}
			}
			d.publishNowPlaying()
		}
	}, func(pos, dur float64) {
		if scr != nil {
			scr.progress(pos, dur)
			scr.finish()
		}
		// Save the final position too: stopping between two progress ticks
		// otherwise lost the last few seconds, and no library event was sent
		// so the home page kept showing the old continue-watching shelf.
		if pos > 0 || dur > 0 {
			_ = d.saveLocalProgress(st, target, pos, dur, syncState, true, time.Now())
			progressPublished = true
		}
		if progressPublished {
			d.publishLibrary(target.ID)
		}
		// Cancel realtime presence (if any) and push the final progress once
		// through the sync outbox as soon as the check-in cleanup finishes.
		if pres != nil {
			pres.finishAndThen(d.requestTraktSyncNow)
		} else {
			d.requestTraktSyncNow()
		}
		next := index + 1
		if next < len(sess.ids) && d.localSessionCurrent(sess) && dur > 0 && pos >= dur*0.9 {
			d.advanceLocalQueue(sess, next)
			return
		}
		d.clearLocalSession(sess)
		// The session is already cleared, so this tells the bar to hide.
		d.publishNowPlaying()
	})
	if err != nil {
		d.stopScrobble()
		return localPlayError(err)
	}
	d.publishNowPlaying()
	return nil
}

func (d *Daemon) localSessionCurrent(sess *localPlaySession) bool {
	d.localPlayMu.Lock()
	defer d.localPlayMu.Unlock()
	return d.localPlaySess == sess && !sess.stopped
}

func (d *Daemon) markLocalSessionStopped() {
	d.localPlayMu.Lock()
	if d.localPlaySess != nil {
		d.localPlaySess.stopped = true
	}
	d.localPlayMu.Unlock()
}

func (d *Daemon) clearLocalSession(sess *localPlaySession) {
	d.localPlayMu.Lock()
	if d.localPlaySess == sess {
		d.localPlaySess = nil
	}
	d.localPlayMu.Unlock()
}

func (d *Daemon) advanceLocalQueue(sess *localPlaySession, next int) {
	for next < len(sess.ids) {
		d.localPlayMu.Lock()
		if d.localPlaySess != sess || sess.stopped {
			d.localPlayMu.Unlock()
			return
		}
		sess.index = next
		d.localPlayMu.Unlock()
		if err := d.startLocalQueueItem(sess, next); err == nil {
			return
		} else {
			d.log.Warn("local queue item failed to start", slog.Int("index", next), slog.String("err", err.Error()))
		}
		next++
	}
	d.clearLocalSession(sess)
	d.publishNowPlaying()
}

// LocalPlay implements ui.Backend: play a local-library item on this PC and
// record its progress in SQLite. A playlist or "play from here" queues the
// following items and auto-advances when one finishes.
func (d *Daemon) LocalPlay(itemID int64, opts ui.LocalPlayOptions) error {
	st := d.local.Load()
	if st == nil {
		return i18n.Errorf(i18n.KeyLibraryLocalDisabled)
	}
	// Switching to the external player replaces an active built-in session.
	d.stopBuiltinCurrent()
	ids, start, err := d.localPlayQueue(st, itemID, opts)
	if err != nil {
		return err
	}
	sess := &localPlaySession{ids: ids, startIndex: start, index: start, opts: opts}
	d.localPlayMu.Lock()
	d.localPlaySess = sess
	d.localPlayMu.Unlock()
	if err := d.startLocalQueueItem(sess, start); err != nil {
		d.clearLocalSession(sess)
		return err
	}
	return nil
}

// LocalPlaystate implements ui.Backend: transport controls for local playback
// (PlayPause | Pause | Resume | Stop | Seek).
func (d *Daemon) LocalPlaystate(command string, position float64) error {
	if d.builtinNowPlaying() != nil {
		return ui.ErrBuiltinControlled
	}
	a := d.curApp.Load()
	if a == nil {
		return app.ErrNotConnected
	}
	if command == "Stop" {
		d.markLocalSessionStopped()
	}
	err := a.LocalPlaystate(command, position)
	d.publishNowPlaying()
	return err
}

// LocalWatched implements ui.Backend: mark a movie/episode watched (clearing
// in-progress position) or unwatched; a series marks all its episodes.
func (d *Daemon) LocalWatched(itemID int64, watched bool) error {
	st := d.local.Load()
	if st == nil {
		return i18n.Errorf(i18n.KeyLibraryLocalDisabled)
	}
	it, err := st.GetItem(itemID)
	if err != nil {
		return err
	}
	if it.Kind == scrape.KindSeries {
		err = st.SetSeriesWatched(it.LibraryID, it.Key, watched)
	} else {
		err = st.SetItemWatched(itemID, watched)
	}
	if err == nil {
		if !watched {
			// Unwatching must not leave an old rewatch position queued to push
			// back to Trakt later.
			d.clearPendingProgressForItem(st, it)
		}
		if d.syncOwnsWrites(st) {
			d.enqueueWatchedChange(st, it, watched, time.Now().Unix())
			if watched {
				d.detectBackfillOnWatched(st, itemID)
			}
			d.requestTraktSync()
		} else {
			d.traktPushWatched(st, it, watched)
		}
		if it.Kind == scrape.KindSeries {
			d.publishLibrary() // all episodes changed
		} else {
			d.publishLibrary(itemID)
		}
	}
	return err
}

// LocalClearProgress implements ui.Backend: forget local playback progress
// without changing the watched flag or history. When two-way sync owns Trakt
// writes the clear is queued as progress.clear so the remote playback entry is
// removed too; watched state is untouched.
func (d *Daemon) LocalClearProgress(itemID int64) error {
	st := d.local.Load()
	if st == nil {
		return i18n.Errorf(i18n.KeyLibraryLocalDisabled)
	}
	it, err := st.GetItem(itemID)
	if err != nil {
		return err
	}
	if err := st.ClearProgress(itemID); err != nil {
		return err
	}
	if d.syncOwnsWrites(st) {
		now := time.Now().Unix()
		if _, ok := d.enqueueTraktChange(st, it, "progress", "clear", 0, now); ok {
			d.requestTraktSync()
		}
	}
	d.publishLibrary(itemID)
	return nil
}

// LocalFavorite implements ui.Backend: persist the flag and tell connected
// shells, so the detail page and the lists settle on the server value.
func (d *Daemon) LocalFavorite(itemID int64, favorite bool) error {
	st := d.local.Load()
	if st == nil {
		return i18n.Errorf(i18n.KeyLibraryLocalDisabled)
	}
	if err := st.SetItemFavorite(itemID, favorite); err != nil {
		return err
	}
	d.publishLibrary(itemID)
	return nil
}

// DeleteLocalItem implements ui.Backend: remove an item (and a series'
// episodes) from the local index without touching the files on disk.
func (d *Daemon) DeleteLocalItem(itemID int64) error {
	st := d.local.Load()
	if st == nil {
		return i18n.Errorf(i18n.KeyLibraryLocalDisabled)
	}
	if err := st.DeleteItem(itemID); err != nil {
		return err
	}
	d.publishLibrary()
	return nil
}

// LocalStop implements ui.Backend.
func (d *Daemon) LocalStop() error {
	d.stopBuiltinCurrent()
	d.markLocalSessionStopped()
	d.stopScrobble()
	if a := d.curApp.Load(); a != nil {
		a.StopLocal()
	}
	d.publishNowPlaying()
	return nil
}

// LocalSettings implements ui.Backend.
// GenreLanguage reports the configured metadata language used to canonicalize
// genre names in settings/filters.
func (d *Daemon) GenreLanguage() string { return d.scrapeConfig().TMDB.Language }

func (d *Daemon) normalizeLibraryGenres(cfg config.LibraryConfig) config.LibraryConfig {
	lang := d.GenreLanguage()
	if lang == "" {
		return cfg
	}
	cfg.GenreRows = scrape.NormalizeGenreNames(cfg.GenreRows, lang)
	cfg.NavGenres = scrape.NormalizeGenreNames(cfg.NavGenres, lang)
	if len(cfg.Shelves) > 0 {
		shelves := make([]config.ShelfConfig, len(cfg.Shelves))
		copy(shelves, cfg.Shelves)
		for i := range shelves {
			if shelves[i].Genre != "" {
				shelves[i].Genre = scrape.NormalizeGenreName(shelves[i].Genre, lang)
			}
		}
		cfg.Shelves = shelves
	}
	return cfg
}

func (d *Daemon) LocalSettings() config.LibraryConfig {
	if v, ok := d.libCfg.Load().(config.LibraryConfig); ok {
		return d.normalizeLibraryGenres(v)
	}
	return config.LibraryConfig{GenreShelves: true}
}

// NavSettings implements ui.Backend.
func (d *Daemon) NavSettings() config.NavConfig {
	if cfg := d.config(); cfg != nil {
		nav := cfg.Nav
		if lang := d.GenreLanguage(); lang != "" {
			nav.Genres = scrape.NormalizeGenreNames(nav.Genres, lang)
		}
		return nav
	}
	return config.NavConfig{}
}

// LocalImageBase implements ui.Backend.
func (d *Daemon) LocalImageBase() string {
	if v, ok := d.imageBase.Load().(string); ok && v != "" {
		return v
	}
	return config.DefaultTMDBImages
}

// Library implements ui.Backend.
func (d *Daemon) Library() mediaserver.Browser {
	if a := d.curApp.Load(); a != nil {
		return a.Library()
	}
	return nil
}

// UserState implements ui.Backend.
func (d *Daemon) UserState() mediaserver.UserState {
	if a := d.curApp.Load(); a != nil {
		return a.UserState()
	}
	return nil
}

// Player implements ui.Backend.
func (d *Daemon) Player() ui.Player { return localPlayer{d} }

// localPlayer forwards to whichever app instance is current.
type localPlayer struct{ d *Daemon }

func (p localPlayer) Play(ids []string, start int, ticks int64) error {
	a := p.d.curApp.Load()
	if a == nil {
		return app.ErrNotConnected
	}
	return a.Play(ids, start, ticks)
}

func (p localPlayer) Playstate(cmd remote.PlaystateCommand) error {
	return p.PlaystateAt(cmd, 0)
}

func (p localPlayer) PlaystateAt(cmd remote.PlaystateCommand, seekTicks int64) error {
	a := p.d.curApp.Load()
	if a == nil {
		return app.ErrNotConnected
	}
	return a.PlaystateAt(cmd, seekTicks)
}

// NowPlaying reports the cast session only: local-library playback has its own
// accessor (LocalNowPlaying), and ui.Player is the cast façade the agent uses
// to route transport commands.
func (p localPlayer) NowPlaying() *playback.NowPlaying {
	a := p.d.curApp.Load()
	if a == nil {
		return nil
	}
	return a.NowPlaying()
}

// iconStyle is the logo style of the applied config. Caller holds d.mu.
func (d *Daemon) iconStyle() string {
	if s := d.st.icon; s != "" {
		return s
	}
	return config.DefaultIconStyle
}

// ConfigPath implements ui.Backend.
func (d *Daemon) ConfigPath() string { return d.opts.ConfigPath }

// Reload implements ui.Backend: re-read the config file now. It waits briefly
// for the change to be applied so the caller sees the new status.
func (d *Daemon) Reload() {
	ack := make(chan struct{})
	select {
	case d.reloadCh <- ack:
	case <-time.After(5 * time.Second):
		return
	}
	select {
	case <-ack:
	case <-time.After(stopTimeout + 5*time.Second):
	}
}

// Status implements ui.Backend; messages are rendered in lang.
func (d *Daemon) Status(lang string) ui.Status {
	a := d.curApp.Load()
	playerDefault := ""
	if cfg := d.config(); cfg != nil {
		playerDefault = cfg.Players.Default
	}
	localItems := 0
	if st := d.local.Load(); st != nil {
		if counts, err := st.Counts(0); err == nil {
			for _, n := range counts {
				localItems += n
			}
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	notes := make([]string, 0, len(d.st.notes))
	keys := make([]string, 0, len(d.st.notes))
	for k := range d.st.notes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		notes = append(notes, d.st.notes[k].In(lang))
	}
	navSearch := d.st.navSearch
	navItems := make([]ui.NavItemStatus, 0, len(d.st.navItems))
	for _, it := range d.st.navItems {
		navItems = append(navItems, ui.NavItemStatus{Path: it.Path, On: it.Visible()})
	}
	skillsEnabled := d.AgentSkillsEnabled()
	return ui.Status{
		APIVersion:     ui.APIVersion,
		Version:        d.opts.Build.Version,
		Commit:         d.opts.Build.Commit,
		BuildDate:      d.opts.Build.Date,
		ConfigPath:     d.opts.ConfigPath,
		Exe:            d.opts.Exe,
		State:          d.st.state,
		Error:          d.st.err.In(lang),
		Language:       d.st.lang,
		Playing:        a != nil && a.Playing(),
		PendingReload:  d.st.pendingReload,
		PendingRestart: d.st.pendingRestart,
		Notes:          notes,
		EnvOverrides:   config.EnvOverriddenKeys(),
		Icon:           d.iconStyle(),
		Theme:          d.st.theme,
		Nav:            d.st.nav,
		NavStart:       d.st.navStart,
		NavSearch:      &navSearch,
		NavGenres:      d.st.navGenres,
		NavItems:       navItems,
		TopFade:        d.st.topFade,
		Ambient:        d.st.ambient,
		Backdrop:       d.st.backdrop,
		Font:           d.st.font,
		ImageCache:     d.st.imageCache,
		ImageCacheDays: d.st.imageCacheDays,
		Emby:           embyStatus(d.curApp.Load()),
		Connected:      a != nil && a.Library() != nil,
		Local:          d.local.Load() != nil,
		LocalItems:     localItems,
		NowPlaying:     d.nowPlaying(a),
		PlayerDefault:  playerDefault,
		Update:         d.st.update,
		UpdateError:    d.st.updateErr.In(lang),
		Updating:       d.st.updating,

		AgentSkillsEnabled: &skillsEnabled,
	}
}
