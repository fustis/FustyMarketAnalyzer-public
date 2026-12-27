import { MINIAPP_HTML } from "./miniapp.js";
import { ONEST_RU_B64, ONEST_B64 } from "./fonts.js";

const GH_API = "https://api.github.com";
const DEFAULT_API = "https://api.telegram.org";
const MIN_ROI = 10;
const QUALITY_NAMES = ["Обычный", "Необычный", "Особый", "Редкий", "Исключительный", "Легендарный", "Уникальный"];
const PUSHED_KEY = "latest_pushed";
const LAPTOP_FRESH_SECONDS = 180;
const STALE_AFTER = 20 * 60;
const LATEST_MEMO_MS = 5000;
let latestMemo = { key: "", at: 0, value: null };
let watchMemo = { key: "", at: 0, value: null };
const WATCH_MEMO_MS = 15000;

export function resetCaches() {
  latestMemo = { key: "", at: 0, value: null };
  watchMemo = { key: "", at: 0, value: null };
}

function validLatest(data) {
  return !!data && typeof data === "object" && Array.isArray(data.items) && typeof data.region === "string";
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/health") {
      return json({ ok: true, service: "fusty-market-bot" });
    }
    if (url.pathname === "/app" && request.method === "GET") {
      return new Response(MINIAPP_HTML, {
        status: 200,
        headers: {
          "Content-Type": "text/html; charset=utf-8",
          "Cache-Control": "no-store",
          "X-Content-Type-Options": "nosniff",
          "Referrer-Policy": "no-referrer",
          "Content-Security-Policy": "default-src 'self' https://telegram.org; script-src 'self' 'unsafe-inline' https://telegram.org; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'",
        },
      });
    }
    if (url.pathname === "/onest-ru.woff2" && request.method === "GET") {
      return fontResponse("ru", ONEST_RU_B64);
    }
    if (url.pathname === "/onest.woff2" && request.method === "GET") {
      return fontResponse("latin", ONEST_B64);
    }
    if (url.pathname === "/api/miniapp/session" && request.method === "GET") {
      return handleMiniAppSession(request, env);
    }
    if (url.pathname === "/api/miniapp/data" && request.method === "GET") {
      return handleMiniAppData(request, env);
    }
    if (url.pathname === "/api/miniapp/watch" && request.method === "POST") {
      return handleMiniAppWatch(request, env);
    }
    if (url.pathname === "/telegram" && request.method === "POST") {
      return handleTelegram(request, env);
    }
    if (url.pathname === "/api/sync" && request.method === "GET") {
      return handleSync(request, env);
    }
    if (url.pathname === "/api/latest" && request.method === "GET") {
      return handleLatest(request, env);
    }
    if (url.pathname === "/api/publish" && request.method === "POST") {
      return handlePublish(request, env);
    }
    if (url.pathname === "/api/dispatch" && request.method === "POST") {
      if (!authorized(request, env)) return json({ error: "unauthorized" }, 401);
      return json(await dispatchCollection(env));
    }
    return json({ error: "not found" }, 404);
  },
  async scheduled(event, env) {
    const pushed = await readPushed(env);
    if (laptopActive(pushed, Math.floor(Date.now() / 1000))) {
      return;
    }
    await dispatchCollection(env);
  },
};

async function dispatchCollection(env) {
  const token = env.GITHUB_DISPATCH_TOKEN || "";
  if (!token) return { ok: true, skipped: "no token" };
  const repo = String(env.GITHUB_DISPATCH_REPO || "fustis/FustyMarketAnalyzer-public").trim();
  if (!/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(repo)) return { ok: false, error: "bad repo" };
  const workflow = String(env.GITHUB_DISPATCH_WORKFLOW || "collect.yml").trim();
  const ref = String(env.GITHUB_DISPATCH_REF || "main").trim();
  const headers = {
    Authorization: `Bearer ${token}`,
    Accept: "application/vnd.github+json",
    "X-GitHub-Api-Version": "2022-11-28",
    "User-Agent": "fusty-market-bot",
  };
  try {
    const runsRes = await fetch(
      `${GH_API}/repos/${repo}/actions/workflows/${encodeURIComponent(workflow)}/runs?per_page=5`,
      { headers },
    );
    if (runsRes.ok) {
      const data = await runsRes.json();
      const now = Date.now();
      for (const run of data.workflow_runs || []) {
        if (["in_progress", "queued", "waiting", "pending"].includes(run.status)) {
          return { ok: true, skipped: "active run" };
        }
        const created = Date.parse(run.created_at || "");
        if (Number.isFinite(created) && now - created < 150 * 1000) {
          return { ok: true, skipped: "recent run" };
        }
      }
    }
    const res = await fetch(
      `${GH_API}/repos/${repo}/actions/workflows/${encodeURIComponent(workflow)}/dispatches`,
      {
        method: "POST",
        headers: { ...headers, "Content-Type": "application/json" },
        body: JSON.stringify({ ref }),
      },
    );
    if (!res.ok && res.status !== 204) {
      console.error("dispatch failed", res.status);
      return { ok: false, status: res.status };
    }
    return { ok: true, dispatched: true };
  } catch (err) {
    console.error("dispatch error", String(err?.message || "unknown"));
    return { ok: false, error: "dispatch error" };
  }
}

function json(value, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" },
  });
}

function timingSafeEqual(a, b) {
  if (typeof a !== "string" || typeof b !== "string" || a.length !== b.length) return false;
  let diff = 0;
  for (let i = 0; i < a.length; i++) diff |= a.charCodeAt(i) ^ b.charCodeAt(i);
  return diff === 0;
}

