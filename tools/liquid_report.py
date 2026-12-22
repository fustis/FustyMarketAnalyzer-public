#!/usr/bin/env python3
"""Собирает Markdown-обзор ликвидных предметов из локального /api/state."""
import argparse
import collections
import json
import sys
import time
import urllib.request

CATS = {
    "misc": "материалы",
    "other": "прочее",
    "supply": "расходники",
    "bullet": "патроны/сумки",
    "weapon_modules": "модули оружия",
    "artefact": "артефакты",
    "weapon": "оружие",
    "armor": "броня",
    "attachment": "обвесы",
    "medicine": "медицина",
    "containers": "контейнеры",
    "backpacks": "рюкзаки",
    "grenade": "гранаты",
    "device": "устройства",
}
TIERS = [5000, 10000, 25000, 50000, 100000]


def rub(v):
    try:
        n = float(v)
    except (TypeError, ValueError):
        return "—"
    if abs(n - round(n)) < 0.005:
        return f"{int(round(n)):,}".replace(",", " ")
    return f"{n:,.2f}".replace(",", " ").replace(".", ",")


def pct(v):
    try:
        n = float(v)
    except (TypeError, ValueError):
        return "—"
    return f"{n:+.1f}%".replace(".", ",")


def msk(ts):
    try:
        return time.strftime("%d.%m.%Y %H:%M", time.gmtime(int(ts) + 3 * 3600))
    except Exception:
        return "—"


def load_state(src):
    if src.startswith("http://") or src.startswith("https://"):
        with urllib.request.urlopen(src, timeout=10) as r:
            return json.load(r)
    with open(src, encoding="utf-8") as f:
        return json.load(f)


def unique_items(rows, min_price):
    by = collections.defaultdict(list)
    for r in rows:
        if float(r.get("Median") or 0) >= min_price:
            by[r["ID"]].append(r)
    out = []
    for uid, rs in by.items():
        best = max(rs, key=lambda x: (int(x.get("Sales") or 0), int(x.get("Volume") or 0)))
        trades = [x.get("Trade") or {} for x in rs]
        best_trade = max(trades, key=lambda t: float(t.get("Gain") or -1e18))
        meds = [float(x.get("Median") or 0) for x in rs]
        asks = [float(x.get("Ask") or 0) for x in rs]
        out.append({
            "id": uid, "name": best["Name"], "cat": best.get("Cat", ""),
            "packs": sorted({int(x.get("Pack") or 0) for x in rs}),
            "ask": min(asks), "median": min(meds), "median_max": max(meds),
            "sales": max(int(x.get("Sales") or 0) for x in rs),
            "offers": max(int(x.get("Offers") or 0) for x in rs),
            "change": float(best.get("Change") or 0),
            "trend": (best.get("Trend") or {}).get("Direction", "none"),
            "partial": any(x.get("Partial") for x in rs),
            "trade": best_trade,
        })
    out.sort(key=lambda x: (-x["sales"], -x["median"]))
    return out


def cat_label(cat):
    return CATS.get(cat, cat or "—")


