#!/usr/bin/env python3
"""Telegram alerts for Fusty's Market Analyzer cloud collector.

Reads the previous and the fresh latest.json, compares them with a small
cooldown state, and sends conservative notifications. No third-party modules.
"""
import argparse
import html
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request

COOLDOWN_CHEAP = 6 * 3600
COOLDOWN_MOVE = 6 * 3600
COOLDOWN_TREND = 12 * 3600
MAX_PER_RUN = 6
MIN_CHEAP_GAIN = 500
MIN_CHEAP_ROI = 10.0
QUALITY_NAMES = {
    0: "Обычный",
    1: "Необычный",
    2: "Особый",
    3: "Редкий",
    4: "Исключительный",
    5: "Легендарный",
    6: "Уникальный",
}
QUALITY_RE = re.compile(r"^Кач\.\s*(\d+)(?:\s*·\s*)?")


def load_json(path):
    try:
        with open(path, "r", encoding="utf-8") as f:
            return json.load(f)
    except (OSError, ValueError):
        return None


def rub(value):
    try:
        v = float(value)
    except (TypeError, ValueError):
        return "—"
    if abs(v - round(v)) < 0.005:
        return f"{int(round(v)):,}".replace(",", " ") + " ₽"
    return f"{v:,.2f}".replace(",", " ").replace(".", ",") + " ₽"


def num(value):
    try:
        return f"{float(value):,.1f}".replace(",", " ").replace(".", ",")
    except (TypeError, ValueError):
        return "—"


def pct(value, sign=True):
    try:
        v = float(value)
    except (TypeError, ValueError):
        return "—"
    return f"{v:+.1f}%".replace(".", ",") if sign else f"{v:.1f}%".replace(".", ",")


def msk(ts):
    try:
        t = time.gmtime(int(ts) + 3 * 3600)
        return time.strftime("%d.%m %H:%M", t)
    except (TypeError, ValueError, OverflowError):
        return "—"


def variant_text(item):
    variant = str(item.get("variant") or "")
    quality = str(item.get("quality") or "")
    rest = variant
    if variant:
        match = QUALITY_RE.match(variant)
        if match:
            rank = int(match.group(1))
            if not quality:
                quality = QUALITY_NAMES.get(rank, f"Кач. {rank}")
            rest = variant[match.end():]
    return " · ".join(part for part in (quality, rest) if part)


def display_name(item):
    name = html.escape(str(item.get("name") or item.get("id") or "?"))
    pack = item.get("pack")
    variant = variant_text(item)
    suffix = []
    if pack:
        suffix.append(f"×{pack}")
    if variant:
        suffix.append(html.escape(variant))
    if suffix:
        return f"{name} ({' · '.join(suffix)})"
    return name


def item_footer(item, generated):
    stamp = msk(item.get("lots_as_of") or item.get("history_as_of") or generated)
    note = " · возможна задержка API"
    if item.get("partial") or item.get("partial_lots"):
        note += " · данные частичные"
    return f"Данные на {stamp} МСК{note}"


def confirmed_offer(item, generated, now):
    """Use the same window and book conditions as the manual shortlist."""
    t, x = item.get("trade"), item.get("exit")
    if not isinstance(t, dict) or not isinstance(x, dict):
        return False
    if item.get("stale") or item.get("partial_lots") or not (t.get("best") and t.get("qualifies")):
        return False
    marks = [generated, item.get("lots_as_of"), item.get("history_as_of")]
    if not all(at and -120 <= now - at <= 1200 for at in marks):
        return False
    gross, cost, qty = t.get("gross", 0), t.get("cost", 0), t.get("qty", 0)
    return (
        min(item.get("quote_until", 0), x.get("rival_end", 0), t.get("end", 0)) > now + 60
        and t.get("confirmed_until", 0) > now
        and t.get("sold_at_target", 0) >= 3 and t.get("recent_moments", 0) >= 2
        and 0 < gross <= min(x.get("max_gross", 0), x.get("book_max", 0), x.get("sales_max", 0))
        and 0 < cost <= t.get("buy_limit", 0) and qty > 0 and item.get("pack") == qty
        and t.get("fee", -1) >= 0 and gross - t["fee"] - cost == t.get("gain")
        and t.get("stress_gain", 0) > 0 and 0 < t.get("stress_gross", 0) <= gross
        and x.get("rival_amount", 0) > 0 and gross * x["rival_amount"] < qty * x.get("rival_total", 0)
    )


def timing_text(item):
    p = item.get("day_night") or {}
    if p.get("timing_ok") and p.get("plan_buy") and 0 < p.get("gross", 0) <= item["exit"]["max_gross"]:
        buy, sell = ("днём", "ночью") if p.get("buy") == "day" else ("ночью", "днём")
        return f"Брать {buy} до {rub(p['plan_buy'])}, выставить {sell} до {rub(p['gross'])} · МСК"
    return "Преимущество дня или ночи не подтверждено."


