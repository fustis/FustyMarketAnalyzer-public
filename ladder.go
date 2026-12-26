package main

import (
	"math"
	"sort"
	"strconv"
	"strings"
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
	asks        competingAsks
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
	asks              competingAsks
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
		if sale.Time > now || sale.Variant == "" || sale.Variant == "?" || sale.Amount <= 0 || sale.Price <= 0 {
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
		if sale.Time > now-day {
			g.prices24 = append(g.prices24, sale.Unit())
		}
		if sale.Time > now-7*day {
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
		g.asks.add(lot.Unit())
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
				level.asks = g.asks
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
	Rival       float64 `json:"rival,omitempty"`
	PriceSales  int     `json:"price_sales,omitempty"`
	Median      float64 `json:"median"`
	Pooled      float64 `json:"pooled,omitempty"`
	Basis       string  `json:"basis"`
	Source      string  `json:"source,omitempty"`
	SourceSales int     `json:"source_sales,omitempty"`
	Capped      bool    `json:"capped,omitempty"`
	Sales24     int     `json:"sales_24"`
	Sales7      int     `json:"sales_7"`
	Offers      int     `json:"offers"`
	Ask         float64 `json:"ask"`
}

type ArtifactRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ArtifactOffer is one active artifact lot, not a collapsed minimum ask.
// Up10/Up15 are resale targets after upgrading this lot to that level.
type ArtifactOffer struct {
	Partial       bool         `json:"partial,omitempty"`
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
	Status        string       `json:"status,omitempty"`
	GoneAt        int64        `json:"gone_at,omitempty"`
	NativeAbove24 int          `json:"native_above_24"`
	NativeAbove7  int          `json:"native_above_7"`
	Native        *OfferTarget `json:"native,omitempty"`
	Up10          *OfferTarget `json:"up10,omitempty"`
	Up15          *OfferTarget `json:"up15,omitempty"`
}

func quantile(prices []float64, q float64) float64 {
	if len(prices) == 0 {
		return 0
	}
	values := append([]float64(nil), prices...)
	sort.Float64s(values)
	if q <= 0 {
		return values[0]
	}
	if q >= 1 {
		return values[len(values)-1]
	}
	pos := q * float64(len(values)-1)
	lo := int(math.Floor(pos))
	hi := lo + 1
	if hi >= len(values) {
		return values[lo]
	}
	return values[lo] + (values[hi]-values[lo])*(pos-float64(lo))
}

type rollPriceSample struct {
	prices24, prices7 []float64
}

func artifactVariantAtUpgrade(v string, target int) string {
	parts := strings.Split(v, "·")
	for i, part := range parts {
		p := strings.TrimSpace(part)
		if len(p) > 1 && p[0] == '+' {
			if _, err := strconv.Atoi(p[1:]); err == nil {
				parts[i] = strings.Replace(part, p, "+"+strconv.Itoa(target), 1)
				return strings.Join(parts, "·")
			}
		}
	}
	return ""
}

// buildOfferTarget values one concrete roll. When that roll has completed
// sales it uses them; otherwise it falls back to a conservative lower
// quantile of the pooled level and caps the price by the current cheapest ask.
func buildOfferTarget(level LadderLevel, roll *rollPriceSample, lotUnit float64, native bool) *OfferTarget {
	target := OfferTarget{Sales24: level.Sales24, Sales7: level.Sales7, Offers: level.Offers, Ask: level.Ask}
	target.Rival = level.Ask
	if native {
		target.Rival = level.asks.other(lotUnit)
	}
	if roll != nil && (len(roll.prices24) > 0 || len(roll.prices7) > 0) {
		if len(roll.prices24) > 0 {
			target.Median = median(append([]float64(nil), roll.prices24...))
			target.Basis, target.Source, target.SourceSales = "24ч", "набор", len(roll.prices24)
		} else {
			target.Median = median(append([]float64(nil), roll.prices7...))
			target.Basis, target.Source, target.SourceSales = "7д", "набор", len(roll.prices7)
		}
	} else if level.Sales24 > 0 && safePrice(level.Median24) {
		target.Pooled = level.Median24
		target.Median = quantile(level.prices24, 0.30)
		if !safePrice(target.Median) {
			target.Median = level.Median24
		}
		target.Basis, target.Source, target.SourceSales = "24ч", "рынок", level.Sales24
	} else if level.Sales7 > 0 && safePrice(level.Median7) {
		target.Pooled = level.Median7
		target.Median = quantile(level.prices7, 0.30)
		if !safePrice(target.Median) {
			target.Median = level.Median7
		}
		target.Basis, target.Source, target.SourceSales = "7д", "рынок", level.Sales7
	} else {
		return nil
	}
	// A cap changes the suggested price, not the number of comparable
	// sales behind the calculation. An ask is not a completed sale.
	target.PriceSales = target.SourceSales
	if level.Ask > 0 && level.Ask < target.Median-1e-9 && (!native || level.Ask < lotUnit-1e-9) {
		target.Median, target.Source, target.SourceSales, target.Capped = level.Ask, "выкуп", level.Offers, true
	}
	return &target
}

// buildArtifactOffersForItem values every active lot of one artifact using
// pooled medians for the same rarity and upgrade level. Stale snapshots are
// included but flagged so all artifact types stay visible while they refresh.
func buildArtifactOffersForItem(item Item, s Snapshot, now int64) []ArtifactOffer {
	if item.Cat != "artefact" || s.ID != item.ID {
		return nil
	}
	checked, stale := offerFreshness(s, now)
	ladder := buildArtifactLadder(item, s, now)
	by := make(map[[2]int]LadderLevel, len(ladder.Levels))
	for _, l := range ladder.Levels {
		by[[2]int{l.QualityRank, l.Upgrade}] = l
	}
	rolls := make(map[string]*rollPriceSample)
	for _, sale := range s.Sales {
		if sale.Time > now || sale.Variant == "" || sale.Variant == "?" || sale.Amount <= 0 || sale.Price <= 0 || sale.Time <= now-7*day {
			continue
		}
		if rank, q := artifactQuality(sale.Variant); q == "" || rank < 0 || rank >= len(artifactQualityNames) {
			continue
		}
		r := rolls[sale.Variant]
		if r == nil {
			r = &rollPriceSample{}
			rolls[sale.Variant] = r
		}
		if sale.Time > now-day {
			r.prices24 = append(r.prices24, sale.Unit())
		}
		r.prices7 = append(r.prices7, sale.Unit())
	}
	out := make([]ArtifactOffer, 0, len(s.Lots))
	seq := lotSequence{}
	for _, lot := range s.Lots {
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
		unit := lot.Unit()
		if l, ok := by[[2]int{rank, upgrade}]; ok {
			native = buildOfferTarget(l, rolls[lot.Variant], unit, true)
			above24 = atOrAbove(l.prices24, unit)
			above7 = atOrAbove(l.prices7, unit)
		}
		if upgrade < 10 {
			if l, ok := by[[2]int{rank, 10}]; ok {
				up10 = buildOfferTarget(l, rolls[artifactVariantAtUpgrade(lot.Variant, 10)], unit, false)
			}
		}
		if upgrade < 15 {
			if l, ok := by[[2]int{rank, 15}]; ok {
				up15 = buildOfferTarget(l, rolls[artifactVariantAtUpgrade(lot.Variant, 15)], unit, false)
			}
		}
		out = append(out, ArtifactOffer{
			Key: seq.key(item.ID, lot), Partial: s.LotsPartial,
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
