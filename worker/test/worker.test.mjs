import test from "node:test";
import assert from "node:assert/strict";
import { gzipSync } from "node:zlib";
import worker, { resetCaches } from "../src/index.js";

const liveUntil = Math.floor(Date.now()/1000)+3600;
const quote = { rival_total: 115000, rival_amount:10, rival_end:liveUntil, max_gross:114985, book_max:114990, sales_max:114985 };
const latest = {
  version: 1,
  region: "RU",
  generated_at: Math.floor(Date.now() / 1000),
  summary: { total: 10, checked: 10, active: 3, paused: false, warning: "" },
  items: [
    {
      key: "m22k|#50", id: "m22k", name: "Водонос", pack: 50, variant: "",
      ask: 480, median: 320, mean: 327.8, sales: 935, hours: 23, offers: 107, stock: 5350,
      change_pct: 144.4, stale: false,
      trend: { direction: "down", change_pct: 38.5, target: 376, projected_pct: -6, trials: 3, hits: 1, why: "оценка" },
      trade: { qualifies: false, gain: -8800, roi: -18, cost: 20000, gross: 11200, qty: 50 },
      reason: "Выкуп не окупается после комиссии",
    },
    {
      key: "magma|Кач. 3 · +0#10", id: "magma", name: "Магма <тест>", pack: 10,
      variant: "Кач. 3 · +0", ask: 1250000, median: 1524000, mean: 1500000, sales: 30,
      hours: 12, offers: 6, stock: 12, change_pct: -18, stale: false,
      trend: { direction: "up", change_pct: -25, target: 1400000, projected_pct: 6, trials: 2, hits: 1, why: "оценка" },
      quote_until: Math.floor(Date.now() / 1000) + 3600,
      exit:quote,
      trade: { best: true, recent_moments: 3, confirmed_until: liveUntil, end:liveUntil, fee:5750, buy_limit:100100, stress_gross:110000, stress_gain: 3000, qualifies: true, gain: 9235, roi: 12, cost: 100000, gross: 114985, qty: 10, resell: 11498.5, sold_at_target: 5, recent_at_target: 5 },
    },
    {
      key: "magma|Кач. 3 · +0#1", id: "magma", name: "Магма <тест>", pack: 1,
      variant: "Кач. 3 · +0", ask: 130000, median: 152000, mean: 150000, sales: 25,
      hours: 10, offers: 4, stock: 4, change_pct: -5, stale: false,
      trend: { direction: "none", change_pct: 0, target: 0, projected_pct: 0, trials: 0, hits: 0, why: "" },
      trade: null,
    },
  ],
};

const env = {
  TELEGRAM_BOT_TOKEN: "123:TEST-TOKEN",
  TELEGRAM_WEBHOOK_SECRET: "hook-secret",
  TELEGRAM_ALLOWED_CHAT_ID: "777",
  GITHUB_DATA_REPO: "fustis/FustyMarketAnalyzer-data",
  GITHUB_DATA_BRANCH: "main",
  GITHUB_DATA_TOKEN: "ghp_test",
  GITHUB_DISPATCH_TOKEN: "dispatch-token",
  GITHUB_DISPATCH_REPO: "fustis/FustyMarketAnalyzer-public",
  GITHUB_DISPATCH_WORKFLOW: "collect.yml",
  GITHUB_DISPATCH_REF: "main",
  APP_SYNC_TOKEN: "sync-secret",
};

const gzBytes = new Uint8Array([0x1f, 0x8b, 0x08, 0x00, 1, 2, 3]);

