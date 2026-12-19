# MeowFlix · 当前状态（STATE）

- 最后更新：2026-12-19 · MiniMax Code
- 当前分支：`main`（跟踪 `upstream/main` = EasyTidy/MeowFlix）· 最新 commit：`088d829`（`fix(shell)` 顶部导航遵循 `nav.items`），本地领先 `upstream/main` 3 个提交（`77964e4` 文档同步、`70b61d5` mpv 连播结束判定、`088d829` 顶部导航开关）；本机 clone 在 `E:\coding\MeowFlixEmby`
- 这一棒想达成：冒烟验收与修复收尾，准备切版本发 Release 并在生产环境更新。

## 进度

- [x] PR #33 合入 `main`（`5a0ff15`，2026-12-15）：跳过片头片尾——`pkg/skip` 解析链（manual > chapters > external）、schema v13 `skip_markers`、IntroDB 按 IMDb 查询、投放与本地两条播放路径、设置页开关与详情页标记编辑
- [x] PR #34 合入 `main`（`bd0bc9b`，2026-12-15）：扫描本地先行 + 无代理快速失败 + `scrape.proxy` 代理设置 + 本地 NFO 复用（`nfo` 状态）
- [x] PR #35 合入 `main`（`f086ea5` / `a3a0159`，2026-12-16）：命名播放列表（`playlists` / `playlist_items`）、元数据编辑扩展（单集剧照、类型、演职员、评分、外部 ID）、卡片与详情操作（播放、从这里开始连播、标记已看、从继续观看移除、从媒体库移除）
- [x] PR #36 合入 `main`（`f3e8c02` / `b5baaf7` + `75b8f1b`，2026-12-17）：Emby 媒体库与本地功能对齐（genres、分页继续观看、可恢复筛选、首页 billboard 与货架/高分榜、切换来源自动刷新、自动命名服务器显示名更新）
- [x] CHANGELOG 补齐 PR #33–#36 记录并推到上游（`c56b69f`，2026-12-18）；本地 `main` 已快进到该提交
- [x] 当前 schema v16（`pkg/scrape/store.go`），含 `skip_markers`、`playlists`、`playlist_items`、`hidden_items` 等表
- [x] 2026-12-19：四份接力文档同步到 HEAD（本轮）
- [x] 2026-12-19：mpv 连播结束判定修复提交（`70b61d5`）
- [x] 2026-12-19：顶部导航遵循 `nav.items` 入口开关与排序（`088d829`）；`nav.search` / `nav.genres` 仅作用于侧边栏
- [x] 2026-12-19：更新失败提示改为本地化友好文案（`8e1f911`）
- [x] 2026-12-19：Windows `meowflix.exe` 嵌入应用图标（`cmd/meowflix/rsrc_windows_{amd64,arm64}.syso`）
- [x] 跳过片头片尾核心实现（分支 `feat/skip-intro-outro`，3 个提交 `1bc0ac4` / `fd54401` / `86fa439`）
  - `pkg/scrape`：schema v13 新增 `skip_markers` 表，`SkipMarkers/SaveSkipMarker/DeleteSkipMarker`；`TMDB.ExternalIMDB` 走 `/external_ids` 解析 IMDb。
  - `pkg/skip`：目标键（`tmdb:` / `imdb:` / `item:`）、按字段合并与校验（`Validate` 丢弃负值/`start>=end`/超 runtime）、`Tracker`（锁存、自适应 `FastPoll`、`Manual`、`Active`、`Status`）、章节标题匹配（`intro/opening/片头`、`outro/ending/credits/片尾`，intro 优先）、`IntroDBClient`（`GET /segments?imdb_id=...`，剧集附 `season/episode`，电影附 `is_movie=true`，5s 超时）、Provider 链（`manual > chapters > external`，chapters 缓存、external 7 天 TTL 负缓存、失败不缓存）。
  - `internal/ffprobe`：从 `internal/ui/ffprobe.go` 抽出共享 ffprobe 查找/自动下载与 `ProbeChapters`；`internal/ui` 保留薄包装。
  - 配置：`playback.skip`（`auto_intro`/`auto_outro`/`external_lookup` 缺省 true，指针经 `Config.Default()` 填成 true 以便设置页正确显示；`external_url` 校验 http(s)），示例配置已补注释。
  - 播放路径：`pkg/playback.Controller` 通过可选 `SkipResolver` 在每项开始前解析标记、`reportUntilExit` 自适应 1s/5s 轮询并自动 seek/提示；`Controller.Skip(kind)` 手动跳过；`NowPlaying.Skip` 带 `skip` 字段。`App.PlayLocalWithOptions` 同样接入，`App.LocalSkip` / `App.SkipActive` 支持本地与投屏手动跳过，`now_playing` 带 `skip`。
  - 守护进程：`internal/daemon/skip.go` 组装 Provider 链、构造本地目标（无 TMDB 退回 `item:<lib>:<key>`，series 走 item key）、`SkipMarkers/SaveSkipMarkers/LocalSkip`；`startApp` 注入 `daemonSkipResolver`。
  - HTTP API：`GET /api/skip/markers?item_id=|target=`、`PUT /api/skip/markers`（缺省保留、`null` 清除）、`POST /api/local/skip`；`Backend` 接口与 `fakeBackend` 已补齐。
  - 界面：Flutter `NowPlaying.skip` 模型 + now-playing 条「跳过片头/片尾」按钮 + 设置→播放三开关 + 详情页「编辑片头片尾」弹窗（电影按钮 + 每集剪刀图标，支持 `mm:ss`/秒）；WebView 设置加同样字段、nowbar 加跳过按钮；Go/Web/Flutter 中英文案同步。
  - 测试证据：
    - `go vet -unsafeptr=false ./...` 通过
    - `go test -count=1 ./...` 全部通过（含新增 `pkg/skip`、`pkg/scrape`、`pkg/playback`、`internal/app`、`internal/daemon`、`internal/ui`、`internal/config`、`internal/ffprobe` 用例）
    - `GOOS=linux GOARCH=amd64 go build ./...` 通过；`go test -c -o /dev/null ./internal/install`、`./internal/ffprobe` 交叉编译通过
    - `app/`：`flutter analyze` 无问题；`flutter test` 187 项全部通过；`node --check` 校验改动的 Web JS
