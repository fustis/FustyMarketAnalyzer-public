package main

import "math"

// A forecast may reduce an exit, never lift it past today's book or
// evidence from actual purchases. Charge flat expenses once per lot.
type ResaleScenario struct {
	Cost, Gross, Fee, Gain, BuyLimit int64
	ROI                              float64
	MeetsGoal, Capped                bool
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
			t.BuyLimit = riskBuyLimit(t.Gross-feeOn(t.Gross, cfg.Fee, cfg.Extra), t.StressGross, cfg)
			t.Qualifies = t.Qualifies && t.Cost <= t.BuyLimit
			if t.StressGain <= 0 && t.Gain > 0 {
				r.Reason = "При снижении до нижней четверти цен прибыль исчезнет"
			}
			t.Best = t.Qualifies && t.Gain > 0 && t.StressGain > 0 && !r.PartialLots && r.QuoteUntil > now+60 &&
				t.SoldAtTarget >= 3 && t.RecentMoments >= 2 && t.ConfirmedUntil > now
		}
	}
	if r.Trend.Direction != "up" || !safePrice(r.Trend.Target) || r.Exit == nil || r.Exit.MaxGross <= 0 || r.Trade == nil {
		return
	}
	gross := math.Floor((r.Trend.Target-float64(cfg.Step))*float64(ask.Amount) + 1e-8)
	if gross < 1 || gross > 1<<53-1 {
		return
	}
	s := &ResaleScenario{Cost: ask.Price, Gross: min(int64(gross), r.Exit.MaxGross), Capped: int64(gross) > r.Exit.MaxGross}
	s.Fee = feeOn(s.Gross, cfg.Fee, cfg.Extra)
	s.Gain = s.Gross - s.Fee - s.Cost
	s.ROI = 100 * float64(s.Gain) / float64(s.Cost)
	s.BuyLimit = riskBuyLimit(s.Gross-s.Fee, min(s.Gross, r.Trade.StressGross), cfg)
	s.MeetsGoal = r.Trade.Best && s.Cost <= s.BuyLimit
	r.Scenario = s
}
