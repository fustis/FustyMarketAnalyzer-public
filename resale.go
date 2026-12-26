package main

import "math"

// A longer-horizon sale is a separate calculation: the competitor currently
// listed may be gone. Neither the immediate flip nor its ranking relies on
// appreciation. Never apply the per-lot expense once per unit.
type ResaleScenario struct {
	Cost, Gross, Fee, Gain, BuyLimit int64
	ROI                              float64
	MeetsGoal                        bool
}

func assessResale(r *Row, ask Lot, prices []Sale, cfg Config, now int64) {
	if r.Stale || ask.Price < 1 || ask.Amount < 1 || ask.End <= now {
		return
	}
	if t := r.Trade; t != nil && len(prices) > 0 {
		totals := make([]float64, 0, len(prices))
		for _, x := range prices {
			if x.Variant == ask.Variant && x.Amount == ask.Amount && x.Time > now-day && x.Time <= now && x.Price > 0 {
				totals = append(totals, float64(x.Price))
			}
		}
		if len(totals) > 0 {
			t.StressGross = min(t.Gross, int64(math.Floor(quantile(totals, .25))))
			t.StressGain = t.StressGross - feeOn(t.StressGross, cfg.Fee, cfg.Extra) - t.Cost
			t.Best = t.Qualifies && t.Gain > 0 && !r.PartialLots && r.QuoteUntil > now+60 &&
				t.SoldAtTarget >= 3 && t.RecentAtTarget >= 1
		}
	}
	if r.Trend.Direction != "up" || !safePrice(r.Trend.Target) {
		return
	}
	gross := math.Floor((r.Trend.Target-float64(cfg.Step))*float64(ask.Amount) + 1e-8)
	if gross < 1 || gross > 1<<53-1 {
		return
	}
	s := &ResaleScenario{Cost: ask.Price, Gross: int64(gross)}
	s.Fee = feeOn(s.Gross, cfg.Fee, cfg.Extra)
	s.Gain = s.Gross - s.Fee - s.Cost
	s.ROI = 100 * float64(s.Gain) / float64(s.Cost)
	s.BuyLimit = buyLimit(s.Gross-s.Fee, cfg)
	s.MeetsGoal = s.Cost <= s.BuyLimit
	r.Scenario = s
}