function mockFetch(state) {
  return async (url, init = {}) => {
    const u = String(url);
    const method = init.method || "GET";
    if (u.includes("/actions/workflows/") && u.includes("/runs")) {
      return new Response(JSON.stringify({ workflow_runs: state.workflowRuns || [] }), { status: 200 });
    }
    if (u.includes("/actions/workflows/") && u.endsWith("/dispatches")) {
      state.dispatches.push({ method, body: JSON.parse(init.body || "{}"), headers: init.headers || {} });
      return new Response(null, { status: 204 });
    }
    if (u.includes("/sendMessage")) {
      state.sent.push(JSON.parse(init.body));
      return new Response(JSON.stringify({ ok: true }), { status: 200 });
    }
    if (u.includes("/answerCallbackQuery")) {
      state.callbacks.push(JSON.parse(init.body));
      return new Response(JSON.stringify({ ok: true }), { status: 200 });
    }
    if (u.startsWith("https://raw.githubusercontent.com/")) {
      const pathname = new URL(u).pathname;
      if (pathname.endsWith("/latest.json")) {
        return new Response(JSON.stringify(state.latest || latest), { status: 200, headers: { "Content-Type": "application/json" } });
      }
      if (pathname.endsWith("/app-sync.json.gz")) {
        return new Response(gzBytes, { status: 200 });
      }
      if (pathname.endsWith("/watchlist.json")) {
        if (!state.watchlist) return new Response("not found", { status: 404 });
        return new Response(JSON.stringify(state.watchlist), { status: 200 });
      }
      return new Response("not found", { status: 404 });
    }
    if (u.startsWith("https://api.github.com/repos/") && u.includes("/contents/watchlist.json")) {
      if (state.watchlistError) return new Response("boom", { status: 500 });
      if (method === "PUT") {
        const body = JSON.parse(init.body);
        const decoded = Buffer.from(body.content, "base64").toString("utf8");
        state.watchlist = JSON.parse(decoded);
        state.puts.push(body);
        return new Response(JSON.stringify({ content: { sha: "new" } }), { status: 200 });
      }
      if (state.watchlist) {
        const accept = String((init.headers || {}).Accept || (init.headers || {}).accept || "");
        if (accept.includes("raw")) return new Response(JSON.stringify(state.watchlist), { status: 200 });
        return new Response(JSON.stringify({ sha: "abc", content: Buffer.from(JSON.stringify(state.watchlist)).toString("base64") }), { status: 200 });
      }
      return new Response("not found", { status: 404 });
    }
    return new Response("unexpected " + u, { status: 500 });
  };
}

function fakeKV() {
  const store = new Map();
  return {
    store,
    async get(key) {
      const entry = store.get(key);
      return entry ? entry.value : null;
    },
    async getWithMetadata(key) {
      const entry = store.get(key);
      if (!entry) return { value: null, metadata: null };
      return { value: entry.value, metadata: entry.metadata };
    },
    async put(key, value, options = {}) {
      store.set(key, { value: String(value), metadata: options.metadata || null });
    },
  };
}

function setup() {
  resetCaches();
  const state = { sent: [], callbacks: [], puts: [], watchlist: null, workflowRuns: [], dispatches: [], kv: fakeKV() };
  globalThis.fetch = mockFetch(state);
  return state;
}

function publishRequest(payload, gzip = false) {
  const body = gzip ? gzipSync(JSON.stringify(payload)) : JSON.stringify(payload);
  const headers = { Authorization: "Bearer sync-secret", "Content-Type": "application/json" };
  if (gzip) headers["Content-Encoding"] = "gzip";
  return new Request("https://bot.example/api/publish", { method: "POST", headers, body });
}

function tgUpdate(text, chatId = 777, userId = 777) {
  return new Request("https://bot.example/telegram", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Telegram-Bot-Api-Secret-Token": "hook-secret",
    },
    body: JSON.stringify({ update_id: 1, message: { message_id: 1, text, chat: { id: chatId }, from: { id: userId } } }),
  });
}

test("health", async () => {
  setup();
  const res = await worker.fetch(new Request("https://bot.example/health"), env);
  assert.equal(res.status, 200);
  assert.deepEqual(await res.json(), { ok: true, service: "fusty-market-bot" });
});

test("webhook secret is required", async () => {
  const state = setup();
  const req = new Request("https://bot.example/telegram", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Telegram-Bot-Api-Secret-Token": "wrong" },
    body: JSON.stringify({ message: { text: "/help", chat: { id: 777 }, from: { id: 777 } } }),
  });
  const res = await worker.fetch(req, env);
  assert.equal(res.status, 403);
  assert.equal(state.sent.length, 0);
});