function bytesToHex(bytes) {
  return Array.from(new Uint8Array(bytes)).map((b) => b.toString(16).padStart(2, "0")).join("");
}

async function hmacSha256(key, data) {
  const enc = new TextEncoder();
  const keyBytes = typeof key === "string" ? enc.encode(key) : key;
  const dataBytes = typeof data === "string" ? enc.encode(data) : data;
  const cryptoKey = await crypto.subtle.importKey(
    "raw", keyBytes, { name: "HMAC", hash: "SHA-256" }, false, ["sign"],
  );
  return new Uint8Array(await crypto.subtle.sign("HMAC", cryptoKey, dataBytes));
}

// Telegram WebApp initData is signed with HMAC-SHA256(bot token). Access fails
// closed: without a configured owner id even a valid Telegram launch is denied.
async function verifyInitData(initData, env, nowSec = Math.floor(Date.now() / 1000)) {
  const token = env.TELEGRAM_BOT_TOKEN || "";
  const allowed = String(env.TELEGRAM_ALLOWED_USER_ID || env.TELEGRAM_ALLOWED_CHAT_ID || "").trim();
  if (!token || !allowed) return { ok: false, reason: "not_configured" };
  if (!initData || typeof initData !== "string" || initData.length > 8192) {
    return { ok: false, reason: "missing" };
  }
  let params;
  try {
    params = new URLSearchParams(initData);
  } catch {
    return { ok: false, reason: "invalid" };
  }
  if (["hash", "user", "auth_date"].some((key) => params.getAll(key).length !== 1)) return { ok: false, reason: "invalid" };
  const hash = params.get("hash") || "";
  if (!/^[0-9a-fA-F]{64}$/.test(hash)) return { ok: false, reason: "invalid" };
  params.delete("hash");
  const pairs = [...params.entries()].sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0));
  const dataCheckString = pairs.map(([k, v]) => `${k}=${v}`).join("\n");
  const secret = await hmacSha256("WebAppData", token);
  const expected = bytesToHex(await hmacSha256(secret, dataCheckString));
  if (!timingSafeEqual(expected, hash.toLowerCase())) return { ok: false, reason: "invalid" };
  const authDate = Number(params.get("auth_date"));
  if (!Number.isFinite(authDate)) return { ok: false, reason: "invalid" };
  const age = nowSec - authDate;
  if (age > 24 * 60 * 60 || age < -5 * 60) return { ok: false, reason: "expired" };
  let user;
  try {
    user = JSON.parse(params.get("user") || "null");
  } catch {
    return { ok: false, reason: "invalid" };
  }
  if (!user || user.id == null) return { ok: false, reason: "invalid" };
  if (String(user.id) !== allowed) return { ok: false, reason: "forbidden" };
  return {
    ok: true,
    user: {
      id: user.id,
      first_name: String(user.first_name || "").slice(0, 64),
      username: String(user.username || "").slice(0, 64),
      language_code: String(user.language_code || "").slice(0, 16),
    },
  };
}

const AUTH_ERROR_STATUS = { forbidden: 403, not_configured: 503 };

async function requireMiniAppAuth(request, env) {
  const auth = await verifyInitData(request.headers.get("X-Telegram-Init-Data") || "", env);
  if (auth.ok) return { user: auth.user };
  return {
    response: json({ error: "unauthorized", reason: auth.reason }, AUTH_ERROR_STATUS[auth.reason] || 401),
  };
}

async function handleMiniAppSession(request, env) {
  const auth = await requireMiniAppAuth(request, env);
  if (auth.response) return auth.response;
  return json({ ok: true, server_time: Math.floor(Date.now() / 1000), user: auth.user });
}

// Everything the Mini App renders, minus raw history the desktop uses. The
// 24-point median chart is kept for the item card.
const MINIAPP_FIELDS = [
  "key", "id", "name", "category", "pack", "variant", "quality", "quality_rank",
  "ask", "median", "mean", "min", "max", "sales", "hours", "volume", "stock", "offers",
  "total_lots", "read_lots", "change_pct", "chart", "stale", "trend", "trade", "reason",
  "checked", "lot_checked", "history_as_of", "lots_as_of", "last_sale", "last_lot",
  "partial", "partial_lots", "active_burst", "quote_until", "day_night", "scenario", "exit",
];

function slimItem(item) {
  const out = {};
  for (const field of MINIAPP_FIELDS) {
    if (!item || item[field] === undefined) continue;
    out[field] = field === "chart" && Array.isArray(item.chart) ? item.chart.slice(-240) : item[field];
  }
  return out;
}

function watchKey(env) {
  return `${env.GITHUB_DATA_REPO || ""}|${env.GITHUB_DATA_BRANCH || ""}`;
}

async function readWatchlistOptional(env) {
  try {
    const res = await fetchDataFile(env, "watchlist.json");
    if (res.status === 404) return [];
    if (!res.ok) return null;
    const data = await res.json();
    const list = Array.isArray(data) ? data : (data && Array.isArray(data.favorites) ? data.favorites : null);
    if (!list) return null;
    return list.filter((x) => typeof x === "string" && /^[A-Za-z0-9_-]{1,60}$/.test(x));
  } catch {
    return null;
  }
}

async function currentWatchlist(env) {
  const key = watchKey(env);
  const now = Date.now();
  if (watchMemo.value && watchMemo.key === key && now - watchMemo.at < WATCH_MEMO_MS) {
    return watchMemo.value;
  }
  const ids = await readWatchlistOptional(env);
  if (ids === null) return watchMemo.key === key && watchMemo.value ? watchMemo.value : [];
  watchMemo = { key, at: now, value: ids };
  return ids;
}

