"use strict";

// Releases tag the build date as a fourth segment (v1.7.0.20261213). The page
// shows the three-part version; the build date lives in the About section.
function shortVersion(version) {
  const m = /^((?:v)?\d+\.\d+\.\d+)\.\d{8}$/.exec(version || "");
  return m ? m[1] : version;
}

// Field schema. type: text | password | number | bool | select | lines | maps | bypath | exe
const SECTIONS = [
  { title: t("默认服务器（配置文件）"), tab: "emby", fields: [
    { path: "server.enabled", label: t("启用 Emby 串流插件"), type: "bool", hint: t("关闭后不连接 Emby；本地媒体库和本地播放器照常使用") },
    { path: "server.type", label: t("类型"), type: "select", options: ["emby", "jellyfin"] },
    { path: "server.address", label: t("服务器地址"), type: "text", hint: t("必须以 http:// 或 https:// 开头") },
    { path: "server.username", label: t("用户名"), type: "text" },
    { path: "server.password", label: t("密码"), type: "password" },
    { path: "server.api_key", label: "API Key", type: "password", hint: t("可选。只填 API Key 时无法作为投放目标，建议用用户名+密码") },
    { path: "server.device_name", label: t("设备名"), type: "text", hint: t("在网页「播放到」列表中显示的名字") },
    { path: "server.skip_tls_verify", label: t("跳过证书校验"), type: "bool", hint: t("仅自签名证书时开启") },
  ]},
  { title: t("播放器"), tab: "playback", fields: [
    { path: "players.default", label: t("默认播放器"), type: "select", options: ["mpv", "vlc", "mpc-hc", "potplayer", "generic"],
      hint: t("mpv 支持全部遥控；vlc / mpc-hc 支持大部分；potplayer / generic 仅启动+停止") },
    { path: "players.fullscreen", label: t("全屏启动"), type: "bool" },
    { path: "players.exe", label: t("可执行文件路径"), type: "exe", keys: ["mpv", "vlc", "mpc-hc", "potplayer", "generic"] },
    { path: "players.by_path", label: t("按路径选择播放器"), type: "bypath", hint: t("媒体路径包含任一关键字时使用指定播放器，关键字用逗号分隔") },
  ]},
  { title: t("播放策略"), tab: "emby", fields: [
    { path: "playback.path_maps", label: t("路径映射"), type: "maps", src: t("服务器路径前缀"), dst: t("本地路径前缀"), hint: t("NAS 已挂载到本机时，把服务器路径换成本地路径直接读盘") },
    { path: "playback.path_check", label: t("校验本地文件存在"), type: "bool" },
    { path: "playback.force_disk_prefixes", label: t("强制本地磁盘前缀"), type: "lines", hint: t("每行一个") },
    { path: "playback.direct_url_hosts", label: t("直连 URL 域名"), type: "lines", hint: t("strm/http 源命中这些关键字时，播放器直连该 URL。每行一个") },
    { path: "playback.one_instance", label: t("播放器单实例"), type: "bool" },
  ]},
  { title: t("跳过片头片尾"), tab: "playback", fields: [
    { path: "playback.skip.auto_intro", label: t("自动跳过片头"), type: "bool", hint: t("关闭后仍可在播放条手动跳过") },
    { path: "playback.skip.auto_outro", label: t("自动跳过片尾"), type: "bool", hint: t("关闭后仍可在播放条手动跳过") },
    { path: "playback.skip.external_lookup", label: t("使用在线片头库"), type: "bool",
      hint: t("IntroDB；失败时静默回退，不影响本地章节与手动标记") },
    { path: "playback.skip.external_url", label: t("在线片头库地址"), type: "text",
      hint: t("留空使用默认 https://api.introdb.app") },
  ]},
  { title: t("openlist 网盘直连"), tab: "emby", fields: [
    { path: "openlist.host", label: t("openlist 地址"), type: "text", hint: t("留空关闭。例：http://192.168.31.10:5255") },
    { path: "openlist.token", label: "Token", type: "password" },
    { path: "openlist.path_maps", label: t("路径映射"), type: "maps", src: t("服务器路径前缀"), dst: t("openlist 路径前缀（可空）"), allowEmptyDst: true },
  ]},
  { title: t("字幕与版本偏好"), tab: "playback", fields: [
    { path: "subtitle.priority", label: t("字幕关键字优先级"), type: "lines", hint: t("越靠前越优先，每行一个") },
    { path: "version.prefer", label: t("多版本关键字优先级"), type: "lines", hint: t("越靠前越优先，每行一个") },
  ]},
  { title: t("界面与托盘"), tab: "general", fields: [
    { path: "ui.language", label: t("界面语言"), type: "select", options: ["auto", "zh", "en"],
      labels: { auto: t("跟随系统"), zh: "中文", en: "English" }, hint: t("右上角 文/A 按钮可在本窗口临时切换") },
    { path: "ui.theme", label: t("界面风格"), type: "select", options: ["dark_gold", "dark_warm", "light_full", "light_warm", "oled"],
      labels: { dark_gold: t("曜石金"), dark_warm: t("暖夜金"), light_full: t("素白靛"), light_warm: t("暖沙靛"), oled: t("纯黑金") },
      hint: t("五套固定配色；右上角 ◐ 按钮可在本窗口临时切换明暗") },
    { path: "nav.position", label: t("导航栏位置"), type: "select", options: ["top", "side"],
      labels: { top: t("顶部"), side: t("侧边") }, hint: t("侧边导航会显示媒体库设置入口") },
    { path: "tray.enabled", label: t("显示托盘图标"), type: "bool", hint: t("仅 Windows。以服务方式运行时不显示") },
    { path: "tray.icon", label: t("图标样式"), type: "icon", hint: t("托盘图标和本页图标，保存后立即切换"),
      options: [["classic", t("经典")], ["screen", t("屏幕猫")], ["line", t("线条")], ["night", t("夜猫")]] },
    { path: "ui.enabled", label: t("启用设置页"), type: "bool", hint: t("关闭后只能编辑配置文件来修改设置") },
    { path: "ui.listen", label: t("设置页监听地址"), type: "text", hint: t("只能是本机回环地址，如 127.0.0.1:18096") },
    { path: "ui.image_cache", label: t("图片缓存"), type: "bool", hint: t("海报与剧照缓存到本地，减少重复网络请求") },
    { path: "ui.image_cache_days", label: t("缓存时长（天）"), type: "number", min: 1, hint: t("默认 30 天，快到期时自动续期") },
  ]},
  { title: t("自动更新"), tab: "general", fields: [
    { path: "update.enabled", label: t("定期检查更新"), type: "bool" },
    { path: "update.auto_install", label: t("自动安装"), type: "bool", hint: t("发现新版本后自动下载安装，空闲时重启") },
    { path: "update.interval_hours", label: t("检查间隔（小时）"), type: "number", min: 1 },
    { path: "update.prerelease", label: t("包含预发布版本"), type: "bool" },
    { path: "update.mirror", label: t("下载镜像"), type: "text",
      hint: t("GitHub 加速前缀，如 https://ghfast.top/ ；也可用含 {url} 的模板。留空直连 GitHub。下载内容始终校验 SHA256") },
    { path: "update.repo", label: t("仓库"), type: "text", hint: "owner/name" },
    { path: "update.api_base", label: t("API 地址"), type: "text", hint: t("默认 https://api.github.com ，可换成兼容的代理") },
  ]},
  { title: t("日志"), tab: "general", fields: [
    { path: "log.level", label: t("级别"), type: "select", options: ["debug", "info", "warn", "error"] },
    { path: "log.file", label: t("日志文件"), type: "text", hint: t("留空输出到控制台") },
  ]},
  { title: t("AI 接入"), tab: "ai", fields: [
    { path: "agent.playback.enabled", label: t("允许 AI 控制播放"), type: "bool",
      hint: t("开启后 MCP / CLI 可暂停、继续、跳转或发起播放；关闭时只读工具照常") },
    { path: "agent.lan.enabled", label: t("启用局域网监听"), type: "bool",
      hint: t("开启后局域网设备可用独立 token 访问 agent API 与 MCP") },
    { path: "agent.lan.listen", label: t("监听地址"), type: "text", hint: t("形如 0.0.0.0:18097；启用局域网时必填") },
    { path: "agent.lan.token", label: t("局域网 token"), type: "password", hint: t("启用局域网时必填；可点下方重新生成") },
    { path: "agent.lan.tls_cert", label: t("TLS 证书"), type: "text", hint: t("证书与私钥必须成对配置；留空走明文 HTTP") },
    { path: "agent.lan.tls_key", label: t("TLS 私钥"), type: "text", hint: t("证书与私钥必须成对配置") },
    { path: "agent.lan.allow_playback", label: t("允许局域网播放"), type: "bool",
      hint: t("还需同时开启「允许 AI 控制播放」，否则局域网写操作返回 playback_disabled") },
    { path: "agent.lan.allowed_origins", label: t("允许的 Origin"), type: "lines",
      hint: t("每行一个；留空则拒绝一切带 Origin 的浏览器请求。非浏览器客户端通常不带 Origin") },
  ]},
];

const $ = (sel) => document.querySelector(sel);
let loaded = null;   // config as last loaded from the server
let configRevision = ""; // hash of the file that produced `loaded`
let activeSettingsTab = "";
let envKeys = [];

function get(obj, path) {
  return path.split(".").reduce((o, k) => (o == null ? undefined : o[k]), obj);
}
function set(obj, path, val) {
  const keys = path.split(".");
  let o = obj;
  for (const k of keys.slice(0, -1)) o = o[k] ??= {};
  o[keys.at(-1)] = val;
}
function el(tag, attrs = {}, ...children) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") e.className = v;
    else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else if (v !== undefined && v !== null && v !== false) e.setAttribute(k, v === true ? "" : v);
  }
  for (const c of children) if (c != null) e.append(c);
  return e;
}

