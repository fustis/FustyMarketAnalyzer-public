package main

import (
	"database/sql"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// Optional, offline model check on a copy of the user's database.
// Report aggregates only. There are no calls to EXBO, the bot or the
// collector. Predictions use only the sales available at each cutoff.
func TestForecastReplay(t *testing.T) {
	name := os.Getenv("FMA_EVALUATE_DB")
	if name == "" {
		t.Skip("set FMA_EVALUATE_DB to a local SQLite snapshot")
	}
	path, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	cfg := defaults()
	if region := os.Getenv("FMA_EVALUATE_REGION"); region != "" {
		cfg.Region = region
	}
	if !cfg.valid() {
		t.Fatal("invalid region")
	}
	_, items := catalog(cfg.Region)
	type score struct {
		errors          []float64
		model, baseline float64
		hits            int
	}
	var all, verified score
	candidates, missing := 0, 0
	err = (&Storage{db: db}).all(cfg.Region, func(s Snapshot) {
		if _, ok := items[s.ID]; !ok || len(s.Sales) < 32 || s.HistoryAsOf == 0 {
			return
		}
		for _, p := range saleGroups(s.Sales) {
			if len(p) < 32 {
				continue
			}
			// Six hours is the longest horizon. Disjoint outcomes, no peeking
			// at a later sale when assessing liquidity or building a forecast.
			end := s.HistoryAsOf
			for at := end - 6*hour; at >= end-72*hour && at >= s.HistoryFrom+1800; at -= 6 * hour {
				if ok, _, _ := liquidity(p, cfg, at); !ok {
					continue
				}
				pred := forecast(p, s.HistoryFrom, at)
				if pred.Direction != "up" && pred.Direction != "down" {
					continue
				}
				candidates++
				actual := statistics(partition(p, at, at+pred.Window))
				if actual.Count < 8 || !safePrice(actual.Median) {
					missing++
					continue
				}
				abs := 100 * math.Abs(pred.Target/actual.Median-1)
				for _, g := range []*score{&all, &verified} {
					if g == &verified && pred.Trials < 4 {
						continue
					}
					g.errors = append(g.errors, abs)
					g.model += abs
					g.baseline += 100 * math.Abs(pred.Latest/actual.Median-1)
					if (pred.Target-pred.Latest)*(actual.Median-pred.Latest) > 0 {
						g.hits++
					}
				}
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("directional estimates %d, insufficient outcomes %d", candidates, missing)
	for i, g := range []*score{&all, &verified} {
		n := float64(len(g.errors))
		if n == 0 {
			continue
		}
		t.Logf("%s: n=%.0f direction=%.2f%% MAPE=%.3f%% median=%.3f%% unchanged=%.3f%%",
			[]string{"all", "4+ prior checks"}[i], n, 100*float64(g.hits)/n, g.model/n, median(g.errors), g.baseline/n)
	}
	if len(all.errors) == 0 {
		t.Skip("no mature signals in this snapshot")
	}
}
