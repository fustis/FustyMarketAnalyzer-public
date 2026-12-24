package main

import (
	"fmt"
	"sort"
)

type LadderLevel struct {
	Quality     string  `json:"quality"`
	QualityRank int     `json:"quality_rank"`
	Upgrade     int     `json:"upgrade"`
	Sales24     int     `json:"sales_24"`
	Median24    float64 `json:"median_24"`
	Mean24      float64 `json:"mean_24"`
	Sales7      int     `json:"sales_7"`
	Median7     float64 `json:"median_7"`
	Mean7       float64 `json:"mean_7"`
	LastSale    int64   `json:"last_sale"`
	Ask         float64 `json:"ask"`
	Offers      int     `json:"offers"`
	Stock       int64   `json:"stock"`
	prices24    []float64
	prices7     []float64
}

type ArtifactLadder struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Region string        `json:"region"`
	Now    int64         `json:"now"`
	Levels []LadderLevel `json:"levels"`
}

type ladderGroup struct {
	prices24, prices7 []float64
	last              int64
	ask               float64
	offers, stock     int64
}

func priceMean(prices []float64) float64 {
	if len(prices) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range prices {
		sum += p
	}
	return sum / float64(len(prices))
}

// buildArtifactLadder pools sales and current lots by artifact quality and
// upgrade level, ignoring individual rolled attributes. It answers how the
// price changes from +0 to +10/+15 for the same rarity.
func buildArtifactLadder(item Item, s Snapshot, now int64) ArtifactLadder {
	groups := map[[2]int]*ladderGroup{}
	get := func(rank, upgrade int) *ladderGroup {
		key := [2]int{rank, upgrade}
		g := groups[key]
		if g == nil {
			g = &ladderGroup{}
			groups[key] = g
		}
		return g
	}
	for _, sale := range s.Sales {
		if sale.Variant == "" || sale.Variant == "?" || sale.Amount <= 0 || sale.Price <= 0 {
			continue
		}
		rank, quality := artifactQuality(sale.Variant)
		if quality == "" || rank < 0 || rank >= len(artifactQualityNames) {
			continue
		}
		upgrade, ok := artifactUpgrade(sale.Variant)
		if !ok {
			continue
		}
		g := get(rank, upgrade)
		if sale.Time >= now-day {
			g.prices24 = append(g.prices24, sale.Unit())
		}
		if sale.Time >= now-7*day {
			g.prices7 = append(g.prices7, sale.Unit())
		}
		if sale.Time > g.last {
			g.last = sale.Time
		}
	}
	for _, lot := range s.Lots {
		if lot.End <= now || lot.Amount <= 0 || lot.Price <= 0 || lot.Variant == "" || lot.Variant == "?" {
			continue
		}
		rank, quality := artifactQuality(lot.Variant)
		if quality == "" || rank < 0 || rank >= len(artifactQualityNames) {
			continue
		}
		upgrade, ok := artifactUpgrade(lot.Variant)
		if !ok {
			continue
		}
		g := get(rank, upgrade)
		g.offers++
		g.stock += lot.Amount
		unit := lot.Unit()
		if g.ask == 0 || unit < g.ask {
			g.ask = unit
		}
	}
	ranks := map[int]bool{}
	for key := range groups {
		ranks[key[0]] = true
	}
	out := make([]LadderLevel, 0, len(ranks)*16)
	for rank := 0; rank < len(artifactQualityNames); rank++ {
		if !ranks[rank] {
			continue
		}
		for upgrade := 0; upgrade <= 15; upgrade++ {
			level := LadderLevel{Quality: artifactQualityNames[rank], QualityRank: rank, Upgrade: upgrade}
			if g := groups[[2]int{rank, upgrade}]; g != nil {
				level.Sales24 = len(g.prices24)
				level.Median24 = median(g.prices24)
				level.Mean24 = priceMean(g.prices24)
				level.Sales7 = len(g.prices7)
				level.Median7 = median(g.prices7)
				level.Mean7 = priceMean(g.prices7)
				level.LastSale = g.last
				level.Ask = g.ask
				level.Offers = int(g.offers)
				level.Stock = g.stock
				level.prices24 = g.prices24
				level.prices7 = g.prices7
			}
			out = append(out, level)
		}
	}
	return ArtifactLadder{ID: item.ID, Name: item.Name, Now: now, Levels: out}
}

// OfferTarget is the pooled market price of a quality/upgrade level used to
// value one concrete active lot.
type OfferTarget struct {
	Median  float64 `json:"median"`
	Basis   string  `json:"basis"`
	Sales24 int     `json:"sales_24"`
	Sales7  int     `json:"sales_7"`
	Offers  int     `json:"offers"`
	Ask     float64 `json:"ask"`
}

type ArtifactRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ArtifactOffer is one active artifact lot, not a collapsed minimum ask.
// Up10/Up15 are resale targets after upgrading this lot to that level.
type ArtifactOffer struct {
	Key           string       `json:"key"`
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Variant       string       `json:"variant"`
	Quality       string       `json:"quality"`
	QualityRank   int          `json:"quality_rank"`
	Upgrade       int          `json:"upgrade"`
	Amount        int64        `json:"amount"`
	Price         int64        `json:"price"`
	Unit          float64      `json:"unit"`
	Start         int64        `json:"start"`
	End           int64        `json:"end"`
	Checked       int64        `json:"checked"`
	Stale         bool         `json:"stale"`
	NativeAbove24 int          `json:"native_above_24"`
	NativeAbove7  int          `json:"native_above_7"`
	Native        *OfferTarget `json:"native,omitempty"`
	Up10          *OfferTarget `json:"up10,omitempty"`
	Up15          *OfferTarget `json:"up15,omitempty"`
}

func offerTarget(l LadderLevel) *OfferTarget {
	if l.Sales24 > 0 && safePrice(l.Median24) {
		return &OfferTarget{Median: l.Median24, Basis: "24ч", Sales24: l.Sales24, Sales7: l.Sales7, Offers: l.Offers, Ask: l.Ask}
	}
	if l.Sales7 > 0 && safePrice(l.Median7) {
		return &OfferTarget{Median: l.Median7, Basis: "7д", Sales24: l.Sales24, Sales7: l.Sales7, Offers: l.Offers, Ask: l.Ask}
	}
	return nil
}

// buildArtifactOffersForItem values every active lot of one artifact using
// pooled medians for the same rarity and upgrade level. Stale snapshots are
// included but flagged so all artifact types stay visible while they refresh.
func buildArtifactOffersForItem(item Item, s Snapshot, now int64) []ArtifactOffer {
	if item.Cat != "artefact" || s.ID != item.ID {
		return nil
	}
	lotChecked := s.LotChecked
	checked := lotChecked
	if checked == 0 {
		checked = s.Checked
	}
	stale := s.Failure != "" || lotChecked == 0 || now-lotChecked > 20*60
	ladder := buildArtifactLadder(item, s, now)
	by := make(map[[2]int]LadderLevel, len(ladder.Levels))
	for _, l := range ladder.Levels {
		by[[2]int{l.QualityRank, l.Upgrade}] = l
	}
	out := make([]ArtifactOffer, 0, len(s.Lots))
	for i, lot := range s.Lots {
		if lot.End <= now || lot.Price <= 0 || lot.Amount <= 0 || lot.Variant == "" || lot.Variant == "?" {
			continue
		}
		rank, quality := artifactQuality(lot.Variant)
		if quality == "" || rank < 0 || rank >= len(artifactQualityNames) {
			continue
		}
		upgrade, ok := artifactUpgrade(lot.Variant)
		if !ok {
			continue
		}
		var native, up10, up15 *OfferTarget
		above24, above7 := 0, 0
		if l, ok := by[[2]int{rank, upgrade}]; ok {
			native = offerTarget(l)
			unit := lot.Unit()
			for _, price := range l.prices24 {
				if price >= unit-1e-9 {
					above24++
				}
			}
			for _, price := range l.prices7 {
				if price >= unit-1e-9 {
					above7++
				}
			}
		}
		if upgrade < 10 {
			if l, ok := by[[2]int{rank, 10}]; ok {
				up10 = offerTarget(l)
			}
		}
		if upgrade < 15 {
			if l, ok := by[[2]int{rank, 15}]; ok {
				up15 = offerTarget(l)
			}
		}
		out = append(out, ArtifactOffer{
			Key:           fmt.Sprintf("%s|%s|%d|%d|%d|%d|%d", item.ID, lot.Variant, lot.Start, lot.End, lot.Amount, lot.Price, i),
			ID:            item.ID,
			Name:          item.Name,
			Variant:       lot.Variant,
			Quality:       quality,
			QualityRank:   rank,
			Upgrade:       upgrade,
			Amount:        lot.Amount,
			Price:         lot.Price,
			Unit:          lot.Unit(),
			Start:         lot.Start,
			End:           lot.End,
			Checked:       checked,
			Stale:         stale,
			NativeAbove24: above24,
			NativeAbove7:  above7,
			Native:        native,
			Up10:          up10,
			Up15:          up15,
		})
	}
	return out
}

func buildArtifactOffers(items map[string]Item, snaps []Snapshot, now int64) []ArtifactOffer {
	var out []ArtifactOffer
	for _, s := range snaps {
		it, ok := items[s.ID]
		if !ok || it.Cat != "artefact" {
			continue
		}
		out = append(out, buildArtifactOffersForItem(it, s, now)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.QualityRank != b.QualityRank {
			return a.QualityRank < b.QualityRank
		}
		if a.Upgrade != b.Upgrade {
			return a.Upgrade < b.Upgrade
		}
		if a.Price != b.Price {
			return a.Price < b.Price
		}
		return a.Key < b.Key
	})
	return out
}