async function api(method, url, body) {
  const opts = { method, headers: { "X-MeowFlix-Lang": window.meowLang.current } };
  if (body !== undefined) {
    opts.headers["Content-Type"] = "application/json";
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(url, opts);
  if (res.status === 401) {
    // Session gone (the daemon restarted): our own window logs in again,
    // a browser shows the "open from the program" page.
    if (!window.meowTheme?.relogin()) location.reload();
    throw new Error(t("会话已过期"));
  }
  const text = await res.text();
  let data;
  try { data = JSON.parse(text); } catch { data = { error: text }; }
  if (!res.ok) throw new Error(data.error || res.statusText);
  return data;
}

// ---- inputs -----------------------------------------------------------------

function rowsEditor(container, rows, makeRow) {
  const list = el("div", { class: "rows" });
  const add = (r) => {
    const parts = makeRow(r);
    const row = el("div", { class: "rowitem" }, ...parts,
      el("button", { type: "button", class: "small", title: t("删除"), onclick: () => row.remove() }, "✕"));
    list.append(row);
  };
  (rows || []).forEach(add);
  container.append(list, el("button", { type: "button", class: "small", onclick: () => add(null) }, t("+ 添加")));
  return list;
}

function renderField(f, cfg) {
  const id = "f-" + f.path.replace(/\./g, "-");
  let val = get(cfg, f.path);
  if (f.path === "ui.theme") {
    // Old files may still say auto/light/dark; show the closest new scheme so
    // saving the form migrates the value.
    val = val === "dark" ? "dark_warm" : val === "light" ? "light_warm" : (!val || val === "auto" ? "dark_gold" : val);
  }
  const wrap = el("div", { class: "field" }, el("label", { for: id }, f.label));
  const box = el("div");
  let read;

  switch (f.type) {
    case "text":
    case "number": {
      const input = el("input", { id, type: f.type, min: f.min, value: val ?? "" });
      box.append(input);
      read = () => (f.type === "number" ? Number(input.value) : input.value.trim());
      break;
    }
    case "password": {
      const input = el("input", { id, type: "password", value: val ?? "" });
      const toggle = el("button", { type: "button", class: "small", onclick: () => {
        input.type = input.type === "password" ? "text" : "password";
      } }, t("显示"));
      box.append(el("div", { class: "pw" }, input, toggle));
      read = () => input.value;
      break;
    }
    case "bool": {
      const input = el("input", { id, type: "checkbox", checked: !!val });
      box.append(input);
      read = () => input.checked;
      break;
    }
    case "select": {
      const opts = [...f.options];
      if (val && !opts.includes(val)) opts.push(val);
      const input = el("select", { id }, ...opts.map((o) => el("option", { value: o, selected: o === val }, f.labels?.[o] ?? o)));
      box.append(input);
      read = () => input.value;
      break;
    }
    case "lines": {
      const input = el("textarea", { id, rows: 3 });
      input.value = (val || []).join("\n");
      box.append(input);
      read = () => input.value.split("\n").map((s) => s.trim()).filter(Boolean);
      break;
    }
    case "maps": {
      const list = rowsEditor(box, val, (r) => [
        el("input", { type: "text", placeholder: f.src, value: r?.src ?? "", "data-k": "src" }),
        el("input", { type: "text", placeholder: f.dst, value: r?.dst ?? "", "data-k": "dst" }),
      ]);
      read = () => [...list.children].map((row) => ({
        src: row.querySelector("[data-k=src]").value.trim(),
        dst: row.querySelector("[data-k=dst]").value.trim(),
      })).filter((m) => m.src || m.dst);
      break;
    }
    case "bypath": {
      const players = SECTIONS[1].fields[0].options;
      const list = rowsEditor(box, val, (r) => [
        el("select", { "data-k": "player" },
          ...players.map((p) => el("option", { value: p, selected: p === (r?.player ?? "vlc") }, p))),
        el("input", { type: "text", placeholder: ".iso, __bdmv", value: (r?.match || []).join(", "), "data-k": "match" }),
      ]);
      read = () => [...list.children].map((row) => ({
        player: row.querySelector("[data-k=player]").value,
        match: row.querySelector("[data-k=match]").value.split(/[,，]/).map((s) => s.trim()).filter(Boolean),
      })).filter((r) => r.match.length);
      break;
    }
    case "icon": {
      const current = val || f.options[0][0];
      const group = el("div", { class: "icon-picker", role: "radiogroup", id });
      for (const [name, text] of f.options) {
        group.append(el("label", { class: "icon-option" },
          el("input", { type: "radio", name: id, value: name, checked: name === current }),
          el("img", { src: `icons/${name}.png`, alt: "", width: 56, height: 56 }),
          el("span", {}, text)));
      }
      box.append(group);
      read = () => group.querySelector("input:checked")?.value || current;
      break;
    }
    case "exe": {
      const exe = val || {};
      const keys = [...f.keys, ...Object.keys(exe).filter((k) => !f.keys.includes(k))];
      const inputs = {};
      for (const k of keys) {
        inputs[k] = el("input", { type: "text", value: exe[k] ?? "", placeholder: t("完整路径，例如 C:\\Green\\mpv\\mpv.exe") });
        box.append(el("div", { class: "rowitem" }, el("span", { class: "muted" }, k), inputs[k]));
      }
      read = () => {
        const out = {};
        for (const [k, input] of Object.entries(inputs)) if (input.value.trim()) out[k] = input.value.trim();
        return out;
      };
      break;
    }
  }
  wrap.append(box);
  if (f.hint) wrap.append(el("div", { class: "hint" }, f.hint));
  if (envKeys.includes(f.path)) {
    wrap.append(el("div", { class: "env" }, t("当前由环境变量覆盖；这里保存的是配置文件中的值")));
  }
  return { path: f.path, read, node: wrap };
}

let readers = [];

function renderForm(cfg) {
  const fields = $("#fields");
  fields.replaceChildren();
  readers = [];
  for (const sec of SECTIONS) {
    const fs = el("fieldset", {}, el("legend", {}, sec.title));
    fs.dataset.tab = sec.tab || "general";
    fs.hidden = fs.dataset.tab !== activeSettingsTab;
    for (const f of sec.fields) {
      const r = renderField(f, cfg);
      readers.push(r);
      fs.append(r.node);
    }
    fields.append(fs);
  }
}

function collect() {
  // Start from the loaded document so fields the form doesn't show survive.
  const cfg = structuredClone(loaded);
  for (const r of readers) set(cfg, r.path, r.read());
  // Turning the LAN listener on implies a working default: an address and a
  // token, so the switch alone is enough and the config passes validation.
  const lan = cfg.agent?.lan;
  if (lan?.enabled) {
    if (!String(lan.listen ?? "").trim()) lan.listen = "0.0.0.0:18097";
    if (!String(lan.token ?? "").trim()) lan.token = newAgentToken();
  }
  return cfg;
}

// ---- status -----------------------------------------------------------------

const STATE_TEXT = {
  starting: t("启动中"), running: t("运行中"), retrying: t("连接失败，稍后重试"),
  config_error: t("配置有误"), stopped: t("已停止"),
};

function renderStatus(s) {
  envKeys = s.env_overrides || [];
  const badge = $("#state");
  if (badge) {
    badge.className = "badge " + s.state;
    badge.textContent = (STATE_TEXT[s.state] || s.state) + (s.playing ? t(" · 播放中") : "");
  }
  const navpos = $("#navpos-toggle");
  if (navpos && s.nav) {
    navpos.title = s.nav === "side" ? t("切换到顶部导航") : t("切换到侧边导航");
    navpos.setAttribute("aria-label", navpos.title);
  }
  const e = s.emby || {};
  const es = $("#emby-state");
  if (es) {
    const text = e.enabled === false ? t("未启用")
      : ({ starting: t("启动中"), connecting: t("连接中"), connected: t("已连接"), error: t("连接失败") })[e.state] || e.state;
    es.className = "badge " + (e.enabled === false ? "off" : e.state === "connected" ? "running" : e.state === "error" ? "config_error" : "starting");
    es.textContent = text;
  }
  const ee = $("#emby-error");
  if (ee) { ee.hidden = !e.error; ee.textContent = e.error || ""; }
  const ver = shortVersion(s.version) + (s.commit && s.commit !== "none" ? ` (${s.commit})` : "");
  $("#version").textContent = ver;
  $("#cfg-path").textContent = s.config_path;
  if ($("#about-version")) $("#about-version").textContent = t("版本") + " " + ver;
  if ($("#about-cfg")) $("#about-cfg").textContent = s.config_path;
  if (s.icon) {
    const src = `icons/${s.icon}.png`;
    if ($("#logo").getAttribute("src") !== src) {
      $("#logo").src = src;
      $("#favicon").href = src;
    }
  }

  const msg = $("#status-msg");
  msg.className = s.error ? "err" : "";
  msg.textContent = s.error || "";
  const notes = [...(s.notes || [])];
  if (s.pending_reload) notes.push(t("配置已更新，将在当前播放结束后生效。"));
  if (s.pending_restart) notes.push(t("新版本已安装，将在当前播放结束后重启。"));
  $("#status-notes").replaceChildren(...notes.map((n) => el("li", {}, n)));
  renderUpdate(s);
  window.meowLang.setConfigured(s.language);
  window.meowTheme?.setConfigured(s.theme);
  window.meowTheme?.setIcon(s.icon);
  window.onStatus?.(s);
}

function renderUpdate(s) {
  const u = s.update;
  const info = $("#update-info");
  const install = $("#btn-install");
  const link = $("#release-link");
  const notes = $("#release-notes");
  install.hidden = true;
  link.hidden = true;
  notes.hidden = true;
  info.className = "muted";
  if (s.updating) {
    info.textContent = t("正在下载并安装更新…");
  } else if (s.update_error) {
    info.className = "err";
    info.textContent = s.update_error;
  } else if (!u) {
    info.textContent = t("尚未检查。");
  } else if (u.available) {
    info.className = "";
    info.textContent = t("发现新版本 {0}（当前 {1}）", u.latest, u.current) + (u.reason ? t("。") + u.reason : "");
    install.hidden = !u.installable || s.pending_restart;
  } else {
    info.textContent = t("已是最新版本（{0}，最新发布 {1}）", u.current, u.latest) + (u.reason ? t("。") + u.reason : "");
  }
  if (u?.page_url) {
    link.href = u.page_url;
    link.hidden = false;
  }
  if (u?.available && u.notes) {
    notes.querySelector("pre").textContent = u.notes;
    notes.hidden = false;
  }
}

async function refreshStatus() {
  try {
    renderStatus(await api("GET", "api/status"));
  } catch (e) {
    const badge = $("#state");
    if (badge) { badge.className = "badge stopped"; badge.textContent = t("无法连接"); }
  }
}

async function loadConfig() {
  const doc = await api("GET", "api/config");
  loaded = doc.config;
  configRevision = doc.revision || "";
  const pe = $("#parse-error");
  pe.hidden = !doc.parse_error;
  pe.textContent = doc.parse_error
    ? t("配置文件无法解析，表单显示的是默认值。请在「YAML 编辑」中修正：\n") + doc.parse_error : "";
  if (!doc.exists) {
    pe.hidden = false;
    pe.textContent = t("还没有配置文件。填写下面的设置并保存即可创建。");
  }
  renderForm(loaded);
}

function flash(target, text, ok) {
  target.className = ok ? "ok" : "err";
  target.textContent = text;
  if (ok) setTimeout(() => { if (target.textContent === text) target.textContent = ""; }, 4000);
}

async function busy(btn, fn) {
  btn.disabled = true;
  try { await fn(); } finally { btn.disabled = false; }
}

// ---- wiring -----------------------------------------------------------------

// The settings page opens on a hub of category cards. Clicking a card
// switches to that category; the back button returns to the hub.
const settingsTabs = () => document.querySelector("#view-settings .tabs");
function hideSettingsContent() {
  for (const sel of ["#general-cards", "#emby-card", "#ai-card", "#form", "#libraries", "#scrape", "#yaml", "#about"]) {
    const node = $(sel);
    if (node) node.hidden = true;
  }
  document.querySelectorAll("#fields fieldset").forEach((fs) => { fs.hidden = true; });
}
function showSettingsHub() {
  activeSettingsTab = "";
  document.querySelectorAll(".tabs button").forEach((x) => x.classList.remove("active"));
  const tabs = settingsTabs();
  if (tabs) tabs.hidden = false;
  $("#settings-back").hidden = true;
  $("#settings-title").textContent = t("设置");
  hideSettingsContent();
}
window.meowSettingsHome = showSettingsHub;

async function showSettingsTab(name) {
  if (!name) { showSettingsHub(); return; }
  if (name === "libraries") name = "library";
  const b = document.querySelector(`.tabs button[data-tab="${name}"]`);
  if (!b) return;
  activeSettingsTab = name;
  document.querySelectorAll(".tabs button").forEach((x) => x.classList.toggle("active", x === b));
  const tabs = settingsTabs();
  if (tabs) tabs.hidden = true;
  $("#settings-back").hidden = false;
  $("#settings-title").textContent = b.querySelector(".tab-label")?.textContent || b.textContent.trim();
  $("#general-cards").hidden = name !== "general";
  $("#emby-card").hidden = name !== "emby";
  $("#ai-card").hidden = name !== "ai";
  $("#form").hidden = name === "library" || name === "yaml" || name === "about";
  $("#libraries").hidden = name !== "library";
  $("#scrape").hidden = name !== "library";
  $("#yaml").hidden = name !== "yaml";
  $("#about").hidden = name !== "about";
  document.querySelectorAll("#fields fieldset").forEach((fs) => { fs.hidden = fs.dataset.tab !== name; });
  if (name === "yaml") await loadYAML();
  else if (name === "library") {
    await loadConfig();
    await loadLibraries();
    await loadScrape();
    await loadTrakt();
  } else if (name !== "about") await loadConfig();
  if (name === "emby") await loadEmbyServers();
  if (name === "ai") renderAI();
}
window.meowSelectSettingsTab = showSettingsTab;

// Toggle between the side rail and the top bar. The settings page keeps the
// same option (nav.position); both write the config file. ui.nav is only read
// as the fallback for configurations written before the nav section existed.
async function toggleNavPosition() {
  try {
    const doc = await api("GET", "api/config");
    const cfg = doc.config;
    const current = cfg.nav?.position || cfg.ui?.nav || "top";
    const next = current === "side" ? "top" : "side";
    cfg.nav = Object.assign({}, cfg.nav, { position: next });
    cfg.revision = doc.revision || "";
    const s = await api("PUT", "api/config", cfg);
    renderStatus(s);
    // Refresh the cached form base so a later save does not put the old
    // navigation position back.
    await loadConfig();
    say(t(next === "side" ? "已切换到侧边导航" : "已切换到顶部导航"));
  } catch (e) {
    say(t("切换失败：") + e.message, true);
  }
}

// ---- saved Emby/Jellyfin servers -------------------------------------------
let embyServers = { servers: [], active_id: 0 };
let editingEmby = 0;

function say(msg, bad) {
  if (typeof window.toast === "function") window.toast(msg, bad);
}

async function loadEmbyServers() {
  try {
    embyServers = await api("GET", "api/emby/servers");
  } catch {
    embyServers = { servers: [], active_id: 0 };
  }
  renderEmbyServers();
}

function renderEmbyServers() {
  const box = $("#emby-server-list");
  if (!box) return;
  const activeID = Number(embyServers.active_id || 0);
  const rows = [];
  const defaultAddr = loaded?.server?.address || "";
  rows.push(el("div", { class: "server-row" },
    el("div", { class: "meta" },
      el("div", { class: "name" }, t("默认（配置文件）"),
        activeID === 0 ? el("span", { class: "pill" }, t("默认")) : ""),
      el("div", { class: "addr" }, defaultAddr || t("尚未配置服务器地址"))),
    el("div", { class: "actions" },
      activeID === 0 ? "" : el("button", { type: "button", class: "small", onclick: () => activateEmby(0) }, t("设为默认")))));
  for (const s of embyServers.servers || []) {
    rows.push(el("div", { class: "server-row" },
      el("div", { class: "meta" },
        el("div", { class: "name" }, s.name || s.address,
          s.id === activeID ? el("span", { class: "pill" }, t("默认")) : ""),
        el("div", { class: "addr" }, s.address + (s.username ? " · " + s.username : ""))),
      el("div", { class: "actions" },
        s.id === activeID ? "" : el("button", { type: "button", class: "small", onclick: () => activateEmby(s.id) }, t("设为默认")),
        el("button", { type: "button", class: "small", onclick: () => openEmbyModal(s.id) }, t("编辑")),
        el("button", { type: "button", class: "small", onclick: () => deleteEmby(s.id) }, t("删除")))));
  }
  box.replaceChildren(...rows);
  renderServerSwitchers();
}

// ---- server switcher (side rail + top bar) ---------------------------------
function embySourceActive() {
  const b = document.querySelector(".source-switch button.active");
  return (b?.dataset.source || localStorage.getItem("meowflix-source") || "") === "emby";
}

function configCurrentID() {
  const list = embyServers.servers || [];
  const cur = Number(embyServers.current_id || 0);
  if (cur > 0) return cur;
  const addr = embyServers.config_address || "";
  if (!addr) return 0;
  const hit = list.find((s) => s.address === addr);
  return hit ? hit.id : 0;
}

function serverAvatar(s) {
  const box = el("span", { class: "srv-avatar" });
  const name = (s?.name || s?.address || "?").trim();
  if (s?.id) {
    const img = el("img", { src: "api/emby/server/" + s.id + "/image", alt: "" });
    img.addEventListener("error", () => {
      img.remove();
      box.textContent = name.slice(0, 1).toUpperCase();
    });
    box.append(img);
  } else {
    box.textContent = name.slice(0, 1).toUpperCase();
  }
  return box;
}

function renderServerSwitchers() {
  const side = $("#side-servers");
  const sideList = $("#side-server-list");
  const picker = $("#server-picker");
  const menu = $("#server-picker-menu");
  const chipName = $("#server-picker-name");
  const chipAvatar = $("#server-picker-avatar");
  if (!side || !sideList || !picker || !menu || !chipName || !chipAvatar) return;
  const list = embyServers.servers || [];
  const show = embySourceActive() && list.length >= 2;
  const current = configCurrentID();
  const makeRow = (s) => el("button", {
    type: "button", role: "menuitem",
    class: "server-nav-item" + (s.id === current ? " current" : ""),
    onclick: () => switchEmbyServer(s.id),
  }, serverAvatar(s), el("span", { class: "srv-name" }, s.name || s.address));
  sideList.replaceChildren(...list.map(makeRow));
  menu.replaceChildren(...list.map(makeRow));
  side.classList.toggle("show", show);
  picker.classList.toggle("show", show);
  if (!show) menu.hidden = true;
  const cur = list.find((s) => s.id === current);
  const label = cur ? (cur.name || cur.address) : (embyServers.config_address || t("配置文件"));
  chipName.textContent = label;
  const av = serverAvatar(cur || { name: label });
  chipAvatar.replaceChildren(...av.childNodes);
  chipAvatar.className = av.className;
}

window.meowRefreshServers = () => { loadEmbyServers(); };

async function switchEmbyServer(id) {
  const menu = $("#server-picker-menu");
  if (menu) menu.hidden = true;
  try {
    await api("POST", "api/emby/servers/current", { id });
    embyServers.current_id = id;
    renderEmbyServers();
    say(t("正在切换服务器…"));
    for (let i = 0; i < 20; i++) {
      await new Promise((r) => setTimeout(r, 800));
      try {
        const s = await api("GET", "api/status");
        if (s?.emby?.state === "connected") break;
      } catch { /* keep waiting */ }
    }
    await loadEmbyServers();
    if (typeof window.route === "function") window.route();
  } catch (e) {
    say(t("切换失败：") + e.message, true);
  }
}

function openEmbyModal(id) {
  editingEmby = id;
  const s = (embyServers.servers || []).find((x) => x.id === id);
  $("#emby-modal-title").textContent = id ? t("编辑服务器") : t("添加服务器");
  $("#emby-name").value = s?.name || "";
  $("#emby-type").value = s?.type || "emby";
  $("#emby-address").value = s?.address || "";
  $("#emby-user").value = s?.username || "";
  $("#emby-pass").value = "";
  $("#emby-pass").placeholder = s?.password_set ? t("已设置，留空保持不变") : "";
  $("#emby-key").value = "";
  $("#emby-key").placeholder = s?.api_key_set ? t("已设置，留空保持不变") : t("可选");
  $("#emby-device").value = s?.device_name || "";
  $("#emby-skip").checked = !!s?.skip_tls_verify;
  $("#emby-modal").hidden = false;
  $("#emby-address").focus();
}

function closeEmbyModal() { $("#emby-modal").hidden = true; }

async function saveEmby() {
  const input = {
    name: $("#emby-name").value.trim(), type: $("#emby-type").value,
    address: $("#emby-address").value.trim(), username: $("#emby-user").value.trim(),
    password: $("#emby-pass").value, api_key: $("#emby-key").value,
    device_name: $("#emby-device").value.trim(), skip_tls_verify: $("#emby-skip").checked,
  };
  if (!input.address) { say(t("请填写服务器地址"), true); return; }
  try {
    if (editingEmby) await api("PUT", "api/emby/servers/" + editingEmby, input);
    else await api("POST", "api/emby/servers", input);
    closeEmbyModal();
    await loadConfig();
    await loadEmbyServers();
    say(t("已保存"));
  } catch (e) {
    say(t("保存失败：") + e.message, true);
  }
}

async function deleteEmby(id) {
  if (!confirm(t("删除这个服务器？"))) return;
  try {
    await api("DELETE", "api/emby/servers/" + id);
    await loadConfig();
    await loadEmbyServers();
    say(t("已删除"));
  } catch (e) {
    say(t("操作失败：") + e.message, true);
  }
}

async function activateEmby(id) {
  try {
    await api("POST", "api/emby/servers/activate", { id });
    say(t("正在切换服务器…"));
    await loadConfig();
    await loadEmbyServers();
    setTimeout(refreshStatus, 1500);
  } catch (e) {
    say(t("切换失败：") + e.message, true);
  }
}

// ---- AI access ---------------------------------------------------------------

// The form fields for the agent section are built by renderForm; the card above
// them only shows derived values (MCP URL, plaintext warning).
const aiField = (name) => document.getElementById("f-agent-lan-" + name);

function aiTLSConfigured() {
  return !!aiField("tls_cert")?.value.trim() && !!aiField("tls_key")?.value.trim();
}

function aiMCPURL() {
  const raw = aiField("listen")?.value.trim() || "";
  let host = raw;
  let port = "18097";
  if (raw.startsWith("[")) {
    const end = raw.indexOf("]");
    if (end > 0) {
      host = raw.slice(0, end + 1);
      const rest = raw.slice(end + 1);
      if (rest.startsWith(":") && rest.length > 1) port = rest.slice(1);
    }
  } else if ((raw.match(/:/g) || []).length === 1) {
    const i = raw.lastIndexOf(":");
    host = raw.slice(0, i);
    if (raw.slice(i + 1)) port = raw.slice(i + 1);
  }
  // A wildcard listener has no usable host name; the user must paste their LAN IP.
  if (!host || host === "0.0.0.0" || host === "::" || host === "[::]") host = "<" + t("局域网 IP") + ">";
  return `${aiTLSConfigured() ? "https" : "http"}://${host}:${port}/mcp`;
}

function renderAI() {
  const url = $("#ai-mcp-url");
  if (url) url.value = aiMCPURL();
  const plain = $("#ai-plaintext");
  if (plain) plain.hidden = !aiField("enabled")?.checked || aiTLSConfigured();
}

async function copyText(text) {
  if (!text) return false;
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const ta = el("textarea");
    ta.value = text;
    Object.assign(ta.style, { position: "fixed", top: "-1000px", left: "-1000px", opacity: "0" });
    document.body.append(ta);
    ta.select();
    let ok = false;
    try { ok = document.execCommand("copy"); } catch { ok = false; }
    ta.remove();
    return ok;
  }
}

