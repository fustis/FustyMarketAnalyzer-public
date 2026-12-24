export const MINIAPP_HTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, viewport-fit=cover">
<title>Fusty Market Monitor</title>
<script src="https://telegram.org/js/telegram-web-app.js"></script>
<style>
:root{color-scheme:dark;--bg:#0b0f14;--card:#141a21;--sub:#1b232c;--line:#26303b;--text:#edf1f5;--muted:#93a0ad;--green:#7ee787;--red:#ff8b82;--blue:#86befc;--gold:#ffd166;--purple:#c9a7ff;--orange:#ffb26b;--pink:#ff9df0}
*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}
html,body{margin:0;background:var(--bg);color:var(--text);font:14px/1.4 -apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-variant-numeric:tabular-nums}
body{padding:12px 12px 28px;max-width:860px;margin:0 auto}
header{display:flex;align-items:center;justify-content:space-between;gap:10px;margin:2px 0 12px}
h1{font-size:20px;line-height:1.15;margin:0;letter-spacing:-.3px}
h1 small{display:block;font-size:11px;color:var(--muted);font-weight:500;letter-spacing:.2px;margin-top:3px}
.refresh{border:1px solid var(--line);background:var(--card);color:var(--text);border-radius:9px;padding:8px 11px;font-size:12px;cursor:pointer}
.refresh:active{transform:scale(.97)}
.summary{display:grid;grid-template-columns:repeat(3,1fr);gap:8px;margin-bottom:10px}
.stat{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:10px 11px}
.stat b{display:block;font-size:19px;line-height:1.15;margin-bottom:2px}
.stat span{font-size:11px;color:var(--muted)}
.stat.profit b{color:var(--green)}
.stat.up b{color:var(--green)}
.stat.down b{color:var(--red)}
.tabs{display:flex;gap:6px;overflow-x:auto;padding-bottom:2px;margin-bottom:9px;scrollbar-width:none}
.tabs::-webkit-scrollbar{display:none}
.tabs button{flex:0 0 auto;border:1px solid var(--line);background:var(--card);color:var(--muted);padding:7px 12px;border-radius:99px;font-size:12px;font-weight:600;cursor:pointer}
.tabs button.active{background:#253021;color:var(--green);border-color:#3f5735}
.controls{display:flex;gap:8px;margin-bottom:9px}
.controls input{flex:1;min-width:0;background:var(--card);border:1px solid var(--line);border-radius:9px;color:var(--text);padding:9px 10px;font:inherit;outline:none}
.controls select{background:var(--card);border:1px solid var(--line);border-radius:9px;color:var(--text);padding:9px 7px;font:inherit;outline:none}
.status{font-size:11px;color:var(--muted);margin:0 2px 9px;display:flex;justify-content:space-between;gap:8px}
.status .err{color:var(--red)}
.list{display:flex;flex-direction:column;gap:8px}
.row{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:11px 12px}
.row.profit{border-color:#365235;background:#121d16}
.row.up{border-left:3px solid #4b7e47}
.row.down{border-left:3px solid #7d4441}
.head{display:flex;justify-content:space-between;align-items:flex-start;gap:9px}
.name{font-weight:650;font-size:14px;line-height:1.3;word-break:break-word}
.meta{font-size:11px;color:var(--muted);margin-top:3px;line-height:1.35}
.price{text-align:right;white-space:nowrap}
.price b{display:block;font-size:14px}
.price small{font-size:10.5px;color:var(--muted)}
.badge{display:inline-flex;align-items:center;padding:2px 6px;border-radius:5px;font-size:10px;font-weight:650;vertical-align:middle;margin-left:4px;white-space:nowrap;background:#2a3036;color:#b1bac4}
.q-ordinary{background:#2b3440;color:#c8d2e0}
.q-unordinary{background:#1f3a27;color:#6fd67a}
.q-special{background:#18364d;color:#58b8ff}
.q-rare{background:#322454;color:#b58cff}
.q-exclusive{background:#422a18;color:#ff9f5a}
.q-legendary{background:#3f3217;color:#ffc84a}
.q-unique{background:#47202e;color:#ff6f91}
.metrics{display:flex;flex-wrap:wrap;gap:5px;margin-top:8px}
.pill{font-size:11px;padding:3px 7px;border-radius:6px;background:var(--sub);color:var(--muted)}
.pill.up{color:var(--green);background:#1c2c1e}
.pill.down{color:var(--red);background:#2d1d1e}
.pill.warn{color:var(--gold);background:#2d2515}
.pill.blue{color:var(--blue);background:#17283b}
.trade{margin-top:8px;padding:7px 9px;border-radius:8px;background:#1d2c1d;color:var(--green);font-size:12px;font-weight:600}
.trade.low{background:var(--sub);color:var(--muted);font-weight:500}
.empty{padding:28px 12px;text-align:center;color:var(--muted);font-size:13px}
@media(max-width:380px){.summary{grid-template-columns:repeat(3,1fr)}.stat b{font-size:16px}.stat{padding:9px 8px}}
</style>
</head>
<body>
<header>
  <h1>Fusty Market Monitor<small id="subtitle">STALZONE · наблюдение в реальном времени</small></h1>
  <button class="refresh" id="refresh" type="button">↻</button>
</header>
<section class="summary" id="summary"></section>
<nav class="tabs" id="tabs">
  <button type="button" data-tab="all" class="active">Все</button>
  <button type="button" data-tab="up">Рост</button>
  <button type="button" data-tab="down">Падение</button>
  <button type="button" data-tab="profit">Выгодные</button>
  <button type="button" data-tab="artifact">Артефакты</button>
</nav>
<div class="controls">
  <input id="search" type="search" placeholder="Поиск: название, ID, качество" autocomplete="off">
  <select id="sort" aria-label="Сортировка">
    <option value="move">По движению</option>
    <option value="upgrade">По точке (+)</option>
    <option value="profit">По прибыли</option>
    <option value="price">По цене</option>
    <option value="name">А – Я</option>
  </select>
</div>
<div class="status"><span id="status">Загрузка…</span><span id="updated"></span></div>
<div class="list" id="list"></div>
<script>
(function () {
  var tg = window.Telegram && window.Telegram.WebApp;
  if (tg) {
    try { tg.ready(); tg.expand(); tg.setHeaderColor('#0b0f14'); tg.setBackgroundColor('#0b0f14'); } catch (e) {}
  }
  var initData = (tg && tg.initData) || '';
  var state = { data: null, tab: 'all', query: '', sort: 'move', loading: false, error: '' };
  var names = ['Обычный', 'Необычный', 'Особый', 'Редкий', 'Исключительный', 'Легендарный', 'Уникальный'];
  var classes = ['ordinary', 'unordinary', 'special', 'rare', 'exclusive', 'legendary', 'unique'];
  var monthNames = ['янв', 'фев', 'мар', 'апр', 'мая', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек'];

  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, function (c) {
      return ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c];
    });
  }
  function num(v, d) {
    var n = Number(v);
    if (!isFinite(n)) return '—';
    return n.toLocaleString('ru-RU', { minimumFractionDigits: d || 0, maximumFractionDigits: d || 0 }) + ' ₽';
  }
  function pct(v) {
    var n = Number(v);
    if (!isFinite(n)) return '—';
    return (n > 0 ? '+' : '') + n.toFixed(1).replace('.', ',') + '%';
  }
  function parseQuality(variant) {
    if (!variant) return null;
    var prefix = 'Кач. ';
    if (variant.indexOf(prefix) !== 0) return null;
    var rest = variant.slice(prefix.length);
    var digits = '';
    for (var i = 0; i < rest.length; i++) {
      var c = rest.charAt(i);
      if (c >= '0' && c <= '9') digits += c; else break;
    }
    if (!digits) return null;
    var rank = Number(digits);
    var tail = rest.slice(digits.length);
    if (tail.indexOf(' · ') === 0) tail = tail.slice(3);
    return { rank: rank, tail: tail };
  }
  function quality(item) {
    var parsed = parseQuality(item.variant || '');
    if (item.quality) {
      var rank = Number.isInteger(item.quality_rank) ? item.quality_rank : names.indexOf(item.quality);
      return { name: item.quality, rank: rank >= 0 ? rank : 0, tail: parsed ? parsed.tail : '' };
    }
    if (!parsed) return null;
    return { name: names[parsed.rank] || ('Кач. ' + parsed.rank), rank: parsed.rank, tail: parsed.tail };
  }
  function qualityBadge(item) {
    var q = quality(item);
    if (!q) return '';
    return '<span class="badge q-' + esc(classes[q.rank] || 'ordinary') + '">' + esc(q.name) + '</span>';
  }
  function variantDetail(item) {
    var q = quality(item);
    if (q) return q.tail || '';
    return item.variant || '';
  }
  function timeMsk(ts) {
    var d = new Date((Number(ts) || 0) * 1000 + 3 * 3600 * 1000);
    var hh = String(d.getUTCHours()).padStart(2, '0');
    var mm = String(d.getUTCMinutes()).padStart(2, '0');
    var ss = String(d.getUTCSeconds()).padStart(2, '0');
    return hh + ':' + mm + ':' + ss;
  }
  function age(ts) {
    var sec = Math.max(0, Math.floor(Date.now() / 1000 - Number(ts || 0)));
    if (sec < 60) return sec + ' с назад';
    if (sec < 3600) return Math.floor(sec / 60) + ' мин назад';
    return Math.floor(sec / 3600) + ' ч назад';
  }
  function minRoi() {
    var c = state.data && state.data.config;
    var v = Number(c && c.min_roi);
    return v > 0 ? v : 10;
  }
  function isProfit(item) {
    var t = item && item.trade;
    if (!(t && Number(t.roi) >= minRoi() && Number(t.gain) >= 500)) return false;
    if (item.category === 'artefact' && Math.max(Number(item.ask) || 0, Number(item.median) || 0) < 100000) return false;
    return true;
  }
  function upgradeOf(item) {
    var parts = String((item && item.variant) || '').split(' · ');
    for (var i = 0; i < parts.length; i++) {
      var part = parts[i].trim();
      if (part.charAt(0) === '+' && part.length > 1) {
        var n = Number(part.slice(1));
        if (isFinite(n)) return n;
      }
    }
    return null;
  }
  function trendLabel(item) {
    var tr = (item && item.trend) || {};
    if (tr.direction === 'up') return { text: '↑ возможен рост ' + pct(tr.projected_pct), cls: 'up' };
    if (tr.direction === 'down') return { text: '↓ возможен спад ' + pct(tr.projected_pct), cls: 'down' };
    if (item && Math.abs(Number(item.change_pct) || 0) >= 20) return { text: 'резкое движение', cls: 'warn' };
    return { text: 'стабильно', cls: '' };
  }
  function matchesTab(item) {
    var tab = state.tab;
    if (tab === 'up') return Number(item.change_pct) > 0 || (item.trend && item.trend.direction === 'up');
    if (tab === 'down') return Number(item.change_pct) < 0 || (item.trend && item.trend.direction === 'down');
    if (tab === 'profit') return isProfit(item);
    if (tab === 'artifact') return item.category === 'artefact' || !!quality(item);
    return true;
  }
  function matchesQuery(item) {
    var q = state.query.toLowerCase().trim();
    if (!q) return true;
    var hay = [item.name, item.id, item.variant, quality(item) ? quality(item).name : '', item.category].join(' ').toLowerCase();
    return hay.indexOf(q) >= 0;
  }
  function sortItems(items) {
    var sort = state.sort;
    return items.slice().sort(function (a, b) {
      if (sort === 'profit') {
        var ga = a.trade ? Number(a.trade.gain) || 0 : -1;
        var gb = b.trade ? Number(b.trade.gain) || 0 : -1;
        return gb - ga;
      }
      if (sort === 'price') return (Number(b.ask) || 0) - (Number(a.ask) || 0);
      if (sort === 'upgrade') {
        var ua = upgradeOf(a), ub = upgradeOf(b);
        return (ub == null ? -1 : ub) - (ua == null ? -1 : ua);
      }
      if (sort === 'name') return String(a.name || '').localeCompare(String(b.name || ''), 'ru');
      var ma = Math.abs(Number(a.change_pct) || 0) + Math.abs(Number((a.trend || {}).projected_pct) || 0);
      var mb = Math.abs(Number(b.change_pct) || 0) + Math.abs(Number((b.trend || {}).projected_pct) || 0);
      return mb - ma;
    });
  }
  function renderSummary(items) {
    var s = (state.data && state.data.summary) || {};
    var profit = items.filter(isProfit).length;
    var up = items.filter(function (x) { return Number(x.change_pct) > 0 || (x.trend && x.trend.direction === 'up'); }).length;
    var down = items.filter(function (x) { return Number(x.change_pct) < 0 || (x.trend && x.trend.direction === 'down'); }).length;
    var html = '';
    html += '<div class="stat"><b>' + esc(s.checked != null ? s.checked + '/' + (s.total != null ? s.total : '—') : items.length) + '</b><span>проверено / всего</span></div>';
    html += '<div class="stat up"><b>' + up + '</b><span>рост / сигнал вверх</span></div>';
    html += '<div class="stat down"><b>' + down + '</b><span>падение / сигнал вниз</span></div>';
    html += '<div class="stat profit"><b>' + profit + '</b><span>выгодных ≥ ' + minRoi() + '%</span></div>';
    html += '<div class="stat"><b>' + esc(s.active != null ? s.active : '—') + '</b><span>активных позиций</span></div>';
    html += '<div class="stat"><b>' + items.length + '</b><span>строк в мониторинге</span></div>';
    document.getElementById('summary').innerHTML = html;
    document.getElementById('subtitle').textContent = 'STALZONE · ' + (state.data.region || 'RU') + ' · автообновление 15 с';
  }
  function itemHtml(item) {
    var change = Number(item.change_pct) || 0;
    var tr = trendLabel(item);
    var profit = isProfit(item);
    var trade = item.trade;
    var q = quality(item);
    var rest = variantDetail(item);
    var upgrade = upgradeOf(item);
    var cls = 'row' + (profit ? ' profit' : (change > 0 ? ' up' : (change < 0 ? ' down' : '')));
    var changeCls = change > 0 ? 'up' : (change < 0 ? 'down' : '');
    var html = '<article class="' + cls + '">';
    html += '<div class="head"><div><div class="name">' + esc(item.name || item.id) + qualityBadge(item) + '</div>';
    html += '<div class="meta">×' + esc(item.pack || 1) + (rest ? ' · ' + esc(rest) : '') + ' · продаж ' + esc(item.sales != null ? item.sales : '—') + ' · лотов ' + esc(item.offers != null ? item.offers : '—') + '</div></div>';
    html += '<div class="price"><b>' + num(item.ask) + '</b><small>медиана ' + num(item.median) + '</small></div></div>';
    html += '<div class="metrics">';
    html += '<span class="pill ' + changeCls + '">' + (change > 0 ? '↑ ' : change < 0 ? '↓ ' : '') + pct(change) + ' за сутки</span>';
    html += '<span class="pill ' + tr.cls + '">' + esc(tr.text) + '</span>';
    if (upgrade !== null) html += '<span class="pill blue">точка +' + upgrade + '</span>';
    if (item.sales != null) html += '<span class="pill">продаж ' + esc(item.sales) + ' / 24ч</span>';
    html += '</div>';
    if (trade && Number(trade.roi) >= minRoi() && Number(trade.gain) > 0) {
      html += '<div class="trade">Выгодный лот: прибыль ' + num(trade.gain) + ' · доходность ' + pct(trade.roi) + ' · выкуп ' + num(trade.cost) + '</div>';
    } else if (trade && Number(trade.gain) > 0) {
      html += '<div class="trade low">Перепродажа: ' + pct(trade.roi) + ' · прибыль ' + num(trade.gain) + ' (ниже порога ' + minRoi() + '%)</div>';
    } else if (item.reason) {
      html += '<div class="trade low">' + esc(item.reason) + '</div>';
    }
    html += '</article>';
    return html;
  }
  function render() {
    if (!state.data) return;
    var items = state.data.items || [];
    renderSummary(items);
    var filtered = sortItems(items.filter(function (x) { return x && !x.stale && matchesTab(x) && matchesQuery(x); }));
    var list = document.getElementById('list');
    if (!filtered.length) {
      var msg = !items.length
        ? 'Сейчас нет свежих ликвидных позиций. STALZONE API мог задержать данные — приложение обновляется автоматически.'
        : 'Нет позиций по этому фильтру';
      list.innerHTML = '<div class="empty">' + msg + '</div>';
    } else {
      list.innerHTML = filtered.map(itemHtml).join('');
    }
    var updated = document.getElementById('updated');
    updated.textContent = 'данные ' + timeMsk(state.data.generated_at) + ' МСК · ' + age(state.data.generated_at);
    var status = document.getElementById('status');
    if (state.error) {
      status.innerHTML = '<span class="err">' + esc(state.error) + '</span>';
    } else {
      status.textContent = 'Показано ' + filtered.length + ' из ' + items.length;
    }
  }
  async function load() {
    if (state.loading) return;
    state.loading = true;
    try {
      var res = await fetch('/api/miniapp/data', {
        headers: { 'X-Telegram-Init-Data': initData },
        cache: 'no-store'
      });
      if (!res.ok) {
        var body = null;
        try { body = await res.json(); } catch (e) {}
        throw new Error(res.status === 401 ? 'Открой приложение через кнопку в боте Telegram' : ('Ошибка данных: HTTP ' + res.status));
      }
      var data = await res.json();
      if (!data || !Array.isArray(data.items)) throw new Error('Некорректный ответ сервера');
      state.data = data;
      state.error = '';
      render();
    } catch (err) {
      state.error = String(err && err.message ? err.message : err);
      if (state.data) render(); else document.getElementById('status').innerHTML = '<span class="err">' + esc(state.error) + '</span>';
    } finally {
      state.loading = false;
    }
  }
  document.getElementById('tabs').addEventListener('click', function (e) {
    var btn = e.target.closest('button[data-tab]');
    if (!btn) return;
    state.tab = btn.getAttribute('data-tab');
    var all = document.querySelectorAll('#tabs button');
    for (var i = 0; i < all.length; i++) all[i].classList.toggle('active', all[i] === btn);
    render();
  });
  document.getElementById('search').addEventListener('input', function (e) {
    state.query = e.target.value || '';
    render();
  });
  document.getElementById('sort').addEventListener('change', function (e) {
    state.sort = e.target.value;
    render();
  });
  document.getElementById('refresh').addEventListener('click', load);
  setInterval(load, 15000);
  setInterval(function () {
    if (state.data) document.getElementById('updated').textContent = 'данные ' + timeMsk(state.data.generated_at) + ' МСК · ' + age(state.data.generated_at);
  }, 1000);
  load();
})();
</script>
</body>
</html>`;
