package main

import (
	"sort"
)

// ItemOffer is one active non-artifact lot valued against sales of the same
// item, variant and pack size. The target is the same-point resale price.
type ItemOffer struct {
	Key         string      `json:"key"`
	RowKey      string      `json:"row_key"`
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Cat         string      `json:"cat"`
	Variant     string      `json:"variant"`
	Quality     string      `json:"quality,omitempty"`
	QualityRank int         `json:"quality_rank"`
	Amount      int64       `json:"amount"`
	Price       int64       `json:"price"`
	Unit        float64     `json:"unit"`
	Start       int64       `json:"start"`
	End         int64       `json:"end"`
	Checked     int64       `json:"checked"`
	Stale       bool        `json:"stale"`
	Partial     bool        `json:"partial,omitempty"`
	Above24     int         `json:"above_24"`
	Above7      int         `json:"above_7"`
	Target      OfferTarget `json:"target"`
}

type ItemRef struct {
	Pooled  *OfferTarget `json:"pooled,omitempty"`
	Checked int64        `json:"checked,omitempty"`
	Stale   bool         `json:"stale,omitempty"`
	Partial bool         `json:"partial,omitempty"`
	Read    int64        `json:"read,omitempty"`
	Total   int64        `json:"total,omitempty"`
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Cat     string       `json:"cat"`
}

type itemOfferGroup struct {
	prices24, prices7 []float64
	target            OfferTarget
}

func (g *itemOfferGroup) addSale(s Sale, now int64) {
	if s.Time <= now-7*day || s.Time > now || s.Price <= 0 || s.Amount <= 0 || s.Variant == "?" {
		return
	}
	g.prices7 = append(g.prices7, s.Unit())
	if s.Time > now-day {
		g.prices24 = append(g.prices24, s.Unit())
	}
}

func (g *itemOfferGroup) price() {
	t := &g.target
	t.Sales24, t.Sales7 = len(g.prices24), len(g.prices7)
	// median sorts in place. The same ordered prices are reused to count
	// demand for every lot, including gifts with thousands of sales.
	m24, m7 := median(g.prices24), median(g.prices7)
	switch {
	case t.Sales24 >= 3 && safePrice(m24):
		t.Median, t.Basis = m24, "24ч"
	case t.Sales7 >= 3 && safePrice(m7):
		t.Median, t.Basis = m7, "7д"
	}
}

func atOrAbove(sorted []float64, unit float64) int {
	return len(sorted) - sort.SearchFloat64s(sorted, unit-1e-9)
}

func buildItemOffersForItem(item Item, s Snapshot, cfg Config, now int64) []ItemOffer {
	out, _ := buildItemReport(item, s, cfg, now)
	return out
}

func buildItemReport(item Item, s Snapshot, _ Config, now int64) ([]ItemOffer, *OfferTarget) {
	if item.Cat == "" || item.Cat == "artefact" || s.ID != item.ID {
		return nil, nil
	}
	checked, stale := offerFreshness(s, now)
	gift := isTrackedGift(item.ID)
	if !gift && len(s.Lots) == 0 {
		return nil, nil
	}
	groups := make(map[string]*itemOfferGroup)
	get := func(variant string, amount int64) *itemOfferGroup {
		key := ""
		if !gift {
			key = bucket(variant, amount)
		}
		if groups[key] == nil {
			groups[key] = &itemOfferGroup{}
		}
		return groups[key]
	}
	// Gift medians are per unit across all packs. Competing asks and
	// navigation to the auction still use the actual variant and pack.
	competitors := map[string]competingAsks{}
	valid := func(l Lot) bool { return l.End > now && l.Price > 0 && l.Amount > 0 && l.Variant != "?" }
	for _, l := range s.Lots {
		if !valid(l) {
			continue
		}
		g := get(l.Variant, l.Amount)
		g.target.Offers++
		if g.target.Ask == 0 || l.Unit() < g.target.Ask {
			g.target.Ask = l.Unit()
		}
		k := bucket(l.Variant, l.Amount)
		asks := competitors[k]
		asks.add(l.Unit())
		competitors[k] = asks
	}
	for _, sale := range s.Sales {
		if sale.Time <= now-7*day || sale.Time > now {
			continue
		}
		if gift {
			get("", 0).addSale(sale, now)
			continue
		}
		if g := groups[bucket(sale.Variant, sale.Amount)]; g != nil {
			g.addSale(sale, now)
		}
	}
	for _, g := range groups {
		g.price()
	}
	var pooled *OfferTarget
	if gift {
		pooled = &get("", 0).target
	}
	out := make([]ItemOffer, 0, len(s.Lots))
	seq := lotSequence{}
	for _, lot := range s.Lots {
		if !valid(lot) {
			continue
		}
		g := get(lot.Variant, lot.Amount)
		unit := lot.Unit()
		rank, quality := -1, ""
		if r, q := artifactQuality(lot.Variant); q != "" && r >= 0 {
			rank, quality = r, q
		}
		key := bucket(lot.Variant, lot.Amount)
		target := g.target
		target.Rival = competitors[key].other(unit)
		out = append(out, ItemOffer{
			Key: seq.key(item.ID, lot), RowKey: keyFor(item.ID, key), ID: item.ID, Name: item.Name, Cat: item.Cat,
			Variant: lot.Variant, Quality: quality, QualityRank: rank, Amount: lot.Amount, Price: lot.Price,
			Unit: unit, Start: lot.Start, End: lot.End, Checked: checked, Stale: stale, Partial: s.LotsPartial,
			Above24: atOrAbove(g.prices24, unit), Above7: atOrAbove(g.prices7, unit), Target: target,
		})
	}
	return out, pooled
}

func sortItemOffers(out []ItemOffer) {
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Cat != b.Cat {
			return a.Cat < b.Cat
		}
		if a.Variant != b.Variant {
			return a.Variant < b.Variant
		}
		if a.Amount != b.Amount {
			return a.Amount < b.Amount
		}
		if a.Price != b.Price {
			return a.Price < b.Price
		}
		return a.Key < b.Key
	})
}

func buildItemOffers(items map[string]Item, snaps []Snapshot, cfg Config, now int64) []ItemOffer {
	var out []ItemOffer
	for _, s := range snaps {
		if it, ok := items[s.ID]; ok {
			out = append(out, buildItemOffersForItem(it, s, cfg, now)...)
		}
	}
	sortItemOffers(out)
	return out
}
