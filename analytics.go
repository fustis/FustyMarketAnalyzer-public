package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

func median(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	sort.Float64s(nums)
	n := len(nums)
	return (nums[(n-1)/2] + nums[n/2]) / 2
}
func statistics(prices []Sale) (s Stats) {
	pts := make([]float64, 0, len(prices))
	sum := 0.0
	for _, p := range prices {
		if p.Amount <= 0 || p.Price <= 0 {
			continue
		}
		sum += float64(p.Price)
		s.Volume += p.Amount
		pts = append(pts, p.Unit())
	}
	s.Count = len(pts)
	if s.Volume > 0 {
		s.Mean = sum / float64(s.Volume)
		s.Median = median(pts)
		s.Min = pts[0]
		s.Max = pts[len(pts)-1]
	}
	return
}
func partition(prices []Sale, from, until int64) []Sale {
	// Stored newest first. Both boundaries of successive windows never overlap.
	a := sort.Search(len(prices), func(i int) bool { return prices[i].Time <= until })
	b := sort.Search(len(prices), func(i int) bool { return prices[i].Time <= from })
	if b < a {
		return nil
	}
	return prices[a:b]
}
func liquidity(prices []Sale, cfg Config, now int64) (ok, burst bool, hours int) {
	p := partition(prices, now-day, now)
	if len(p) < cfg.Sales || now-p[0].Time > int64(cfg.FreshHours)*hour {
		return false, false, 0
	}
	h := map[int64]bool{}
	minutes := map[int64]bool{}
	veryRecent := 0
	for _, x := range p {
		h[(now-x.Time)/hour] = true
		if now-x.Time < 2*hour {
			veryRecent++
			minutes[x.Time/60] = true
		}
	}
	hours = len(h)
	// High turnover can push a full day out of the first page within minutes.
	burst = hours < cfg.Hours && veryRecent >= 4*cfg.Sales && len(minutes) >= max(10, cfg.Hours*2)
	return hours >= cfg.Hours || burst, burst, hours
}

// Historical demand is always measured for one exact stack and variant.
// The competing price ceiling considers all comparable active sizes.
func bucket(v string, amount int64) string {
	return v + "#" + strconv.FormatInt(amount, 10)
}
func saleGroups(ss []Sale) map[string][]Sale {
	groups := map[string][]Sale{}
	for _, s := range ss {
		if s.Variant != "?" && s.Amount > 0 && s.Price > 0 {
			k := bucket(s.Variant, s.Amount)
			groups[k] = append(groups[k], s)
		}
	}
	return groups
}
func qualified(ss []Sale, cfg Config, now int64) bool {
	for _, g := range saleGroups(ss) {
		if ok, _, _ := liquidity(g, cfg, now); ok {
			return true
		}
	}
	return false
}
func makeSeries(p []Sale, from, to, interval int64) []Point {
	out := []Point{}
	if to <= from || interval <= 0 {
		return out
	}
	for t := from; t < to; t += interval {
		last := min(t+interval, to)
		a := statistics(partition(p, t, last))
		if a.Count > 0 {
			out = append(out, Point{Time: t + (last-t)/2, Volume: a.Volume, Mean: a.Mean, Median: a.Median, Count: a.Count, Min: a.Min, Max: a.Max})
		}
	}
	return out
}

// Desktop settings use basis points. Split the whole amount into blocks
// before multiplication to preserve exact rounding even for large totals.
func feeOn(total int64, percent float64, extra int64) int64 {
	points := int64(math.Round(percent * 100))
	if total >= 0 && math.Abs(percent*100-float64(points)) < 1e-8 {
		return total/10000*points + (total%10000*points+9999)/10000 + extra
	}
	return int64(math.Ceil(float64(total)*percent/100-1e-8)) + extra
}

