#!/usr/bin/env python3
import json
import os
import sys
import tempfile
import unittest
from unittest import mock
import contextlib
import io

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import alerts  # noqa: E402
import local_alerts  # noqa: E402


def item(**overrides):
    base = {
        "key": "magma|Кач. 3 · +0#1",
        "id": "magma",
        "name": "Магма",
        "pack": 1,
        "variant": "Кач. 3 · +0",
        "ask": 1250000,
        "median": 1524000,
        "sales": 30,
        "offers": 6,
        "stock": 12,
        "change_pct": 0,
        "stale": False,
        "partial": False,
        "lots_as_of": 1797954000,
        "trade": None,
        "trend": {"direction": "none", "change_pct": 0, "target": 0, "projected_pct": 0,
                  "trials": 0, "hits": 0, "why": ""},
    }
    base.update(overrides)
    return base


def with_proof(row, now=1797954000):
    t = row["trade"]
    proof = dict(t, best=True, fee=t.get("fee", 0), confirmed_until=now+800,
                 end=now+3600, recent_moments=3, buy_limit=t["cost"]+1,
                 stress_gain=t["gain"], stress_gross=t["gross"])
    return dict(row, trade=proof, quote_until=now+3600, lots_as_of=now, history_as_of=now, pack=t["qty"],
                exit=dict(rival_amount=1, rival_total=t["gross"]+100, rival_end=now+3600,
                          max_gross=t["gross"], sales_max=t["gross"], book_max=t["gross"]))


def current(items, generated=1797954000):
    return {"version": 1, "region": "RU", "generated_at": generated, "items": items}