async function handleMiniAppData(request, env) {
  const auth = await requireMiniAppAuth(request, env);
  if (auth.response) return auth.response;
  try {
    const latest = await getLatest(env);
    const favorites = await currentWatchlist(env);
    return json({
      ok: true,
      server_time: Math.floor(Date.now() / 1000),
      source: latest.source,
      hidden_stale: latest.hidden_stale || 0,
      region: latest.region || "RU",
      generated_at: latest.generated_at || 0,
      summary: latest.summary || {},
      config: { ...(latest.config || {}), favorites },
      items: (latest.items || []).map(slimItem),
    });
  } catch {
    return json({ error: "data unavailable" }, 502);
  }
}

async function handleMiniAppWatch(request, env) {
  const auth = await requireMiniAppAuth(request, env);
  if (auth.response) return auth.response;
  let body;
  try {
    body = await request.json();
  } catch {
    return json({ error: "bad body" }, 400);
  }
  if (!body || typeof body !== "object" || Array.isArray(body)) return json({ error: "bad body" }, 400);
  const id = String(body.id || "").trim();
  if (!/^[A-Za-z0-9_-]{1,60}$/.test(id)) return json({ error: "bad id" }, 400);
  if (typeof body.on !== "boolean") return json({ error: "bad action" }, 400);
  try {
    const ids = await editWatchlist(env, id, body.on);
    if (!ids) return json({ ok: false, error: "В списке уже 200 предметов" }, 409);
    return json({ ok: true, favorites: ids });
  } catch (err) {
    console.error("miniapp watch failed", String(err?.message || "unknown").replace(/bot\d+:[A-Za-z0-9_-]+/g, "bot<token>"));
    return json({ error: "watchlist unavailable" }, 502);
  }
}

const fontCache = new Map();

function fontResponse(name, b64) {
  let bytes = fontCache.get(name);
  if (!bytes) {
    const bin = atob(b64);
    bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    fontCache.set(name, bytes);
  }
  return new Response(bytes, {
    status: 200,
    headers: {
      "Content-Type": "font/woff2",
      "Cache-Control": "public, max-age=86400, immutable",
      "Content-Length": String(bytes.length),
      "X-Content-Type-Options": "nosniff",
    },
  });
}

function miniAppUrl(env) {
  return String(env.MINIAPP_URL || "https://fusty-market-bot.fusty-market-bot.workers.dev:8443/app").trim();
}

function miniAppKeyboard(env) {
  const url = miniAppUrl(env);
  if (!url) return null;
  return { inline_keyboard: [[{ text: "📊 Открыть мониторинг", web_app: { url } }]] };
}

function authorized(request, env) {
  const expected = env.APP_SYNC_TOKEN || "";
  if (!expected) return false;
  const header = request.headers.get("Authorization") || "";
  const got = header.startsWith("Bearer ") ? header.slice(7) : "";
  return timingSafeEqual(got, expected);
}

function validWebhook(request, env) {
  const expected = env.TELEGRAM_WEBHOOK_SECRET || "";
  if (!expected) return false;
  return timingSafeEqual(
    request.headers.get("X-Telegram-Bot-Api-Secret-Token") || "",
    expected,
  );
}

function repoConfig(env) {
  const repo = String(env.GITHUB_DATA_REPO || "fustis/FustyMarketAnalyzer-data").trim();
  if (!/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(repo)) throw new Error("bad GITHUB_DATA_REPO");
  return {
    repo,
    branch: String(env.GITHUB_DATA_BRANCH || "main").trim() || "main",
    token: env.GITHUB_DATA_TOKEN || "",
  };
}

function encodePath(path) {
  return String(path).split("/").map(encodeURIComponent).join("/");
}

async function fetchDataFile(env, path) {
  const { repo, branch, token } = repoConfig(env);
  const apiUrl = `${GH_API}/repos/${repo}/contents/${encodePath(path)}?ref=${encodeURIComponent(branch)}`;
  const apiHeaders = {
    Accept: "application/vnd.github.raw+json",
    "X-GitHub-Api-Version": "2022-11-28",
    "User-Agent": "fusty-market-bot",
  };
  if (token) apiHeaders.Authorization = `Bearer ${token}`;
  let res = await fetch(apiUrl, { headers: apiHeaders, cf: { cacheTtl: 0 } });
  if (res.ok) return res;
  const url = `https://raw.githubusercontent.com/${repo}/${branch}/${encodePath(path)}?t=${Date.now()}`;
  const headers = { "User-Agent": "fusty-market-bot" };
  if (token) headers.Authorization = `Bearer ${token}`;
  res = await fetch(url, { headers, cf: { cacheTtl: 0 } });
  return res;
}

async function readPushed(env) {
  const kv = env && env.MARKET_KV;
  if (!kv) return null;
  try {
    const { value, metadata } = await kv.getWithMetadata(PUSHED_KEY, "text");
    if (!value || !metadata) return null;
    const pushedAt = Number(metadata.pushed_at) || 0;
    const generatedAt = Number(metadata.generated_at) || 0;
    let data;
    try {
      data = JSON.parse(value);
    } catch {
      return null;
    }
    if (!validLatest(data)) return null;
    return { pushedAt, generatedAt, data };
  } catch {
    return null;
  }
}

function freshItem(item, generated, now) {
  if (!item || item.stale || !item.key || !item.id) return false;
  const until = Number(item.quote_until || item.trade?.end || 0);
  if (until && until <= now) return false;
  const stamps = [generated, item.history_as_of || item.checked || generated, item.lots_as_of || item.lot_checked || generated];
  return stamps.every((at) => Number(at) > 0 && at <= now + 120 && now - at <= STALE_AFTER);
}

