package main

import "testing"

func TestArtifactUpgradeParse(t *testing.T) {
	for _, tc := range []struct {
		variant string
		level   int
		ok      bool
	}{
		{"Кач. 3 · +15 · Набор abc", 15, true},
		{"Кач. 2 · +0", 0, true},
		{"Кач. 2 · +10 · Набор abc", 10, true},
		{"Кач. 2", 0, false},
		{"?", 0, false},
	} {
		level, ok := artifactUpgrade(tc.variant)
		if level != tc.level || ok != tc.ok {
			t.Fatalf("artifactUpgrade(%q) = (%d, %v), want (%d, %v)", tc.variant, level, ok, tc.level, tc.ok)
		}
	}
}

func TestBuildArtifactLadderPoolsRollsAndQuality(t *testing.T) {
	now := int64(1800000000)
	s := Snapshot{
		ID: "kqr0",
		Sales: []Sale{
			{Time: now - 60, Amount: 1, Price: 100000, Variant: "Кач. 2 · +0 · Набор roll-a"},
			{Time: now - 120, Amount: 1, Price: 120000, Variant: "Кач. 2 · +0 · Набор roll-b"},
			{Time: now - 3*hour, Amount: 1, Price: 150000, Variant: "Кач. 2 · +0 · Набор roll-a"},
			{Time: now - 2*day, Amount: 1, Price: 130000, Variant: "Кач. 2 · +0 · Набор roll-c"},
			{Time: now - 8*day, Amount: 1, Price: 90000, Variant: "Кач. 2 · +0 · Набор roll-old"},
			{Time: now - 30, Amount: 1, Price: 300000, Variant: "Кач. 2 · +10 · Набор roll-a"},
			{Time: now - 90, Amount: 1, Price: 260000, Variant: "Кач. 2 · +10 · Набор roll-z"},
			{Time: now - 40, Amount: 1, Price: 500000, Variant: "Кач. 5 · +15 · Набор roll-x"},
			{Time: now - 20, Amount: 1, Price: 10, Variant: "?"},
		},
		Lots: []Lot{
			{Start: now - 10, End: now + 100, Amount: 1, Price: 280000, Variant: "Кач. 2 · +10 · Набор roll-a"},
			{Start: now - 10, End: now + 100, Amount: 1, Price: 295000, Variant: "Кач. 2 · +10 · Набор roll-b"},
			{Start: now - 10, End: now - 1, Amount: 1, Price: 1000, Variant: "Кач. 2 · +10 · Набор expired"},
		},
	}
	l := buildArtifactLadder(Item{ID: "kqr0", Name: "Гелий", Cat: "artefact"}, s, now)
	if len(l.Levels) != 32 {
		t.Fatalf("levels = %d, want 32 (two qualities x 16 upgrades)", len(l.Levels))
	}
	find := func(rank, upgrade int) LadderLevel {
		for _, x := range l.Levels {
			if x.QualityRank == rank && x.Upgrade == upgrade {
				return x
			}
		}
		t.Fatalf("missing level %d/%d", rank, upgrade)
		return LadderLevel{}
	}
	zero := find(2, 0)
	if zero.Quality != "Особый" || zero.Sales24 != 3 || zero.Sales7 != 4 || zero.Median24 != 120000 ||
		zero.Median7 != 125000 || zero.LastSale != now-60 {
		t.Fatalf("unexpected +0 level: %+v", zero)
	}
	ten := find(2, 10)
	if ten.Sales24 != 2 || ten.Median24 != 280000 || ten.Ask != 280000 || ten.Offers != 2 || ten.Stock != 2 {
		t.Fatalf("unexpected +10 level: %+v", ten)
	}
	legendary := find(5, 15)
	if legendary.Quality != "Легендарный" || legendary.Sales24 != 1 || legendary.Median24 != 500000 {
		t.Fatalf("unexpected +15 level: %+v", legendary)
	}
}