function regenerateAgentToken() {
  const input = aiField("token");
  if (!input) return;
  input.value = newAgentToken();
  input.type = "text"; // the fresh value is meant to be copied right away
  say(t("已生成新的 token，点「保存并应用」后生效"));
}

// Same shape the desktop shell generates: MF_ plus 32 mixed-case
// alphanumerics, at least one of each class, no look-alike glyphs (0/O, 1/l/I).
function newAgentToken() {
  const upper = "ABCDEFGHJKLMNPQRSTUVWXYZ";
  const lower = "abcdefghijkmnopqrstuvwxyz";
  const digits = "23456789";
  const all = upper + lower + digits;
  const pick = (set) => set[randomIndex(set.length)];
  const chars = [pick(upper), pick(lower), pick(digits)];
  while (chars.length < 32) chars.push(pick(all));
  for (let i = chars.length - 1; i > 0; i -= 1) {
    const j = randomIndex(i + 1);
    [chars[i], chars[j]] = [chars[j], chars[i]];
  }
  return "MF_" + chars.join("");
}

// Uniform index in [0, n) without modulo bias.
function randomIndex(n) {
  const buf = new Uint8Array(1);
  const max = 256 - (256 % n);
  for (;;) {
    crypto.getRandomValues(buf);
    if (buf[0] < max) return buf[0] % n;
  }
}


