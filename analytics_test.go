package main

import (
	"math"
	"slices"
	"testing"
)

const anchor int64 = 1780000000

var itemTest = Item{ID: "pack_test", Name: "Изолента", Cat: "other"}

func history(now, amount, unit int64, n int, period int64, variant string) []Sale {
	out := make([]Sale, n)
	for k := range out {
		out[k] = Sale{now - int64(k)*period, amount, unit * amount, variant}
	}
	return out
}
func book(now, amount int64, variant string, prices ...int64) []Lot {
	out := make([]Lot, len(prices))
	for k, v := range prices {
		out[k] = Lot{now - int64(k+1)*60, now + hour, amount, v, variant}
	}
	return out
}
func fixture(now int64) Snapshot {
	s := Snapshot{ID: itemTest.ID, Checked: now, LotChecked: now, HistoryAsOf: now, LotsAsOf: now, HistoryFrom: now - 7*day}
	s.Sales = append(history(now, 1, 3000, 24, hour, ""), history(now, 50, 200, 30, 1800, "")...)
	s.Lots = append(book(now, 1, "", 3000, 3100, 3250), book(now, 50, "", 8000, 10005, 11500)...)
	s.normalize(now)
	return s
}
func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
func TestStatisticsWeightedByQuantity(t *testing.T) {
	a := statistics([]Sale{{Time: 5, Amount: 10, Price: 1000}, {Time: 4, Amount: 1, Price: 200}, {Time: 3, Price: 1200}, {Time: 2, Amount: 3, Price: 0}})
	if a.Count != 2 || a.Volume != 11 || !near(a.Mean, 1200.0/11) || a.Median != 150 || a.Min != 100 || a.Max != 200 {
		t.Fatalf("stats %+v", a)
	}
	if statistics(nil) != (Stats{}) {
		t.Fatal("empty stats")
	}
}
func TestWindowBoundariesNeverDoubleCount(t *testing.T) {
	p := history(anchor, 4, 50, 25, hour, "")
	if q := partition(p, anchor-day, anchor); len(q) != 24 || q[0].Time != anchor {
		t.Fatal(len(q))
	}
	points := makeSeries(p, anchor-day, anchor, hour)
	if len(points) != 24 {
		t.Fatal(len(points))
	}
	for _, x := range points {
		if x.Count != 1 || x.Volume != 4 || x.Median != 50 {
			t.Fatalf("point %+v", x)
		}
	}
	if len(makeSeries(p, anchor, anchor, 0)) != 0 {
		t.Fatal("empty span")
	}
}
func TestLiquidityRequiresSalesFrequencyAndFreshness(t *testing.T) {
	for _, tc := range []struct {
		name           string
		n              int
		spacing, delay int64
		pass, burst    bool
	}{
		{"threshold", 20, 1000, 0, true, false},
		{"thin", 19, hour, 0, false, false},
		{"old", 20, hour, 7201, false, false},
		{"spike", 120, 1, 0, false, false},
		{"busy", 80, 60, 0, true, true},
		{"low spread", 79, 60, 0, false, false},
		{"past day", 24, 7200, 0, false, false},
		{"future", 24, 1, -1000, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := history(anchor-tc.delay, 1, 10, tc.n, tc.spacing, "")
			ok, burst, _ := liquidity(p, defaults(), anchor)
			if ok != tc.pass || burst != tc.burst {
				t.Fatalf("ok=%t burst=%t", ok, burst)
			}
		})
	}
}
func TestDifferentPackSizesAndGradesStaySeparate(t *testing.T) {
	s := fixture(anchor)
	for _, v := range []string{"?", "Кач. 2 · +5", "Кач. 2 · +10"} {
		s.Sales = append(s.Sales, history(anchor, 1, 100000, 15, hour, v)...)
		s.Lots = append(s.Lots, book(anchor, 1, v, 1, 2, 3)...)
	}
	s.normalize(anchor)
	rows := rowsFor(s, itemTest, defaults(), anchor)
	if len(rows) != 2 || rows[0].Key == rows[1].Key {
		t.Fatalf("rows %+v", rows)
	}
	for _, r := range rows {
		d := detailFor(s, r, anchor, day)
		if r.Offers != 3 || len(d.Offers) != 3 || r.Volume != int64(r.Sales)*r.Pack || d.Stats.Mean != r.Mean || len(d.Sales) != r.Sales {
			t.Fatalf("wrong volume %+v", r)
		}
		for _, l := range d.Offers {
			if l.Amount != r.Pack || l.Variant != r.Variant {
				t.Fatal("mixed lots")
			}
		}
		for _, x := range d.Sales {
			if x.Amount != r.Pack || x.Variant != r.Variant {
				t.Fatal("mixed sales")
			}
		}
		if r.Pack == 1 && (r.Median != 3000 || r.Ask != 3000 || r.Trade.Gain >= 0) {
			t.Fatal("single")
		}
		if r.Pack == 50 && (r.Median != 200 || r.Ask != 160 || r.Trade.Gross != 9955 || r.Trade.Fee != 498 || r.Trade.Gain != 1457) {
			t.Fatalf("pack %+v", r.Trade)
		}
	}
}
func TestInactiveLotsAndUnknownVariantsNeverQualify(t *testing.T) {
	s := fixture(anchor)
	for i := range s.Lots {
		if i%3 == 0 {
			s.Lots[i].End = anchor
		}
	}
	if a := rowsFor(s, itemTest, defaults(), anchor); len(a) > 0 {
		t.Fatalf("expected no offers %+v", a)
	}
	p := append(history(anchor, 1, 1, 19, hour, ""), history(anchor, 50, 1, 19, hour, "")...)
	p = append(p, history(anchor, 1, 1, 300, 60, "?")...)
	if qualified(p, defaults(), anchor) {
		t.Fatal("two illiquid groups must not combine")
	}
	art := Item{Cat: "artefact"}
	if variant(art, map[string]any{"qlt": float64(3)}) != "Кач. 3 · +0" {
		t.Fatal("artifact without ptn must be +0")
	}
	if variant(art, map[string]any{"qlt": float64(3), "ptn": float64(0), "player": "other"}) != "Кач. 3 · +0" {
		t.Fatal("grade")
	}
	if variant(art, map[string]any{"ptn": float64(5)}) != "?" {
		t.Fatal("artifact without quality must be ignored")
	}
}
func TestNoSignalsForStaleData(t *testing.T) {
	s := fixture(anchor)
	s.LotsAsOf = anchor - 1201
	rows := rowsFor(s, itemTest, defaults(), anchor)
	if len(rows) != 2 {
		t.Fatal("no prior data")
	}
	for _, r := range rows {
		if r.Trade != nil || !r.Stale || r.Trend.Direction != "none" || r.Reason == "" {
			t.Fatalf("stale %+v", r)
		}
	}
}
func TestFlipCommissionBudgetAndBreakEven(t *testing.T) {
	c := defaults()
	c.Extra = 11
	offers := book(anchor, 10, "", 802, 1201, 1300)
	a, reason := flip(offers, 101.5, 300, c)
	if reason != "" || a.Cost != 802 || a.Gross != 1015 || a.Resell != 101.5 || a.Fee != 62 || a.Gain != 151 || !near(a.ROI, 15100.0/802.0) {
		t.Fatalf("%+v %s", a, reason)
	}
	minGross := int64(math.Round(a.BreakEven * 10))
	net := func(g int64) int64 { return g - feeOn(g, c.Fee, c.Extra) }
	if net(minGross) < 802 || net(minGross-1) >= 802 {
		t.Fatal("incorrect break-even price")
	}
	c.Budget = 801
	if v, r := flip(offers, 120, 200, c); v != nil || r == "" {
		t.Fatal("budget")
	}
	c.Budget = 0
	if v, _ := flip(offers, 120, 9, c); v != nil {
		t.Fatal("volume")
	}
	offers[1].Amount = 1
	if v, _ := flip(offers, 120, 300, c); v != nil {
		t.Fatal("mixed packs")
	}
	if v, _ := flip(offers[:1], 120, 300, c); v != nil {
		t.Fatal("single ask")
	}
}
func TestMergeRepeatedAndIdenticalRecords(t *testing.T) {
	p := Sale{1, 1, 35, ""}
	q := Sale{2, 1, 35, ""}
	s, add, overlap := mergeSales([]Sale{q, p, p}, []Sale{p})
	if !overlap || len(s) != 3 || !slices.Equal(add, []Sale{q, p}) {
		t.Fatal(s, add)
	}
	merged, added, _ := mergeSales([]Sale{q, p, p}, s)
	if len(merged) != 3 || len(added) > 0 {
		t.Fatal("duplicates")
	}
	if diff := available([]Sale{q, p, p, p}, s); !slices.Equal(diff, []Sale{p}) {
		t.Fatal(diff)
	}
}

