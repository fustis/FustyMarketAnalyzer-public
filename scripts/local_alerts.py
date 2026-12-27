#!/usr/bin/env python3
"""Fast local Telegram alerts from the running desktop app.

Polls the local analyzer API and reports newly profitable (cheap) lots without
waiting for the cloud workflow. Read-only: does not call EXBO.
"""
import argparse
import json
import os
import subprocess
import sys
import time
import urllib.request

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import alerts  # noqa: E402

DEFAULT_URL = "http://127.0.0.1:48751/api/state"
DEFAULT_DIR = os.path.expanduser("~/.local/share/FustyMarketAnalyzer")
DEFAULT_STATE = os.path.join(DEFAULT_DIR, "local_alert_state.json")
DEFAULT_TOKEN_FILE = os.path.join(DEFAULT_DIR, "telegram_bot_token")
DEFAULT_CHAT_FILE = os.path.join(DEFAULT_DIR, "telegram_chat_id")
MIN_GAIN = 500.0
MIN_ROI = 10.0
MAX_PER_CYCLE = 10
REENTRY_COOLDOWN = 30 * 60
IMPROVE_COOLDOWN = 15 * 60
IMPROVE_FACTOR = 1.5


def row_to_item(row):
    trend = row.get("Trend") or {}
    trade = row.get("Trade")
    period = row.get("DayNight") or {}
    item = {
        "exit": row.get("Exit"),
        "quote_until": row.get("QuoteUntil") or 0,
        "day_night": {
            "buy": period.get("BuyPeriod"),
            "timing_ok": period.get("TimingOK"),
            "plan_buy": period.get("PlanBuy"),
            "gross": period.get("Gross") or 0,
        },
        "key": row.get("Key"),
        "id": row.get("ID"),
        "name": row.get("Name"),
        "pack": row.get("Pack"),
        "variant": row.get("Variant") or "",
        "quality": row.get("Quality") or "",
        "quality_rank": row.get("QualityRank") or 0,
        "ask": row.get("Ask"),
        "median": row.get("Median"),
        "mean": row.get("Mean"),
        "sales": row.get("Sales"),
        "hours": row.get("Hours"),
        "offers": row.get("Offers"),
        "stock": row.get("Stock"),
        "change_pct": row.get("Change") or 0,
        "stale": bool(row.get("Stale")),
        "partial": bool(row.get("Partial")),
        "partial_lots": bool(row.get("PartialLots")),
        "lots_as_of": row.get("LotsAsOf"),
        "history_as_of": row.get("HistoryAsOf"),
        "reason": row.get("Reason") or "",
        "trend": {
            "direction": trend.get("Direction"),
            "change_pct": trend.get("Change") or 0,
            "why": trend.get("Why") or "",
            "target": trend.get("Target"),
            "projected_pct": trend.get("Projected") or 0,
            "trials": trend.get("Trials") or 0,
            "hits": trend.get("Hits") or 0,
        },
        "trade": None,
    }
    if isinstance(trade, dict):
        item["trade"] = {
            "best": bool(trade.get("Best")),
            "confirmed_until": trade.get("ConfirmedUntil") or 0,
            "recent_moments": trade.get("RecentMoments") or 0,
            "end": trade.get("End") or 0,
            "buy_limit": trade.get("BuyLimit") or 0,
            "stress_gain": trade.get("StressGain") or 0,
            "stress_gross": trade.get("StressGross") or 0,
            "fee": trade.get("Fee", -1),
            "qualifies": bool(trade.get("Qualifies")),
            "gain": trade.get("Gain") or 0,
            "roi": trade.get("ROI") or 0,
            "qty": trade.get("Qty") or 0,
            "cost": trade.get("Cost") or 0,
            "gross": trade.get("Gross") or 0,
            "resell": trade.get("Resell") or 0,
            "sold_at_target": trade.get("SoldAtTarget") or 0,
            "recent_at_target": trade.get("RecentAtTarget") or 0,
        }
    return item


def cheap_candidates(state):
    result = {}
    for row in state.get("Rows") or []:
        if not isinstance(row, dict) or row.get("Stale"):
            continue
        trade = row.get("Trade")
        if not isinstance(trade, dict) or not trade.get("Qualifies"):
            continue
        gain = float(trade.get("Gain") or 0)
        roi = float(trade.get("ROI") or 0)
        if gain < MIN_GAIN or roi < MIN_ROI:
            continue
        item = row_to_item(row)
        if not alerts.confirmed_offer(item, state.get("Now"), int(time.time())):
            continue
        key = str(item.get("key") or item.get("id") or "")
        if key:
            result[key] = {"item": item, "magnitude": gain}
    return result


def load_state(path):
    try:
        with open(path, "r", encoding="utf-8") as f:
            data = json.load(f)
        if isinstance(data, dict):
            data.setdefault("active", {})
            data.setdefault("last", {})
            return data
    except (OSError, ValueError):
        pass
    return None