def trend_label(direction):
    return {"up": "возможен рост", "down": "возможен спад", "flat": "нейтрально"}.get(direction, "нет сигнала")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--state", default="http://127.0.0.1:48751/api/state")
    ap.add_argument("--min", type=int, default=5000)
    ap.add_argument("--out", default="docs/LIQUID_ITEMS.md")
    args = ap.parse_args()
    s = load_state(args.state)
    rows = [r for r in s.get("Rows", []) if not r.get("Stale")]
    now = int(s.get("Now") or time.time())
    min_price = args.min
    items = unique_items(rows, min_price)
    lines = []
    lines.append("# Ликвидные предметы на аукционе — дорогой сегмент")
    lines.append("")
    lines.append(f"Данные на {msk(now)} МСК. Проверено {s.get('Checked', '—')} из {s.get('Total', '—')} предметов каталога; "
                 f"в выдаче {len(rows)} ликвидных строк по {len({r['ID'] for r in rows})} предметам. "
                 f"Порог 500 ₽ не используется: основной список — от {min_price:,} ₽ за штуку.".replace(",", " "))
    lines.append("")
    lines.append("Ликвидность определяется приложением: не менее 20 продаж за сутки (или особо активный предмет), "
                 "свежая продажа за 2 часа и минимум 3 лота с выкупом; пачки и варианты качества/заточки учитываются раздельно. "
                 "Цены — за одну штуку, медиана продаж за 24 часа. API STALZONE может запаздывать на 10–20 минут.")
    lines.append("")
    lines.append("## Сколько дорогих ликвидных предметов")
    lines.append("")
    lines.append("| Порог медианы за штуку | Ликвидных строк | Уникальных предметов |")
    lines.append("| ---: | ---: | ---: |")
    for th in TIERS:
        sub = [r for r in rows if float(r.get("Median") or 0) >= th]
        lines.append(f"| от {rub(th)} ₽ | {len(sub)} | {len({r['ID'] for r in sub})} |")
    lines.append("")
    lines.append(f"## Предметы от {rub(min_price)} ₽ и выше")
    lines.append("")
    lines.append("| Предмет (ID) | Категория · пачки | Выкуп → медиана, ₽/шт | Продажи · лоты · примечание |")
    lines.append("| --- | --- | ---: | --- |")
    for it in items:
        packs = "/".join(str(p) for p in it["packs"])
        med = rub(it["median"]) if it["median"] == it["median_max"] else f"{rub(it['median'])}–{rub(it['median_max'])}"
        note = []
        if it["trade"].get("Qualifies") and float(it["trade"].get("Gain") or 0) > 0:
            note.append(f"перепродажа +{rub(it['trade']['Gain'])} ({pct(it['trade'].get('ROI'))})")
        elif abs(it["change"]) >= 10:
            note.append(f"изм. {pct(it['change'])}")
        if it["trend"] in ("up", "down"):
            note.append(trend_label(it["trend"]))
        if it["partial"]:
            note.append("частичные данные")
        note_text = "; ".join(note) if note else "—"
        lines.append(f"| {it['name']} ({it['id']}) | {cat_label(it['cat'])} · ×{packs} | {rub(it['ask'])} → {med} | "
                     f"{it['sales']} · {it['offers']} · {note_text} |")
    lines.append("")
    premium = [it for it in unique_items(rows, 50000)]
    lines.append("## Премиум-сегмент: от 50 000 ₽ за штуку")
    lines.append("")
    lines.append("| Предмет (ID) | Категория · пачки | Выкуп → медиана, ₽/шт | Продажи · лоты |")
    lines.append("| --- | --- | ---: | --- |")
    for it in sorted(premium, key=lambda x: -x["median"])[:30]:
        packs = "/".join(str(p) for p in it["packs"])
        med = rub(it["median"]) if it["median"] == it["median_max"] else f"{rub(it['median'])}–{rub(it['median_max'])}"
        lines.append(f"| {it['name']} ({it['id']}) | {cat_label(it['cat'])} · ×{packs} | {rub(it['ask'])} → {med} | "
                     f"{it['sales']} · {it['offers']} |")
    lines.append("")
    trades = []
    for it in items:
        t = it["trade"]
        if t.get("Qualifies") and float(t.get("Gain") or 0) > 0:
            trades.append((it, t))
    lines.append("## Расчётная перепродажа среди дорогих ликвидных предметов")
    lines.append("")
    if trades:
        lines.append("| Предмет (пачка) | Купить → продать, ₽ | Прибыль · доходность | Спрос: 2ч / 24ч |")
        lines.append("| --- | ---: | ---: | ---: |")
        for it, t in sorted(trades, key=lambda x: -float(x[1].get("Gain") or 0)):
            lines.append(f"| {it['name']} (×{t.get('Qty', it['packs'][0])}) | {rub(t.get('Cost'))} → {rub(t.get('Gross'))} | "
                         f"+{rub(t.get('Gain'))} · {pct(t.get('ROI'))} | {t.get('RecentAtTarget', 0)} / {t.get('SoldAtTarget', 0)} |")
    else:
        lines.append("Сейчас подходящих лотов с положительной прибылью нет.")
    lines.append("")
    lines.append("## Важные оговорки")
    lines.append("")
    lines.append("- Обход каталога ещё не завершён; список пополняется по мере проверки остальных предметов.")
    lines.append("- Пометка «частичные данные» означает, что прочитана не вся история или не все страницы лотов.")
    lines.append("- Это информация о рынке, а не команда покупать. Цены могут измениться; перед сделкой проверь лот в игре.")
    lines.append("- Расчёт прибыли использует комиссию из настроек приложения (по умолчанию 5%); сверь её с игрой.")
    lines.append("")
    with open(args.out, "w", encoding="utf-8") as f:
        f.write("\n".join(lines))
    print(f"written {args.out}: {len(items)} items >= {min_price}, rows={len(rows)}")


if __name__ == "__main__":
    main()
