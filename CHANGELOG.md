# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范。

## [Unreleased]

### Windows 可执行文件图标

#### Added
- Windows 版 `meowflix.exe` 嵌入 MeowFlix 应用图标（windows/amd64 与 windows/arm64），资源管理器、任务管理器与快捷方式不再显示系统默认图标。

### 播放结束判定与导航设置修复

#### Fixed
- 连播与播放结束：mpv 以 `end-file` 事件判定播放结束并传入 `--idle=no`，结束后主动退出播放器，修复播放列表不自动推进、播放条不消失与残留播放器窗口。
- 导航设置：`nav.items` 的入口开关与排序在顶部导航同样生效（此前仅侧边栏）；`nav.search` 与 `nav.genres` 仍只作用于侧边栏。
- 更新错误提示：检查更新与安装更新失败时按原因显示本地化提示（连接超时、DNS、连接被拒、网络中断、TLS、HTTP 状态、校验/签名失败、磁盘写入），不再直接暴露下载地址与 TCP 原始错误；设置页改为提示条展示，未知错误保留原始详情。

### Emby 媒体库与本地功能对齐

#### Added
- Emby 来源新增类型（genres）、分页继续观看、可恢复的条目筛选；首页新增 Emby 宣传图（billboard）、可配置货架、类型货架和高分榜。
- 媒体库条目接口与客户端支持年份、评分、收藏、播放状态筛选；Flutter 与内置网页媒体库新增类型页和类型导航。

#### Changed
- 切换媒体来源或服务器连接变化时自动刷新浏览网格；自动命名的已保存服务器在获取友好名称后自动更新显示名。

### 播放列表、元数据编辑与卡片操作

#### Added
- 新增命名播放列表（SQLite 存储）、独立播放列表页、卡片/详情页加入播放列表菜单，以及按播放列表顺序本地连播。
- 元数据编辑扩展：支持编辑单集剧照、类型、演职员、评分与外部 ID；图片编辑弹窗同步增强。
- 卡片与详情操作新增播放、从这里开始连播、标记已看、从继续观看移除、从媒体库移除；卡片菜单改为海报头部与分组操作。

#### Changed
- 播放后立即刷新首页继续观看；已从媒体库移除的条目在重新扫描后保持隐藏。

### 扫描体验、代理设置与 NFO 复用

#### Added
- 扫描本地先行索引：本地目录解析结果先写入 SQLite 再进入 TMDB 匹配；无代理网络错误最多尝试 2 次、单次 12 秒超时，连续 2 个条目失败时中止后续匹配并保留本地索引；标题完美匹配时提前结束变体搜索。
- 新增 `scrape.proxy` 代理设置：支持 `system`（Windows 系统代理 / macOS `scutil` / 环境变量回退）、`none`、`http`、`socks5`；作用于 TMDB、NFO/图片导出与设置页图片代理，CLI 支持 `-proxy-mode/-proxy-url`，Web/Flutter 设置页与 FFI 同步支持。
- 新增本地 NFO 复用 `scrape.reuse_nfo`（默认开启）：识别电影、剧集与单集已有 NFO，匹配状态记为 `nfo`，跳过 TMDB 匹配且不覆写已有 NFO，手动匹配优先且不会被覆盖；Web/Flutter 增加筛选与开关。

#### Fixed
- 构建 TMDB 客户端时校验代理配置，避免无效代理在扫描时才失败。

### 跳过片头与片尾

#### Added
- 新增 `skip_markers` 存储（SQLite schema v13）与跳过解析链：手动标记 > ffprobe 章节标题匹配 > IntroDB 外部片头库；支持电影与剧集，按目标与字段合并。
- IntroDB 通过 IMDb ID 查询外部片头/片尾区间；本地条目缺少 IMDb 时经 TMDB `/external_ids` 按需解析，external 结果缓存 7 天（失败不写负缓存）。
- 投放与本地播放均在条目开始前解析标记，靠近区间时轮询从 5 秒自适应降到 1 秒并自动 seek；`now_playing` 带跳过状态。
- 配置新增 `playback.skip`（自动跳过片头/片尾、外部查询开关与外部地址）；Web/Flutter 设置页可配置。
- 播放条新增手动「跳过片头/片尾」按钮；详情页新增「编辑片头片尾」弹窗，支持电影与每集标记（`mm:ss` 或秒）。
- HTTP API 新增 `GET /api/skip/markers`、`PUT /api/skip/markers`、`POST /api/local/skip`；抽出共享 `internal/ffprobe` 用于章节探测与 ffprobe 自动下载。