def save_state(path, state):
    tmp = path + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(state, f, ensure_ascii=False, separators=(",", ":"))
    os.replace(tmp, path)


def read_secret(path, env_name):
    value = os.environ.get(env_name, "").strip()
    if value:
        return value
    try:
        with open(path, "r", encoding="utf-8") as f:
            return f.read().strip()
    except OSError:
        return ""


def send_telegram(token, chat_id, text):
    if alerts.send_telegram(token, chat_id, text):
        return True
    payload = json.dumps({
        "chat_id": chat_id,
        "text": text[:4096],
        "parse_mode": "HTML",
        "disable_web_page_preview": True,
    }, ensure_ascii=False)
    url = f"https://api.telegram.org/bot{token}/sendMessage"
    try:
        res = subprocess.run(
            ["curl", "-sS", "-m", "20", "--resolve", "api.telegram.org:443:149.154.166.110",
             "-H", "Content-Type: application/json", "--data-binary", "@-", url],
            input=payload.encode("utf-8"), capture_output=True, timeout=25,
        )
        data = json.loads(res.stdout.decode("utf-8", "replace") or "{}")
        return bool(data.get("ok"))
    except Exception:
        return False


def fetch_state(url):
    with urllib.request.urlopen(url, timeout=10) as res:
        return json.loads(res.read())


def poll_once(args, token, chat_id):
    state = load_state(args.state)
    current = cheap_candidates(fetch_state(args.url))
    now = int(time.time())
    if state is None:
        state = {
            "active": {k: {"at": now, "magnitude": v["magnitude"]} for k, v in current.items()},
            "last": {k: now for k in current},
        }
        save_state(args.state, state)
        print(f"seeded {len(current)} cheap items at {now}", flush=True)
        return 0

    active = state.setdefault("active", {})
    last = state.setdefault("last", {})
    candidates = []
    for key, entry in current.items():
        prev = active.get(key)
        magnitude = float(entry["magnitude"])
        if prev is None:
            if now - float(last.get(key) or 0) >= REENTRY_COOLDOWN:
                candidates.append((key, entry))
        else:
            old = float(prev.get("magnitude") or 0)
            at = float(prev.get("at") or 0)
            if old > 0 and magnitude >= old * IMPROVE_FACTOR and now - at >= IMPROVE_COOLDOWN:
                candidates.append((key, entry))
    candidates.sort(key=lambda pair: -pair[1]["magnitude"])
    candidates = candidates[:MAX_PER_CYCLE]

    # Remove items that are no longer cheap; keep "last" for re-entry cooldown.
    for key in list(active.keys()):
        if key not in current:
            active.pop(key, None)
    for key, entry in current.items():
        if key not in active and all(key != c[0] for c in candidates):
            active[key] = {"at": now, "magnitude": entry["magnitude"]}
            last[key] = now

    sent = 0
    for key, entry in candidates:
        item = entry["item"]
        generated = int(time.time())
        text = alerts.cheap_text(item, generated)
        if args.dry_run:
            print(f"alert: {key}", flush=True)
            print(text, flush=True)
            print("---", flush=True)
            sent += 1
            continue
        if not send_telegram(token, chat_id, text):
            print(f"telegram failed for {key}; will retry", flush=True)
            break
        active[key] = {"at": now, "magnitude": entry["magnitude"]}
        last[key] = now
        sent += 1
        time.sleep(1.05)
    if sent or state != load_state(args.state):
        save_state(args.state, state)
    if sent:
        print(f"sent {sent}/{len(candidates)} local cheap alerts", flush=True)
    return sent


def main(argv=None):
    parser = argparse.ArgumentParser(description="Fast local Telegram alerts for profitable lots")
    parser.add_argument("--url", default=DEFAULT_URL)
    parser.add_argument("--state", default=DEFAULT_STATE)
    parser.add_argument("--token-file", default=DEFAULT_TOKEN_FILE)
    parser.add_argument("--chat-file", default=DEFAULT_CHAT_FILE)
    parser.add_argument("--interval", type=float, default=15)
    parser.add_argument("--once", action="store_true")
    parser.add_argument("--dry-run", action="store_true")
    args = parser.parse_args(argv)
    token = read_secret(args.token_file, "TELEGRAM_BOT_TOKEN")
    chat_id = read_secret(args.chat_file, "TELEGRAM_CHAT_ID")
    if not args.dry_run and (not token or not chat_id):
        print("TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID is missing", file=sys.stderr)
        return 2
    while True:
        try:
            poll_once(args, token, chat_id)
        except Exception as exc:
            print(f"poll failed: {type(exc).__name__}", flush=True)
        if args.once:
            break
        time.sleep(max(1.0, args.interval))
    return 0


if __name__ == "__main__":
    sys.exit(main())
