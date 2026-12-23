package main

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
	last               int64
	ask                float64
	offers, stock      int64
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
			}
			out = append(out, level)
		}
	}
	return ArtifactLadder{ID: item.ID, Name: item.Name, Now: now, Levels: out}
}