// One block of 10 trades per six hours. Index zero is the latest block.
func timeline(values ...int64) []Sale {
	var p []Sale
	for i, v := range values {
		p = append(p, history(anchor-int64(i)*6*hour, 1, v, 10, 600, "")...)
	}
	return p
}
func TestForecastDoesNotUseFutureAndSuppressesUnreliablePatterns(t *testing.T) {
	for _, tc := range []struct {
		name      string
		price     int64
		direction string
	}{
		{"dip", 85, "up"}, {"rise", 115, "down"}, {"tiny change", 101, "flat"}, {"jump", 170, "none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := timeline(tc.price, 100, 100, 100, 100)
			a := forecast(p, anchor-30*hour, anchor)
			if a.Direction != tc.direction || a.Reference != 100 || a.Latest != float64(tc.price) || math.Abs(a.Projected) > 20 || a.Trials != 0 {
				t.Fatalf("%+v", a)
			}
			later := append(history(anchor+hour, 1, 333, 10, 60, ""), p...)
			if b := forecast(later, anchor-30*hour, anchor); b != a {
				t.Fatal("future leak")
			}
		})
	}
	if q := forecast(timeline(30), anchor-120, anchor); q.Direction != "none" {
		t.Fatal("short history")
	}
	if capDip := forecast(timeline(60, 100, 100, 100, 100), anchor-30*hour, anchor); capDip.Direction != "up" || capDip.Projected != 20 {
		t.Fatalf("large dip projection should be capped at 20%%: %+v", capDip)
	}
	var trend []int64
	for k := range 17 {
		trend = append(trend, 250-int64(k)*8)
	}
	a := forecast(timeline(trend...), anchor-17*6*hour, anchor)
	if a.Trials < 4 || a.Hits != 0 || a.Direction != "none" || a.ModelError <= a.BaselineError {
		t.Fatalf("weak rule %+v", a)
	}
	var swings []int64
	for k := range 23 {
		swings = append(swings, 100+int64(k%2)*14)
	}
	b := forecast(timeline(swings...), anchor-23*6*hour, anchor)
	if b.Trials < 4 || b.Trials != b.Hits || b.Direction != "up" || b.ModelError >= b.BaselineError {
		t.Fatalf("valid rule %+v", b)
	}
}
func TestEventSeparation(t *testing.T) {
	now := timestamp()
	old := fixture(now)
	rows := rowsFor(old, itemTest, defaults(), now)
	for i := range rows {
		if rows[i].Pack == 50 {
			rows[i].Ask = 170
		}
	}
	events := makeEvents(old, old, rows, []Sale{{now, 1, 170, ""}, {now, 50, 8500, ""}, {now, 5, 22000, ""}}, []Lot{{now, now + 300, 1, 2200, ""}})
	if len(events) != 4 {
		t.Fatalf("event count %+v", events)
	}
	for _, e := range events {
		if e.Kind == "price" {
			if e.Before != 160 || e.Price != 170 || e.Pack != 50 {
				t.Fatalf("price %+v", e)
			}
		} else if e.Amount != e.Pack {
			t.Fatal("wrong pack")
		}
	}
}