- [x] PR #32 合入 `main`（`6703e1e`）：dev 配置启用本地刮削库、Windows 二进制改为 GUI 子系统
- [x] 项目接力文档建立并推送：`PROJECT.md`、`HANDOFF.md`、`STATE.md`、`DECISIONS.md`
- [x] PR #31 合入 `main`（`7688819`）：开发版实例隔离 + 安装名从 MeowFlixEmby 改为 MeowFlix + 首次运行默认配置 + 首次配置模板修正
- [x] 「跳过片头 / 片尾」设计文档落盘：`docs/superpowers/specs/2026-12-15-skip-intro-outro-design.md`

## 下一步

1. PR #37（`SaboZhang:fix/playback-nav`）已开，包含连播修复、顶部导航开关、更新错误提示与 Windows exe 图标等提交；等待 CI 并合入 `EasyTidy/MeowFlix`。
2. 切版本发 Release：建议 `v1.8.0.20261219`（格式 `v<major>.<minor>.<patch>.<YYYYMMDD>`）；`CHANGELOG.md` 的 `[Unreleased]` 落成该版本号并补日期，推 `v*` tag 触发 `.github/workflows/release.yml`。
3. 打包/CI 通过后在真实（生产）环境更新并冒烟验证。
4. 发版后再评估：补高风险包测试、在线字幕、跳过片头增强。
5. 投屏条目的 ProviderIDs 若只有单集 IMDb（非剧集 IMDb），external 查询可能查不到；可后续用本地库按路径/标题关联，或补充 series IMDb 获取。
6. 连播结束判定修复（`70b61d5`）与顶部导航开关修复（`088d829`）均已提交并通过验证。

## 悬而未决 / 待验证

- IntroDB 公开读取仅接受 `imdb_id`（OpenAPI 见 `https://api.introdb.app/openapi.json`）；本地无 IMDb 时用 TMDB `/external_ids` 现查，需用户配置 TMDB API Key，且受 TMDB 限流影响（无缓存到目标本身，随 external 7 天 TTL 缓存结果）。
- 投屏条目 ProviderIds 可能缺失或只带单集 IMDb：v1 接受，查不到则回退 manual/chapters。
- 投屏路径解析标记在播放器启动前同步执行（上限 10s 上下文；外部客户端 5s 超时），网络很差时首个画面可能延迟；如体验不好可改为后台解析动态挂载 Tracker。
- Flutter 设置页的 `playback.skip` 缺省值依赖 `Config.Default()` 把指针填为 true；若未来改回 nil 需同步改 Web `!!val` 与 Flutter `_skipOpt` 的默认处理。
- 本机 `go test ./internal/daemon` 的 `coreEqual` 已显式比较 SkipConfig 的布尔有效值与 URL（指针不能进 `%+v` 比较）。

- 播放列表按顺序本地连播、卡片「从这里开始连播」在真实播放器下的表现尚未实测。
- Emby 的 genres、分页继续观看与可恢复筛选依赖服务器版本，只读验证覆盖不到写操作（收藏/已看/移除）。
- 仓库残留三个 `.cindy-worktrees` 工作树（cheerful-hertz / inspiring-torvalds / trusty-fermi），对应分支均已合入上游，可清理。
## 踩到的坑