### 开发版实例隔离

#### Added
- 开发版（版本号不是发布 tag，或带 `-local` / `-dev`，或设置 `MEOWFLIX_DEV=1`）使用独立的
  `MeowFlixDev` 身份：默认配置 `meowflix-dev.yaml`、设置页端口 18197、数据目录
  `%LOCALAPPDATA%\MeowFlixDev`，服务/开机自启/快捷方式都以 `MeowFlixDev` 命名，并关闭自动更新。
- 新增绿色开发图标样式 `dev`（托盘、窗口、设置页、Flutter 界面同步）；Flutter 窗口通过
  `--dev` 参数切换标题和任务栏图标。
- 新增 `scripts/dev.sh`：构建并运行隔离的开发部署；`--ui` 会用开发图标重建 Flutter 界面，
  构建后自动恢复仓库里的正式图标。

#### Changed
- 从 Launcher 启动的 Flutter 界面会收到 `--dev`，标题显示 `MeowFlix Dev`，任务栏使用开发图标。

### 安装目录与服务改名 MeowFlix

#### Changed
- Windows 的安装目录、开始菜单/桌面快捷方式、卸载项、开机自启项、`%LOCALAPPDATA%` 数据目录
  和 Windows 服务名从 `MeowFlixEmby` 统一改为 `MeowFlix`。可执行文件、配置文件名和发布资源名不变。
- 升级迁移：安装包检测旧版按用户安装，整体移动到新目录（`meowflix.yaml`、数据库和日志一并保留），
  清理旧快捷方式、Run 值和卸载注册表项；首次启动把 `%LOCALAPPDATA%\MeowFlixEmby` 数据目录和
  开机自启项迁到新名字。
- Windows 服务无法由免管理员的安装包替换：旧服务 `MeowFlixEmby` 仍会被识别，在设置页先卸载再
  安装新服务即可（需要管理员）。自动更新后若旧服务仍在，daemon 会按旧服务名继续运行，避免服务停掉。

### 界面显示三段版本号

#### Changed
- 顶部栏、关于页和更新页的版本号只显示三段（如 `v1.7.0`），不再显示完整构建号
  `v1.7.0.20261213`；构建日期仍在「设置 → 关于 → 构建时间」单独显示。内置网页界面同步。
  磁盘上的 `ui-<完整版本号>/` 目录和更新判断仍使用完整版本号，不受影响。

### 首次设置不再报配置错误

#### Fixed
- Windows「1-首次设置.bat」把 `meowflix.example.yaml` 原样复制成 `meowflix.yaml` 时，
  模板里的 `server.enabled: true` 和占位账号（`emby.example.com` / `alice` / 空密码）
  会让应用一启动就进入 `config_error`，顶部显示
  “provide server.api_key, or both server.username and server.password”。
  模板现在默认 `server.enabled: false`、地址和账号留空：复制后可以直接启动，
  填好地址和账号再把 `enabled` 改成 `true`。同步更新了 Windows 引导、新手指南和 README。

### 首次运行生成默认配置

#### Added
- 首次运行（没有 `meowflix.yaml`）时自动生成一份默认配置：顶部导航（`nav.position: top`）、
  顶部渐变开启（`library.top_fade: true`）、默认石墨色（`ui.theme: dark_gold`）；
  Emby 投放默认关闭，其余项沿用内置默认值。已存在的配置文件不会被覆盖。

### 首次运行仍打开网页

#### Fixed
- 没有 `meowflix.yaml` 时（首次解压运行），守护进程进入 `config_error`，
  但配置加载失败会让原生界面判断直接返回 false，于是仍然打开内置网页。
  现在配置不可用按默认 `ui.shell: auto` 处理：桌面界面正常启动，用户可以在
  设置页填写并保存配置；配置可读时 `ui.shell: web` 仍然优先。

## [1.7.0.20261213] - 2026-12-13

### 首个不依赖网页界面的版本

#### Changed
- 桌面界面（Flutter）随发布包分发并默认启动：在 Windows（amd64/arm64）、Linux amd64
  与 macOS Apple Silicon 上，浏览、播放、设置与 AI 接入都在原生界面完成，不再需要打开内置网页。
  Linux arm64 与 macOS Intel 没有 Flutter 构建，仍使用内置网页；其余平台上内置网页只在
  桌面界面缺失或启动失败时作为救援页保留。