document.addEventListener("DOMContentLoaded", async () => {
  for (const b of document.querySelectorAll(".tabs button")) {
    b.addEventListener("click", () => {
      // Keep the open tab in the URL so a status refresh / source switch
      // (which calls route()) does not kick the user back to the settings hub.
      const target = `#/settings/${b.dataset.tab}`;
      if (location.hash !== target) location.hash = target;
      else showSettingsTab(b.dataset.tab);
    });
  }
  $("#settings-back")?.addEventListener("click", () => {
    showSettingsHub();
    if (location.hash.startsWith("#/settings")) location.hash = "#/settings";
  });
  showSettingsHub();

  $("#form").addEventListener("submit", (ev) => {
    ev.preventDefault();
    const btn = ev.submitter || $("#form button[type=submit]");
    busy(btn, async () => {
      try {
        const body = collect();
        body.revision = configRevision;
        const s = await api("PUT", "api/config", body);
        renderStatus(s);
        // Saving ui.listen/ui.enabled restarts the settings server; the
        // follow-up read can lose the connection, which is not a save error.
        try { await loadConfig(); } catch { /* server is restarting */ }
        window.meowTheme?.clearOverride();
        window.meowLang.clearOverride();
        flash($("#save-msg"), t("已保存。"), true);
      } catch (e) {
        flash($("#save-msg"), t("保存失败：") + e.message, false);
      }
    });
  });
  $("#btn-reset").addEventListener("click", () => renderForm(loaded));

  $("#btn-ai-copy")?.addEventListener("click", async () => {
    const ok = await copyText($("#ai-mcp-url")?.value || "");
    say(ok ? t("已复制 MCP 地址") : t("复制失败，请手动选择"), !ok);
  });
  $("#btn-ai-copy-token")?.addEventListener("click", async () => {
    const ok = await copyText(aiField("token")?.value || "");
    say(ok ? t("已复制 token") : t("复制失败，请手动选择"), !ok);
  });
  $("#btn-ai-token")?.addEventListener("click", regenerateAgentToken);
  for (const ev of ["input", "change"]) {
    $("#fields")?.addEventListener(ev, () => { if (activeSettingsTab === "ai") renderAI(); });
  }

  $("#btn-yaml-reload").addEventListener("click", loadYAML);
  $("#btn-yaml-save").addEventListener("click", (ev) => busy(ev.target, async () => {
    try {
      renderStatus(await api("PUT", "api/config/raw", { yaml: $("#yaml-text").value }));
      flash($("#yaml-msg"), t("已保存。"), true);
    } catch (e) {
      flash($("#yaml-msg"), t("保存失败：") + e.message, false);
    }
  }));

  $("#btn-check").addEventListener("click", (ev) => busy(ev.target, async () => {
    try { renderStatus(await api("POST", "api/update/check", {})); } catch { await refreshStatus(); }
  }));
  $("#btn-install").addEventListener("click", (ev) => {
    if (!confirm(t("下载并安装新版本？安装后程序会自动重启（正在播放时会等播放结束）。"))) return;
    busy(ev.target, async () => {
      const poll = setInterval(refreshStatus, 1500);
      try { renderStatus(await api("POST", "api/update/install", {})); } catch { await refreshStatus(); }
      finally { clearInterval(poll); }
    });
  });

  $("#server-picker-btn")?.addEventListener("click", (ev) => {
    ev.stopPropagation();
    const m = $("#server-picker-menu");
    if (!m) return;
    m.hidden = !m.hidden;
    $("#server-picker-btn")?.setAttribute("aria-expanded", String(!m.hidden));
  });
  document.addEventListener("click", (ev) => {
    if (ev.target.closest?.("#server-picker")) return;
    const m = $("#server-picker-menu");
    if (m) m.hidden = true;
  });
  document.addEventListener("keydown", (ev) => {
    if (ev.key === "Escape") {
      const m = $("#server-picker-menu");
      if (m) m.hidden = true;
    }
  });
  loadEmbyServers();
  $("#emby-add")?.addEventListener("click", () => openEmbyModal(0));
  $("#emby-cancel")?.addEventListener("click", closeEmbyModal);
  $("#emby-save")?.addEventListener("click", saveEmby);
  $("#emby-modal")?.addEventListener("click", (ev) => { if (ev.target.id === "emby-modal") closeEmbyModal(); });
  $("#navpos-toggle")?.addEventListener("click", toggleNavPosition);
  $("#theme-toggle").addEventListener("click", () => {
    const next = window.meowTheme?.current?.() === "dark" ? "light" : "dark";
    // Persist the choice and keep the artwork pages in the same scheme.
    window.meowTheme?.set(next);
    window.meowHomeTheme?.(next);
  });
  $("#lang-toggle").addEventListener("click", () => window.meowLang.toggle());
  // In our own window, links that would open a new window go to the
  // default browser instead.
  document.addEventListener("click", (ev) => {
    const a = ev.target.closest?.("a[target=_blank]");
    if (a && typeof window.meowOpenExternal === "function") {
      ev.preventDefault();
      window.meowOpenExternal(a.href);
    }
  });
  await refreshStatus();
  await loadConfig();
  await loadInstall();
  // The floating scan bubble stays in sync even when the scan was started
  // from another tab, the CLI or the Emby plugin.
  fetchScrapeStatus();
  setInterval(fetchScrapeStatus, 4000);
  setInterval(refreshStatus, 5000);
});