func TestBuildArtifactOffersAnalyzesEveryLot(t *testing.T) {
	now := int64(1800000000)
	item := Item{ID: "kqr0", Name: "Гелий", Cat: "artefact"}
	s := Snapshot{
		ID:         item.ID,
		LotChecked: now - 60,
		Sales: []Sale{
			{Time: now - 60, Amount: 1, Price: 100000, Variant: "Кач. 2 · +0 · Набор a"},
			{Time: now - 120, Amount: 1, Price: 100000, Variant: "Кач. 2 · +0 · Набор b"},
			{Time: now - 180, Amount: 1, Price: 100000, Variant: "Кач. 2 · +0 · Набор c"},
			{Time: now - 30, Amount: 1, Price: 250000, Variant: "Кач. 2 · +10 · Набор a"},
			{Time: now - 40, Amount: 1, Price: 250000, Variant: "Кач. 2 · +10 · Набор b"},
			{Time: now - 50, Amount: 1, Price: 300000, Variant: "Кач. 2 · +15 · Набор a"},
			{Time: now - 3*day, Amount: 1, Price: 280000, Variant: "Кач. 2 · +15 · Набор b"},
			{Time: now - 3*day, Amount: 1, Price: 400000, Variant: "Кач. 3 · +15 · Набор a"},
			{Time: now - 4*day, Amount: 1, Price: 420000, Variant: "Кач. 3 · +15 · Набор b"},
		},
		Lots: []Lot{
			{Start: now - 100, End: now + 1000, Amount: 1, Price: 90000, Variant: "Кач. 2 · +0 · Набор a"},
			{Start: now - 90, End: now + 2000, Amount: 2, Price: 200000, Variant: "Кач. 2 · +0 · Набор b"},
			{Start: now - 80, End: now + 3000, Amount: 1, Price: 150000, Variant: "Кач. 2 · +5 · Набор c"},
			{Start: now - 70, End: now + 4000, Amount: 1, Price: 250000, Variant: "Кач. 2 · +15 · Набор a"},
			{Start: now - 60, End: now + 5000, Amount: 1, Price: 50000, Variant: "Кач. 3 · +0 · Набор a"},
			{Start: now - 50, End: now - 1, Amount: 1, Price: 1000, Variant: "Кач. 2 · +0 · Набор old"},
			{Start: now - 40, End: now + 1000, Amount: 1, Price: 1000, Variant: "?"},
			{Start: now - 30, End: now + 1000, Amount: 1, Price: 1000, Variant: "Кач. 2"},
		},
	}
	offers := buildArtifactOffersForItem(item, s, now)
	if len(offers) != 5 {
		t.Fatalf("offers = %d, want 5 (every active analyzable lot)", len(offers))
	}
	seen := map[string]bool{}
	byPrice := map[int64]ArtifactOffer{}
	for _, o := range offers {
		if seen[o.Key] {
			t.Fatalf("duplicate offer key %q", o.Key)
		}
		seen[o.Key] = true
		byPrice[o.Price] = o
	}
	first := byPrice[90000]
	if first.Quality != "Особый" || first.QualityRank != 2 || first.Upgrade != 0 || first.Amount != 1 || first.Unit != 90000 || first.Checked != s.LotChecked || first.Stale {
		t.Fatalf("unexpected first offer: %+v", first)
	}
	if first.NativeAbove24 != 3 || first.NativeAbove7 != 3 {
		t.Fatalf("sales at or above this lot price = %d/%d, want 3/3", first.NativeAbove24, first.NativeAbove7)
	}
	if first.Native == nil || first.Native.Median != 100000 || first.Native.Basis != "24ч" || first.Native.Source != "набор" || first.Native.SourceSales != 1 || first.Native.Sales24 != 3 {
		t.Fatalf("unexpected native target: %+v", first.Native)
	}
	if first.Up10 == nil || first.Up10.Median != 250000 || first.Up10.Sales24 != 2 || first.Up10.Source != "набор" {
		t.Fatalf("unexpected +10 target: %+v", first.Up10)
	}
	if first.Up15 == nil || first.Up15.Median != 250000 || first.Up15.Basis != "24ч" || first.Up15.Sales7 != 2 || !first.Up15.Capped || first.Up15.Source != "выкуп" || first.Up15.Pooled != 0 {
		t.Fatalf("unexpected +15 target: %+v", first.Up15)
	}
	pack := byPrice[200000]
	if pack.Amount != 2 || pack.Unit != 100000 || pack.Up15 == nil || pack.Up15.Median != 250000 || !pack.Up15.Capped {
		t.Fatalf("second +0 lot must be analyzed separately: %+v", pack)
	}
	mid := byPrice[150000]
	if mid.Upgrade != 5 || mid.Native != nil || mid.Up10 == nil || mid.Up15 == nil {
		t.Fatalf("+5 lot targets are wrong: %+v", mid)
	}
	top := byPrice[250000]
	if top.Upgrade != 15 || top.Native == nil || top.Up10 != nil || top.Up15 != nil {
		t.Fatalf("+15 lot must use only its native target: %+v", top)
	}
	if top.NativeAbove24 != 1 || top.NativeAbove7 != 2 {
		t.Fatalf("+15 sales above lot = %d/%d, want 1/2", top.NativeAbove24, top.NativeAbove7)
	}
	week := byPrice[50000]
	if week.QualityRank != 3 || week.Native != nil || week.Up15 == nil || week.Up15.Basis != "7д" || week.Up15.Median != 400000 || week.Up15.Sales24 != 0 || week.Up15.Source != "набор" {
		t.Fatalf("7-day fallback target is wrong: %+v", week)
	}
	stale := s
	stale.LotChecked = now - 20*60 - 1
	if got := buildArtifactOffersForItem(item, stale, now); len(got) != 5 || !got[0].Stale || got[0].Checked != stale.LotChecked {
		t.Fatalf("stale snapshot must stay analyzable but flagged: %+v", got)
	}
	failed := s
	failed.Failure = "ошибка"
	if got := buildArtifactOffersForItem(item, failed, now); len(got) != 5 || !got[0].Stale {
		t.Fatalf("failed snapshot must stay analyzable but flagged: %+v", got)
	}
	zero := s
	zero.LotChecked = 0
	zero.Checked = now - 30
	if got := buildArtifactOffersForItem(item, zero, now); len(got) != 5 || !got[0].Stale || got[0].Checked != zero.Checked {
		t.Fatalf("missing LotChecked must fall back to Checked and be stale: %+v", got)
	}
	all := buildArtifactOffers(map[string]Item{
		item.ID:     item,
		"other":     {ID: "other", Name: "Не артефакт", Cat: "weapon"},
		"empty-art": {ID: "empty-art", Name: "Без лотов", Cat: "artefact"},
	}, []Snapshot{s, {ID: "other", LotChecked: now, Lots: s.Lots}, {ID: "empty-art", LotChecked: now}}, now)
	if len(all) != 5 {
		t.Fatalf("wrapper offers = %d, want 5", len(all))
	}
}