test("strangers are ignored", async () => {
  const state = setup();
  const res = await worker.fetch(tgUpdate("/help", 999, 999), env);
  assert.equal(res.status, 200);
  assert.equal(state.sent.length, 0);
});

test("/help and /start", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/help"), env);
  await worker.fetch(tgUpdate("/start"), env);
  assert.equal(state.sent.length, 2);
  assert.match(state.sent[0].text, /\/price/);
  assert.equal(state.sent[0].chat_id, 777);
  assert.equal(state.sent[0].parse_mode, "HTML");
});

test("/price finds item and formats metrics", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/price водонос"), env);
  assert.equal(state.sent.length, 1);
  const text = state.sent[0].text;
  assert.match(text, /Водонос/);
  assert.match(text, /Мин\. выкуп/);
  assert.match(text, /479|480/);
  assert.match(text, /возможен спад/);
  assert.match(text, /задержка API/);
});

test("/price lists ambiguous matches and escapes HTML", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/price Магма"), env);
  const text = state.sent[0].text;
  assert.match(text, /Найдено: 2/);
  assert.match(text, /&lt;тест&gt;/);
  assert.doesNotMatch(text, /<тест>/);
});

test("/price supports id and missing item", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/price m22k"), env);
  assert.match(state.sent[0].text, /Водонос/);
  await worker.fetch(tgUpdate("/price нетакого"), env);
  assert.match(state.sent[1].text, /Ничего не найдено/);
});

test("/top includes movers and profitable lots", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/top"), env);
  const text = state.sent[0].text;
  assert.match(text, /Топ движения/);
  assert.match(text, /Водонос/);
  assert.match(text, /Выгодные лоты/);
  assert.match(text, /Магма/);
});

test("/status shows freshness and counts", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/status"), env);
  const text = state.sent[0].text;
  assert.match(text, /Статус сбора/);
  assert.match(text, /Ликвидных позиций: 3/);
  assert.match(text, /fustis\/FustyMarketAnalyzer-data/);
});

test("/watch and /unwatch update private watchlist", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/watch Водонос"), env);
  assert.deepEqual(state.watchlist, ["m22k"]);
  assert.equal(state.puts[0].branch, "main");
  await worker.fetch(tgUpdate("/watch m22k"), env);
  assert.deepEqual(state.watchlist, ["m22k"]);
  await worker.fetch(tgUpdate("/unwatch Водонос"), env);
  assert.deepEqual(state.watchlist, []);
  assert.match(state.sent[2].text, /Убрано из избранного/);
});

test("/api/sync and /api/latest require bearer token", async () => {
  setup();
  for (const path of ["/api/sync", "/api/latest"]) {
    const denied = await worker.fetch(new Request("https://bot.example" + path), env);
    assert.equal(denied.status, 401);
  }
  const sync = await worker.fetch(
    new Request("https://bot.example/api/sync", { headers: { Authorization: "Bearer sync-secret" } }),
    env,
  );
  assert.equal(sync.status, 200);
  assert.equal(sync.headers.get("Content-Type"), "application/gzip");
  assert.deepEqual(new Uint8Array(await sync.arrayBuffer()), gzBytes);
  const lat = await worker.fetch(
    new Request("https://bot.example/api/latest", { headers: { Authorization: "Bearer sync-secret" } }),
    env,
  );
  assert.equal(lat.status, 200);
  assert.equal((await lat.json()).region, "RU");
});

test("scheduled dispatches collect when no recent run exists", async () => {
  const state = setup();
  await worker.scheduled({ cron: "*/10 * * * *" }, env);
  assert.equal(state.dispatches.length, 1);
  assert.equal(state.dispatches[0].method, "POST");
  assert.deepEqual(state.dispatches[0].body, { ref: "main" });
});

test("scheduled skips dispatch while a run is active or recent", async () => {
  const state = setup();
  state.workflowRuns = [{ status: "in_progress", created_at: "2020-01-01T00:00:00Z" }];
  await worker.scheduled({ cron: "*/10 * * * *" }, env);
  assert.equal(state.dispatches.length, 0);

  state.workflowRuns = [{ status: "completed", created_at: new Date().toISOString() }];
  await worker.scheduled({ cron: "*/5 * * * *" }, env);
  assert.equal(state.dispatches.length, 0);

  state.workflowRuns = [{ status: "completed", created_at: new Date(Date.now() - 5 * 60 * 1000).toISOString() }];
  await worker.scheduled({ cron: "*/5 * * * *" }, env);
  assert.equal(state.dispatches.length, 1);
});