- Linux CI 会测试非 Windows 构建标签文件；本地 Windows 开发容易漏改 `install_other.go`（PR #31 曾因此失败）。新增 `internal/ffprobe` 的 `ffprobe_windows.go`/`ffprobe_other.go` 也要保持同签名。
- 上游 `origin` 只有 `main`；PR 来自 fork，更新 PR 需推到 fork 的分支（`git push forkold <branch>`）。
- 仓库里 `pkg/mediaserver/emby/browse.go`、`pkg/mediaserver/library.go`、`pkg/scrape/engine_test.go`、`pkg/scrape/store_test.go` 在当前 gofmt 下本就有格式差异，提交前只格式化自己改的文件，避免无关 churn。
- WebView 设置页 bool 字段用 `!!val`，所以新增 `*bool` 配置必须在 `Config.Default()` 里填成 true 指针，否则首次保存会被写成 false。
- 接力文档 `STATE.md` 里的「本机无 gh CLI / WSL」已过时：本机现在有 `gh` CLI（SaboZhang 账号）与可用 Flutter 3.50.2 / Node。

- `git fetch` 一次带多个 refspec 时，只要有一个 ref 不存在，整条命令就中止且不更新任何远程跟踪引用；判断远端状态前先确认 fetch 没有报错（本轮曾因此误判 CHANGELOG 提交不存在）。
## 2026-12-15 本轮：扫描体验 / 代理 / NFO 复用（已合并 upstream/main 5a0ff15）

- [x] 扫描本地先行：沿用上游 `UpsertItems` 立即发布本地解析结果；匹配阶段保持上游 4 worker 并发与批写入
- [x] 无代理快速失败：TMDB 网络错误最多 2 次尝试、12s 超时；连续 2 个条目错误中止后续匹配并保留本地索引；命中完美分提前结束标题变体搜索；中止时跳过导出与远程回填
- [x] 代理设置：新增 `pkg/scrape/proxy.go` 与平台系统代理实现（Windows 注册表 / macOS scutil / 其他回退环境变量）；模式 `system|none|http|socks5`；接入 TMDB、导出、UI 图片代理、CLI `-proxy-mode/-proxy-url`、FFI、Web 设置页、Flutter 设置页（`ScrapeSettings.proxy_mode/proxy_url`）
- [x] 本地 NFO 复用：新增 `pkg/scrape/nfo.go`、`MatchNFO="nfo"` 状态、`scrape.reuse_nfo` 默认 true；NFO 命中跳过 TMDB/导出覆写，手工匹配优先；Web/Flutter 增加筛选与开关；旧客户端 PUT 省略新字段时 UI 层保留原值
- [x] 合并 upstream/main 并解决冲突（engine/model/scan/tmdb/config/daemon/i18n/ffi/cli/app.js 及上游新增 relay 文档），保留上游的跳过片头片尾、并发扫描匹配、重复合并、upsert 等全部能力
- 测试证据：
  - `go build ./...` 通过
  - `go test -count=1 ./...` 全部通过（含 `pkg/scrape` 新增 NFO/代理/快速失败用例）
  - `cd app && flutter analyze`：`No issues found!`
  - `cd app && flutter test`：189 项全部通过
  - `node --check internal/ui/web/app.js internal/ui/web/i18n.js` 通过

## 2026-12-19 本轮：文档同步 + 本机真实环境冒烟

