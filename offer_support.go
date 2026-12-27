package main

import (
	"math"
	"sort"
)

// Raw item and upgrade screens can show thousands of lots. Calculate the
// evidence once per exact pack/roll, independently of configurable fees
// and step, so changes to the settings can't leave stale fee calculations
// in the per-item cache.
type SaleSupport struct {
	Gross  int64 `json:"gross"`
	Stress int64 `json:"stress"`
	Until  int64 `json:"until"`
}

func supports(s Snapshot, now int64) map[string]*SaleSupport {
	groups := map[string][]Sale{}
	for _, sale := range s.Sales {
		if sale.Time <= now-day || sale.Time > now || sale.Amount <= 0 || sale.Price <= 0 || sale.Variant == "?" {
			continue
		}
		k := bucket(sale.Variant, sale.Amount)
		groups[k] = append(groups[k], sale)
	}
	out := make(map[string]*SaleSupport)
	for key, p := range groups {
		if len(p) < 3 {
			continue
		}
		// The cache may receive an unnormalised snapshot after import.
		sort.SliceStable(p, func(i, j int) bool { return p[i].Time > p[j].Time })
		if p[1].Time <= now-2*hour {
			continue
		}
		totals := make([]float64, 0, len(p))
		for _, x := range p {
			totals = append(totals, float64(x.Price))
		}
		g := int64(math.Floor(median(totals)))
		if recent := shortSaleCap(p, now); recent > 0 {
			g = min(g, recent)
		}
		if g <= 0 || g > maxSafePrice {
			continue
		}
		t := Trade{Gross: g}
		t.checkDemand(p, now)
		if t.SoldAtTarget < 3 || t.RecentMoments < 2 || t.ConfirmedUntil <= now {
			continue
		}
		out[key] = &SaleSupport{Gross: g, Stress: min(g, int64(math.Floor(quantile(totals, .25)))), Until: t.ConfirmedUntil}
	}
	return out
}

func (t *OfferTarget) limit(asks askPair, support *SaleSupport, bought Lot) {
	if t == nil {
		return
	}
	t.Support = support
	rival := asks.other(bought)
	if rival.Amount > 0 {
		t.Rival = rival.Unit()
		t.RivalTotal, t.RivalAmount, t.RivalEnd = rival.Price, rival.Amount, rival.End
	}
}