class AlertsTest(unittest.TestCase):
    def test_no_previous_means_no_alerts(self):
        alerts_out, _ = alerts.build_alerts(None, current([item()]), {}, 1000)
        self.assertEqual(alerts_out, [])
        alerts_out, _ = alerts.build_alerts({"items": []}, current([item()]), {}, 1000)
        self.assertEqual(alerts_out, [])

    def test_cheap_lot_alert_and_cooldown(self):
        cheap = item(trade={
            "qty": 15, "cost": 90000, "gross": 114985, "fee": 5750, "gain": 19235,
            "roi": 21.372, "resell": 7665.67, "qualifies": True, "sold_at_target": 5,
            "recent_at_target": 5, "recent_sales": 7,
        })
        prev = current([item(trade=None)])
        now = 1797954000
        cheap = with_proof(cheap, now)
        out, state = alerts.build_alerts(prev, current([cheap]), {}, now)
        self.assertEqual([a["key"] for a in out], ["cheap:magma|Кач. 3 · +0#1"])
        self.assertIn("Выгодный лот", out[0]["text"])
        self.assertIn("19 235 ₽", out[0]["text"])
        self.assertIn("доходность 21,4%", out[0]["text"])
        low = item(trade={
            "qty": 15, "cost": 100000, "gross": 114985, "fee": 5750, "gain": 9235,
            "roi": 9.235, "resell": 7665.67, "qualifies": True, "sold_at_target": 5,
            "recent_at_target": 5, "recent_sales": 7,
        })
        low_out, _ = alerts.build_alerts(prev, current([with_proof(low)]), {}, now)
        self.assertNotIn("cheap:magma|Кач. 3 · +0#1", [a["key"] for a in low_out])
        again, state = alerts.build_alerts(prev, current([cheap]), state, now + 60)
        self.assertEqual(again, [])
        later_at = now + alerts.COOLDOWN_CHEAP + 1
        later, state = alerts.build_alerts(prev, current([with_proof(cheap, later_at)], later_at), state, later_at)
        self.assertEqual(len(later), 1)
        grew = dict(cheap, trade=dict(cheap["trade"], cost=79235, gain=30000))
        sooner_at = now + alerts.COOLDOWN_CHEAP + 1000
        sooner, _ = alerts.build_alerts(prev, current([with_proof(grew, sooner_at)], sooner_at), state, sooner_at)
        self.assertEqual(len(sooner), 1, "much better profit may bypass the cooldown")

    def test_sharp_move_and_trend(self):
        moving = item(
            change_pct=25.5,
            trend={"direction": "down", "change_pct": 25.5, "target": 1400000,
                   "projected_pct": -8, "trials": 2, "hits": 1,
                   "why": "Последняя медиана отличается от обычной на +25.5%."},
        )
        prev = current([item()])
        now = 1797954000
        out, _ = alerts.build_alerts(prev, current([moving]), {}, now)
        keys = {a["key"] for a in out}
        self.assertIn("move:magma|Кач. 3 · +0#1:up", keys)
        self.assertIn("trend:magma|Кач. 3 · +0#1:down", keys)
        move = next(a for a in out if a["key"].startswith("move:"))
        trend = next(a for a in out if a["key"].startswith("trend:"))
        self.assertIn("Резкий рост цены", move["text"])
        self.assertIn("+25,5%", move["text"])
        self.assertIn("Возможен спад", trend["text"])
        self.assertIn("вероятностная оценка", trend["text"])

    def test_manual_shortlist_and_cloud_exclude_false_profit(self):
        now = 1797954000
        row = with_proof(item(trade={"gain": 5000, "qty": 1, "cost": 14000, "gross": 20000,
                                     "fee": 1000, "sold_at_target": 4, "qualifies": True, "roi": 35}))
        self.assertTrue(alerts.confirmed_offer(row, now, now))
        self.assertIn("днём", alerts.timing_text(dict(row, day_night={
            "timing_ok": True, "plan_buy": 13000, "gross": 20000, "buy": "night"})))
        for bad in [dict(row, exit=None), dict(row, partial_lots=True),
                    dict(row, exit=dict(row["exit"], rival_total=16000)),
                    dict(row, trade=dict(row["trade"], stress_gain=-50)),
                    dict(row, trade=dict(row["trade"], confirmed_until=now)),
                    dict(row, trade=dict(row["trade"], best=False))]:
            self.assertFalse(alerts.confirmed_offer(bad, now, now))
        self.assertFalse(alerts.confirmed_offer(row, now, now+1201))
        source = {"Key": "synthetic", "Now": now, "LotsAsOf": now, "HistoryAsOf": now,
                  "QuoteUntil": now+3600, "Exit": row["exit"], "Pack": 1,
                  "Trade": {"Best": True, "Qualifies": True, "RecentMoments": 2, "SoldAtTarget": 4,
                            "End": now+3600, "ConfirmedUntil": now+800, "BuyLimit": 15000,
                            "Cost": 14000, "Qty": 1, "Gross": 20000, "Fee": 1000, "Gain": 5000,
                            "ROI": 35, "StressGross": 18000, "StressGain": 3100}}
        state = {"Rows": [source], "Now": now}
        with mock.patch("local_alerts.time.time", return_value=now):
            self.assertIn("synthetic", local_alerts.cheap_candidates(state))
            source["Trade"]["RecentMoments"] = 1
            self.assertFalse(local_alerts.cheap_candidates(state))

    def test_filters_stale_and_small_volume(self):
        stale = item(stale=True, change_pct=99)
        weak = item(change_pct=40, sales=3)
        micro = item(trade={"qualifies": True, "gain": 100, "roi": 1.0})
        out, state = alerts.build_alerts(current([item()]), current([stale, weak, micro]), {}, 1000)
        self.assertEqual(out, [])
        self.assertEqual(state, {})

    def test_html_escape(self):
        bad = item(name="<script>alert(1)</script>", change_pct=30)
        out, _ = alerts.build_alerts(current([item()]), current([bad]), {}, 1000)
        self.assertEqual(len(out), 1)
        self.assertNotIn("<script>", out[0]["text"])
        self.assertIn("&lt;script&gt;", out[0]["text"])

    def test_dry_run_writes_state(self):
        cheap = item(trade={
            "qty": 1, "cost": 1000, "gross": 1800, "fee": 90, "gain": 710,
            "roi": 71, "resell": 1800, "qualifies": True, "sold_at_target": 3,
            "recent_at_target": 3, "recent_sales": 3,
        })
        with tempfile.TemporaryDirectory() as d:
            prev = os.path.join(d, "prev.json")
            cur = os.path.join(d, "cur.json")
            state = os.path.join(d, "state.json")
            with open(prev, "w", encoding="utf-8") as f:
                json.dump(current([item()]), f)
            with open(cur, "w", encoding="utf-8") as f:
                json.dump(current([with_proof(cheap)]), f)
            rc = alerts.main(["--previous", prev, "--current", cur, "--state", state,
                              "--dry-run", "--now", "1797954000"])
            self.assertEqual(rc, 0)
            with open(state, encoding="utf-8") as f:
                saved = json.load(f)
            self.assertIn("cheap:magma|Кач. 3 · +0#1", saved)

    def test_cooldown_only_after_delivery_and_no_private_keys_in_log(self):
        with tempfile.TemporaryDirectory() as d:
            prev, cur, state = [os.path.join(d, name) for name in ("prev", "cur", "state")]
            entries = [item(key=f"private-{i}", change_pct=30+i) for i in range(3)]
            for path, obj in ((prev, current([item()])), (cur, current(entries))):
                with open(path, "w", encoding="utf-8") as f:
                    json.dump(obj, f)
            log = io.StringIO()
            with mock.patch.dict(os.environ, TELEGRAM_BOT_TOKEN="test", TELEGRAM_CHAT_ID="test"), \
                    mock.patch.object(alerts, "MAX_PER_RUN", 2), \
                    mock.patch.object(alerts, "send_telegram", side_effect=[True, False]), \
                    mock.patch.object(alerts.time, "sleep"), \
                    contextlib.redirect_stdout(log), contextlib.redirect_stderr(log):
                rc = alerts.main(["--previous", prev, "--current", cur, "--state", state,
                                  "--now", "1797954000"])
            self.assertNotEqual(rc, 0)
            self.assertNotIn("private-", log.getvalue())
            with open(state, encoding="utf-8") as f:
                self.assertEqual(list(json.load(f)), ["move:private-2:up"])

    def test_formats(self):
        self.assertEqual(alerts.rub(9235), "9 235 ₽")
        self.assertEqual(alerts.rub(999.9), "999,90 ₽")
        self.assertEqual(alerts.pct(-25.0), "-25,0%")
        self.assertEqual(alerts.msk(1797954000), "22.12 18:40")


if __name__ == "__main__":
    unittest.main()