// ---- start methods (Windows) ------------------------------------------------

const SERVICE_STATE = {
  running: t("运行中"), stopped: t("已停止"), "start-pending": t("正在启动"), "stop-pending": t("正在停止"),
};

async function loadInstall() {
  let st;
  try { st = await api("GET", "api/install"); } catch { return; }
  renderInstall(st);
}

function renderInstall(st) {
  const card = $("#install-card");
  card.hidden = !st.supported;
  if (!st.supported) return;
  $("#install-current").textContent = st.running_as_service
    ? t("当前以 Windows 服务运行（开机即运行，无需登录；为 Emby 串流插件提供后台服务；服务模式下没有托盘图标）。")
    : t("当前以普通进程运行（双击 meowflix.exe 或 2-启动.bat 启动）。以下选项控制 MeowFlix 后台守护进程（Emby 串流插件依赖它运行）；本地资源库和本地播放不依赖 Emby 插件。开机自启与 Windows 服务二选一。");

  const row = (title, state, desc, buttons) => el("div", { class: "install-row" },
    el("div", {}, el("b", {}, title), " ", el("span", { class: "pill" }, state), el("div", { class: "muted small" }, desc)),
    el("div", { class: "row-actions" }, ...buttons));
  const btn = (text, action, opts = {}) => el("button", {
    type: "button", class: opts.primary ? "primary" : "", disabled: opts.disabled,
    title: opts.title, onclick: (ev) => doInstall(ev.target, action, opts.confirm),
  }, text);

  const a = st.autostart, sv = st.service, sc = st.shortcut;
  const rows = [];
  rows.push(row(t("开机自启"),
    a.installed ? (a.points_here ? t("已开启") : t("已开启（指向其他位置）")) : t("未开启"),
    t("登录 Windows 后自动在后台运行守护进程（Emby 插件依赖它提供串流），不显示控制台窗口。无需管理员权限。"),
    a.installed
      ? [btn(t("关闭"), "autostart-uninstall", { disabled: st.running_as_service,
          confirm: a.points_here ? "" : t("这条开机自启指向另一处安装：\n") + a.command + t("\n确定移除？") })]
      : [btn(t("开启"), "autostart-install", { primary: true, disabled: st.running_as_service || sv.installed,
          title: sv.installed ? t("已安装 Windows 服务，二者择一") : "" })]));
  const svcButtons = [];
  if (!sv.installed) {
    svcButtons.push(btn(t("安装并启动"), "service-install", { primary: true, disabled: st.running_as_service,
      confirm: t("将弹出管理员权限确认。安装后服务会接替当前进程运行，设置页会自动重新打开。继续？") }));
  } else {
    if (sv.state === "running") {
      svcButtons.push(btn(t("停止"), "service-stop", { confirm: t("停止 Windows 服务？") }));
    } else if (!st.running_as_service) {
      svcButtons.push(btn(t("启动"), "service-start", { primary: true, confirm: t("将弹出管理员权限确认，服务会接替当前进程运行。继续？") }));
    }
    svcButtons.push(btn(t("卸载"), "service-uninstall", { confirm: t("卸载 Windows 服务？") + (st.running_as_service ? t("后台守护进程会随之停止。") : "") }));
  }
  rows.push(row(t("Windows 服务"),
    sv.installed ? (SERVICE_STATE[sv.state] || sv.state) + (sv.points_here ? "" : t("（指向其他位置）")) : t("未安装"),
    t("开机即运行守护进程（Emby 插件依赖它提供串流），无需登录；适合常开的电脑。安装/启动/卸载需要管理员权限（会弹出 UAC 确认）。"),
    svcButtons));
  rows.push(row(t("桌面快捷方式"),
    sc.exists ? t("已创建") : t("未创建"),
    t("双击快捷方式打开本页；后台守护进程未运行时会先启动。") + (st.running_as_service ? t("（服务模式下创建在公共桌面）") : ""),
    sc.exists ? [btn(t("删除"), "shortcut-remove")] : [btn(t("创建"), "shortcut-create", { primary: true })]));
  $("#install-rows").replaceChildren(...rows);
}

async function doInstall(button, action, confirmText) {
  if (confirmText && !confirm(confirmText)) return;
  await busy(button, async () => {
    try {
      const res = await api("POST", "api/install", { action });
      flash($("#install-msg"), res.message, true);
      renderInstall(res.status);
    } catch (e) {
      flash($("#install-msg"), e.message, false);
      await loadInstall();
    }
  });
}

async function loadYAML() {
  try {
    $("#yaml-text").value = (await api("GET", "api/config/raw")).yaml;
  } catch (e) {
    flash($("#yaml-msg"), t("读取失败：") + e.message, false);
  }
}

// ---- Trakt -------------------------------------------------------------------

let traktStatus = { configured: false, connected: false };
let traktPolling = null;

async function loadTrakt() {
  try {
    traktStatus = await api("GET", "api/trakt/status");
  } catch {
    traktStatus = { configured: false, connected: false };
  }
  renderTrakt();
}

function renderTrakt() {
  const s = traktStatus || {};
  const badge = $("#trakt-state");
  if (badge) {
    let text = t("未配置"), cls = "badge";
    if (s.connected) { text = t("已连接"); cls += " running"; }
    else if (s.configured) { text = t("未连接"); cls += " starting"; }
    if (s.error) { text = t("同步出错"); cls += " config_error"; }
    badge.className = cls;
    badge.textContent = text;
    badge.title = s.error || "";
  }
  const idEl = $("#trakt-client-id");
  if (idEl && !idEl.value) idEl.value = s.client_id || "";
  const secret = $("#trakt-client-secret");
  if (secret) {
    secret.placeholder = t(s.client_secret_set ? "已保存（留空不修改）" : "Trakt Client Secret");
  }
  const connect = $("#trakt-connect");
  const disconnect = $("#trakt-disconnect");
  if (connect) connect.hidden = !!s.connected;
  if (disconnect) disconnect.hidden = !s.connected;
}

async function saveTraktSettings() {
  const clientID = ($("#trakt-client-id")?.value || "").trim();
  const clientSecret = $("#trakt-client-secret")?.value || "";
  traktStatus = await api("POST", "api/trakt/settings", { client_id: clientID, client_secret: clientSecret });
  const secret = $("#trakt-client-secret");
  if (secret) secret.value = "";
  renderTrakt();
  return traktStatus;
}

async function connectTrakt() {
  const msg = $("#trakt-msg");
  try {
    await saveTraktSettings();
    const dev = await api("POST", "api/trakt/device", {});
    $("#trakt-device").hidden = false;
    $("#trakt-code").textContent = dev.user_code || "";
    const link = $("#trakt-verify");
    if (link && dev.verification_url) link.href = dev.verification_url;
    const note = $("#trakt-device-msg");
    if (note) note.textContent = t("等待授权…");
    clearTimeout(traktPolling);
    const interval = Math.max(2, dev.interval || 5) * 1000;
    const poll = async () => {
      try {
        const r = await api("POST", "api/trakt/device/poll", { device_code: dev.device_code });
        if (r.status === "connected") {
          $("#trakt-device").hidden = true;
          await loadTrakt();
          toast(t("Trakt 已连接"));
          return;
        }
        if (note) note.textContent = r.status === "slow_down" ? t("请稍候…") : t("等待授权…");
        traktPolling = setTimeout(poll, interval);
      } catch (e) {
        if (note) note.textContent = e.message;
      }
    };
    traktPolling = setTimeout(poll, interval);
  } catch (e) {
    if (msg) { msg.textContent = e.message; msg.className = "err"; }
  }
}

async function disconnectTrakt() {
  try {
    traktStatus = await api("POST", "api/trakt/disconnect", {});
    clearTimeout(traktPolling);
    $("#trakt-device").hidden = true;
    renderTrakt();
    toast(t("已断开 Trakt"));
  } catch (e) {
    toast(t("操作失败：") + e.message, true);
  }
}

// ---- scraper page -------------------------------------------------------------

let scrapePoll = null;
let matchCtx = null;
let scanWasRunning = false;
let scanStatusBusy = false;
let lastScanErr = "";
let scanRefreshKey = "";
let lastLiveRefresh = 0;
// Background identification (manual match / refresh) follows the same status
// poll as scanning and shows in the same bottom-right bubble.
let identifyFinishedSeen = -1;
let identifyWatchUntil = 0;
let repairFinishedSeen = -1;
let repairWatchUntil = 0;
let lastScrapeStatus = null;

const SCAN_PHASES = { scan: "扫描目录", match: "匹配 TMDB", write: "写入元数据" };