test("scheduled does nothing without dispatch token", async () => {
  const state = setup();
  await worker.scheduled({ cron: "*/10 * * * *" }, { ...env, GITHUB_DISPATCH_TOKEN: "" });
  assert.equal(state.dispatches.length, 0);
});

test("/api/publish stores a gzipped laptop snapshot and bot reads it", async () => {
  const state = setup();
  const mkv = { ...env, MARKET_KV: state.kv };
  const pushed = {
    ...latest,
    generated_at: Math.floor(Date.now() / 1000),
    items: [{ ...latest.items[0], name: "Свежий водонос", chart: [1, 2, 3] }],
  };
  const denied = await worker.fetch(
    new Request("https://bot.example/api/publish", { method: "POST", body: JSON.stringify(pushed) }),
    mkv,
  );
  assert.equal(denied.status, 401);
  const bad = await worker.fetch(publishRequest({ region: "RU", items: "no" }), mkv);
  assert.equal(bad.status, 400);
  const res = await worker.fetch(publishRequest(pushed, true), mkv);
  assert.equal(res.status, 200);
  const ack = await res.json();
  assert.equal(ack.ok, true);
  assert.equal(ack.items, 1);
  const stored = state.kv.store.get("latest_pushed");
  assert.equal(stored.metadata.generated_at, pushed.generated_at);

  await worker.fetch(tgUpdate("/price водонос"), mkv);
  assert.match(state.sent[0].text, /Свежий водонос/);
  const lat = await worker.fetch(
    new Request("https://bot.example/api/latest", { headers: { Authorization: "Bearer sync-secret" } }),
    mkv,
  );
  assert.equal(lat.status, 200);
  assert.equal((await lat.json()).items[0].name, "Свежий водонос");
  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const mini = await worker.fetch(
    new Request("https://bot.example/api/miniapp/data", { headers: { "X-Telegram-Init-Data": init } }),
    mkv,
  );
  const miniData = await mini.json();
  assert.equal(miniData.items[0].name, "Свежий водонос");
  assert.deepEqual(miniData.items[0].chart, [1, 2, 3]);
  assert.equal(miniData.items[0].mean, 327.8);
});

test("scheduled skips dispatch while the laptop snapshot is fresh", async () => {
  const state = setup();
  const mkv = { ...env, MARKET_KV: state.kv };
  const pushed = { ...latest, generated_at: Math.floor(Date.now() / 1000) };
  const res = await worker.fetch(publishRequest(pushed), mkv);
  assert.equal(res.status, 200);
  await worker.scheduled({ cron: "*/3 * * * *" }, mkv);
  assert.equal(state.dispatches.length, 0);
  state.kv.store.get("latest_pushed").metadata.pushed_at -= 600;
  resetCaches();
  await worker.scheduled({ cron: "*/3 * * * *" }, mkv);
  assert.equal(state.dispatches.length, 1);
});

async function makeInitData(userId, token, hashOverride = null, authDate = Math.floor(Date.now() / 1000)) {
  const params = new URLSearchParams({
    auth_date: String(authDate),
    query_id: "test-query",
    user: JSON.stringify({ id: userId, first_name: "Fusty", username: "xFusty" }),
  });
  const dcs = [...params.entries()]
    .sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0))
    .map(([k, v]) => `${k}=${v}`)
    .join("\n");
  const enc = new TextEncoder();
  const hmac = async (key, data) => {
    const ck = await crypto.subtle.importKey("raw", key, { name: "HMAC", hash: "SHA-256" }, false, ["sign"]);
    return new Uint8Array(await crypto.subtle.sign("HMAC", ck, data));
  };
  const secret = await hmac(enc.encode("WebAppData"), enc.encode(token));
  const sig = await hmac(secret, enc.encode(dcs));
  const hash = [...sig].map((b) => b.toString(16).padStart(2, "0")).join("");
  params.set("hash", hashOverride || hash);
  return params.toString();
}

