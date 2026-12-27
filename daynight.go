package main

import "math"

// A market day starts at 08:00 Moscow time. The night following that day
// includes 00:00–07:59 on the next calendar date. Use the same zone even
// when the desktop has travelled or the collector runs on a UTC host.
const (
	marketOffset   = 3 * hour
	marketMorning  = 8
	marketEvening  = 22
	comparisonSpan = 7 * day
	minPeriodSales = 5
)

type PeriodSales struct {
	Count  int
	Volume int64
	Median float64 // per unit, derived from completed trades of one pack/variant
	Last   int64
}

// A watch price is for a future cheaper listing. All currently visible
// lots, including today's cheapest one, still compete with that purchase.
type WatchPrice struct {
	Buy        int64 `json:"buy"`
	Sell       int64 `json:"sell"`
	Gain       int64 `json:"gain"`
	StressGain int64 `json:"stress_gain"`
	Matches    int   `json:"matches"`
}

type DayNight struct {
	Watch                                                      *WatchPrice `json:",omitempty"`
	PlanBuy, PlanGain                                          int64
	ForwardPairs, NetWins                                      int
	TimingOK, Capped                                           bool
	Day, Night                                                 PeriodSales
	Partial, Enough                                            bool
	BuyPeriod                                                  string
	Spread                                                     float64 // percentage difference relative to the cheaper median
	Paired, Matches                                            int
	Cost, TypicalCost, Gross, Fee, Gain, BuyLimit, TypicalGain int64 // per pack
	ROI                                                        float64
	MeetsGoal                                                  bool
}

func marketHour(t int64) int   { return int((t + marketOffset) % day / hour) }
func daytime(h int) bool       { return h >= marketMorning && h < marketEvening }
func marketDate(t int64) int64 { return (t + marketOffset - marketMorning*hour) / day }

func periodSales(p []Sale) PeriodSales {
	st := statistics(p)
	var last int64
	if len(p) > 0 {
		last = p[0].Time
	}
	return PeriodSales{Count: st.Count, Volume: st.Volume, Median: st.Median, Last: last}
}

// Never estimate a missing time slot. Use the whole matching history, not
// the last 200 records displayed by the sales table or a chart bucket.
func hourlySales(p []Sale, now int64) [24]PeriodSales {
	var buckets [24][]Sale
	for _, s := range partition(p, now-comparisonSpan, now) {
		h := marketHour(s.Time)
		buckets[h] = append(buckets[h], s)
	}
	var out [24]PeriodSales
	for h, sales := range buckets {
		out[h] = periodSales(sales)
	}
	return out
}

func dayNightStats(p []Sale, ask Lot, cfg Config, now, historyFrom int64) DayNight {
	window := partition(p, now-comparisonSpan, now)
	type cycle struct{ light, dark []float64 }
	cycles := make(map[int64]*cycle, 8)
	var light, dark []Sale
	for _, s := range window {
		if s.Amount <= 0 || s.Price <= 0 || s.Amount != ask.Amount || s.Variant != ask.Variant {
			continue
		}
		date := marketDate(s.Time)
		part := cycles[date]
		if part == nil {
			part = &cycle{}
			cycles[date] = part
		}
		if daytime(marketHour(s.Time)) {
			light = append(light, s)
			part.light = append(part.light, s.Unit())
		} else {
			dark = append(dark, s)
			part.dark = append(part.dark, s.Unit())
		}
	}
	out := DayNight{Day: periodSales(light), Night: periodSales(dark), Partial: historyFrom > now-comparisonSpan, Cost: ask.Price}
	if out.Day.Count == 0 || out.Night.Count == 0 {
		return out
	}
	out.Enough = min(out.Day.Count, out.Night.Count) >= minPeriodSales
	low, high := out.Day.Median, out.Night.Median
	if low == high {
		return out
	}
	out.BuyPeriod = "day"
	if low > high {
		out.BuyPeriod = "night"
		low, high = high, low
	}
	out.Spread = 100 * (high/low - 1)
	// Report how often the same ordering was seen within a single cycle.
	// A long upward trend alone does not demonstrate a day/night effect.
	for date, part := range cycles {
		// In the night-to-day direction only the following morning can
		// realise the spread. Keep the descriptive same-day count separate.
		buy, sell := part.light, part.dark
		if out.BuyPeriod == "night" {
			buy, sell = part.dark, nil
			if next := cycles[date+1]; next != nil {
				sell = next.light
			}
		}
		if len(buy) >= 3 && len(sell) >= 3 {
			out.ForwardPairs++
			gross := packFloor(median(sell)-float64(cfg.Step), ask.Amount)
			cost := int64(math.Ceil(median(buy)*float64(ask.Amount) - 1e-8))
			if gross > 0 && gross-feeOn(gross, cfg.Fee, cfg.Extra) > cost {
				out.NetWins++
			}
		}
		if min(len(part.light), len(part.dark)) < 3 {
			continue
		}
		out.Paired++
		d, n := median(part.light), median(part.dark)
		if d < n && out.BuyPeriod == "day" || n < d && out.BuyPeriod == "night" {
			out.Matches++
		}
	}
	if !out.Enough || ask.Amount <= 0 || ask.Price <= 0 {
		return out
	}
	// Historical spread. Live rows apply the current book and risk caps below.
	qty := float64(ask.Amount)
	gross := math.Floor((high-float64(cfg.Step))*qty + 1e-8)
	typical := math.Ceil(low*qty - 1e-8)
	if gross < 1 || gross > 1<<53-1 || typical > 1<<53-1 {
		return out
	}
	out.TypicalCost = int64(typical)
	out.Gross = int64(gross)
	out.reprice(cfg)
	return out
}

