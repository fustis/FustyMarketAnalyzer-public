package main

import (
	"testing"
	"time"
)

func TestMarketHourAndNightAcrossMidnight(t *testing.T) {
	// Moscow is UTC+03. A single night continues through midnight.
	start := time.Date(2026, time.December, 20, 5, 0, 0, 0, time.UTC).Unix()
	for _, tc := range []struct {
		offset int64
		light  bool
		delta  int64
	}{
		{-1, false, -1}, {0, true, 0}, {14*hour - 1, true, 0}, {14 * hour, false, 0},
		{16 * hour, false, 0}, {24*hour - 1, false, 0}, {24 * hour, true, 1},
	} {
		got := start + tc.offset
		if daytime(marketHour(got)) != tc.light || marketDate(got)-marketDate(start) != tc.delta {
			t.Fatalf("offset %d: hour %d, date %d", tc.offset, marketHour(got), marketDate(got))
		}
	}
}

func TestDayNightCostsAndSessions(t *testing.T) {
	now := time.Date(2026, time.December, 22, 4, 0, 0, 0, time.UTC).Unix()
	cfg := defaults()
	cfg.Step = 2
	cfg.Extra = 11
	cfg.MinProfit = 100
	cfg.MinROI = 20
	cfg.Budget = 1030
	var p []Sale
	for i := range 2 {
		// 07:00 MSK and 16:00 of the previous date are part of the same cycle.
		p = append(p, history(now-int64(i)*day, 10, 140, 5, 60, "xy")...)
		p = append(p, history(now-int64(i)*day-15*hour, 10, 100, 6, 60, "xy")...)
	}
	p = append(p, Sale{Time: now - 7*day, Amount: 10, Price: 100000, Variant: "xy"})
	ask := Lot{Amount: 10, Variant: "xy", Price: 1001}
	c := dayNightStats(p, ask, cfg, now, now-2*day)
	if !c.Enough || !c.Partial || c.Day.Count != 12 || c.Night.Count != 10 || c.Day.Volume != 120 || c.Day.Median != 100 || c.Night.Median != 140 || c.BuyPeriod != "day" || c.Matches != 2 || c.Paired != 2 || !near(c.Spread, 40) {
		t.Fatalf("wrong comparison: %+v", c)
	}
	// 140*10 - 2*10 = 1380. Fee 69 plus 11 extra, net 1300.
	if c.Gross != 1380 || c.Fee != 80 || c.TypicalGain != 300 || c.Gain != 299 || c.BuyLimit != 1030 || !c.MeetsGoal || !near(c.ROI, 100*299.0/1001) {
		t.Fatalf("bad whole-pack calculation: %+v", c)
	}
	cfg.Budget = 0
	cfg.MinROI = 40
	c = dayNightStats(p, ask, cfg, now, 0)
	if c.BuyLimit != 928 || c.MeetsGoal {
		t.Fatalf("ROI not enforced: %+v", c)
	}
}

func TestDayNightHandlesMissingFlatAndSmallSamples(t *testing.T) {
	now := time.Date(2026, time.December, 22, 4, 0, 0, 0, time.UTC).Unix()
	ask := Lot{Amount: 1, Price: 100}
	night := history(now, 1, 100, 6, 60, "")
	light := history(now-12*hour, 1, 150, 6, 60, "")
	for _, p := range [][]Sale{nil, night, light, append(night, light[:4]...)} {
		c := dayNightStats(p, ask, defaults(), now, 0)
		if c.Enough || c.BuyLimit != 0 || c.MeetsGoal || c.Gross != 0 {
			t.Fatalf("invented a comparison: %+v", c)
		}
	}
	c := dayNightStats(append(night, light...), ask, defaults(), now, 0)
	if c.BuyPeriod != "night" || c.Day.Median != 150 || c.Night.Median != 100 || c.Paired != 1 || c.Matches != 1 {
		t.Fatalf("reversed prices: %+v", c)
	}
	same := append(night, history(now-12*hour, 1, 100, 6, 60, "")...)
	flat := dayNightStats(same, ask, defaults(), now, 0)
	if !flat.Enough || flat.BuyPeriod != "" || flat.MeetsGoal || flat.Spread != 0 {
		t.Fatal("flat period generated opportunity")
	}
}

func TestDayNightWholeHistoryForExactPackAndVariant(t *testing.T) {
	now := time.Date(2026, time.December, 22, 4, 0, 0, 0, time.UTC).Unix()
	s := fixture(now)
	s.Sales = append(history(now, 1, 100, 300, 1, ""), history(now-6*hour, 1, 300, 12, 1800, "")...)
	s.Sales = append(s.Sales, history(now-10*hour, 1, 200, 30, 120, "")...)
	s.Sales = append(s.Sales, history(now-10*hour, 1, 90000, 140, 60, "high")...)
	s.Sales = append(s.Sales, history(now-10*hour, 50, 5000, 100, 60, "")...)
	s.Lots = book(now, 1, "", 90, 100, 110)
	s.normalize(now)
	rows := rowsFor(s, itemTest, defaults(), now)
	if len(rows) != 1 {
		t.Fatalf("rows %d", len(rows))
	}
	d := detailFor(s, rows[0], now, hour)
	if len(d.Sales) != 200 || d.Row.DayNight.Day.Median != 200 || d.Row.DayNight.Night.Median != 100 {
		t.Fatalf("chart cutoff or cross-variant mix: %+v", d.Row.DayNight)
	}
	var count int
	for _, slot := range d.Hourly {
		count += slot.Count
	}
	if count != 342 || d.Hourly[21].Count != 3 || d.Hourly[20].Count != 31 || d.Hourly[20].Median != 200 || d.Hourly[8].Count != 0 || d.Hourly[8].Median != 0 {
		t.Fatalf("hourly totals %d %+v", count, d.Hourly)
	}
}