func TestRolledPropertiesAreNotInterchangeable(t *testing.T) {
	mod := Item{ID: "1pyq", Cat: "weapon_modules"}
	a := map[string]any{"qlt": float64(2), "attributes": []any{map[string]any{"roll": float64(7)}}}
	x := variant(mod, a)
	a["player"] = "not used"
	if variant(mod, a) != x || x == "?" {
		t.Fatal("stable variant id")
	}
	a["attributes"] = []any{map[string]any{"roll": float64(3)}}
	if variant(mod, a) == x {
		t.Fatal("incompatible rolls grouped")
	}
	delete(a, "attributes")
	if variant(mod, a) != "?" {
		t.Fatal("missing roll compared")
	}
	if !outdated(Snapshot{LotChecked: 1}, mod) || outdated(Snapshot{LotChecked: 1, VariantSchema: variantSchema}, mod) {
		t.Fatal("old data migration")
	}
}

func TestDemandUsesSamePackAndIgnoresChartSpan(t *testing.T) {
	s := fixture(anchor)
	// The smaller lots must not appear in the demand count for the larger pack.
	for i, p := range s.Sales {
		if p.Amount == 50 && p.Time == anchor {
			s.Sales[i].Price = 9800
		}
	}
	cfg := defaults()
	cfg.MinROI = 0
	rows := rowsFor(s, itemTest, cfg, anchor)
	for _, r := range rows {
		if r.Pack != 50 {
			continue
		}
		tr := r.Trade
		if tr.Gross != 9955 || tr.RecentSales != 4 || tr.SoldAtTarget != 29 || tr.RecentAtTarget != 3 {
			t.Fatalf("demand %+v", tr)
		}
		if !tr.Qualifies || tr.BuyLimit != 9456 {
			t.Fatalf("limit %+v", tr)
		}
		short, long := detailFor(s, r, anchor, hour), detailFor(s, r, anchor, 7*day)
		if !slices.Equal(short.DayLevels, long.DayLevels) || len(short.DayLevels) != 2 || short.DayLevels[0].Count != 1 || short.DayLevels[1].Recent != 3 {
			t.Fatal("the selected chart period changed the demand")
		}
		return
	}
	t.Fatal("missing row")
}
func TestDesiredNetAndRoiLimit(t *testing.T) {
	c := defaults()
	for _, tc := range []struct {
		net, profit, budget int64
		roi                 float64
		want                int64
	}{
		{10000, 0, 0, 0, 9999}, {10000, 1000, 0, 5, 9000}, {10000, 250, 0, 10, 9090},
		{10000, 250, 5000, 10, 5000}, {2000, 3000, 0, 25, 0}, {-1, 0, 0, 10, 0},
		{11000, 0, 0, 10, 10000}, {300, 10, 0, 50, 200},
	} {
		c.MinProfit = tc.profit
		c.MinROI = tc.roi
		c.Budget = tc.budget
		if actual := buyLimit(tc.net, c); actual != tc.want {
			t.Errorf("%+v => %d", tc, actual)
		}
	}
}
