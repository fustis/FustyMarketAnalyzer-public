package main

import (
	"math"
	"math/bits"
	"strings"
)

// All ceilings are totals for the selected pack. Only RivalTotal describes
// a different pack (RivalAmount). Never add a predicted rise to a ceiling.
type ExitLimits struct {
	RivalTotal  int64 `json:"rival_total"`
	RivalAmount int64 `json:"rival_amount"`
	RivalEnd    int64 `json:"rival_end"`
	OtherRoll   bool  `json:"other_roll,omitempty"`
	BookMax     int64 `json:"book_max"`
	SalesMax    int64 `json:"sales_max"`
	RecentMax   int64 `json:"recent_max,omitempty"`
	MaxGross    int64 `json:"max_gross"`
	OwnMax      int64 `json:"own_max"`
}

const maxSafePrice = 1<<53 - 1

// Only competition can cross pack boundaries. For artifacts of the same
// quality and upgrade use cheaper rolls as a defensive cap, never as sales.
func competitionGroup(cat, variant string) string {
	if cat == "artefact" {
		if _, ok := artifactUpgrade(variant); ok {
			if _, q := artifactQuality(variant); q != "" {
				v, _, _ := strings.Cut(variant, " · Набор ")
				return v
			}
		}
	}
	return variant
}

type askPair struct{ first, second Lot }

func cheaper(a, b Lot) bool {
	if b.Amount == 0 {
		return true
	}
	ah, al := bits.Mul64(uint64(a.Price), uint64(b.Amount))
	bh, bl := bits.Mul64(uint64(b.Price), uint64(a.Amount))
	return ah < bh || ah == bh && (al < bl || al == bl && a.End < b.End)
}

func (p *askPair) add(l Lot) {
	if cheaper(l, p.first) {
		p.second, p.first = p.first, l
	} else if cheaper(l, p.second) {
		p.second = l
	}
}

func (p askPair) other(bought Lot) Lot {
	if p.first == bought {
		return p.second
	}
	return p.first
}

func competition(s Snapshot, cat string, now int64) map[string]askPair {
	out := map[string]askPair{}
	for _, l := range s.Lots {
		if l.End <= now || l.Price < 1 || l.Amount < 1 || l.Variant == "?" {
			continue
		}
		key := competitionGroup(cat, l.Variant)
		pair := out[key]
		pair.add(l)
		out[key] = pair
	}
	return out
}

// Compare exact unit prices. Remove the step before scaling and round down
// only once for the whole stack. Large cross-products must not wrap.
func undercut(l Lot, qty, step int64) int64 {
	if l.Price <= 0 || l.Amount <= 0 || qty <= 0 || step < 1 || step > l.Price/l.Amount {
		return 0
	}
	diff := l.Price - step*l.Amount
	hi, lo := bits.Mul64(uint64(diff), uint64(qty))
	if hi >= uint64(l.Amount) {
		return maxSafePrice
	}
	price, _ := bits.Div64(hi, lo, uint64(l.Amount))
	return int64(min(price, uint64(maxSafePrice)))
}

func packFloor(unit float64, qty int64) int64 {
	total := unit * float64(qty)
	if qty <= 0 || !safePrice(total) || total > maxSafePrice {
		return 0
	}
	return int64(math.Floor(total + 1e-8))
}

// These are completed transactions, newest first, for precisely this pack.
// A short drop may not yet be visible in the full-day median.
func shortSaleCap(prices []Sale, now int64) int64 {
	recent := partition(prices, now-2*hour, now)
	if len(recent) < 3 {
		return 0
	}
	total := func(p []Sale) int64 {
		a := make([]float64, len(p))
		for i, s := range p {
			a[i] = float64(s.Price)
		}
		return int64(math.Floor(median(a)))
	}
	v := total(recent)
	if len(recent) > 5 {
		v = min(v, total(recent[:5]))
	}
	return v
}

func exitLimits(ask Lot, pair askPair, prices []Sale, ref float64, trend Trend, cfg Config, now int64) *ExitLimits {
	rival := pair.other(ask)
	x := &ExitLimits{
		RivalTotal: rival.Price, RivalAmount: rival.Amount, RivalEnd: rival.End,
		OtherRoll: rival.Amount > 0 && rival.Variant != ask.Variant,
		BookMax:   undercut(rival, ask.Amount, cfg.Step),
		SalesMax:  packFloor(ref, ask.Amount),
		RecentMax: shortSaleCap(prices, now),
	}
	if x.RecentMax > 0 {
		x.SalesMax = min(x.SalesMax, x.RecentMax)
	}
	if trend.Direction == "down" {
		x.SalesMax = min(x.SalesMax, packFloor(trend.Target, ask.Amount))
	}
	x.MaxGross = min(x.SalesMax, x.BookMax)
	x.OwnMax = min(x.SalesMax, undercut(pair.first, ask.Amount, cfg.Step))
	return x
}

func riskBuyLimit(net, stressGross int64, cfg Config) int64 {
	if stressGross <= 0 {
		return 0
	}
	return max(int64(0), min(buyLimit(net, cfg), stressGross-feeOn(stressGross, cfg.Fee, cfg.Extra)-1))
}