test("/app serves the redesigned Mini App behind an auth gate", async () => {
  setup();
  const res = await worker.fetch(new Request("https://bot.example/app"), env);
  assert.equal(res.status, 200);
  assert.match(res.headers.get("Content-Type"), /text\/html/);
  assert.match(res.headers.get("Content-Security-Policy"), /font-src 'self'/);
  assert.equal(res.headers.get("Referrer-Policy"), "no-referrer");
  const html = await res.text();
  assert.match(html, /telegram-web-app\.js/);
  assert.match(html, /Fusty’s/);
  assert.match(html, /Проверяем авторизацию Telegram/);
  assert.match(html, /Доступ запрещён/);
  assert.match(html, /X-Telegram-Init-Data/);
  assert.match(html, /\/api\/miniapp\/session/);
  assert.match(html, /\/api\/miniapp\/data/);
  assert.match(html, /\/api\/miniapp\/watch/);
  assert.match(html, /Аукцион/);
  assert.match(html, /Перепродажа/);
  assert.match(html, /Артефакты/);
  assert.match(html, /Сигналы/);
  assert.match(html, /onest-ru\.woff2/);
  assert.doesNotMatch(html, /Fusty Market Monitor/);
});

test("Onest font assets are served from the Worker", async () => {
  setup();
  for (const path of ["/onest-ru.woff2", "/onest.woff2"]) {
    const res = await worker.fetch(new Request("https://bot.example" + path), env);
    assert.equal(res.status, 200);
    assert.equal(res.headers.get("Content-Type"), "font/woff2");
    assert.match(res.headers.get("Cache-Control"), /max-age=86400/);
    assert.ok((await res.arrayBuffer()).byteLength > 10000);
  }
});

test("/api/miniapp/session verifies Telegram signature, age and owner", async () => {
  setup();
  const url = "https://bot.example/api/miniapp/session";
  const missing = await worker.fetch(new Request(url), env);
  assert.equal(missing.status, 401);
  assert.equal((await missing.json()).reason, "missing");

  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const ok = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": init } }), env);
  assert.equal(ok.status, 200);
  const session = await ok.json();
  assert.equal(session.ok, true);
  assert.equal(session.user.id, 777);
  assert.equal(session.user.first_name, "Fusty");
  assert.equal(session.user.username, "xFusty");

  const badHash = await makeInitData(777, env.TELEGRAM_BOT_TOKEN, "0".repeat(64));
  const badRes = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": badHash } }), env);
  assert.equal(badRes.status, 401);
  assert.equal((await badRes.json()).reason, "invalid");

  const wrongUser = await makeInitData(999, env.TELEGRAM_BOT_TOKEN);
  const wrongRes = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": wrongUser } }), env);
  assert.equal(wrongRes.status, 403);
  assert.equal((await wrongRes.json()).reason, "forbidden");

  const old = await makeInitData(777, env.TELEGRAM_BOT_TOKEN, null, Math.floor(Date.now() / 1000) - 25 * 3600);
  const oldRes = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": old } }), env);
  assert.equal(oldRes.status, 401);
  assert.equal((await oldRes.json()).reason, "expired");

  const future = await makeInitData(777, env.TELEGRAM_BOT_TOKEN, null, Math.floor(Date.now() / 1000) + 3600);
  const futureRes = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": future } }), env);
  assert.equal(futureRes.status, 401);
  assert.equal((await futureRes.json()).reason, "expired");
});

test("Mini App fails closed when the owner id is not configured", async () => {
  setup();
  const openEnv = { ...env, TELEGRAM_ALLOWED_CHAT_ID: "", TELEGRAM_ALLOWED_USER_ID: "" };
  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const req = new Request("https://bot.example/api/miniapp/data", { headers: { "X-Telegram-Init-Data": init } });
  const res = await worker.fetch(req, openEnv);
  assert.equal(res.status, 503);
  assert.equal((await res.json()).reason, "not_configured");
});