- 版本号改为「三段版本号 + 构建日期」：发布标签形如 `v1.7.0.20261213`，
  第四段是完整的 `YYYYMMDD` 构建日期。自动更新按数值比较，跨年重建也能正确排序；
  同标签重建仍由发布时间判定新旧。

### 安装包构建修复

#### Fixed
- NSIS 安装包在 Linux/CI 上构建失败：`makensis` 会先切换到 .nsi 所在目录，
  再按该目录解析相对路径；许可文件改用相对脚本目录的文件名，修复
  `LicenseData: open failed`。

### 详情页导航栏与首页一致

#### Fixed
- 电影/剧集详情页的顶部导航改为与首页相同的「封面渐变」样式：透明渐变背景、白色文字，
  搜索框、主题/语言按钮与来源切换同样使用半透明样式，不再显示成一条独立的深色栏。
- 详情页的原生标题栏颜色也跟随封面主色，和首页保持一致。

### 电影/剧集流式加载

#### Changed
- 电影、剧集列表（本地资源库与 Emby 来源）改为滚动到底部自动加载下一页，
  不再需要点「加载更多」；加载时有转圈提示，全部加载完显示「已全部加载」。
  不支持 IntersectionObserver 的旧内核仍保留手动按钮作为回退。

### 扫描过程中即时显示

#### Changed
- 扫描结果改为边扫描边入库：目录遍历结束后先把扫到的条目写入索引，之后每匹配完一部就分批写入；
  资源库首页/列表与设置页「匹配项」在扫描期间约每 4 秒自动刷新，不必等整次扫描结束。
- 图片/NFO 下载移到索引写入之后，元数据先可见，不再被最耗时的下载阶段拖住。
- `items` 写入改为按 `(library_id, key)` upsert：重扫时保留行 ID，本地播放进度和已打开的详情页
  不会因整库替换而丢失；只有磁盘上已删除的条目才会被移除并清理播放记录。

### 电影合集

#### Added
- 电影匹配时读取 TMDB 的 `belongs_to_collection`，同一系列电影自动归组为「合集」；
  合集名称/海报/背景图随影片一起入库。
- 首页新增「合集」货架；侧边/顶部导航新增「合集」入口（仅本地资源库显示）。
  合集页按年份列出该系列已入库的影片，电影详情页显示所属合集并可跳转。
- 接口 `/api/local/collections`、`/api/local/collection/{id}`。

#### Changed
- SQLite schema v8：`items` 新增 `collection_id/name/poster/backdrop/checked`；
  旧索引在启动后自动分批补全合集信息（每批 400 部，不影响「最近添加」排序）。

### 扫描提速与悬浮进度

#### Added
- 扫描期间右下角显示悬浮进度气泡（呼吸浮动 + 旋转进度环），任意页面可见，点击跳到「刮削」页；
  目录遍历阶段进度条改为流光动画，并显示已扫描目录数。
- 扫描结果排除「无视频目录」：目录树中没有任何视频文件的子目录不进入索引，
  刮削页与进度气泡显示跳过的目录数量。

#### Changed
- 目录遍历改为并发（8 路），网络盘/机械盘上的扫描明显加快。
- TMDB 匹配改为 4 路并发，NFO/图片写入改为 4 路并发；TMDB 请求间隔由 250ms 降到 100ms
  （仍保留 429/5xx 退避重试），首次扫描整体耗时显著下降。

### TMDB 参数传递与镜像地址清理

#### Added
- CLI 新增 `-tmdb-key` / `-tmdb-api` / `-tmdb-image` / `-tmdb-lang`，可在单次运行中覆盖
  SQLite 里的 TMDB 设置，便于其他工具集成；
- 共享库新增 `MeowflixScrapeStartEx`（本次运行覆盖）与 `MeowflixScrapeSetTMDB`
  （写入 SQLite）；`Search`/`Match` 改为读取 SQLite 设置。

#### Changed
- 从代码仓库移除个人 TMDB 镜像地址（设计稿改用官方 image.tmdb.org）；镜像地址只保留在
  本机配置/SQLite 中，不再随源码发布。

### 命令行刮削目录

#### Added
- `meowflix scrape` 支持把目录作为位置参数直接传入（可多个），新增 `-library <id>`
  按媒体库扫描；不带目录时扫描 SQLite 中所有启用的媒体库。
- CLI 现在优先读取 SQLite 中的刮削设置（TMDB Key/镜像/语言、NFO/图片开关），
  传入的目录会自动登记为媒体库。

### 媒体库设置入库与可视化管理