function laptopActive(pushed, now) {
  const data = pushed?.data;
  if (!data || !pushed.pushedAt || data.summary?.paused || data.summary?.ready === false) return false;
  const stamps = [pushed.pushedAt, Number(data.generated_at), Number(data.summary?.last_success) || Number(data.generated_at)];
  if (stamps.some((at) => !at || at > now + 120 || now - at >= LAPTOP_FRESH_SECONDS)) return false;
  return data.items.some((x) => freshItem(x, data.generated_at, now));
}

// Guard against a cached pre-1.9 snapshot, expiring proof and partially
// upgraded publishers. Do not mutate the memoised data across requests.
function validQuote(item, now, step = 1) {
  const x = item.exit, t = item.trade;
  if (!t || !x || !(t.gross > 0) || !(t.qty === item.pack && t.qty > 0) ||
      !(x.rival_amount > 0 && x.rival_total > 0 && x.rival_end > now)) return false;
  return t.gross <= Math.min(x.max_gross, x.book_max, x.sales_max) &&
    t.gross + step * t.qty <= x.rival_total / x.rival_amount * t.qty + 1e-8 &&
    t.gross - t.fee - t.cost === t.gain;
}

function safeOffer(item, now) {
  const t = item.trade;
  return !!(t?.best && t.qualifies && !item.partial_lots && !item.stale &&
    t.cost > 0 && t.cost <= t.buy_limit && t.gain > 0 && t.stress_gain > 0 && t.stress_gross <= t.gross &&
    t.sold_at_target >= 3 && t.recent_moments >= 2 && t.confirmed_until > now &&
    item.quote_until > now + 60 && item.exit?.rival_end > now + 60 && t.end > now + 60);
}

function watchPrice(item) {
  const d = item.day_night, w = d?.watch;
  if (!w || !d.timing_ok || !item.trade || item.trade.best || !item.exit) return null;
  return w.matches >= 2 && w.matches <= d.forward_pairs && w.buy > 0 && w.buy <= d.plan_buy &&
    w.buy < item.trade.cost && w.sell <= Math.min(d.gross, item.exit.own_max, item.exit.max_gross) &&
    w.gain > 0 && w.stress_gain > 0 ? w : null;
}

function checkedQuote(item, now, step) {
  const ok = validQuote(item, now, step);
  const best = ok && safeOffer(item, now);
  const data = { ...item };
  if (item.trade) {
    if (!ok) {
      data.trade = null;
      data.reason = "Пока нет проверенной цены выхода.";
    } else if (item.trade.best && !best) data.trade = { ...item.trade, best: false };
  }
  if (item.scenario && (!ok || !(item.scenario.gross <= item.exit.max_gross))) data.scenario = null;
  const p = item.day_night;
  if (p?.gross && (!ok || p.gross > item.exit.max_gross)) {
    data.day_night = { ...p, gross: 0, buy_limit: 0, gain: 0, roi: 0, plan_buy: 0, plan_gain: 0, timing_ok: false, meets_goal: false };
  } else if (p?.timing_ok && !(ok && !item.partial_lots && item.quote_until > now+60 &&
    item.trade.confirmed_until > now && p.enough && p.plan_buy > 0 && p.plan_buy <= p.buy_limit &&
    p.net_wins >= 2 && p.net_wins * 2 > p.forward_pairs && p.gross > p.plan_buy)) {
    data.day_night = { ...p, timing_ok: false, meets_goal: false };
  }
  if (p?.watch && !watchPrice(data)) data.day_night = { ...data.day_night, watch: null };
  return data;
}

function visibleLatest(data, now) {
  const items = data.items.filter((item) => freshItem(item, data.generated_at, now))
    .map((item) => checkedQuote(item, now, data.config?.step || 1));
  return { ...data, items, hidden_stale: data.items.length - items.length };
}

// The laptop clock stopping is not a reason to rewind the price list. The
// cloud may need a full collection pass before it has a newer snapshot.
async function getLatest(env) {
  const key = `${env.GITHUB_DATA_REPO || ""}|${env.GITHUB_DATA_BRANCH || ""}|${env.MARKET_KV ? "kv" : "no-kv"}`;
  const now = Date.now(), sec = Math.floor(now / 1000);
  if (latestMemo.value && latestMemo.key === key && now - latestMemo.at < LATEST_MEMO_MS) {
    return visibleLatest(latestMemo.value, sec);
  }
  const pushed = await readPushed(env);
  let snapshot = pushed?.data ? { ...pushed.data, source: "laptop" } : null;
  if (!laptopActive(pushed, sec)) {
    try {
      const res = await fetchDataFile(env, "latest.json");
      if (!res.ok) throw new Error("latest.json unavailable");
      const data = await res.json();
      if (!validLatest(data) || !(data.generated_at > 0) || data.generated_at > sec + 120) throw new Error("invalid cloud snapshot");
      const newer = !snapshot || data.generated_at >= snapshot.generated_at;
      const usable = data.items.some((x) => freshItem(x, data.generated_at, sec));
      const laptopHasPrices = snapshot?.items.some((x) => freshItem(x, snapshot.generated_at, sec));
      if (!laptopHasPrices || (newer && usable)) snapshot = { ...data, source: "cloud" };
    } catch (err) {
      if (!snapshot) throw err;
    }
  }
  if (!snapshot) throw new Error("no market data");
  latestMemo = { key, at: now, value: snapshot };
  return visibleLatest(snapshot, sec);
}