- 文档同步：`STATE.md` / `HANDOFF.md` / `PROJECT.md` / `DECISIONS.md` 已同步到 `c56b69f`（PR #33–#36 之后）。
- 基线：`go build ./...`、`go vet -unsafeptr=false ./...`、`go test -count=1 ./...` 全绿；`flutter analyze` 无问题，`flutter test` 204 项通过。
- 冒烟环境：临时沙箱目录 + 独立配置 + 开发身份（`MEOWFLIX_DEV=1`，端口 18197），不触碰真实媒体库；Emby 用 `meowflix.local.yaml` 里的测试服只读访问。
- 通过项：
  - 扫描与 NFO 复用：电影/剧集命中本地 NFO（状态 `nfo`，标题/简介/评分/时长/类型来自 NFO），无 NFO 条目保持 `unmatched`；刮削设置读写持久化（`proxy_mode` system→none、`reuse_nfo` 保持）。
  - 跳过片头片尾：章节自动解析（Intro 5–15s、Outro 55–65s，来源 `chapters`）；mpv 实播自动跳过（4.7s→15s、53.8s→69.5s）；手动标记覆盖章节（来源 `manual`）；手动「跳过片尾」按钮生效（→19.9s）；`Seek` 生效。
  - 播放列表：创建 / 加入 / 排序 / 改名 / 移除条目 / 删除全部正常；非法顺序（重复 ID、外来 ID）返回 400。
  - 元数据编辑：标题、年份、评分、类型、简介、演职员写入后回读一致。
  - 卡片动作：收藏、标记已看、取消已看（继续观看清空）、从媒体库移除后重新扫描保持隐藏。
  - 继续观看：播放 12 秒后条目出现在继续观看（total=1），本地首页货架为 `continue`。
  - Emby 只读：首页（6 货架 / 10 featured / 42 类型）、genres（42）、继续观看分页（total 21）、条目列表（total 3346，分页、type=Movie 474 / Series 45、类型筛选「爱情」16、年份区间 634、评分≥8 862、收藏 0、排序生效）、条目详情、剧集列表（50 集）。
  - 更新检查：`POST /api/update/check` 返回 200，latest `v1.7.0.20261213`，开发版按预期拒绝自动更新。
- 未通过 / 待处理：
  - 播放列表顺序连播在本机不推进（daemon 只等播放器进程退出，而本机 mpv 便携配置 `idle=yes` 让 mpv 片尾不退出）——同日已修复并复验通过，见文末「2026-12-19 连播结束判定修复」。
  - `GET /api/library/persons` 无搜索与搜索「斯」都返回 0 条，未能验证有数据场景。
- 环境备注：沙箱目录 `%TEMP%\meowflix-smoke` 因安全策略不允许删除工作区外目录而保留；守护进程已停止，无残留 mpv 进程。
## 2026-12-19 连播结束判定修复

- 现象：播放列表顺序连播不推进、`now_playing` 停在最后一条；本机 mpv 便携配置 `idle=yes`（`E:\Program Files (x86)\mpv_config-2026.04.14\portable_config\mpv.conf`）让 mpv 片尾不退出，而 daemon 只等播放器进程退出。
- 修复（`pkg/player/mpv`，已提交 `70b61d5`）：
  - 启动参数加 `--idle=no`，覆盖用户配置。
  - 把 mpv 的 `end-file` 事件当作播放结束：`Wait()` 现在等「进程退出」或「最后一条结束」；只对最后一条（`playlist_entry_id >= lastEntry`）判定结束，避免打断 mpv 原生播放列表。
  - 判定结束后主动发 `quit`（独立 goroutine，不阻塞 IPC 读循环），避免 IPC 客户端保持连接时留下孤儿窗口。
- 测试（先写失败测试再实现）：`TestStartArgsDisablesIdle`、`TestEndFileEndsWait`、`TestEndFileOfEarlierEntryKeepsPlaying`、`TestEndFileQuitsPlayer`；`go vet -unsafeptr=false ./...` 与 `go test -count=1 ./...` 全绿。
- 真机复验（真实 mpv，保留 `idle=yes` 配置）：单条播完 `playing` 变 false 且无残留 mpv 进程；播放列表「第一集 → Smoke Movie」约 36 秒自动推进到下一条；停止后无孤儿进程。
- 备注：沙箱目录 `%TEMP%\meowflix-smoke` 仍在（安全策略不允许删除工作区外目录）。
## 2026-12-19 顶部导航开关修复

- 现象：默认顶部导航布局下，设置 → 导航的入口开关、拖拽排序保存后顶栏不变；搜索框开关也看似无效果。
- 根因：`TopNav` 直接渲染固定 `navItems(ref)`，只读 `nav.items` / `nav.search` 的是侧边栏；顶栏完全忽略 `status.railEntries`。
- 修复（`088d829`）：
  - `arrangedNavItems()` 按 `nav.items` 过滤关闭项并应用顺序（首页固定首位，未列出的入口按默认顺序追加），顶栏与侧边栏共用同一套规则。
  - 规则确认（2026-12-19）：`nav.items` 的入口开关与排序对顶部导航和侧边栏都生效；`nav.search` / `nav.genres`（侧边栏元素）只作用于侧边栏，顶栏搜索图标保持不变。
- 测试证据：`flutter analyze` 无问题；`flutter test` 206 项全部通过（新增顶栏开关/排序、`navSearch` 不影响顶栏两条用例）；`go build ./...`、`go vet -unsafeptr=false ./...`、`go test -count=1 ./...` 全绿。
- 冒烟环境：`%TEMP%\meowflix-smoke` 已切 `ui.shell: flutter` 并部署新构建的 `ui-dev/meowflix_ui.exe`（daemon 端口 18197，Flutter 窗口已打开）。
