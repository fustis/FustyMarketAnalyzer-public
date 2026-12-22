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

type DayNight struct {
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
	for _, part := range cycles {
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
	// A deferred sale is a distinct scenario from the immediate flip. Future
	// competing asks are unknown. Subtract the configured step per unit.
	qty := float64(ask.Amount)
	gross := math.Floor((high-float64(cfg.Step))*qty + 1e-8)
	typical := math.Ceil(low*qty - 1e-8)
	if gross < 1 || gross > 1<<53-1 || typical > 1<<53-1 {
		return out
	}
	out.TypicalCost = int64(typical)
	out.Gross = int64(gross)
	out.Fee = feeOn(out.Gross, cfg.Fee, cfg.Extra)
	net := out.Gross - out.Fee
	out.TypicalGain = net - out.TypicalCost
	out.Gain = net - ask.Price
	out.ROI = 100 * float64(out.Gain) / float64(ask.Price)
	out.BuyLimit = buyLimit(net, cfg)
	out.MeetsGoal = ask.Price <= out.BuyLimit
	return out
}