async function handlePublish(request, env) {
  if (!authorized(request, env)) return json({ error: "unauthorized" }, 401);
  const kv = env.MARKET_KV;
  if (!kv) return json({ ok: false, error: "kv not configured" }, 503);
  const limit = 16 * 1024 * 1024;
  let text;
  try {
    const raw = new Uint8Array(await request.arrayBuffer());
    if (raw.length > limit) return json({ ok: false, error: "too large" }, 413);
    if ((request.headers.get("Content-Encoding") || "").toLowerCase() === "gzip") {
      const stream = new Response(raw).body.pipeThrough(new DecompressionStream("gzip"));
      text = await new Response(stream).text();
    } else {
      text = new TextDecoder().decode(raw);
    }
  } catch {
    return json({ ok: false, error: "bad body" }, 400);
  }
  if (text.length > limit) return json({ ok: false, error: "too large" }, 413);
  let data;
  try {
    data = JSON.parse(text);
  } catch {
    return json({ ok: false, error: "bad json" }, 400);
  }
  if (!validLatest(data)) return json({ ok: false, error: "bad shape" }, 400);
  const pushedAt = Math.floor(Date.now() / 1000);
  if (!laptopActive({ pushedAt, data }, pushedAt)) return json({ ok: false, error: "no fresh local prices" }, 409);
  try {
    await kv.put(PUSHED_KEY, text, {
      metadata: { pushed_at: pushedAt, generated_at: Number(data.generated_at) || 0 },
    });
  } catch {
    return json({ ok: false, error: "kv write failed" }, 503);
  }
  resetCaches();
  return json({ ok: true, pushed_at: pushedAt, items: data.items.length });
}

function b64encode(text) {
  const bytes = new TextEncoder().encode(text);
  let bin = "";
  for (const b of bytes) bin += String.fromCharCode(b);
  return btoa(bin);
}

function b64decode(text) {
  const bin = atob(String(text).replace(/\s+/g, ""));
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new TextDecoder().decode(bytes);
}

async function editWatchlist(env, id, on) {
  const { repo, branch, token } = repoConfig(env);
  if (!token) throw new Error("no GitHub token");
  const headers = {
    Accept: "application/vnd.github+json",
    Authorization: `Bearer ${token}`,
    "X-GitHub-Api-Version": "2022-11-28",
    "User-Agent": "fusty-market-bot",
    "Content-Type": "application/json",
  };
  const url = `${GH_API}/repos/${repo}/contents/watchlist.json`;
  // Read contents and revision together. Reapply only the requested change
  // if another Telegram session saved the list in the meantime.
  for (let attempt = 0; attempt < 3; attempt++) {
    const current = await fetch(`${url}?ref=${encodeURIComponent(branch)}`, { headers, cf: { cacheTtl: 0 } });
    if (!current.ok && current.status !== 404) throw new Error(`GitHub read HTTP ${current.status}`);
    let value = [], sha;
    if (current.ok) {
      const file = await current.json();
      if (!file?.sha || !file.content) throw new Error("Missing watchlist revision");
      sha = file.sha;
      value = JSON.parse(b64decode(file.content));
    }
    const raw = Array.isArray(value) ? value : value?.favorites;
    if (!Array.isArray(raw) || raw.some((x) => typeof x !== "string" || !/^[A-Za-z0-9_-]{1,60}$/.test(x))) {
      throw new Error("Invalid watchlist");
    }
    const ids = [...new Set(raw)];
    if (ids.includes(id) !== on) {
      if (on && ids.length >= 200) return null;
      if (on) ids.push(id);
      else ids.splice(ids.indexOf(id), 1);
      const next = Array.isArray(value) ? ids : { ...value, favorites: ids };
      const body = { message: "bot: update watchlist", content: b64encode(JSON.stringify(next, null, 2) + "\n"), branch, sha };
      const saved = await fetch(url, { method: "PUT", headers, body: JSON.stringify(body) });
      if (saved.status === 409 || saved.status === 422) continue;
      if (!saved.ok) throw new Error(`GitHub write HTTP ${saved.status}`);
    }
    watchMemo = { key: watchKey(env), at: Date.now(), value: ids };
    return ids;
  }
  throw new Error("Watchlist changed concurrently");
}

function escapeHtml(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}

function rub(value) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "—";
  if (Math.abs(n - Math.round(n)) < 0.005) {
    return Math.round(n).toLocaleString("ru-RU") + " ₽";
  }
  return n.toLocaleString("ru-RU", { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + " ₽";
}

function pct(value, sign = true) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "—";
  const text = Math.abs(n).toFixed(1).replace(".", ",");
  if (!sign) return `${text}%`;
  return `${n >= 0 ? "+" : "−"}${text}%`;
}

function msk(ts) {
  const n = Number(ts);
  if (!Number.isFinite(n) || n <= 0) return "—";
  return new Date(n * 1000).toLocaleString("ru-RU", {
    timeZone: "Europe/Moscow", day: "2-digit", month: "2-digit",
    hour: "2-digit", minute: "2-digit",
  });
}

function variantText(item) {
  const variant = String(item.variant || "");
  let quality = String(item.quality || "");
  let rest = variant;
  const match = /^Кач\.\s*(\d+)(?:\s*·\s*)?/.exec(variant);
  if (match) {
    if (!quality) quality = QUALITY_NAMES[Number(match[1])] || `Кач. ${match[1]}`;
    rest = variant.slice(match[0].length);
  }
  return [quality, rest].filter(Boolean).join(" · ");
}

function displayName(item) {
  const parts = [];
  if (item.pack) parts.push(`×${item.pack}`);
  const variant = variantText(item);
  if (variant) parts.push(escapeHtml(variant));
  return escapeHtml(item.name || item.id) + (parts.length ? ` (${parts.join(" · ")})` : "");
}