#### Added
- 媒体库目录（名称/路径/类型/启用）与刮削参数（TMDB Key、镜像、语言、NFO、图片开关）
  改为保存在 SQLite（schema v3：`libraries` 增加 name/enabled，新增 `settings` 表），
  类似 tinyMediaManager；首次启动从配置导入作为初始值。
- 设置页新增「媒体库」页：媒体库增删改、目录浏览选择器、单库扫描、刮削设置表单。
- `/api/libraries`、`/api/library/settings`、`/api/fs/dirs`，扫描支持按 library_id；
  设置页「刮削」页的统计与扫描改为以 SQLite 媒体库为准。

### NFO/图片落盘与共享库刮削 API

#### Added
- 刮削匹配后写入 Emby/Jellyfin/Kodi 兼容的 `.nfo`：电影 `<影片>.nfo`（或 `movie.nfo`）、
  剧集 `tvshow.nfo`、单集 `<集>.nfo`；同时下载 `-poster.jpg` / `-fanart.jpg` /
  `-thumb.jpg`，可配置 `scrape.write_nfo` 与 `scrape.download_images`。
- C 共享库新增刮削接口：`MeowflixScrapeStart/Cancel/Status/List/Search/Match`，
  扫描进度通过事件回调（`type: "scrape"`）推送；手动匹配会同步写 NFO/图片。
- `docs/ffi/EVENTS.md` 补充事件与接口说明。

### 刮削设置页

#### Added
- 设置页新增「刮削」标签：显示媒体目录、索引统计、TMDB 配置与上次扫描结果；
  一键开始/取消扫描，实时显示阶段、进度、匹配/失败数量。
- 匹配管理：按状态（未匹配/自动/手动/失败/全部）列出电影与剧集；每条可手动匹配，
  搜索 TMDB（电影/剧集）并应用，剧集匹配会同步更新其所有单集。
- 接口：`/api/scrape/{status,scan,cancel,items,search,match}`。

### 资源库首页改版与本地播放

#### Added
- 资源库首页按设计稿重做：全屏主图轮播、类型胶囊、类型货架、继续观看、最近添加、高分推荐；
  深色电影感遮罩在明亮主题下同样适用。
- 刮削写入 TMDB genres（`items.genres`），新增 `library.genre_shelves` / `library.genre_rows`
  配置与设置页「资源库」分区，类型货架可关闭或指定类型。
- 本地播放：资源库条目直接用本机播放器播放（不依赖 Emby），进度写入 SQLite
  `play_history`，「继续观看」据此生成；与 Emby 的进度分开保存。
- 页面滚动条改为悬浮指示条（滚动出现、可拖动、不占布局），主图可铺满窗口；
  刮削库封面经 TMDB 图片代理显示。

### 刮削（第一阶段：索引与 TMDB 匹配）

#### Added
- `pkg/scrape`：目录扫描与命名解析（中文片名、年份、`S01E02`、`第01集`、`1x02`、
  多版本合并、跳过 sample/花絮/回收站）；TMDB 客户端（v3 key / v4 token、镜像地址、
  语言、限速重试）；匹配打分（片名相似度 + 年份，阈值拦截低置信度）。
- SQLite 索引（纯 Go 驱动，CGO-free）：`libraries` / `items` / `scrape_runs`，
  重复扫描整库替换；包不依赖 `internal/`，可直接用于后续 C 共享库导出。
- 命令行：`meowflix scrape -config ... [-root ...] [-no-match] [-json]`。
- 配置项 `scrape`（数据库路径、TMDB、媒体目录）。

### 品牌更名

#### Changed
- 对外名称改为 **MeowFlix（喵影）**，原名 MeowFlixEmby。`meowflix.exe`、`meowflix.yaml`、发布资源名、
  Windows 服务名、安装目录、开机自启项与桌面快捷方式文件名均保持不变，现有安装和自动更新无需迁移。
- 设置窗口标题、页面标题、托盘提示、日志与各平台安装包文案同步更新。
- 仓库与 Go 模块路径改为 `github.com/EasyTidy/MeowFlix`；旧地址 `EasyTidy/MeowFlixEmby` 由 GitHub
  301 跳转。自动更新的默认仓库改名为 `EasyTidy/MeowFlix`，资源文件名不变，老版本客户端仍可更新。

### 媒体库界面、运行方式管理与安装包

