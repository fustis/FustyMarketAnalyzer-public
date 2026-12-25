package main

import (
	"fmt"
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
	Above24     int         `json:"above_24"`
	Above7      int         `json:"above_7"`
	Target      OfferTarget `json:"target"`
}

type ItemRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Cat  string `json:"cat"`
}

type itemOfferGroup struct {
	sales  []Sale
	lots   []Lot
	target OfferTarget
}

func buildItemOffersForItem(item Item, s Snapshot, _ Config, now int64) []ItemOffer {
	if item.Cat == "" || item.Cat == "artefact" || s.ID != item.ID {
		return nil
	}
	lotChecked := s.LotChecked
	checked := lotChecked
	if checked == 0 {
		checked = s.Checked
	}
	stale := s.Failure != "" || lotChecked == 0 || now-lotChecked > 20*60
	gift := isTrackedGift(item.ID)
	groups := make(map[string]*itemOfferGroup)
	if gift {
		valid := make([]Sale, 0, len(s.Sales))
		for _, x := range s.Sales {
			if x.Variant != "?" && x.Amount > 0 && x.Price > 0 {
				valid = append(valid, x)
			}
		}
		p24 := partition(valid, now-day, now)
		p7 := partition(valid, now-7*day, now)
		st24, st7 := statistics(p24), statistics(p7)
		target := OfferTarget{Sales24: st24.Count, Sales7: st7.Count}
		switch {
		case st24.Count >= 3 && safePrice(st24.Median):
			target.Median, target.Basis = st24.Median, "24ч"
		case st7.Count >= 3 && safePrice(st7.Median):
			target.Median, target.Basis = st7.Median, "7д"
		}
		groups[""] = &itemOfferGroup{sales: valid, target: target}
	} else {
		for key, sales := range saleGroups(s.Sales) {
			p24 := partition(sales, now-day, now)
			p7 := partition(sales, now-7*day, now)
			st24, st7 := statistics(p24), statistics(p7)
			target := OfferTarget{Sales24: st24.Count, Sales7: st7.Count}
			switch {
			case st24.Count >= 3 && safePrice(st24.Median):
				target.Median, target.Basis = st24.Median, "24ч"
			case st7.Count >= 3 && safePrice(st7.Median):
				target.Median, target.Basis = st7.Median, "7д"
			}
			groups[key] = &itemOfferGroup{sales: sales, target: target}
		}
	}
	for _, lot := range s.Lots {
		if lot.End <= now || lot.Price <= 0 || lot.Amount <= 0 || lot.Variant == "?" {
			continue
		}
		key := bucket(lot.Variant, lot.Amount)
		if gift {
			key = ""
		}
		g := groups[key]
		if g == nil {
			g = &itemOfferGroup{}
			groups[key] = g
		}
		g.lots = append(g.lots, lot)
		if g.target.Ask == 0 || lot.Unit() < g.target.Ask {
			g.target.Ask = lot.Unit()
		}
	}
	if len(groups) == 0 {
		return nil
	}
	for _, g := range groups {
		g.target.Offers = len(g.lots)
	}
	out := make([]ItemOffer, 0, len(s.Lots))
	for i, lot := range s.Lots {
		if lot.End <= now || lot.Price <= 0 || lot.Amount <= 0 || lot.Variant == "?" {
			continue
		}
		key := bucket(lot.Variant, lot.Amount)
		if gift {
			key = ""
		}
		g := groups[key]
		if g == nil || len(g.lots) == 0 {
			continue
		}
		unit := lot.Unit()
		above24, above7 := 0, 0
		for _, sale := range partition(g.sales, now-day, now) {
			if sale.Unit() >= unit-1e-9 {
				above24++
			}
		}
		for _, sale := range partition(g.sales, now-7*day, now) {
			if sale.Unit() >= unit-1e-9 {
				above7++
			}
		}
		rank, quality := -1, ""
		if r, q := artifactQuality(lot.Variant); q != "" && r >= 0 {
			rank, quality = r, q
		}
		out = append(out, ItemOffer{
			Key:         fmt.Sprintf("%s|%s|%d|%d|%d|%d|%d", item.ID, lot.Variant, lot.Start, lot.End, lot.Amount, lot.Price, i),
			RowKey:      keyFor(item.ID, key),
			ID:          item.ID,
			Name:        item.Name,
			Cat:         item.Cat,
			Variant:     lot.Variant,
			Quality:     quality,
			QualityRank: rank,
			Amount:      lot.Amount,
			Price:       lot.Price,
			Unit:        unit,
			Start:       lot.Start,
			End:         lot.End,
			Checked:     checked,
			Stale:       stale,
			Above24:     above24,
			Above7:      above7,
			Target:      g.target,
		})
	}
	return out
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