async function fetchScrapeStatus() {
  if (scanStatusBusy) return;
  scanStatusBusy = true;
  try {
    renderScrapeStatus(await api("GET", "api/scrape/status"));
  } catch { /* keep the last known state */ }
  finally { scanStatusBusy = false; }
}

async function loadScrape() {
  try {
    renderScrapeStatus(await api("GET", "api/scrape/status"));
  } catch (e) {
    flash($("#scrape-msg"), e.message, false);
  }
  await loadScrapeItems();
}

function scanPercent(s) {
  return s.total ? Math.min(100, Math.round((s.done / s.total) * 100)) : 0;
}

// One-line description of the current scan phase for the scraper page.
function scanPhaseText(s) {
  if (s.phase === "scan" && !s.total) {
    let text = t("正在扫描目录：已扫描 {0} 个目录", s.dirs || 0);
    if (s.empty_dirs) text += t("，跳过 {0} 个无视频目录", s.empty_dirs);
    return text;
  }
  if (s.phase === "scan") {
    return t("已找到 {0} 个条目，跳过 {1} 个无视频目录", s.total, s.empty_dirs || 0);
  }
  if (s.phase === "write") {
    return t("正在写入元数据：{0}/{1}", s.done, s.total) + (s.current ? "  " + s.current : "");
  }
  return t("正在匹配 TMDB：{0}/{1}，匹配 {2}，失败 {3}", s.done, s.total, s.matched, s.failed) +
    (s.current ? "  " + s.current : "");
}

function renderScanBubble(s) {
  const bubble = $("#scan-bubble");
  if (!bubble) return;
  if (s.repair_running) {
    scanWasRunning = false;
    bubble.hidden = false;
    bubble.title = t("扫描缺失数据");
    const pct = s.repair_total ? Math.min(100, Math.round((s.repair_done / s.repair_total) * 100)) : 0;
    bubble.style.setProperty("--pct", String(pct));
    $("#scan-bubble-phase").textContent = t("扫描缺失数据");
    let detail = t("扫描缺失数据：{0}/{1}，已修复 {2}", s.repair_done || 0, s.repair_total || 0, s.repair_fixed || 0);
    if (s.repair_current) detail += "  " + s.repair_current;
    $("#scan-bubble-detail").textContent = detail;
    return;
  }
  if (s.identify_running) {
    scanWasRunning = false;
    bubble.hidden = false;
    bubble.title = t("识别元数据");
    const pct = s.identify_total ? Math.min(100, Math.round((s.identify_done / s.identify_total) * 100)) : 0;
    bubble.style.setProperty("--pct", String(pct));
    $("#scan-bubble-phase").textContent = t("识别元数据");
    let detail = t("{0}/{1} · {2}%", s.identify_done || 0, s.identify_total || 0, pct);
    if (s.identify_current) detail += "  " + s.identify_current;
    $("#scan-bubble-detail").textContent = detail;
    return;
  }
  if (!s.running) {
    bubble.hidden = true;
    if (scanWasRunning && !s.error) say(t("扫描完成"));
    scanWasRunning = false;
    return;
  }
  scanWasRunning = true;
  bubble.hidden = false;
  bubble.title = t("查看扫描进度");
  const pct = scanPercent(s);
  const scanning = s.phase === "scan" && !s.total;
  bubble.style.setProperty("--pct", String(scanning ? 0 : pct));
  $("#scan-bubble-phase").textContent = SCAN_PHASES[s.phase] || t("扫描中");
  let detail;
  if (scanning) {
    detail = t("已扫描 {0} 个目录", s.dirs || 0);
  } else if (s.phase === "scan") {
    detail = t("找到 {0} 个条目，跳过 {1} 个无视频目录", s.total, s.empty_dirs || 0);
  } else {
    detail = t("{0}/{1} · {2}%", s.done, s.total, pct);
    if (s.current) detail += "  " + s.current;
  }
  $("#scan-bubble-detail").textContent = detail;
}

// While a scan publishes matches, refresh the local-library page (and the
// settings match list) so completed items appear without a manual reload.
function refreshLibraryWhileScanning(s) {
  if (!s.running) {
    if (scanRefreshKey) {
      scanRefreshKey = "";
      window.meowLibraryRefresh?.(true);
      if (activeSettingsTab === "library") loadScrapeItems();
    }
    return;
  }
  const key = [s.phase || "", s.done || 0, s.total || 0, s.dirs || 0].join(":");
  if (key === scanRefreshKey) return;
  scanRefreshKey = key;
  const now = Date.now();
  if (now - lastLiveRefresh < 4000) return;
  lastLiveRefresh = now;
  window.meowLibraryRefresh?.();
  if (activeSettingsTab === "library") loadScrapeItems();
}

// meowWatchIdentify tells the status poll to keep checking (fast) until the
// queued identification finishes, even though the modal is already closed.
window.meowWatchIdentify = () => {
  identifyWatchUntil = Date.now() + 10 * 60 * 1000;
  setTimeout(fetchScrapeStatus, 300);
};

// meowWatchRepair keeps the status poll fast until the repair pass finishes.
window.meowWatchRepair = () => {
  repairWatchUntil = Date.now() + 30 * 60 * 1000;
  setTimeout(fetchScrapeStatus, 300);
};

// handleRepairStatus reacts to the missing-metadata pass finishing.
function handleRepairStatus(s) {
  const finished = Number(s.repair_finished || 0);
  if (repairFinishedSeen < 0) {
    repairFinishedSeen = finished;
    return;
  }
  if (finished !== repairFinishedSeen) {
    repairFinishedSeen = finished;
    if (!s.repair_running) {
      repairWatchUntil = 0;
      if (s.repair_error) toast(t("缺失数据扫描失败：") + s.repair_error, true);
      else if (!s.repair_total) toast(t("没有发现缺失的媒体数据"));
      else toast(t("缺失数据扫描完成，处理 {0} 条，修复 {1} 条", s.repair_total || 0, s.repair_fixed || 0));
      window.meowLibraryRefresh?.(true);
      if (activeSettingsTab === "library") loadScrapeItems();
      if (location.hash && !location.hash.startsWith("#/settings")) route();
    }
  }
}

// handleIdentifyStatus reacts to background identification finishing: show
// the result, refresh the visible library, and stop the fast poll.
function handleIdentifyStatus(s) {
  const finished = Number(s.identify_finished || 0);
  if (identifyFinishedSeen < 0) {
    identifyFinishedSeen = finished;
    return;
  }
  if (finished !== identifyFinishedSeen) {
    identifyFinishedSeen = finished;
    if (!s.identify_running) {
      identifyWatchUntil = 0;
      if (s.identify_error) toast(t("识别失败：") + s.identify_error, true);
      else toast(t("识别完成"));
      window.meowLibraryRefresh?.(true);
      if (activeSettingsTab === "library") loadScrapeItems();
      // A detail page is not covered by meowLibraryRefresh; redraw it.
      if (location.hash && !location.hash.startsWith("#/settings")) route();
    }
  }
}

function renderScrapeStatus(s) {
  lastScrapeStatus = s;
  handleIdentifyStatus(s);
  handleRepairStatus(s);
  const counts = s.counts || {};
  $("#scrape-summary").textContent = [
    t("目录：{0}", (s.roots || []).join("、") || t("未配置")),
    t("索引：电影 {0} · 剧集 {1} · 单集 {2}", counts.movie || 0, counts.series || 0, counts.episode || 0),
    t("TMDB：{0}", s.tmdb ? t("已配置") : t("未配置")),
    s.db ? "DB: " + s.db : "",
  ].filter(Boolean).join("    ");
  $("#scrape-start").disabled = !!s.running;
  $("#scrape-cancel").hidden = !s.running;
  const busyAny = !!s.running || !!s.identify_running || !!s.repair_running;
  const repairBtn = $("#scrape-repair");
  if (repairBtn) repairBtn.disabled = busyAny;
  const indeterminate = !!s.running && s.phase === "scan" && !s.total;
  const pct = scanPercent(s);
  const repairPct = s.repair_total ? Math.min(100, Math.round((s.repair_done / s.repair_total) * 100)) : 0;
  $("#scrape-progress")?.classList.toggle("indeterminate", indeterminate);
  $("#scrape-fill").style.width =
    (s.repair_running ? repairPct : (s.running ? (indeterminate ? 100 : pct) : 0)) + "%";
  let text = t("空闲");
  if (s.repair_running) {
    text = t("扫描缺失数据：{0}/{1}，已修复 {2}", s.repair_done || 0, s.repair_total || 0, s.repair_fixed || 0) +
      (s.repair_current ? "  " + s.repair_current : "");
  } else if (s.running) text = scanPhaseText(s);
  else if (s.done > 0) {
    text = t("上次扫描：共 {0}，匹配 {1}，失败 {2}", s.total, s.matched, s.failed) +
      (s.empty_dirs ? t("，跳过 {0} 个无视频目录", s.empty_dirs) : "");
  }
  $("#scrape-progress-text").textContent = text;
  // Only rewrite the message line when the daemon error changes, so flash
  // messages (manual match, save) are not wiped by the 4s status poll.
  const scanErr = s.error || "";
  if (scanErr !== lastScanErr) {
    lastScanErr = scanErr;
    $("#scrape-msg").textContent = scanErr;
    $("#scrape-msg").className = scanErr ? "err" : "";
  }
  renderScanBubble(s);
  refreshLibraryWhileScanning(s);
  clearTimeout(scrapePoll);
  scrapePoll = null;
  if (s.running || s.identify_running || s.repair_running ||
      Date.now() < identifyWatchUntil || Date.now() < repairWatchUntil) {
    scrapePoll = setTimeout(fetchScrapeStatus, 1000);
  }
}

