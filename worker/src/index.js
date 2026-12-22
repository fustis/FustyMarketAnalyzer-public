const GH_API = "https://api.github.com";
const DEFAULT_API = "https://api.telegram.org";
const MIN_ROI = 10;
const QUALITY_NAMES = ["Обычный", "Необычный", "Особый", "Редкий", "Исключительный", "Легендарный", "Уникальный"];

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/health") {
      return json({ ok: true, service: "fusty-market-bot" });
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
    if (url.pathname === "/api/dispatch" && request.method === "POST") {
      if (!authorized(request, env)) return json({ error: "unauthorized" }, 401);
      return json(await dispatchCollection(env));
    }
    return json({ error: "not found" }, 404);
  },
  async scheduled(event, env) {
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
        if (Number.isFinite(created) && now - created < 4 * 60 * 1000) {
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

async function getLatest(env) {
  const res = await fetchDataFile(env, "latest.json");
  if (!res.ok) throw new Error("latest.json unavailable");
  const data = await res.json();
  if (!data || typeof data !== "object" || !Array.isArray(data.items)) {
    throw new Error("latest.json has wrong shape");
  }
  return data;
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

async function readWatchlist(env) {
  try {
    const res = await fetchDataFile(env, "watchlist.json");
    if (!res.ok) return [];
    const data = await res.json();
    const list = Array.isArray(data) ? data : (data && Array.isArray(data.favorites) ? data.favorites : []);
    return list.filter((x) => typeof x === "string" && /^[A-Za-z0-9_-]{1,60}$/.test(x));
  } catch {
    return [];
  }
}

async function writeWatchlist(env, ids) {
  const { repo, branch, token } = repoConfig(env);
  if (!token) throw new Error("no GitHub token");
  const headers = {
    Accept: "application/vnd.github+json",
    Authorization: `Bearer ${token}`,
    "X-GitHub-Api-Version": "2022-11-28",
    "User-Agent": "fusty-market-bot",
    "Content-Type": "application/json",
  };
  let sha = null;
  const currentRes = await fetch(
    `${GH_API}/repos/${repo}/contents/watchlist.json?ref=${encodeURIComponent(branch)}`,
    { headers },
  );
  if (currentRes.ok) {
    const current = await currentRes.json();
    if (current && current.sha) sha = current.sha;
  }
  const text = JSON.stringify(ids, null, 2) + "\n";
  const body = {
    message: "bot: update watchlist",
    content: b64encode(text),
    branch,
  };
  if (sha) body.sha = sha;
  const res = await fetch(`${GH_API}/repos/${repo}/contents/watchlist.json`, {
    method: "PUT",
    headers,
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`GitHub write HTTP ${res.status}`);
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
  const q = norm(query);
  if (!q) return [];
  const tokens = q.split(/\s+/).filter(Boolean);
  const found = [];
  for (const item of latest.items || []) {
    if (!item || !item.key) continue;
    const hay = norm(`${item.name || ""} ${item.id || ""} ${item.variant || ""}`);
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

function priceDetail(item, generated) {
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
  const trade = item.trade;
  if (trade && Number(trade.gain) > 0 && Number(trade.roi) >= MIN_ROI) {
    const prefix = trade.qualifies ? "Расчётная перепродажа" : "Перепродажа";
    lines.push(
      `${prefix}: купить ${rub(trade.cost)} → продать ${rub(trade.gross)}; прибыль <b>${rub(trade.gain)}</b> (${pct(trade.roi)})`,
    );
  } else if (trade && Number(trade.gain) > 0) {
    lines.push(`Перепродажа: доходность ${pct(trade.roi)} ниже порога ${MIN_ROI}%`);
  } else if (item.reason) {
    lines.push(`Перепродажа: ${escapeHtml(item.reason)}`);
  }
  lines.push(`Данные на ${msk(item.lots_as_of || item.history_as_of || generated)} МСК · возможна задержка API. Это информация, не команда покупать.`);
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
  const trades = items
    .filter((x) => x.trade && Number(x.trade.roi) >= MIN_ROI && Number(x.trade.gain) >= 500)
    .sort((a, b) => Number(b.trade.gain) - Number(a.trade.gain))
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
        `${i + 1}. ${displayName(item)} — прибыль ${rub(item.trade.gain)} (${pct(item.trade.roi)}) · купить ${rub(item.trade.cost)}`,
      );
    });
  }
  lines.push("", "Оценки вероятностные, данные API могут запаздывать. Это информация, а не команда покупать; проверяй цену в игре.");
  return lines.join("\n").slice(0, 4096);
}

function statusMessage(latest, env) {
  const now = Math.floor(Date.now() / 1000);
  const age = Math.max(0, now - Number(latest.generated_at || 0));
  const summary = latest.summary || {};
  const lines = [
    "<b>Статус сбора</b>",
    `Регион: ${escapeHtml(latest.region || "—")} · данные на ${msk(latest.generated_at)} МСК (${Math.round(age / 60)} мин назад)`,
    `Ликвидных позиций: ${(latest.items || []).length} · проверено: ${summary.checked ?? "—"} из ${summary.total ?? "—"}`,
  ];
  if (summary.paused) lines.push("Сбор приостановлен.");
  if (summary.warning) lines.push(`Предупреждение: ${escapeHtml(summary.warning)}`);
  const repo = String(env.GITHUB_DATA_REPO || "");
  if (repo) lines.push(`Данные: ${escapeHtml(repo)}`);
  return lines.join("\n").slice(0, 4096);
}

const HELP = [
  "<b>Fusty's Market Bot</b>",
  "Данные приходят из закрытого репозитория с облачным сбором STALZONE.",
  "",
  "/price <название> — цена, медиана, ликвидность и сигнал",
  "/top — сильные движения и выгодные лоты",
  "/watch <название или ID> — добавить в избранное",
  "/unwatch <название или ID> — убрать из избранного",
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
  if (String(chatId) !== allowed && String(userId) !== allowed) return json({ ok: true });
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
    if (!text.startsWith("/")) {
      reply = "Напиши /price <название> или /help.";
    } else {
      const match = /^\/([A-Za-zА-Яа-яЁё_]+)(?:@\S+)?(?:\s+([\s\S]*))?$/.exec(text);
      const command = (match?.[1] || "").toLowerCase();
      const arg = (match?.[2] || "").trim();
      if (command === "start" || command === "help") {
        reply = HELP;
      } else if (command === "price" || command === "p" || command === "item" || command === "цена") {
        if (!arg) {
          reply = "Укажи название: <code>/price Магма</code>";
        } else {
          const latest = await getLatest(env);
          const items = findItems(latest, arg);
          if (items.length === 0) {
            reply = `Ничего не найдено по запросу «${escapeHtml(arg)}». Попробуй часть названия или ID.`;
          } else if (items.length === 1) {
            reply = priceDetail(items[0], latest.generated_at);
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
          if (matches.length > 1) {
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
              const ids = await readWatchlist(env);
              if (command === "watch") {
                if (!ids.includes(id)) ids.push(id);
                if (ids.length > 200) ids.length = 200;
              } else {
                const pos = ids.indexOf(id);
                if (pos >= 0) ids.splice(pos, 1);
              }
              await writeWatchlist(env, ids);
              const name = target ? displayName(target) : escapeHtml(id);
              reply = command === "watch"
                ? `Добавлено в избранное: ${name} (ID <code>${escapeHtml(id)}</code>). Следующий сбор проверит его в первую очередь.`
                : `Убрано из избранного: ${name} (ID <code>${escapeHtml(id)}</code>).`;
            }
          }
        }
      } else {
        reply = "Неизвестная команда. Напиши /help.";
      }
    }
    if (reply) await sendTelegram(env, chatId, reply);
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
  const res = await fetchDataFile(env, "latest.json");
  if (!res.ok) return json({ error: "latest.json not found" }, 404);
  const body = await res.arrayBuffer();
  return new Response(body, {
    status: 200,
    headers: { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" },
  });
}