func (d *DayNight) reprice(cfg Config) {
	d.Fee = feeOn(d.Gross, cfg.Fee, cfg.Extra)
	net := d.Gross - d.Fee
	d.TypicalGain = net - d.TypicalCost
	d.Gain = net - d.Cost
	d.ROI = 100 * float64(d.Gain) / float64(d.Cost)
	d.BuyLimit = buyLimit(net, cfg)
	d.MeetsGoal = d.Cost > 0 && d.Cost <= d.BuyLimit
}

// Show the timing separately from the price of today's first lot. There
// must be a repeated after-fee edge in chronological buy/sell pairs.
func (d *DayNight) applyLimits(r *Row, prices []Sale, cfg Config, now int64) {
	if !d.Enough || d.Gross <= 0 || d.Cost <= 0 {
		return
	}
	if r.Exit == nil || r.Exit.MaxGross <= 0 {
		d.Capped = true
		d.MeetsGoal = false
		d.Gross, d.Fee, d.Gain, d.TypicalGain, d.ROI, d.BuyLimit = 0, 0, 0, 0, 0, 0
		return
	}
	d.Capped = d.Gross > r.Exit.MaxGross
	d.Gross = min(d.Gross, r.Exit.MaxGross)
	d.reprice(cfg)
	d.MeetsGoal = false
	if r.Trade == nil || r.PartialLots || r.Stale || r.QuoteUntil <= now+60 {
		return
	}
	d.BuyLimit = riskBuyLimit(d.Gross-d.Fee, min(d.Gross, r.Trade.StressGross), cfg)
	d.TimingOK = d.NetWins >= 2 && 2*d.NetWins > d.ForwardPairs && d.TypicalGain > 0 && d.BuyLimit > 0 &&
		r.Trade.SoldAtTarget >= 3 && r.Trade.RecentMoments >= 2 && r.Trade.ConfirmedUntil > now
	if !d.TimingOK {
		return
	}
	d.PlanBuy = min(d.BuyLimit, packFloor(min(d.Day.Median, d.Night.Median), r.Pack))
	d.PlanGain = d.Gross - d.Fee - d.PlanBuy
	d.MeetsGoal = d.Cost <= d.PlanBuy
	if !r.Trade.Best {
		d.Watch = d.watchPrice(r, prices, cfg, now)
	}
}

// Count pairs with an actual transaction at each limit in chronological
// order. This measures historical feasibility, not the chance of a fill.
func (d DayNight) watchPrice(r *Row, prices []Sale, cfg Config, now int64) *WatchPrice {
	sell := min(d.Gross, r.Exit.OwnMax)
	if sell < 1 {
		return nil
	}
	net := sell - feeOn(sell, cfg.Fee, cfg.Extra)
	stress := min(sell, r.Trade.StressGross)
	// For a price that has not appeared yet, require the user's full
	// target even at the lower quartile, rather than a one-ruble buffer.
	buy := min(d.PlanBuy, buyLimit(stress-feeOn(stress, cfg.Fee, cfg.Extra), cfg))
	if buy < 1 || buy >= d.Cost || net <= d.TypicalCost {
		return nil
	}
	w := &WatchPrice{Buy: buy, Sell: sell, Gain: net - buy, StressGain: stress - feeOn(stress, cfg.Fee, cfg.Extra) - buy}
	type slot struct {
		entries, exits int
		low, high      bool
	}
	cycles := map[int64]*slot{}
	for _, x := range partition(prices, now-comparisonSpan, now) {
		if x.Variant != r.Variant || x.Amount != r.Pack || x.Price <= 0 {
			continue
		}
		date := marketDate(x.Time)
		daySale := daytime(marketHour(x.Time))
		if d.BuyPeriod == "night" && daySale {
			date--
		}
		c := cycles[date]
		if c == nil {
			c = &slot{}
			cycles[date] = c
		}
		if daySale == (d.BuyPeriod == "day") {
			c.entries++
			c.low = c.low || x.Price <= buy
		} else {
			c.exits++
			c.high = c.high || x.Price >= sell
		}
	}
	for _, c := range cycles {
		if c.entries >= 3 && c.exits >= 3 && c.low && c.high {
			w.Matches++
		}
	}
	if w.Matches < 2 {
		return nil
	}
	return w
}