function norm(text) {
  return String(text || "").toLowerCase().replaceAll("ё", "е").trim();
}

function findItems(latest, query) {
  const q = norm(query).slice(0, 120);
  if (!q) return [];
  const pack = q.match(/(?:^|\s)[xх×#]\s*(\d+)$/u);
  const tokens = (pack ? q.slice(0, pack.index) : q).split(/\s+/).filter(Boolean);
  const found = [];
  for (const item of latest.items || []) {
    if (!item || !item.key || (pack && Number(pack[1]) !== Number(item.pack))) continue;
    const hay = norm(`${item.name || ""} ${item.id || ""} ${item.variant || ""} ${variantText(item)}`);
    if (!tokens.every((t) => hay.includes(t))) continue;
    let score = 0;
    if (norm(item.name) === q) score += 60;
    if (String(item.id).toLowerCase() === q) score += 45;
    if (hay === q) score += 100;
    if (hay.startsWith(q)) score += 20;
    score += Math.min(10, Math.log10((Number(item.sales) || 0) + 1) * 2);
    found.push({ item, score });
  }
  found.sort((a, b) => b.score - a.score || (Number(b.item.sales) || 0) - (Number(a.item.sales) || 0));
  return found.map((x) => x.item);
}

function timingLine(item) {
  const p = item.day_night;
  if (!p?.enough) return "Мало продаж для сравнения дня и ночи.";
  if (!p.buy) return "Днём и ночью цена одинакова.";
  const day = p.buy === "day";
  const direction = day ? "День → ночь" : "Ночь → день";
  const w = watchPrice(item);
  if (w) {
    return `Ждать снижения · ${direction} МСК · брать ${day ? "днём" : "ночью"} до ${rub(w.buy)} · выставить ${day ? "ночью" : "днём"} до ${rub(w.sell)}. Цены встречались в ${w.matches} из ${p.forward_pairs} пар.`;
  }
  if (item.trade?.best && p.timing_ok && p.plan_buy && p.gross) {
    return `${direction} МСК · брать ${day ? "днём" : "ночью"} до ${rub(p.plan_buy)} · выставить ${day ? "ночью" : "днём"} до ${rub(p.gross)} · в плюс ${p.net_wins} из ${p.forward_pairs} раз`;
  }
  return `${direction} по медианам · преимущество после затрат не подтверждено.`;
}

function priceDetail(item, generated, minROI = MIN_ROI) {
  const lines = [`<b>${displayName(item)}</b>`];
  const trend = item.trend || {};
  const change = Number(item.change_pct);
  lines.push(`Мин. выкуп: <b>${rub(item.ask)}</b>/шт · лотов: ${item.offers ?? "—"} · запас: ${item.stock ?? "—"} шт`);
  lines.push(`Медиана 24ч: ${rub(item.median)}/шт · средняя: ${rub(item.mean)}/шт`);
  lines.push(`Продаж: ${item.sales ?? 0} за 24ч (объём ${item.volume ?? 0} шт) · часов активности: ${item.hours ?? 0}`);
  if (Number.isFinite(change) && Math.abs(change) > 0.05) {
    lines.push(`Изменение за сутки: ${pct(change)}`);
  }
  if (trend.direction === "up" || trend.direction === "down") {
    const label = trend.direction === "up" ? "возможен рост" : "возможен спад";
    const trials = Number(trend.trials) || 0;
    lines.push(
      `Сигнал: <b>${label}</b> (цель ${rub(trend.target)}/шт, ${pct(trend.projected_pct)}; проверок ${trials}, совпадений ${trend.hits ?? 0})`,
    );
  }
  if (trend.trials >= 4 && Number.isFinite(trend.model_error)) {
    lines.push(`Средняя ошибка ${trend.model_error.toFixed(1)}% · без изменения ${Number(trend.baseline_error).toFixed(1)}%`);
  } else if (trend.direction === "up" || trend.direction === "down") {
    lines.push("Предварительный прогноз, мало проверок.");
  }
  const p = item.day_night;
  if (p) {
    const day = p.day_sales ? rub(p.day) : "—", night = p.night_sales ? rub(p.night) : "—";
    lines.push(`За штуку по МСК · день 08–22 ${day} (${p.day_sales}) · ночь 22–08 ${night} (${p.night_sales})`);
    lines.push(timingLine(item));
    if (p.partial) lines.push("История за 7 дней неполная.");
  }
  const trade = item.trade;
  if (safeOffer(item, Math.floor(Date.now()/1000))) {
    lines.push(
      `Выкуп ${rub(trade.cost)} при лимите ${rub(trade.buy_limit)} → выставить ${rub(trade.gross)} · чистыми <b>${rub(trade.gain)}</b> (${pct(trade.roi)})`,
      `Конкурент ×${item.exit.rival_amount} за ${rub(item.exit.rival_total)} · при продаже за ${rub(trade.stress_gross)} останется ${rub(trade.stress_gain)}`,
    );
  } else if (trade && Number(trade.gain) > 0) {
    lines.push(trade.roi < minROI ? `Доходность ${pct(trade.roi)} ниже порога ${minROI}%` : "Предложение не прошло проверку цены, спроса или риска.");
  } else if (item.reason) {
    lines.push(`Перепродажа: ${escapeHtml(item.reason)}`);
  }
  lines.push(`Данные на ${msk(item.lots_as_of || item.history_as_of || generated)} МСК · возможна задержка API. Проверь цену в игре.`);
  return lines.join("\n").slice(0, 4096);
}

function fmtList(items, generated, limit = 5) {
  const lines = [`<b>Найдено: ${items.length}</b> (показаны первые ${Math.min(items.length, limit)})`];
  items.slice(0, limit).forEach((item, i) => {
    lines.push(
      `${i + 1}. ${displayName(item)} — выкуп ${rub(item.ask)}/шт · медиана ${rub(item.median)} · продаж ${item.sales ?? 0}`,
    );
  });
  lines.push(`Уточни название или добавь размер пачки. Данные на ${msk(generated)} МСК.`);
  return lines.join("\n").slice(0, 4096);
}

function topMessage(latest) {
  const generated = latest.generated_at;
  const items = [...(latest.items || [])].filter((x) => x && !x.stale);
  const movers = items
    .filter((x) => Number(x.sales) >= 10 && Number.isFinite(Number(x.change_pct)))
    .sort((a, b) => Math.abs(Number(b.change_pct)) - Math.abs(Number(a.change_pct)))
    .slice(0, 5);
  const now = Math.floor(Date.now() / 1000);
  const trades = items
    .filter((x) => safeOffer(x, now))
    .sort((a, b) => b.trade.stress_gain - a.trade.stress_gain || b.trade.gain - a.trade.gain || b.trade.recent_at_target - a.trade.recent_at_target)
    .slice(0, 3);
  const lines = [`<b>Топ движения за сутки</b> (${escapeHtml(latest.region || "")}, ${msk(generated)} МСК)`];
  if (movers.length === 0) lines.push("Пока нет данных с достаточным объёмом продаж.");
  movers.forEach((item, i) => {
    const sign = Number(item.change_pct) >= 0 ? "рост" : "падение";
    lines.push(`${i + 1}. ${sign}: ${displayName(item)} — ${pct(item.change_pct)} · медиана ${rub(item.median)} · продаж ${item.sales}`);
  });
  if (trades.length) {
    lines.push("", "<b>Выгодные лоты</b>");
    trades.forEach((item, i) => {
      lines.push(
        `${i + 1}. ${displayName(item)} — прибыль ${rub(item.trade.gain)} (${pct(item.trade.roi)}) · выкуп ${rub(item.trade.cost)} (до ${rub(item.trade.buy_limit)}) → выставить ${rub(item.trade.gross)} · при снижении ${rub(item.trade.stress_gain)}`,
        timingLine(item),
      );
    });
  }
  const waiting = items.filter(watchPrice)
    .sort((a,b) => b.day_night.watch.buy / b.trade.cost - a.day_night.watch.buy / a.trade.cost)
    .slice(0, 3);
  if (waiting.length) {
    lines.push("", "<b>Ждать цены · сейчас дороже</b>");
    waiting.forEach((item, i) => lines.push(`${i+1}. ${displayName(item)} · сейчас ${rub(item.trade.cost)}`, timingLine(item)));
  }
  lines.push("", "День 08–22, ночь 22–08 МСК. Цены за лот. Данные API могут запаздывать. Проверь цену в игре.");
  return lines.join("\n").slice(0, 4096);
}

function statusMessage(latest, env) {
  const now = Math.floor(Date.now() / 1000);
  const age = Math.max(0, now - Number(latest.generated_at || 0));
  const summary = latest.summary || {};
  const lines = [
    "<b>Статус сбора</b>",
    latest.source === "laptop" ? "Цены с ноутбука" : "Облачный список наблюдения",
    `Регион: ${escapeHtml(latest.region || "—")} · данные на ${msk(latest.generated_at)} МСК (${Math.round(age / 60)} мин назад)`,
    `Ликвидных позиций: ${(latest.items || []).length} · проверено: ${summary.checked ?? "—"} из ${summary.total ?? "—"}`,
  ];
  if (latest.hidden_stale) lines.push(`Скрыто устаревших вариантов: ${latest.hidden_stale}`);
  if (summary.paused) lines.push("Сбор приостановлен.");
  if (summary.warning) lines.push(`Предупреждение: ${escapeHtml(summary.warning)}`);
  const repo = String(env.GITHUB_DATA_REPO || "");
  if (repo) lines.push(`Данные: ${escapeHtml(repo)}`);
  return lines.join("\n").slice(0, 4096);
}

const HELP = [
  "<b>Fusty's Market Bot</b>",
  "Цены STALZONE с ноутбука или из резервного облачного списка.",
  "",
  "/app — открыть приложение мониторинга (вход только для владельца через проверку Telegram)",
  "/price &lt;название&gt; — цены днём и ночью, спрос и прогноз. Для пачки добавь ×10.",
  "/top — сильные движения и выгодные лоты",
  "/watch &lt;название или ID&gt; — добавить в избранное",
  "/unwatch &lt;название или ID&gt; — убрать из избранного",
  "/status — свежесть данных и состояние сбора",
  "/help — эта справка",
  "",
  "API STALZONE отдаёт данные с задержкой; проверяй цену в игре.",
].join("\n");

async function sendTelegram(env, chatId, text, extra = {}) {
  const token = env.TELEGRAM_BOT_TOKEN || "";
  if (!token) return false;
  const base = String(env.TELEGRAM_API_BASE || DEFAULT_API).replace(/\/+$/, "");
  const res = await fetch(`${base}/bot${token}/sendMessage`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      chat_id: chatId,
      text: String(text).slice(0, 4096),
      parse_mode: "HTML",
      disable_web_page_preview: true,
      ...extra,
    }),
  });
  return res.ok;
}