// Maximal whole-lot cost that meets the chosen return and net-profit
// requirements. Even the zero setting asks for a positive gain.
func buyLimit(net int64, cfg Config) int64 {
	if net <= 0 {
		return 0
	}
	profitBound := net - max(int64(1), cfg.MinProfit)
	points := int64(math.Round(cfg.MinROI * 100))
	factor := 10000 + points
	roiBound := net/factor*10000 + (net%factor)*10000/factor
	if math.Abs(cfg.MinROI*100-float64(points)) >= 1e-8 {
		roiBound = int64(math.Floor(float64(net)/(1+cfg.MinROI/100) + 1e-8))
	}
	limit := max(int64(0), min(profitBound, roiBound))
	if cfg.Budget > 0 {
		limit = min(limit, cfg.Budget)
	}
	return limit
}
func saleLevels(prices []Sale, now int64) []SaleLevel {
	by := make(map[int64]SaleLevel)
	for _, p := range partition(prices, now-day, now) {
		x := by[p.Price]
		x.Total = p.Price
		x.Count++
		if p.Time > now-2*hour {
			x.Recent++
		}
		by[p.Price] = x
	}
	levels := make([]SaleLevel, 0, len(by))
	for _, x := range by {
		levels = append(levels, x)
	}
	sort.Slice(levels, func(i, j int) bool { return levels[i].Total < levels[j].Total })
	return levels
}
func (t *Trade) checkDemand(prices []Sale, now int64) {
	if t == nil {
		return
	}
	var last int64
	for _, p := range partition(prices, now-day, now) {
		if p.Time > now-2*hour {
			t.RecentSales++
		}
		if p.Price < t.Gross {
			continue
		}
		t.SoldAtTarget++
		if t.SoldAtTarget == 3 && (t.ConfirmedUntil == 0 || p.Time+day < t.ConfirmedUntil) {
			t.ConfirmedUntil = p.Time + day
		}
		if p.Time > now-2*hour {
			t.RecentAtTarget++
			if p.Time != last {
				t.RecentMoments++
				last = p.Time
				if t.RecentMoments == 2 && (t.ConfirmedUntil == 0 || p.Time+2*hour < t.ConfirmedUntil) {
					t.ConfirmedUntil = p.Time + 2*hour
				}
			}
		}
	}
}
func flip(lots []Lot, ref float64, vol int64, cfg Config) (*Trade, string) {
	if len(lots) < 2 || !safePrice(ref) {
		return nil, "Недостаточно цен для сравнения"
	}
	return flipWithLimit(lots, min(undercut(lots[1], lots[0].Amount, cfg.Step), packFloor(ref, lots[0].Amount)), vol, cfg)
}
func flipWithLimit(lots []Lot, gross, vol int64, cfg Config) (*Trade, string) {
	if len(lots) < 2 {
		return nil, "Недостаточно цен для сравнения"
	}
	first, second := lots[0], lots[1]
	qty := first.Amount
	if first.Price <= 0 || second.Price <= 0 || qty <= 0 || qty != second.Amount || first.Variant != second.Variant {
		return nil, "Лоты несопоставимы"
	}
	if gross < 1 || gross > maxSafePrice || first.Price > maxSafePrice {
		return nil, "Нет положительной цены выхода"
	}
	target := float64(gross) / float64(qty)
	if qty > vol {
		return nil, "Объём пачки выше подтверждённого объёма продаж"
	}
	if cfg.Budget > 0 && first.Price > cfg.Budget {
		return nil, "Стоимость лота выше заданного бюджета"
	}
	fee := feeOn(gross, cfg.Fee, cfg.Extra)
	gain := gross - fee - first.Price
	t := &Trade{Qty: qty, Cost: first.Price, Resell: target, Gross: gross, Fee: fee, Gain: gain, ROI: 100 * float64(gain) / float64(first.Price), Start: first.Start, End: first.End}
	t.BreakEven = math.Ceil(float64(first.Price+cfg.Extra)/(1-cfg.Fee/100)-1e-8) / float64(qty)
	t.BuyLimit = buyLimit(gross-fee, cfg)
	t.Qualifies = first.Price <= t.BuyLimit
	if gain <= 0 {
		return t, "Выкуп не окупается после комиссии"
	}
	if !t.Qualifies {
		return t, "Доход ниже выбранного порога"
	}
	return t, ""
}

// Compare the most recent window with the four preceding windows pooled.
// Only sales at or before "at" are available to each comparison.
type sample struct {
	latestShift, weightedShift          float64
	short                               bool
	latest, reference, move, projection float64
	tailAdjustment                      float64
	recent, earlier                     int
}

func dispersion(s []Sale, center float64) float64 {
	d := make([]float64, 0, len(s))
	for _, x := range s {
		d = append(d, math.Abs(x.Unit()-center))
	}
	return median(d) / center
}

// The newest few trades and the time-weighted median react at different
// speeds. Bound each shift independently so a single thin price level
// cannot make the projection jump. Shorter windows use the same rule.
func recentShifts(prices []Sale, at, w int64, center float64) (float64, float64, bool) {
	if len(prices) < 8 || !safePrice(center) || w <= 0 {
		return 0, 0, false
	}
	type tick struct{ price, weight float64 }
	ticks := make([]tick, len(prices))
	var sum float64
	for i, s := range prices {
		ticks[i] = tick{s.Unit(), math.Exp2(-8 * float64(at-s.Time) / float64(w))}
		sum += ticks[i].weight
	}
	sort.Slice(ticks, func(i, j int) bool { return ticks[i].price < ticks[j].price })
	if ticks[0].price == ticks[len(ticks)-1].price {
		return 0, 0, false
	}
	newest := statistics(prices[:5]).Median
	weighted := center
	half := sum / 2
	for _, v := range ticks {
		half -= v.weight
		if half <= 0 {
			weighted = v.price
			break
		}
	}
	move := func(p float64) float64 { return min(20.0, max(-20.0, 100*(p/center-1))) }
	return move(newest), move(weighted), true
}