func TestArtifactOfferWithoutSalesStillListed(t *testing.T) {
	now := int64(1800000000)
	item := Item{ID: "kqr0", Name: "Гелий", Cat: "artefact"}
	s := Snapshot{ID: item.ID, LotChecked: now - 60, Lots: []Lot{
		{Start: now - 10, End: now + 1000, Amount: 1, Price: 150000, Variant: "Кач. 2 · +0 · Набор new"},
	}}
	offers := buildArtifactOffersForItem(item, s, now)
	if len(offers) != 1 {
		t.Fatalf("offers = %d, want 1 even without sales history", len(offers))
	}
	if offers[0].Native != nil || offers[0].Up10 != nil || offers[0].Up15 != nil || offers[0].Price != 150000 {
		t.Fatalf("unexpected offer without targets: %+v", offers[0])
	}
}

func TestBuildOfferTargetRollAwareAndConservative(t *testing.T) {
	level := LadderLevel{Sales24: 5, Median24: 300, Sales7: 5, Median7: 280, Offers: 2,
		prices24: []float64{100, 200, 300, 400, 500}}
	pooled := buildOfferTarget(level, nil, 150, false)
	if pooled == nil || pooled.Median != 220 || pooled.Pooled != 300 || pooled.Source != "рынок" || pooled.SourceSales != 5 || pooled.Capped {
		t.Fatalf("unexpected conservative pooled target: %+v", pooled)
	}
	roll := buildOfferTarget(level, &rollPriceSample{prices24: []float64{150, 170}, prices7: []float64{150, 170}}, 120, true)
	if roll == nil || roll.Median != 160 || roll.Basis != "24ч" || roll.Source != "набор" || roll.SourceSales != 2 || roll.Capped {
		t.Fatalf("unexpected roll target: %+v", roll)
	}
	level.Ask = 100
	rollAboveAsk := buildOfferTarget(level, &rollPriceSample{prices24: []float64{180}}, 120, false)
	if rollAboveAsk == nil || rollAboveAsk.Median != 100 || rollAboveAsk.Source != "выкуп" || !rollAboveAsk.Capped || rollAboveAsk.PriceSales != 1 {
		t.Fatalf("ask cap must bound target: %+v", rollAboveAsk)
	}
	nativeCheapest := buildOfferTarget(level, &rollPriceSample{prices24: []float64{180}}, 100, true)
	if nativeCheapest == nil || nativeCheapest.Median != 180 || nativeCheapest.Capped {
		t.Fatalf("own cheapest ask must not cap native roll price: %+v", nativeCheapest)
	}
	if got := artifactVariantAtUpgrade("Кач. 2 · +0 · Набор a", 15); got != "Кач. 2 · +15 · Набор a" {
		t.Fatalf("variant upgrade rewrite = %q", got)
	}
}