#### Added
- **媒体库界面**：新增「主页 / 电影 / 剧集」、详情页和搜索。主页含继续观看、接下来、各库最新添加；
  详情页含季/集列表、观看进度、演职人员。点播放在本机播放器播放，剧集自动排入整季队列；
  顶部「正在播放」条可暂停/停止/上下集。新增 `mediaserver.Browser`（`pkg/mediaserver/emby/browse.go`），
  图片经 `/api/library/image` 转发。
- **运行方式管理**（Windows，`internal/install`）：设置页可开启/关闭开机自启，安装/启动/停止/卸载
  Windows 服务（UAC 提权，`-service install,start` 一次完成），创建/删除桌面快捷方式。
  从普通进程切换到服务时自动交接（服务等待旧进程退出），服务就绪后重新打开设置页。
- **明亮 / 暗色风格**：新配置项 `ui.theme`（`auto` 跟随系统 / `light` / `dark`），设置页和媒体库都随之切换；
  右上角 ◐ 按钮可在当前窗口临时切换。
- **中英文界面**：新配置项 `ui.language`（`auto` 跟随系统 / `zh` / `en`），设置页、媒体库、托盘菜单和提示信息都随之切换；右上角「文/A」按钮可在当前窗口临时切换。前端词典 `internal/ui/web/i18n.js`，后端 `internal/i18n`（测试保证每条提示都有英文）。
- **独立窗口与标题栏**：设置页在自己的 WebView2 窗口中打开（`internal/window`，`-window` 参数），标题栏颜色、标题、图标随明亮/暗色风格和图标样式变化；只保留一个窗口。缺少 WebView2 时退回浏览器应用窗口。
- **`-settings` 参数**：打开设置页，未运行则先启动；桌面快捷方式使用它。
- **安装包**（`packaging/`，`release.yml` 新增三个任务）：Windows NSIS `_setup.exe`（按用户安装、免管理员）、
  Linux `.deb` / `.rpm`（nfpm）、macOS 通用 `.pkg`（pkgbuild）。本地脚本 `scripts/package.sh`。

#### Changed
- 设置页改用 Edge / Chrome 的应用窗口打开（无地址栏），找不到时退回默认浏览器。
- 同一配置只运行一个实例：控制台启动时发现已有实例会退出（双击则打开它的设置页）；服务会等旧实例退出后接管。

#### Fixed
- 发版流程改为复制已改名的新手指南（`docs/00-新手入门指南.md` → `docs/zh-CN/Getting-Started-Windows.md`），
  修复 v1.1.2.1129 打包失败。
- Linux 安装包任务改为下载 nfpm 官方预编译文件并校验 SHA256（`go install` 要求 Go ≥ 1.27.4，与 go.mod 锁定的版本冲突）；
  `actions/download-artifact` 升级到 v7（Node.js 24），消除 Node.js 20 弃用警告。

### 设置页、托盘、热加载与自动更新

#### Added
- **本地设置页**（`internal/ui`）：入口只有双击 `meowflix.exe` 和托盘菜单；直接输入地址只显示提示页
  （一次性登录链接 + 会话 Cookie）。双击时若已有实例运行（任意启动方式，含服务），
  经 `internal/instance`（配置同目录 `.meowflix-instance.json` + 启动密钥）只打开其设置页，
  否则按原方式启动并打开设置页。表单编辑全部配置，
  另有 YAML 原文编辑；保存前校验，表单保存保留配置文件注释（`config.Save` 基于 yaml.Node 合并）。
  只监听回环地址，校验 Host（防 DNS rebinding）与 Origin / Sec-Fetch-Site / JSON
  Content-Type（防其他网页 CSRF）。新配置段 `ui`。
- **配置热加载**（`internal/daemon`）：每秒检查配置文件，变更稳定后自动应用。
  `log`/`ui`/`tray`/`update` 改动即时生效；其余改动重建投放会话，正在播放时延后到播放结束。
  新配置无效时保留旧配置；配置缺失/无效时不再退出，设置页保持可用。
  会话异常退出时按 10s → 5min 退避重试。
- **系统托盘**（`internal/tray`，Windows，基于 `fyne.io/systray`）：打开设置、
  检查更新 / 安装新版本、重新加载配置、打开日志、退出。新配置段 `tray`，默认关闭（与加入托盘前一致）。
- **自动更新**（`internal/update`）：查询 GitHub Release（支持四段版本号如 `v1.0.2.0725`），
  下载本平台压缩包，按 `SHA256SUMS.txt` 校验，试运行 `-version` 后替换可执行文件并重启。
  `update.mirror` 支持前缀或 `{url}` 模板形式的下载镜像；API 不可用时经
  `releases/latest` 跳转获取版本。开发版只提示不安装。新配置段 `update`。