func compare(p []Sale, at, w int64) (sample, bool) {
	var v sample
	recent := partition(p, at-w, at)
	base := partition(p, at-5*w, at-w)
	if len(recent) < 8 || len(base) < 16 || at-recent[0].Time > w/2 || base[len(base)-1].Time > at-2*w {
		return v, false
	}
	v.latest = statistics(recent).Median
	v.reference = statistics(base).Median
	if !safePrice(v.latest) || !safePrice(v.reference) || dispersion(recent, v.latest) > .2 || dispersion(base, v.reference) > .25 {
		return sample{}, false
	}
	v.recent = len(recent)
	v.earlier = len(base)
	v.move = 100 * (v.latest/v.reference - 1)
	// A partial return to the historical median is a scenario, not a probability.
	if math.Abs(v.move) >= 2.5 && math.Abs(v.move) <= 40 {
		v.latestShift, v.weightedShift, v.short = recentShifts(recent, at, w, v.latest)
		v.projection = math.Max(-20, math.Min(20, 100*(v.reference/v.latest-1)/3))
		// In a busy market a six-hour median can lag far behind the last
		// trades. Use half the most recent quarter's deviation, with the
		// same dispersion and sample guards as the main window.
		tail := partition(recent, at-w/4, at)
		if len(tail) >= 8 {
			center := statistics(tail).Median
			if safePrice(center) && dispersion(tail, center) <= .2 {
				v.tailAdjustment = max(-10.0, min(10.0, 50*(center/v.latest-1)))
			}
		}
	}
	return v, true
}

// Calibrate only on completed, earlier windows of the same direction. Keep
// four observations' worth of weight on the original one-third rule. The
// median limits the effect of rare anomalous trades in thin markets.
func reboundFraction(samples []float64) float64 {
	n := len(samples)
	if n < 2 {
		return 1.0 / 3
	}
	typical := median(samples)
	return max(.12, min(.80, (4.0/3+float64(n)*typical)/float64(n+4)))
}

func reboundPrice(v sample, fraction float64) float64 {
	gap := 100 * (v.reference/v.latest - 1)
	change := gap*fraction + v.tailAdjustment
	// Give equal weight to the bounded historical estimate, the newest
	// five trades, and the time-weighted centre. If both fast estimates
	// still move away from the reference, withhold the reversal.
	if v.short {
		base := max(min(0.0, gap), min(max(0.0, gap), change))
		base = max(-20.0, min(20.0, base))
		change = (base + v.latestShift + v.weightedShift) / 3
		if v.latestShift*gap < 0 && v.weightedShift*gap < 0 {
			return 0
		}
		if math.Abs(change) < 1 {
			return 0
		}
	}
	// A continuation may cancel a reversal. Never flip its direction,
	// extrapolate beyond the historical price or move over 20 percent.
	if gap > 0 {
		return max(0.0, min(20.0, gap, change))
	}
	return min(0.0, max(-20.0, gap, change))
}