test("/api/miniapp/data validates Telegram initData and returns items", async () => {
  setup();
  const url = "https://bot.example/api/miniapp/data";
  const denied = await worker.fetch(new Request(url), env);
  assert.equal(denied.status, 401);

  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const ok = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": init } }), env);
  assert.equal(ok.status, 200);
  const data = await ok.json();
  assert.equal(data.ok, true);
  assert.equal(data.items.length, 3);
  assert.equal(data.items[0].name, "Водонос");
  assert.equal(typeof data.server_time, "number");
  assert.equal(data.items[0].mean, 327.8);
  assert.equal(data.items[0].offers, 107);

  const badHash = await makeInitData(777, env.TELEGRAM_BOT_TOKEN, "0".repeat(64));
  const badRes = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": badHash } }), env);
  assert.equal(badRes.status, 401);

  const wrongUser = await makeInitData(999, env.TELEGRAM_BOT_TOKEN);
  const wrongRes = await worker.fetch(new Request(url, { headers: { "X-Telegram-Init-Data": wrongUser } }), env);
  assert.equal(wrongRes.status, 403);
});

test("/api/miniapp/data returns all UI fields as plain JSON for edge compression", async () => {
  setup();
  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const req = new Request("https://bot.example/api/miniapp/data", {
    headers: { "X-Telegram-Init-Data": init, "Accept-Encoding": "gzip" },
  });
  const res = await worker.fetch(req, env);
  assert.equal(res.status, 200);
  // Cloudflare compresses plain JSON at the edge; the Worker itself must not double-compress.
  assert.equal(res.headers.get("Content-Encoding"), null);
  const data = await res.json();
  assert.equal(data.ok, true);
  assert.equal(data.items.length, 3);
  assert.equal(data.items[1].name, "Магма <тест>");
  assert.equal(data.items[0].mean, 327.8);
  assert.equal(data.items[0].hours, 23);
  assert.equal(data.items[0].stock, 5350);
  assert.equal(data.items[0].offers, 107);
});

test("/api/miniapp/watch updates the owner watchlist with valid auth", async () => {
  const state = setup();
  const url = "https://bot.example/api/miniapp/watch";
  const denied = await worker.fetch(new Request(url, { method: "POST", body: JSON.stringify({ id: "m22k", on: true }) }), env);
  assert.equal(denied.status, 401);

  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const post = (body) => worker.fetch(new Request(url, {
    method: "POST",
    headers: { "X-Telegram-Init-Data": init, "Content-Type": "application/json" },
    body: JSON.stringify(body),
  }), env);

  const add = await post({ id: "m22k", on: true });
  assert.equal(add.status, 200);
  const added = await add.json();
  assert.equal(added.ok, true);
  assert.deepEqual(added.favorites, ["m22k"]);
  assert.deepEqual(state.watchlist, ["m22k"]);

  const dataRes = await worker.fetch(new Request("https://bot.example/api/miniapp/data", {
    headers: { "X-Telegram-Init-Data": init },
  }), env);
  const data = await dataRes.json();
  assert.deepEqual(data.config.favorites, ["m22k"]);

  const again = await post({ id: "m22k", on: true });
  assert.deepEqual((await again.json()).favorites, ["m22k"]);

  const remove = await post({ id: "m22k", on: false });
  assert.deepEqual((await remove.json()).favorites, []);
  assert.deepEqual(state.watchlist, []);
  const afterRes = await worker.fetch(new Request("https://bot.example/api/miniapp/data", {
    headers: { "X-Telegram-Init-Data": init },
  }), env);
  assert.deepEqual((await afterRes.json()).config.favorites, []);

  assert.equal((await post({ id: "bad id!", on: true })).status, 400);
  assert.equal((await post({ id: "m22k", on: "yes" })).status, 400);

  // A failed watchlist read must not overwrite saved favorites with an empty list.
  await post({ id: "m22k", on: true });
  state.watchlistError = true;
  const failed = await post({ id: "m22k", on: false });
  assert.equal(failed.status, 502);
  assert.deepEqual(state.watchlist, ["m22k"]);
  state.watchlistError = false;
});