def cheap_text(item, generated):
    t = item.get("trade") or {}
    qty = int(t.get("qty") or item.get("pack") or 1)
    cost = float(t.get("cost") or 0)
    gross = float(t.get("gross") or 0)
    unit_buy = cost / qty if qty else 0
    unit_sell = float(t.get("resell") or 0)
    lines = [
        f"<b>Выгодный лот: {display_name(item)}</b>",
        f"Выкуп {rub(cost)} за {qty} шт ({rub(unit_buy)}/шт) · предел {rub(t.get('buy_limit'))}",
        f"Выставить до {rub(gross)} ({rub(unit_sell)}/шт)",
        timing_text(item),
        f"При снижении до {rub(t.get('stress_gross'))} останется {rub(t.get('stress_gain'))}",
        f"Прибыль: <b>{rub(t.get('gain'))}</b> · доходность {num(t.get('roi'))}%",
        f"Спрос: {int(t.get('sold_at_target') or 0)} продаж по цене выхода за 24ч "
        f"({int(t.get('recent_at_target') or 0)} за 2ч)",
        f"Медиана: {rub(item.get('median'))}/шт · мин. выкуп: {rub(item.get('ask'))}/шт · "
        f"продаж: {int(item.get('sales') or 0)}",
        item_footer(item, generated),
        "Перед покупкой сверь цены и лоты в игре.",
    ]
    return "\n".join(lines)


def move_text(item, generated):
    change = float(item.get("change_pct") or 0)
    kind = "Резкий рост цены" if change >= 0 else "Резкое падение цены"
    lines = [
        f"<b>{kind}: {display_name(item)}</b>",
        f"Изменение за сутки по графику: <b>{pct(change)}</b>",
        f"Медиана: {rub(item.get('median'))}/шт · мин. выкуп: {rub(item.get('ask'))}/шт",
        f"Продаж: {int(item.get('sales') or 0)} · лотов: {int(item.get('offers') or 0)} · "
        f"запас: {int(item.get('stock') or 0)} шт",
        item_footer(item, generated),
    ]
    return "\n".join(lines)


def trend_text(item, generated):
    tr = item.get("trend") or {}
    direction = tr.get("direction")
    kind = "Возможен рост" if direction == "up" else "Возможен спад"
    why = html.escape(str(tr.get("why") or ""))
    lines = [
        f"<b>{kind}: {display_name(item)}</b>",
        why,
        f"Оценка цели: {rub(tr.get('target'))}/шт ({pct(tr.get('projected_pct'))})",
        f"Проверок на истории: {int(tr.get('trials') or 0)} · совпадений: {int(tr.get('hits') or 0)}",
        "Это вероятностная оценка, а не гарантия.",
        item_footer(item, generated),
    ]
    return "\n".join(lines)


def allowed_by_cooldown(state, key, now, cooldown, magnitude):
    entry = state.get(key)
    if not isinstance(entry, dict):
        return True
    at = float(entry.get("at") or 0)
    old = float(entry.get("magnitude") or 0)
    if now - at >= cooldown:
        return True
    if magnitude >= old * 1.5 and magnitude > 0 and now - at >= 900:
        return True
    return False


def record(state, key, now, magnitude):
    state[key] = {"at": now, "magnitude": round(float(magnitude), 2)}


def prune(state, now):
    cutoff = now - 30 * 86400
    for key in list(state.keys()):
        entry = state.get(key)
        if not isinstance(entry, dict) or float(entry.get("at") or 0) < cutoff:
            del state[key]