async function handleTelegram(request, env) {
  if (!validWebhook(request, env)) return json({ error: "forbidden" }, 403);
  let update;
  try {
    update = await request.json();
  } catch {
    return json({ ok: true });
  }
  const message = update.message || update.edited_message;
  const callback = update.callback_query;
  const chatId = message?.chat?.id ?? callback?.message?.chat?.id;
  const userId = message?.from?.id ?? callback?.from?.id;
  const allowed = String(env.TELEGRAM_ALLOWED_CHAT_ID || env.TELEGRAM_ALLOWED_USER_ID || "").trim();
  if (!allowed) return json({ ok: true });
  const owner = String(env.TELEGRAM_ALLOWED_USER_ID || allowed).trim();
  if (String(chatId) !== allowed || String(userId) !== owner) return json({ ok: true });
  if (callback) {
    const base = String(env.TELEGRAM_API_BASE || DEFAULT_API).replace(/\/+$/, "");
    const token = env.TELEGRAM_BOT_TOKEN || "";
    if (token) {
      await fetch(`${base}/bot${token}/answerCallbackQuery`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ callback_query_id: callback.id, text: "Кнопка устарела. Напиши /help." }),
      });
    }
    return json({ ok: true });
  }
  const text = String(message?.text || "").trim();
  if (!text) return json({ ok: true });
  try {
    let reply;
    let replyExtra = {};
    if (!text.startsWith("/")) {
      reply = "Напиши /price &lt;название&gt; или /help.";
    } else {
      const match = /^\/([A-Za-zА-Яа-яЁё_]+)(?:@\S+)?(?:\s+([\s\S]*))?$/.exec(text);
      const command = (match?.[1] || "").toLowerCase();
      const arg = (match?.[2] || "").trim();
      if (command === "start" || command === "help") {
        reply = HELP;
        const keyboard = miniAppKeyboard(env);
        if (keyboard) replyExtra = { reply_markup: keyboard };
      } else if (command === "app" || command === "monitor") {
        reply = "<b>Мониторинг рынка</b>\nНажми кнопку ниже, чтобы открыть приложение в Telegram. Доступ только для владельца: приложение проверяет подписанный вход Telegram.";
        const keyboard = miniAppKeyboard(env);
        if (keyboard) replyExtra = { reply_markup: keyboard };
      } else if (command === "price" || command === "p" || command === "item" || command === "цена") {
        if (!arg) {
          reply = "Укажи название: <code>/price Магма</code>";
        } else {
          const latest = await getLatest(env);
          const items = findItems(latest, arg);
          if (items.length === 0) {
            reply = latest.hidden_stale && !latest.items.length ? "Цены устарели. Жду следующую проверку рынка." : `Ничего не найдено по запросу «${escapeHtml(arg)}». Попробуй часть названия или ID.`;
          } else if (items.length === 1) {
            reply = priceDetail(items[0], latest.generated_at, latest.config?.min_roi ?? MIN_ROI);
          } else {
            reply = fmtList(items, latest.generated_at);
          }
        }
      } else if (command === "top") {
        reply = topMessage(await getLatest(env));
      } else if (command === "status") {
        reply = statusMessage(await getLatest(env), env);
      } else if (command === "watch" || command === "unwatch") {
        if (!arg) {
          reply = `Укажи предмет: <code>/${command} Магма</code>`;
        } else {
          const latest = await getLatest(env);
          const matches = findItems(latest, arg);
          let target = matches[0];
          if (matches.length > 1 && new Set(matches.map((x) => x.id)).size > 1) {
            const exact = matches.filter((x) => norm(x.name) === norm(arg));
            if (exact.length === 1) target = exact[0];
            else {
              reply = fmtList(matches, latest.generated_at);
            }
          }
          if (!reply) {
            let id = target?.id;
            if (!id && /^[A-Za-z0-9_-]{1,60}$/.test(arg)) id = arg;
            if (!id) {
              reply = "Предмет не найден в текущем списке ликвидных. Укажи точное название или ID.";
            } else {
              const ids = await editWatchlist(env, id, command === "watch");
              if (!ids) {
                reply = "В списке уже 200 предметов. Убери один перед добавлением.";
              } else {
                const name = target ? displayName(target) : escapeHtml(id);
                reply = command === "watch"
                  ? `Добавлено в избранное: ${name} (ID <code>${escapeHtml(id)}</code>). Следующий сбор проверит его в первую очередь.`
                  : `Убрано из избранного: ${name} (ID <code>${escapeHtml(id)}</code>).`;
              }
            }
          }
        }
      } else {
        reply = "Неизвестная команда. Напиши /help.";
      }
    }
    if (reply) await sendTelegram(env, chatId, reply, replyExtra);
  } catch (err) {
    const detail = String(err?.message || "unknown").replace(/bot\d+:[A-Za-z0-9_-]+/g, "bot<token>");
    console.error("telegram handler error", detail);
    try {
      await sendTelegram(env, chatId, "Не удалось получить данные. Попробуй позже.");
    } catch {}
  }
  return json({ ok: true });
}

async function handleSync(request, env) {
  if (!authorized(request, env)) return json({ error: "unauthorized" }, 401);
  const res = await fetchDataFile(env, "app-sync.json.gz");
  if (!res.ok) return json({ error: "app-sync.json.gz not found" }, 404);
  const body = await res.arrayBuffer();
  return new Response(body, {
    status: 200,
    headers: {
      "Content-Type": "application/gzip",
      "Cache-Control": "no-store",
      "Content-Disposition": 'attachment; filename="app-sync.json.gz"',
    },
  });
}

async function handleLatest(request, env) {
  if (!authorized(request, env)) return json({ error: "unauthorized" }, 401);
  try {
    const latest = await getLatest(env);
    return new Response(JSON.stringify(latest), {
      status: 200,
      headers: { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" },
    });
  } catch {
    return json({ error: "latest.json not found" }, 404);
  }
}