test("/start and /app include a Mini App button", async () => {
  const state = setup();
  await worker.fetch(tgUpdate("/start"), env);
  const kb = state.sent[0].reply_markup?.inline_keyboard?.[0]?.[0];
  assert.ok(kb?.web_app?.url);
  assert.match(kb.web_app.url, /\/app$/);
  await worker.fetch(tgUpdate("/app"), env);
  const kb2 = state.sent[1].reply_markup?.inline_keyboard?.[0]?.[0];
  assert.equal(kb2.web_app.url, kb.web_app.url);
});

test("old, empty and paused publications cannot stop collection or replace good prices", async () => {
  const state = setup();
  const e = { ...env, MARKET_KV: state.kv };
  const now = Math.floor(Date.now()/1000);
  assert.equal((await worker.fetch(publishRequest(latest), e)).status, 200);
  const old = state.kv.store.get("latest_pushed");
  for (const bad of [
    { ...latest, generated_at: now-600 },
    { ...latest, generated_at: now+300 },
    { ...latest, summary: { paused: true } },
    { ...latest, summary: { last_success: now-400 } },
    { ...latest, items: [] },
    { ...latest, items: [{ ...latest.items[0], history_as_of: now-1500, lots_as_of: now }] },
    { ...latest, items: [{ ...latest.items[0], quote_until: now-5 }] },
  ]) {
    assert.equal((await worker.fetch(publishRequest(bad), e)).status, 409);
    assert.deepEqual(state.kv.store.get("latest_pushed"), old);
  }
  old.value = JSON.stringify({ ...latest, generated_at: now-400 });
  await worker.scheduled({}, e);
  assert.equal(state.dispatches.length, 1);
});

test("laptop to cloud transition does not rewind or keep expired prices", async () => {
  const state = setup();
  const e = { ...env, MARKET_KV: state.kv };
  const now = Math.floor(Date.now() / 1000);
  const init = await makeInitData(777, env.TELEGRAM_BOT_TOKEN);
  const data = async () => {
    resetCaches();
    const res = await worker.fetch(new Request("https://bot.example/api/miniapp/data", {
      headers: { "X-Telegram-Init-Data": init },
    }), e);
    assert.equal(res.status, 200);
    return res.json();
  };
  const daily = { day: 45, day_sales: 23, night: 54, night_sales: 10, buy: "day" };
  const scenario = { cost: 450, gain: 60, gross: 537 };
  const laptop = { ...latest, generated_at: now-210, items: [
    { ...latest.items[0], day_night: daily, scenario, exit:{...quote, rival_total:17500,rival_amount:50}, trade:{...latest.items[0].trade,fee:0}, quote_until: now+400 },
    { ...latest.items[1], quote_until: now-10 },
    { ...latest.items[2], lots_as_of: now-1300 },
  ] };
  await state.kv.put("latest_pushed", JSON.stringify(laptop), { metadata: { generated_at: now-210, pushed_at: now-210 } });
  state.latest = { ...latest, generated_at: now-700 };
  const early = await data();
  assert.equal(early.source,"laptop");
  assert.equal(early.items.length,1);
  assert.equal(early.hidden_stale,2);
  assert.deepEqual(early.items[0].day_night,daily);
  assert.deepEqual(early.items[0].scenario,scenario);
  state.latest = { ...latest, generated_at: now-3 };
  assert.equal((await data()).source,"cloud");
  state.latest.generated_at = now-3900;
  state.kv.store.clear();
  assert.equal((await data()).items.length,0);
  await worker.fetch(tgUpdate("/top"), e);
  assert.doesNotMatch(state.sent[0].text,/Выгодные лоты|Магма/);
});

test("price lookup selects the pack, reports day and night, and only replies to the owner in the configured chat", async () => {
  const state = setup();
  state.latest = structuredClone(latest);
  state.latest.items[1].day_night = { day: 12000, night: 9400, day_sales: 12, night_sales: 34, enough: true, cost: 100000, gross: 114985, gain: 9235, roi: 9.24, buy: "night", timing_ok:true, plan_buy:93000,buy_limit:100100, net_wins:3,forward_pairs:4 };
  await worker.fetch(tgUpdate("/price Магма ×10", 123, 777), env);
  await worker.fetch(tgUpdate("/price Магма ×10", 777, 123), env);
  assert.equal(state.sent.length,0);
  await worker.fetch(tgUpdate("/price Магма ×10"), env);
  assert.match(state.sent[0].text,/Ночь → день/);
  assert.match(state.sent[0].text,/брать ночью до .*выставить днём до/);
  assert.match(state.sent[0].text,/Предварительный прогноз/);
  await worker.fetch(tgUpdate("/help"),env);
  assert.doesNotMatch(state.sent[1].text,/<название/);
  await worker.fetch(tgUpdate("/watch Магма"),env);
  assert.deepEqual(state.watchlist,["magma"]);
  await worker.fetch(tgUpdate("/watch Магма"),env);
  assert.equal(state.puts.length,1);
});

