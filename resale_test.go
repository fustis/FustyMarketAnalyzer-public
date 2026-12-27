package main

import (
	"math"
	"testing"
)

func TestBestUsesThePackAndRealRival(t *testing.T) {
	cfg := defaults()
	cfg.Extra = 37
	best := func(s Snapshot) Row {
		t.Helper()
		for _, r := range rowsFor(s, itemTest, cfg, anchor) {
			if r.Pack == 50 {
				return r
			}
		}
		t.Fatal("missing pack")
		return Row{}
	}
	s := fixture(anchor)
	r := best(s)
	tr := r.Trade
	if tr == nil || !tr.Best || tr.Gross != 9955 || tr.Cost != 8000 || tr.Fee != 535 || tr.Gain != 1420 || tr.StressGross != 9955 || tr.StressGain != 1420 || tr.BuyLimit != 8563 || tr.SoldAtTarget != 30 || tr.RecentAtTarget != 4 {
		t.Fatalf("step, fees, demand or quantities: %+v", tr)
	}
	s.Lots = append(s.Lots, book(anchor, 50, "", 8000)...)
	s.normalize(anchor)
	if tie := best(s).Trade; tie == nil || tie.Best || tie.Gain >= 0 || tie.Gross != 7950 {
		t.Fatalf("ignored tied competitor: %+v", tie)
	}
	s = fixture(anchor)
	s.LotsPartial = true
	if best(s).Trade.Best {
		t.Fatal("incomplete order book")
	}
	s = fixture(anchor)
	for i, l := range s.Lots {
		if l.Price == 10005 {
			s.Lots[i].End = anchor + 60
		}
	}
	if p := best(s); p.Trade.Best || p.QuoteUntil != anchor+60 {
		t.Fatal("ignored expiring second lot")
	}
	s = fixture(anchor)
	for i, v := range s.Sales {
		if v.Amount == 50 && v.Time > anchor-2*hour {
			s.Sales[i].Price = 9000
		}
	}
	if p := best(s).Trade; p.Best || p.Gross != 9000 || p.SoldAtTarget != 30 || p.RecentAtTarget != 4 || p.Gain != 513 {
		t.Fatalf("ignored the recent decline: %+v", p)
	}
	s = fixture(anchor)
	for i, v := range s.Sales {
		if v.Amount == 50 && v.Time > anchor-5*hour {
			s.Sales[i].Price = 7700
		}
	}
	if p := best(s).Trade; p.StressGross != 7700 || p.StressGain != -722 {
		t.Fatalf("lower quartile test: %+v", p)
	}
	cfg.Budget = 7999
	if best(fixture(anchor)).Trade != nil {
		t.Fatal("over budget")
	}
}

func TestGrowthScenarioAndExportKeepNetValues(t *testing.T) {
	cfg := defaults()
	cfg.Extra = 37
	cfg.Budget = 8050
	ask := book(anchor, 50, "", 8000)[0]
	r := Row{ID: itemTest.ID, Pack: 50, Exit: &ExitLimits{MaxGross: 9955, BookMax: 9955, RivalTotal: 10005, RivalAmount: 50}, QuoteUntil: anchor + 360, Trend: Trend{Direction: "up", Target: 221.75, MedianError: 2.5, Rebound: 41}, Trade: &Trade{Gross: 9955, Cost: 8000, Gain: 1420, Qualifies: true, SoldAtTarget: 4, RecentAtTarget: 2, RecentMoments: 2, ConfirmedUntil: anchor + 360}}
	r.DayNight.Day.Count = 8
	r.DayNight.Day.Median = 211
	assessResale(&r, ask, history(anchor, 50, 200, 4, 1800, ""), cfg, anchor)
	p := r.Scenario
	if p == nil || !p.Capped || p.Gross != 9955 || p.Fee != 535 || p.Gain != 1420 || !p.MeetsGoal || p.BuyLimit != 8050 || !near(p.ROI, 17.75) {
		t.Fatalf("growth at pack level: %+v", p)
	}
	out := buildLatest(State{Rows: []Row{r}, Config: cfg}, anchor).Items[0]
	if out.Scenario == nil || out.Scenario.Gain != p.Gain || !out.Scenario.Capped || out.Exit == nil || out.Exit.RivalTotal != 10005 || out.Trade.ConfirmedUntil != anchor+360 || !out.Trade.Best || out.Trade.StressGain != 1420 || out.DayNight == nil || out.DayNight.Day != 211 || out.Trend.MedianError != 2.5 || out.Trend.Rebound != 41 || out.QuoteUntil != r.QuoteUntil {
		t.Fatalf("cloud fields lost: %+v", out)
	}
	for _, x := range []Row{{Stale: true, Trend: r.Trend}, {Trend: Trend{Direction: "down", Target: 209}}, {Trend: Trend{Direction: "up", Target: math.NaN()}}} {
		assessResale(&x, ask, nil, cfg, anchor)
		if x.Scenario != nil {
			t.Fatal("invalid growth scenario")
		}
	}
}

func TestCalibratedForecastOnlyUsesClosedWindows(t *testing.T) {
	swings := make([]int64, 23)
	for k := range swings {
		swings[k] = 100 + int64(k%2)*14
	}
	p := timeline(swings...)
	from := anchor - int64(len(swings))*6*hour
	f := forecast(p, from, anchor)
	if f.Direction != "up" || f.Trials < 4 || f.Rebound <= 100.0/3 || f.Rebound > 80 || f.MedianError <= 0 || f.ModelError >= f.BaselineError || f.Projected > 20 {
		t.Fatalf("failed to adapt to a repeating dip: %+v", f)
	}
	future := append(history(anchor+6*hour, 1, 10000, 18, 600, ""), p...)
	if after := forecast(future, from, anchor); after != f {
		t.Fatalf("future prices changed historical estimates: %+v", after)
	}
	if !near(reboundFraction([]float64{2}), 1.0/3) || reboundFraction([]float64{-1, -1, -1}) != .12 || reboundFraction([]float64{2, 2, 2, 2}) != .8 {
		t.Fatal("not enough shrinkage or bound missing")
	}
}
func TestRecentQuarterCanConfirmOrCancelReversal(t *testing.T) {
	makeSeries := func(price int64, count int) Trend {
		p := history(anchor, 1, price, count, 60, "")
		p = append(p, history(anchor-2*hour, 1, 90, 14, 600, "")...)
		for i := 1; i <= 4; i++ {
			p = append(p, history(anchor-int64(i)*6*hour, 1, 100, 10, 600, "")...)
		}
		return forecast(p, anchor-30*hour, anchor)
	}
	thin, normal := makeSeries(98, 7), makeSeries(90, 8)
	if thin.Target <= normal.Target || thin.Target >= 98 || thin.LatestShift <= 0 || thin.WeightedShift <= 0 || !near(normal.Target, 90+10.0/3) {
		t.Fatalf("recent medians ignored or extrapolated: %+v", thin)
	}
	if confirm := makeSeries(98, 8); confirm.Direction != "up" || confirm.Target <= thin.Target || confirm.Target > 98 {
		t.Fatalf("ignored recent trades: %+v", confirm)
	}
	if cancel := makeSeries(80, 8); cancel.Direction != "none" || cancel.Projected != 0 || cancel.Target != 90 {
		t.Fatalf("false reversal: %+v", cancel)
	}
	if over := makeSeries(110, 8); over.Target != 100 {
		t.Fatalf("went beyond baseline: %+v", over)
	}
}
