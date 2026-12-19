package i18n

// Key identifies a translatable message.
//
// Values are stable English identifiers in dot notation (`daemon.uiDisabled`).
// They are deliberately not the Chinese copy: a contributor who does not read
// Chinese can still find, copy and translate a message without matching
// full-width punctuation or stray spaces. Never rename a key without updating
// every table and call site.
type Key string

// Shared.
const (
	// KeyCommonMessage wraps a single message: "%s".
	KeyCommonMessage Key = "common.message"
)

// Daemon status and configuration.
const (
	KeyDaemonConfigMissing    Key = "daemon.configMissing"
	KeyDaemonConfigInvalid    Key = "daemon.configInvalid"
	KeyDaemonRetryIn          Key = "daemon.retryIn"
	KeyDaemonUIDisabled       Key = "daemon.uiDisabled"
	KeyDaemonUIStartFailed    Key = "daemon.uiStartFailed"
	KeyDaemonTrayAfterRestart Key = "daemon.trayAfterRestart"
)

// Configuration the settings page can ask for. These replace the raw field
// names the daemon used to return for an incomplete agent.lan section.
const (
	KeyConfigAgentLANListen  Key = "config.agent.lan.listen"
	KeyConfigAgentLANToken   Key = "config.agent.lan.token"
	KeyConfigAgentLANTLSPair Key = "config.agent.lan.tlsPair"
)

// Tray: the state line and the menu items.
const (
	KeyTrayStateStarting      Key = "tray.state.starting"
	KeyTrayStateRunning       Key = "tray.state.running"
	KeyTrayStateConnectFailed Key = "tray.state.connectFailed"
	KeyTrayStateConfigError   Key = "tray.state.configError"
	KeyTrayStateStopped       Key = "tray.state.stopped"

	KeyTrayUpdating        Key = "tray.update.updating"
	KeyTrayUpdateInstalled Key = "tray.update.installed"
	KeyTrayUpdateAvailable Key = "tray.update.available"
	KeyTrayUpToDate        Key = "tray.update.upToDate"

	KeyTrayOpenSettings   Key = "tray.menu.openSettings"
	KeyTrayInstallUpdate  Key = "tray.menu.installUpdate"
	KeyTrayInstallVersion Key = "tray.menu.installVersion"
	KeyTrayCheckUpdate    Key = "tray.menu.checkUpdate"
	KeyTrayReload         Key = "tray.menu.reload"
	KeyTrayOpenLog        Key = "tray.menu.openLog"
	KeyTrayQuit           Key = "tray.menu.quit"
)

// Updates: check/install failures shown on the settings page and in API errors.
const (
	KeyUpdateCheckFailed   Key = "update.checkFailed"
	KeyUpdateInstallFailed Key = "update.installFailed"
	KeyUpdateErrTimeout    Key = "update.error.timeout"
	KeyUpdateErrDNS        Key = "update.error.dns"
	KeyUpdateErrRefused    Key = "update.error.refused"
	KeyUpdateErrNetwork    Key = "update.error.network"
	KeyUpdateErrTLS        Key = "update.error.tls"
	KeyUpdateErrHTTP       Key = "update.error.http"
	KeyUpdateErrChecksum   Key = "update.error.checksum"
	KeyUpdateErrSignature  Key = "update.error.signature"
	KeyUpdateErrDisk       Key = "update.error.disk"
	KeyUpdateErrBusy       Key = "update.error.busy"
	KeyUpdateErrUnknown    Key = "update.error.unknown"
)

// Start methods: Windows service, autostart, shortcuts.
const (
	KeyStartServiceBothInstalled       Key = "start.service.bothInstalled"
	KeyStartAutostartAdded             Key = "start.autostart.added"
	KeyStartAutostartRemoved           Key = "start.autostart.removed"
	KeyStartShortcutCreated            Key = "start.shortcut.created"
	KeyStartShortcutDeleted            Key = "start.shortcut.deleted"
	KeyStartServiceAlreadyRunning      Key = "start.service.alreadyRunning"
	KeyStartServiceAlreadyInstalled    Key = "start.service.alreadyInstalled"
	KeyStartServiceNotInstalled        Key = "start.service.notInstalled"
	KeyStartCancelledAdminStart        Key = "start.service.cancelledAdminStart"
	KeyStartCancelledAdmin             Key = "start.service.cancelledAdmin"
	KeyStartServiceStarted             Key = "start.service.started"
	KeyStartServiceInstalledStarted    Key = "start.service.installedStarted"
	KeyStartAutostartRemovedForService Key = "start.autostart.removedForService"
	KeyStartExitingForService          Key = "start.service.exiting"
	KeyStartUninstalling               Key = "start.service.uninstalling"
	KeyStartStopping                   Key = "start.service.stopping"
	KeyStartServiceUninstalled         Key = "start.service.uninstalled"
	KeyStartServiceStopped             Key = "start.service.stopped"
)