async function loadScrapeItems() {
  const state = $("#scrape-filter").value;
  let page;
  try {
    page = await api("GET", "api/scrape/items?" + new URLSearchParams({ state, limit: 100 }));
  } catch (e) {
    $("#scrape-list").replaceChildren(el("div", { class: "muted small" }, e.message));
    return;
  }
  if (!page.items.length) {
    $("#scrape-list").replaceChildren(el("div", { class: "muted small" }, t("没有符合条件的条目。")));
    return;
  }
  $("#scrape-list").replaceChildren(...page.items.map((it) => {
    const img = el("img", { src: it.primary_url || "", alt: "" });
    if (!it.primary_url) img.style.visibility = "hidden";
    const stateText = { unmatched: t("未匹配"), auto: t("自动匹配"), manual: t("手动匹配"), nfo: t("本地 NFO"), failed: t("匹配失败") }[it.match_state] || it.match_state;
    return el("div", { class: "scrape-row" },
      img,
      el("div", { class: "main" },
        el("b", {}, it.name + (it.year ? ` (${it.year})` : "")),
        el("span", { class: "muted small" }, it.type === "Movie" ? t("电影") : t("剧集") + (it.tmdb_id ? ` · TMDB ${it.tmdb_id}` : ""))),
      el("span", { class: "scrape-state " + (it.match_state || "") }, stateText),
      el("button", { type: "button", class: "small", onclick: () => openMatch(it) }, t("手动匹配")));
  }));
}

let matchOpenToken = 0;
function openMatch(item) {
  matchCtx = item;
  const token = ++matchOpenToken;
  $("#match-title").textContent = t("手动匹配：{0}", item.name);
  $("#match-q").value = item.name;
  const idInput = $("#match-id");
  if (idInput) idInput.value = "";
  const pathBox = $("#match-path");
  if (pathBox) {
    const paths = item.paths || [];
    if (paths.length) {
      // List responses now carry the files, so the dialog shows the path
      // immediately (a separate detail fetch was queued behind image loads).
      pathBox.hidden = false;
      pathBox.replaceChildren(...paths.map((p) => el("div", { class: "match-path-line", title: p }, p)));
    } else if (item.id) {
      pathBox.hidden = false;
      pathBox.replaceChildren(el("div", { class: "muted" }, t("正在读取文件路径…")));
      api("GET", "api/local/item/" + encodeURIComponent(item.id))
        .then((doc) => {
          if (token !== matchOpenToken) return;
          const list = (doc.item && doc.item.paths) || [];
          pathBox.replaceChildren(...(list.length
            ? list.map((p) => el("div", { class: "match-path-line", title: p }, p))
            : [el("div", { class: "muted" }, t("没有可用的文件路径"))]));
        })
        .catch(() => {
          if (token === matchOpenToken) pathBox.hidden = true;
        });
    } else {
      pathBox.hidden = true;
    }
  }
  $("#match-kind").value = item.type === "Series" ? "tv" : "movie";
  $("#match-results").replaceChildren(el("div", { class: "muted small" }, t("输入片名搜索 TMDB")));
  $("#match-modal").hidden = false;
  $("#match-q").focus();
}

async function searchMatch(ev) {
  if (ev) ev.preventDefault();
  const q = $("#match-q").value.trim();
  if (!q) return;
  $("#match-results").replaceChildren(el("div", { class: "muted small" }, t("搜索中…")));
  let page;
  try {
    page = await api("GET", "api/scrape/search?" + new URLSearchParams({ q, kind: $("#match-kind").value }));
  } catch (e) {
    $("#match-results").replaceChildren(el("div", { class: "err" }, e.message));
    return;
  }
  if (!page.items.length) {
    $("#match-results").replaceChildren(el("div", { class: "muted small" }, t("没有找到「{0}」相关的内容。", q)));
    return;
  }
  $("#match-results").replaceChildren(...page.items.map((hit) => {
    const row = el("div", { class: "match-hit", role: "button", tabindex: "0" },
      hit.poster ? el("img", { src: hit.poster, alt: "" }) : el("img", { alt: "" }),
      el("div", {},
        el("b", {}, hit.title + (hit.year ? ` (${hit.year})` : "")),
        el("div", { class: "muted small" }, (hit.overview || "").slice(0, 120))));
    row.onclick = () => applyMatch(hit.id);
    row.onkeydown = (e) => { if (e.key === "Enter") applyMatch(hit.id); };
    return row;
  }));
}

async function applyMatch(tmdbID) {
  if (!matchCtx) return;
  $("#match-results").replaceChildren(el("div", { class: "muted small" }, t("识别中…")));
  const idBtn = $("#match-apply-id");
  if (idBtn) idBtn.disabled = true;
  try {
    // The daemon queues the work and returns immediately; it keeps running if
    // this window closes, and the bottom-right bubble follows it.
    await api("POST", "api/scrape/match", { id: matchCtx.id, tmdb_id: tmdbID });
    $("#match-modal").hidden = true;
    toast(t("已转入后台识别"));
    window.meowWatchIdentify?.();
  } catch (e) {
    $("#match-results").replaceChildren(el("div", { class: "err" }, e.message));
    flash($("#scrape-msg"), e.message, false);
  } finally {
    if (idBtn) idBtn.disabled = false;
  }
}

$("#trakt-save")?.addEventListener("click", (ev) => busy(ev.target, async () => {
  try {
    await saveTraktSettings();
    toast(t("已保存。"));
  } catch (e) {
    toast(t("保存失败：") + e.message, true);
  }
}));
$("#trakt-connect")?.addEventListener("click", (ev) => busy(ev.target, connectTrakt));
$("#trakt-disconnect")?.addEventListener("click", (ev) => busy(ev.target, disconnectTrakt));

$("#scrape-repair")?.addEventListener("click", (ev) => busy(ev.target, async () => {
  try {
    renderScrapeStatus(await api("POST", "api/scrape/repair", {}));
    window.meowWatchRepair?.();
    toast(t("已开始扫描缺失数据"));
  } catch (e) {
    flash($("#scrape-msg"), e.message, false);
  }
}));

$("#scrape-start").addEventListener("click", (ev) => busy(ev.target, async () => {
  try {
    renderScrapeStatus(await api("POST", "api/scrape/scan", {}));
    await loadScrapeItems();
  } catch (e) {
    flash($("#scrape-msg"), e.message, false);
  }
}));
$("#scrape-cancel").addEventListener("click", async () => {
  try { renderScrapeStatus(await api("POST", "api/scrape/cancel", {})); } catch { /* ignore */ }
});
$("#scrape-filter").addEventListener("change", loadScrapeItems);
$("#match-form").addEventListener("submit", searchMatch);
$("#match-apply-id")?.addEventListener("click", () => {
  const raw = ($("#match-id")?.value || "").trim();
  const tmdbID = Number(raw);
  if (!raw || !Number.isInteger(tmdbID) || tmdbID <= 0) {
    $("#match-results").replaceChildren(el("div", { class: "err" }, t("请输入 TMDB 编号")));
    $("#match-id")?.focus();
    return;
  }
  applyMatch(tmdbID);
});
// Typing a new value must clear the previous validation error, otherwise it
// looks as if the new click did nothing.
$("#match-id")?.addEventListener("input", () => {
  const box = $("#match-results");
  if (box && box.querySelector(".err")) {
    box.replaceChildren(el("div", { class: "muted small" }, t("输入片名搜索 TMDB")));
  }
});
$("#match-id")?.addEventListener("keydown", (ev) => {
  if (ev.key === "Enter") {
    ev.preventDefault();
    $("#match-apply-id")?.click();
  }
});
$("#match-close").addEventListener("click", () => { $("#match-modal").hidden = true; });
$("#match-modal").addEventListener("click", (e) => { if (e.target.id === "match-modal") $("#match-modal").hidden = true; });
$("#scan-bubble")?.addEventListener("click", () => {
  const scroll = () => $("#scrape")?.scrollIntoView({ behavior: "smooth", block: "start" });
  if (location.hash.startsWith("#/settings")) {
    window.meowSelectSettingsTab?.("library");
    setTimeout(scroll, 60);
  } else {
    location.hash = "#/settings/library";
    setTimeout(scroll, 450);
  }
});

// ---- media libraries (SQLite, tinyMediaManager-like) ---------------------------

let editLibraryID = 0;
let dirState = { path: "" };

const KIND_TEXT = { auto: t("自动"), movies: t("电影"), tv: t("剧集") };

async function loadLibraries() {
  let page;
  try { page = await api("GET", "api/libraries"); } catch (e) {
    $("#lib-list").replaceChildren(el("div", { class: "muted small" }, e.message));
    return;
  }
  const rows = (page.items || []).map((lib) => el("div", { class: "lib-row" },
    el("div", { class: "main" },
      el("b", {}, lib.name || lib.root),
      el("span", {}, `${lib.root} · ${KIND_TEXT[lib.kind] || lib.kind} · ${lib.enabled ? t("已启用") : t("已停用")}`)),
    el("button", { type: "button", class: "small", onclick: () => scanLibrary(lib.id) }, t("扫描")),
    el("button", { type: "button", class: "small", onclick: () => openLibrary(lib) }, t("编辑")),
    el("button", { type: "button", class: "small", onclick: () => deleteLibrary(lib) }, t("删除"))));
  $("#lib-list").replaceChildren(...(rows.length ? rows : [el("div", { class: "muted small" }, t("还没有媒体库，点击右上角添加。"))]));
  await loadLibSettings();
}

async function loadLibSettings() {
  let s;
  try { s = await api("GET", "api/library/settings"); } catch { return; }
  $("#set-key").value = "";
  $("#set-key-hint").textContent = s.key_set ? t("已配置，留空保持不变") : t("未配置");
  $("#set-api").value = s.tmdb_api || "";
  $("#set-img").value = s.tmdb_image || "";
  const langSel = $("#set-lang");
  const lang = s.tmdb_language || "zh-CN";
  if (![...langSel.options].some((o) => o.value === lang)) {
    langSel.append(el("option", { value: lang }, lang));
  }
  langSel.value = lang;
  $("#set-proxy-mode").value = s.proxy_mode || "system";
  $("#set-proxy-url").value = s.proxy_url || "";
  $("#set-reuse-nfo").checked = s.reuse_nfo !== false;
  syncProxyFields();
  $("#set-nfo").checked = !!s.write_nfo;
  $("#set-images").checked = !!s.download_images;
  await loadLibAppearance();
}