func forecast(p []Sale, from, now int64) Trend {
	t := Trend{Direction: "none", Why: "Мало свежих продаж или цены слишком сильно различаются."}
	for _, w := range []int64{6 * hour, 3 * hour, hour, 1800, 900, 300} {
		if from > now-5*w {
			continue
		}
		v, ok := compare(p, now, w)
		if !ok {
			continue
		}
		t.Window = w
		t.Reference = v.reference
		t.Latest = v.latest
		t.Change = v.move
		t.Previous = v.earlier
		t.Recent = v.recent
		t.Direction = "flat"
		t.Target = v.latest
		t.Why = "Медианы близки, выраженного движения нет."
		if v.projection == 0 {
			if math.Abs(v.move) > 40 {
				t.Direction = "none"
				t.Why = "Резкий скачок цены. Сценарий возврата к обычной цене ненадёжен."
			}
			return t
		}
		// Closed, non-overlapping outcome windows. Replay the same rule with no
		// future data at each anchor. Compare to simply keeping the last median.
		earliest := max(max(from, now-30*day)+5*w, now-120*w)
		first := now - ((now-earliest)/w)*w
		var corrections, errors []float64
		for anchor := first; anchor <= now-w; anchor += w {
			h, valid := compare(p, anchor, w)
			if !valid || h.projection*v.projection <= 0 {
				continue
			}
			actual := statistics(partition(p, anchor, anchor+w))
			if actual.Count < 8 || !safePrice(actual.Median) {
				continue
			}
			projected := reboundPrice(h, reboundFraction(corrections))
			// The just-observed price is unavailable to its own prediction.
			corrections = append(corrections, max(-1.0, min(2.0, (actual.Median-h.latest)/(h.reference-h.latest))))
			if projected == 0 {
				continue
			}
			t.Trials++
			pred := h.latest * (1 + projected/100)
			err := 100 * math.Abs(pred/actual.Median-1)
			errors = append(errors, err)
			t.ModelError += err
			t.BaselineError += 100 * math.Abs(h.latest/actual.Median-1)
			if (actual.Median-h.latest)*h.projection > 0 {
				t.Hits++
			}
		}
		if t.Trials > 0 {
			t.MedianError = median(errors)
			t.ModelError /= float64(t.Trials)
			t.BaselineError /= float64(t.Trials)
		}
		if t.Trials >= 4 && (t.Hits*2 <= t.Trials || t.ModelError >= t.BaselineError) {
			t.Direction = "none"
			t.Why = "В похожих периодах направление совпало не чаще половины раз или ошибка оказалась не меньше, чем при неизменной цене."
			return t
		}
		t.Rebound = 100 * reboundFraction(corrections)
		t.LatestShift, t.WeightedShift = v.latestShift, v.weightedShift
		t.Projected = reboundPrice(v, t.Rebound/100)
		if t.Projected == 0 {
			t.Direction = "none"
			t.Why = "Последние сделки не подтверждают разворот или ожидаемое изменение меньше 1%."
			return t
		}
		t.Target = v.latest * (1 + t.Projected/100)
		t.Direction = "up"
		if t.Projected < 0 {
			t.Direction = "down"
		}
		t.Why = fmt.Sprintf("Последняя медиана отличается от обычной на %+.1f%%. Базовая доля возврата к обычной цене %.0f%%.", v.move, t.Rebound)
		if v.short {
			t.Why += fmt.Sprintf(" Учтены 5 последних сделок (%+.1f%%) и медиана с большим весом свежих продаж (%+.1f%%).", v.latestShift, v.weightedShift)
		}
		if math.Abs(v.tailAdjustment) >= .05 {
			t.Why += " Учтены сделки последней четверти периода."
		}
		if t.Trials < 4 {
			t.Why += " Пока мало проверок на истории. Это предварительная оценка."
		}
		return t
	}
	return t
}
func rowsFor(s Snapshot, item Item, cfg Config, now int64) []Row {
	out := []Row{}
	if s.LotChecked == 0 || len(s.Lots) == 0 {
		return out
	}
	book := competition(s, item.Cat, now)
	by := map[string][]Lot{}
	for _, l := range s.Lots {
		if l.Variant != "?" && l.End > now && l.Price > 0 && l.Amount > 0 {
			k := bucket(l.Variant, l.Amount)
			by[k] = append(by[k], l)
		}
	}
	for v, p := range saleGroups(s.Sales) {
		lots := by[v]
		if len(lots) < cfg.Buyouts {
			continue
		}
		ok, burst, hours := liquidity(p, cfg, now)
		if !ok {
			continue
		}
		start := now - day
		prices := partition(p, start, now)
		stats := statistics(prices)
		r := Row{ID: item.ID, Name: item.Name, Cat: item.Cat, Key: keyFor(item.ID, v), Variant: p[0].Variant, Pack: p[0].Amount,
			Checked: s.Checked, LotChecked: s.LotChecked, HistoryAsOf: s.HistoryAsOf, LotsAsOf: s.LotsAsOf, Changed: s.Changes[v], Next: s.Next, LotDue: s.LotDue, Last: prices[0].Time,
			Partial: s.HistoryFrom > start, PartialLots: s.LotsPartial, TotalLots: s.TotalLots, ReadLots: s.ReadLots, ActiveBurst: burst,
			Hours: hours, Sales: stats.Count, Volume: stats.Volume, Mean: stats.Mean, Median: stats.Median, Min: stats.Min, Max: stats.Max, Offers: len(lots), Ask: lots[0].Unit()}
		if item.Cat == "artefact" {
			r.QualityRank, r.Quality = artifactQuality(p[0].Variant)
		}
		for _, l := range lots {
			r.Stock += l.Amount
			r.LastLot = max(r.LastLot, l.Start)
		}
		r.QuoteUntil = lots[0].End
		if len(lots) > 1 {
			r.QuoteUntil = min(r.QuoteUntil, lots[1].End)
		}
		r.Stale = now-s.LotsAsOf > staleFeedAfter || now-s.HistoryAsOf > staleFeedAfter || s.Failure != ""
		if !r.Stale {
			r.DayNight = dayNightStats(p, lots[0], cfg, now, s.HistoryFrom)
			r.Trend = forecast(p, s.HistoryFrom, now)
			r.Exit = exitLimits(lots[0], book[competitionGroup(item.Cat, r.Variant)], prices, stats.Median, r.Trend, cfg, now)
			if r.Exit.RivalEnd > 0 {
				r.QuoteUntil = min(r.QuoteUntil, r.Exit.RivalEnd)
			}
			r.Trade, r.Reason = flipWithLimit(lots, r.Exit.MaxGross, r.Volume, cfg)
			r.Trade.checkDemand(prices, now)
			assessResale(&r, lots[0], prices, cfg, now)
			r.DayNight.applyLimits(&r, p, cfg, now)
		} else {
			r.Reason = "Снимок устарел, нужна свежая проверка"
			r.Trend = Trend{Direction: "none", Why: r.Reason}
		}
		// Fixed count groups, avoiding interpolation over long gaps.
		n := min(len(prices), 144)
		part := (n + 23) / 24
		for i := n; i > 0; i -= part {
			r.Chart = append(r.Chart, statistics(prices[max(0, i-part):i]).Median)
		}
		if len(r.Chart) >= 2 {
			r.Change = 100 * (r.Chart[len(r.Chart)-1]/r.Chart[0] - 1)
		}
		out = append(out, r)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Key < out[b].Key })
	return out
}
func detailFor(s Snapshot, r Row, now, span int64) Detail {
	p := saleGroups(s.Sales)[bucket(r.Variant, r.Pack)]
	prices := partition(p, now-span, now)
	var lots []Lot
	for _, l := range s.Lots {
		if l.Variant == r.Variant && l.Amount == r.Pack && l.End > now && l.Price > 0 {
			lots = append(lots, l)
		}
	}
	step := max(int64(60), span/90)
	if len(prices) > 0 {
		step = max(30, min(step, (now-prices[len(prices)-1].Time)/50))
	}
	d := Detail{Row: r, DayLevels: saleLevels(p, now), Stats: statistics(prices), Partial: s.HistoryFrom > now-span, Points: makeSeries(prices, now-span, now, step),
		Offers: lots, Sales: prices[:min(len(prices), 200)], HistoryIssue: s.HistoryIssue, LotsIssue: s.LotsIssue, HistoryFrom: s.HistoryFrom, TotalHistory: s.TotalHistory, Stored: int64(len(p))}
	d.Hourly = hourlySales(p, now)
	d.Daily = dailyPrices(p, now, 14)
	today := mskDayStart(now)
	weekAgo := today - 7*day
	for _, dp := range d.Daily {
		if dp.Day == weekAgo && dp.Sales > 0 && safePrice(dp.Median) {
			d.WeekAgoMedian = dp.Median
			d.WeekAgoSales = dp.Sales
			if safePrice(r.Median) {
				d.WeekChangePct = 100 * (r.Median/dp.Median - 1)
			}
			break
		}
	}
	return d
}

const mskOffset int64 = 3 * hour

func mskDayStart(t int64) int64 {
	x := t + mskOffset
	return x - ((x%day)+day)%day - mskOffset
}

// dailyPrices returns a fixed calendar of MSK days (oldest first), including
// days without sales so the UI can show gaps instead of connecting far dates.
func dailyPrices(p []Sale, now int64, days int) []DailyPrice {
	if days <= 0 {
		return nil
	}
	today := mskDayStart(now)
	start := today - int64(days-1)*day
	buckets := make([][]Sale, days)
	for _, s := range p {
		if s.Time < start || s.Time >= today+day {
			continue
		}
		idx := int((mskDayStart(s.Time) - start) / day)
		if idx >= 0 && idx < days {
			buckets[idx] = append(buckets[idx], s)
		}
	}
	out := make([]DailyPrice, days)
	for i, group := range buckets {
		dp := DailyPrice{Day: start + int64(i)*day}
		if len(group) > 0 {
			st := statistics(group)
			dp.Sales = st.Count
			dp.Volume = st.Volume
			dp.Mean = st.Mean
			dp.Median = st.Median
			dp.Min = st.Min
			dp.Max = st.Max
		}
		out[i] = dp
	}
	return out
}