// Single-instance handoff between a second launch and the running process.
const (
	KeyInstanceUIUnavailable      Key = "instance.uiUnavailable"
	KeyInstanceAlreadyRunning     Key = "instance.alreadyRunning"
	KeyInstanceAlreadyRunningNoUI Key = "instance.alreadyRunningNoUI"
	KeyInstanceNotRunning         Key = "instance.notRunning"
	KeyInstanceStartTimeout       Key = "instance.startTimeout"
)

// Library browsing and playback.
const (
	KeyLibraryNotConnected         Key = "library.notConnected"
	KeyLibraryContinueWatching     Key = "library.continueWatching"
	KeyLibraryNextUp               Key = "library.nextUp"
	KeyLibraryLatest               Key = "library.latest"
	KeyLibraryNoEpisodes           Key = "library.noEpisodes"
	KeyLibraryMovies               Key = "library.movies"
	KeyLibraryTVShows              Key = "library.tvShows"
	KeyLibraryRecentlyAdded        Key = "library.recentlyAdded"
	KeyLibraryTopRated             Key = "library.topRated"
	KeyLibraryLocalDisabled        Key = "library.localDisabled"
	KeyLibraryNotMatched           Key = "library.notMatched"
	KeyLibraryImagesNotMatched     Key = "library.imagesNotMatched"
	KeyLibraryQueueFull            Key = "library.queueFull"
	KeyLibraryIdentifying          Key = "library.identifying"
	KeyLibraryRepairing            Key = "library.repairing"
	KeyLibraryTaskRunning          Key = "library.taskRunning"
	KeyLibraryNoFile               Key = "library.noFile"
	KeyLibraryNoFolders            Key = "library.noFolders"
	KeyLibraryNotFound             Key = "library.notFound"
	KeyLibraryFolderRequired       Key = "library.folderRequired"
	KeyLibraryUnavailable          Key = "library.unavailable"
	KeyLibraryInvalidImage         Key = "library.invalidImage"
	KeyLibraryImageFailed          Key = "library.imageFailed"
	KeyLibraryInvalidItemID        Key = "library.invalidItemID"
	KeyLibraryInvalidServerID      Key = "library.invalidServerID"
	KeyLibraryServerNotFound       Key = "library.serverNotFound"
	KeyLibrarySeriesNoEpisodes     Key = "library.seriesNoEpisodes"
	KeyPlayerNotFound              Key = "player.notFound"
	KeyLibraryDBDisabled           Key = "library.dbDisabled"
	KeyLibraryBadServerType        Key = "library.badServerType"
	KeyLibraryBadServerURL         Key = "library.badServerURL"
	KeyLibraryCollections          Key = "library.collections"
	KeyLibraryCollectionNotFound   Key = "library.collectionNotFound"
	KeyLibraryPlaylistNameRequired Key = "library.playlistNameRequired"
	KeyLibraryPlaylistNotFound     Key = "library.playlistNotFound"
	KeyLibraryPlaylistInvalidOrder Key = "library.playlistInvalidOrder"
	KeyLibraryPlaylistEmpty        Key = "library.playlistEmpty"
	KeyLibraryFavorites            Key = "library.favorites"
	KeyLibraryAllMovies            Key = "library.allMovies"
	KeyLibraryRuleByAdded          Key = "library.ruleByAdded"
	KeyLibraryRuleGenreNewest      Key = "library.ruleGenreNewest"
	KeyLibraryAll                  Key = "library.all"
)

// Scraping and metadata.
const (
	KeyScrapeInvalidTMDBID    Key = "scrape.invalidTMDBID"
	KeyScrapeIdentifyFailed   Key = "scrape.identifyFailed"
	KeyScrapeAlreadyRunning   Key = "scrape.alreadyRunning"
	KeyScrapeCancelled        Key = "scrape.cancelled"
	KeyScrapeNoAPIKey         Key = "scrape.noAPIKey"
	KeyScrapeUnsupportedMatch Key = "scrape.unsupportedMatch"
	KeyScrapeInvalidProxyMode Key = "scrape.invalidProxyMode"
	KeyScrapeProxyURLRequired Key = "scrape.proxyURLRequired"
	KeyScrapeProxyURLInvalid  Key = "scrape.proxyURLInvalid"
)

// Trakt device authorisation.
const (
	KeyTraktMissingCredentials Key = "trakt.missingCredentials"
	KeyTraktSaveCredentials    Key = "trakt.saveCredentials"
)

// Skip intro/outro.
const (
	KeySkipSection        Key = "skip.section"
	KeySkipIntro          Key = "skip.intro"
	KeySkipOutro          Key = "skip.outro"
	KeySkipAutoIntro      Key = "skip.autoIntro"
	KeySkipAutoOutro      Key = "skip.autoOutro"
	KeySkipExternalLookup Key = "skip.externalLookup"
)