function syncProxyFields() {
  const sel = $("#set-proxy-mode");
  if (!sel) return;
  const mode = sel.value;
  const manual = mode === "http" || mode === "socks5";
  const input = $("#set-proxy-url");
  if (!input) return;
  input.disabled = !manual;
  const field = input.closest(".field");
  if (field) field.style.opacity = manual ? "1" : "0.55";
  input.placeholder = mode === "socks5"
    ? "socks5://127.0.0.1:7891 或 127.0.0.1:7891"
    : "http://127.0.0.1:7890 或 127.0.0.1:7890";
}

// loadLibAppearance fills the local-home appearance controls from ui config.
async function loadLibAppearance() {
  const lib = (loaded && loaded.library) || {};
  const ambient = $("#lib-ambient");
  if (ambient) ambient.value = lib.ambient || "follow";
  const genres = $("#lib-genres");
  if (genres) genres.checked = lib.genre_shelves !== false;
  const topFade = $("#lib-top-fade");
  if (topFade) topFade.checked = lib.top_fade !== false;

  const box = $("#lib-nav-genres-list");
  const btn = $("#lib-nav-genres-btn");
  const menu = $("#lib-nav-genres-menu");
  const label = $("#lib-nav-genres-label");
  if (!box || !btn || !menu || !label) return;
  let all = [];
  try { all = (await api("GET", "api/local/genres")).genres || []; } catch { /* keep empty */ }
  // nav.genres replaced library.nav_genres; the daemon migrates the old key
  // into the new section when it reads the file.
  const nav = (loaded && loaded.nav) || {};
  const chosen = new Set(nav.genres || lib.nav_genres || []);
  const updateLabel = () => {
    const picked = [...box.querySelectorAll("input:checked")].map((x) => x.value);
    label.textContent = picked.length ? picked.join("、") : t("未选择");
    btn.title = label.textContent;
  };
  if (!all.length) {
    box.replaceChildren(el("div", { class: "muted small multi-select-empty" }, t("还没有类型数据，请先扫描媒体库。")));
    btn.disabled = true;
    updateLabel();
    return;
  }
  btn.disabled = false;
  box.replaceChildren(...all.map((g) => el("label", {},
    el("input", { type: "checkbox", value: g, checked: chosen.has(g) }), g)));
  updateLabel();
  // onchange (not addEventListener): the library tab is re-entered many times
  // and used to stack one listener per visit.
  box.onchange = updateLabel;
}

document.addEventListener("click", (ev) => {
  const wrap = $("#lib-nav-genres");
  const menu = $("#lib-nav-genres-menu");
  const btn = $("#lib-nav-genres-btn");
  if (!wrap || !menu || !btn) return;
  if (btn.contains(ev.target)) {
    const open = menu.hidden;
    menu.hidden = !open;
    btn.setAttribute("aria-expanded", String(open));
  } else if (!wrap.contains(ev.target)) {
    menu.hidden = true;
    btn.setAttribute("aria-expanded", "false");
  }
});
document.addEventListener("keydown", (ev) => {
  if (ev.key !== "Escape") return;
  const menu = $("#lib-nav-genres-menu");
  const btn = $("#lib-nav-genres-btn");
  if (menu && !menu.hidden) {
    menu.hidden = true;
    btn?.setAttribute("aria-expanded", "false");
  }
});

function openLibrary(lib) {
  editLibraryID = lib ? lib.id : 0;
  $("#lib-modal-title").textContent = lib ? t("编辑媒体库") : t("添加媒体库");
  $("#lib-name").value = lib?.name || "";
  $("#lib-path").value = lib?.root || "";
  $("#lib-kind").value = lib?.kind || "auto";
  $("#lib-enabled").checked = lib ? !!lib.enabled : true;
  $("#lib-modal").hidden = false;
}

async function saveLibrary() {
  const body = {
    name: $("#lib-name").value.trim(),
    path: $("#lib-path").value.trim(),
    kind: $("#lib-kind").value,
    enabled: $("#lib-enabled").checked,
  };
  if (!body.path) { flash($("#lib-settings-msg"), t("路径不能为空"), false); return; }
  try {
    if (editLibraryID) await api("PUT", "api/libraries/" + editLibraryID, body);
    else await api("POST", "api/libraries", body);
    $("#lib-modal").hidden = true;
    flash($("#lib-settings-msg"), t("已保存。"), true);
    await loadLibraries();
  } catch (e) {
    flash($("#lib-settings-msg"), e.message, false);
  }
}

async function deleteLibrary(lib) {
  if (!confirm(t("删除媒体库「{0}」？该库的索引数据也会删除。", lib.name || lib.root))) return;
  try {
    await api("DELETE", "api/libraries/" + lib.id);
    await loadLibraries();
  } catch (e) { flash($("#lib-settings-msg"), e.message, false); }
}

async function scanLibrary(id) {
  try {
    renderScrapeStatus(await api("POST", "api/scrape/scan", { library_id: id }));
    flash($("#lib-settings-msg"), t("扫描已开始，可在「刮削」页查看进度。"), true);
  } catch (e) { flash($("#lib-settings-msg"), e.message, false); }
}

function parentDir(p) {
  p = String(p || "").replace(/[\\/]+$/, "");
  if (!p) return "";
  const i = Math.max(p.lastIndexOf("\\"), p.lastIndexOf("/"));
  if (i < 0) return "";
  const parent = p.slice(0, i);
  return /^[A-Za-z]:$/.test(parent) ? parent + "\\" : parent;
}

async function browseDir(path) {
  dirState.path = path || "";
  $("#dir-path").textContent = dirState.path || t("磁盘");
  let page;
  try { page = await api("GET", "api/fs/dirs?" + new URLSearchParams({ path: dirState.path })); }
  catch (e) { flash($("#lib-settings-msg"), e.message, false); return; }
  $("#dir-list").replaceChildren(...(page.items || []).map((d) =>
    el("button", { type: "button", class: "dir-item", onclick: () => browseDir(d.path) }, "📁 " + d.name)));
}

$("#lib-add").addEventListener("click", () => openLibrary(null));
$("#lib-cancel").addEventListener("click", () => { $("#lib-modal").hidden = true; });
$("#lib-save").addEventListener("click", saveLibrary);
$("#lib-browse").addEventListener("click", () => {
  $("#dir-modal").hidden = false;
  browseDir($("#lib-path").value.trim());
});
$("#dir-close").addEventListener("click", () => { $("#dir-modal").hidden = true; });
$("#dir-up").addEventListener("click", () => browseDir(parentDir(dirState.path)));
$("#dir-choose").addEventListener("click", () => {
  if (dirState.path) {
    $("#lib-path").value = dirState.path;
    if (!$("#lib-name").value) {
      const parts = dirState.path.replace(/[\\/]+$/, "").split(/[\\/]/);
      $("#lib-name").value = parts[parts.length - 1] || dirState.path;
    }
  }
  $("#dir-modal").hidden = true;
});
$("#set-official").addEventListener("click", () => {
  $("#set-api").value = "https://api.themoviedb.org/3";
  $("#set-img").value = "https://image.tmdb.org/t/p";
});

$("#lib-appearance-save").addEventListener("click", async (ev) => {
  const btn = ev.target;
  btn.disabled = true;
  try {
    if (!loaded) await loadConfig();
    const cfg = structuredClone(loaded);
    const navGenres = [...document.querySelectorAll("#lib-nav-genres-list input:checked")].map((x) => x.value);
    cfg.library = { ...(cfg.library || {}), ambient: $("#lib-ambient").value, genre_shelves: $("#lib-genres").checked, top_fade: $("#lib-top-fade").checked };
    // The nav page in the desktop shell owns this key too; both write nav.genres
    // so the two interfaces never disagree about which genres the rail shows.
    // The old library.nav_genres is no longer written.
    delete cfg.library.nav_genres;
    cfg.nav = { ...(cfg.nav || {}), genres: navGenres };
    cfg.revision = configRevision;
    renderStatus(await api("PUT", "api/config", cfg));
    await loadConfig();
    flash($("#lib-appearance-msg"), t("已保存。"), true);
  } catch (e) {
    flash($("#lib-appearance-msg"), t("保存失败：") + e.message, false);
  } finally { btn.disabled = false; }
});

$("#set-proxy-mode")?.addEventListener("change", syncProxyFields);
$("#lib-settings-save").addEventListener("click", async (ev) => {
  const btn = ev.target;
  btn.disabled = true;
  try {
    const proxyMode = $("#set-proxy-mode").value;
    const proxyURL = $("#set-proxy-url").value.trim();
    if ((proxyMode === "http" || proxyMode === "socks5") && !proxyURL) {
      flash($("#lib-settings-msg"), t("请填写代理地址"), false);
      btn.disabled = false;
      return;
    }
    const body = {
      tmdb_api: $("#set-api").value.trim(),
      tmdb_image: $("#set-img").value.trim(),
      tmdb_language: $("#set-lang").value.trim(),
      proxy_mode: proxyMode,
      proxy_url: proxyURL,
      reuse_nfo: $("#set-reuse-nfo").checked,
      write_nfo: $("#set-nfo").checked,
      download_images: $("#set-images").checked,
    };
    const key = $("#set-key").value.trim();
    if (key) body.tmdb_key = key;
    await api("PUT", "api/library/settings", body);
    flash($("#lib-settings-msg"), t("已保存。"), true);
    await loadLibSettings();
  } catch (e) {
    flash($("#lib-settings-msg"), e.message, false);
  } finally { btn.disabled = false; }
});