def build_alerts(previous, current, state, now):
    """Return (alerts, state). Each alert is dict with key/text/priority/magnitude."""
    alerts = []
    if not isinstance(previous, dict) or not isinstance(current, dict):
        return alerts, state
    prev_items = previous.get("items")
    items = current.get("items")
    if not isinstance(prev_items, list) or not prev_items or not isinstance(items, list):
        return alerts, state
    generated = current.get("generated_at") or now
    for item in items:
        if not isinstance(item, dict) or item.get("stale"):
            continue
        key = str(item.get("key") or item.get("id") or "")
        if not key:
            continue
        sales = int(item.get("sales") or 0)
        trade = item.get("trade")
        if (
            confirmed_offer(item, generated, now)
            and float(trade.get("gain") or 0) >= MIN_CHEAP_GAIN
            and float(trade.get("roi") or 0) >= MIN_CHEAP_ROI
        ):
            ck = f"cheap:{key}"
            magnitude = float(trade.get("gain") or 0)
            if allowed_by_cooldown(state, ck, now, COOLDOWN_CHEAP, magnitude):
                record(state, ck, now, magnitude)
                alerts.append({"key": ck, "priority": 0, "magnitude": magnitude,
                               "text": cheap_text(item, generated)})
        change = float(item.get("change_pct") or 0)
        if abs(change) >= 20 and sales >= 10:
            direction = "up" if change > 0 else "down"
            mk = f"move:{key}:{direction}"
            magnitude = abs(change)
            if allowed_by_cooldown(state, mk, now, COOLDOWN_MOVE, magnitude):
                record(state, mk, now, magnitude)
                alerts.append({"key": mk, "priority": 1, "magnitude": magnitude,
                               "text": move_text(item, generated)})
        tr = item.get("trend") or {}
        direction = tr.get("direction")
        tchange = float(tr.get("change_pct") or 0)
        if direction in ("up", "down") and abs(tchange) >= 15 and sales >= 20:
            tk = f"trend:{key}:{direction}"
            magnitude = abs(tchange)
            if allowed_by_cooldown(state, tk, now, COOLDOWN_TREND, magnitude):
                record(state, tk, now, magnitude)
                alerts.append({"key": tk, "priority": 2, "magnitude": magnitude,
                               "text": trend_text(item, generated)})
    alerts.sort(key=lambda a: (a["priority"], -a["magnitude"]))
    prune(state, now)
    return alerts, state


def send_telegram(token, chat_id, text, api_base="https://api.telegram.org"):
    url = f"{api_base.rstrip('/')}/bot{token}/sendMessage"
    payload = json.dumps({
        "chat_id": chat_id,
        "text": text[:4096],
        "parse_mode": "HTML",
        "disable_web_page_preview": True,
    }).encode("utf-8")
    req = urllib.request.Request(url, data=payload, method="POST",
                                 headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=20) as res:
            body = res.read(65536)
            data = json.loads(body)
            return bool(data.get("ok"))
    except urllib.error.HTTPError as e:
        print(f"telegram HTTP {e.code}", file=sys.stderr)
        if e.code == 429:
            try:
                wait = int(json.loads(e.read(4096)).get("parameters", {}).get("retry_after", 2))
            except Exception:
                wait = 2
            time.sleep(min(max(wait, 1), 30))
            return False
        return False
    except Exception:
        # Never print the URL: it contains the bot token.
        print("telegram request failed", file=sys.stderr)
        return False


def main(argv=None):
    parser = argparse.ArgumentParser(description="Telegram alerts for auction data")
    parser.add_argument("--previous", default="")
    parser.add_argument("--current", required=True)
    parser.add_argument("--state", default="")
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--now", type=float, default=0)
    args = parser.parse_args(argv)

    now = int(args.now or time.time())
    current = load_json(args.current)
    if not isinstance(current, dict):
        print("current latest.json not found", file=sys.stderr)
        return 1
    previous = load_json(args.previous) if args.previous else None
    state = load_json(args.state) if args.state else None
    if not isinstance(state, dict):
        state = {}
    # Planning may generate more candidates than can be sent in this run.
    # Only a successfully delivered message starts its cooldown.
    alerts, candidates = build_alerts(previous, current, dict(state), now)
    prune(state, now)

    def save_state():
        if not args.state:
            return
        tmp = args.state + ".tmp"
        with open(tmp, "w", encoding="utf-8") as f:
            json.dump(state, f, ensure_ascii=False, separators=(",", ":"))
        os.replace(tmp, args.state)

    if not alerts:
        save_state()
        print("alerts: none")
        return 0
    if len(alerts) > MAX_PER_RUN:
        print(f"alerts: capped {len(alerts)} -> {MAX_PER_RUN}", file=sys.stderr)
        alerts = alerts[:MAX_PER_RUN]
    token = os.environ.get("TELEGRAM_BOT_TOKEN", "")
    chat_id = os.environ.get("TELEGRAM_CHAT_ID", "")
    api_base = os.environ.get("TELEGRAM_API_BASE", "https://api.telegram.org")
    sent = 0
    for alert in alerts:
        if args.dry_run:
            print(f"alert: {alert['key']}")
            print(alert["text"])
            print("---")
        elif not token or not chat_id:
            print("TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID is missing", file=sys.stderr)
            return 2
        elif not send_telegram(token, chat_id, alert["text"], api_base):
            print("alert not sent, will retry next run", file=sys.stderr)
            break
        state[alert["key"]] = candidates[alert["key"]]
        save_state()
        sent += 1
        if not args.dry_run:
            time.sleep(1.05)
    print(f"alerts sent: {sent}/{len(alerts)}")
    return 0 if sent == len(alerts) else 1


if __name__ == "__main__":
    sys.exit(main())