test("top only ranks liquid lots with confirmed demand and time left", async () => {
  const state = setup();
  const item = latest.items[1];
  state.latest = { ...latest,items:[
    { ...item, name:"Надёжный", trade:{ ...item.trade,stress_gain: 5000 } },
    { ...item, name:"Тонкий", trade:{ ...item.trade,stress_gain: -300, gain: 88888 } },
    { ...item, name:"Уходит", quote_until:Math.floor(Date.now()/1000)+15 },
    { ...item, name:"Частичный", partial_lots:true },
    { ...item, name:"Вне бюджета", trade:{ ...item.trade,qualifies:false } },
    { ...item, name:"Старый",exit:null },
    { ...item, name:"Слабый", trade:{...item.trade,recent_moments:1} },
    { ...item, name:"Протух", trade:{...item.trade,confirmed_until:1} },
    { ...item, name:"Дешевле", exit:{...quote,rival_total:10000} },
  ]};
  await worker.fetch(tgUpdate("/top"),env);
  const section=state.sent[0].text.split("Выгодные лоты")[1];
  assert.match(section,/Надёжный/);
  assert.doesNotMatch(section,/Уходит|Частичный|Вне бюджета|Старый|Протух|Дешевле|Тонкий|Слабый/);
});

test("favorites retry a concurrent edit and never silently truncate a full list", async () => {
  const state=setup();
  state.watchlist=["other"];
  const original=globalThis.fetch;
  let conflict=true;
  globalThis.fetch=async (url,init)=>{
    if (conflict&&init?.method==="PUT"){
      conflict=false;
      state.watchlist.push("other-device");
      return new Response("conflict",{status:409});
    }
    return original(url,init);
  };
  const init=await makeInitData(777,env.TELEGRAM_BOT_TOKEN);
  const edit=(id,on)=>worker.fetch(new Request("https://bot.example/api/miniapp/watch",{
    method:"POST",headers:{"X-Telegram-Init-Data":init,"Content-Type":"application/json"},body:JSON.stringify({id,on})
  }),env);
  assert.equal((await edit("m22k",true)).status,200);
  assert.deepEqual(state.watchlist,["other","other-device","m22k"]);
  state.watchlist=Array.from({length:200},(_,i)=>"s"+i);
  assert.equal((await edit("m22k",true)).status,409);
  assert.equal(state.puts.length,1);
  assert.equal(state.watchlist.length,200);
});

test("watch prices stay separate from live deals and never exceed the standing ask", async () => {
  const state = setup();
  const item = latest.items[1];
  const waiting = {
    ...item, name: "План", exit: { ...quote, own_max: 99990 },
    trade: { ...item.trade, best:false, qualifies:false },
    day_night: {
      day: 11990, night: 8650, enough:true, buy:"night", timing_ok:true, gross:114985, buy_limit:97000,
      plan_buy:86000, net_wins:4, forward_pairs:6, watch:{ buy:84000,sell:99500,gain:10525,stress_gain:9500,matches:3 }
    }
  };
  state.latest = { ...latest,items:[waiting,{ ...waiting,name:"Неверный",exit:{...quote,own_max:90500} }] };
  await worker.fetch(tgUpdate("/top"),env);
  assert.doesNotMatch(state.sent[0].text,/Выгодные лоты/);
  const plans = state.sent[0].text.split("Ждать цены")[1];
  assert.match(plans,/План[\s\S]+ночью до 84\s*000[\s\S]+днём до 99\s*500/);
  assert.doesNotMatch(plans,/Неверный/);
});