- **Logo 与图标样式**：四种样式 `classic`（经典，默认）/ `screen`（屏幕猫）/ `line`（线条）/
  `night`（夜猫），由 `tray.icon` 或设置页选择，托盘图标与设置页图标即时切换。
  图标由 `go run ./tools/genlogo` 生成（SDF 渲染）：托盘 ICO、设置页 PNG、`assets/logo*.png`
  及预览图 `assets/logo-styles.png`。

#### Changed
- 控制台与服务模式改由 `internal/daemon` 统一托管；`playback.Controller` 新增 `Active()`，
  `app.App` 新增 `Playing()`，`App.Run` 会等指令消费者退出（播放器已停止）后再返回。

### M6 — 打包、服务化与 FFI

#### Added
- **Windows 服务**：`meowflix -service install|uninstall|start|stop|status|run`，
  基于 `golang.org/x/sys/windows/svc`。自动启动 + 失败自动重启（5s/5s/30s），
  由 SCM 启动时自动检测并进入服务模式。封装脚本 `deploy/windows/install-service.ps1`。
- **Windows 开机启动项**（免管理员）`deploy/windows/setup-autostart.ps1`：
  注册到 HKCU Run，运行在交互桌面会话，默认经 .vbs 隐藏控制台窗口；
  与服务方式二选一。前台运行始终可用（无需安装任何一种）。
- **自启模板**：systemd 用户级 unit（`deploy/systemd/meowflix.service`）、
  macOS launchd LaunchAgent（`deploy/launchd/com.easytidy.meowflix.plist`）。
- **`.vscode/settings.json`**：为 gopls 启用 CGO_ENABLED=1，消除 cgo 文件
  （`api/ffi`）中 `C.*` 符号的"undefined"误报。
- **GitHub Actions 发行流程** `.github/workflows/release.yml`：推送 `v*` 标签触发，
  跨平台构建可执行文件（6 组 OS×arch）+ 原生构建 FFI 共享库（win/linux/mac）+
  SHA256 校验和，自动发布 GitHub Release（`-` 标签标记为 prerelease）。
- **跨平台构建脚本** `scripts/build.sh`：支持 `host` / `all`（windows/linux/darwin ×
  amd64/arm64），产物在 `dist/`，通过 `-ldflags` 注入版本/commit/构建时间。
- **`-version` 标志**：打印版本、commit 与构建时间。
- **FFI c-shared 库**（`api/ffi`）：导出 `MeowflixStart` / `MeowflixStop` /
  `MeowflixIsRunning` / `MeowflixVersion` / `MeowflixLastError` /
  `MeowflixSetEventCallback` / `MeowflixFreeString`，生命周期事件以 JSON 回调交付。
  构建脚本 `scripts/build-shared.sh`，事件 schema 见 `api/ffi/EVENTS.md`。
- **文件日志**：`log.file` 配置项，控制台/服务两种启动路径共用；服务无控制台时写文件。

### M5 — 端到端闭环与直连网盘

#### Added
- 播放编排（`pkg/playback`）：resolver 决策 → 拉起播放器 → 周期回传进度 →
  遥控（暂停/快进/Seek/停止/音量/字幕/音轨）与 ≥90% 自动连播下一集。
- openlist（AList 兼容）直连网盘策略：`/api/fs/get` 取 `raw_url`；
  优先级 本地挂载磁盘（校验文件存在）→ openlist → HTTP Direct Stream 兜底。
- 播放器驱动扩展：VLC（HTTP 接口）、PotPlayer / generic（仅拉起）、
  MPC-HC（WebUI 命令 + 进度）。

### M3–M4 — 遥控会话与 mpv

#### Added
- Emby/Jellyfin WebSocket 遥控会话（`pkg/mediaserver/emby/websocket.go`），
  网页端 "Play On" 投放本机；GeneralCommand / Playstate / Play 指令解码。
- mpv JSON IPC 驱动（Windows 命名管道 / Unix socket），
  Emby 绝对流索引 → mpv track-list ff-index 映射。

### M0–M2 — 基础设施

#### Added
- 配置加载与校验（`internal/config`）、结构化日志（log/slog）。
- Emby 客户端：鉴权、能力上报、进度回传接口。
- 项目分层与接口隔离（URLBuilder / Reporter / Server），纯函数 resolver。
