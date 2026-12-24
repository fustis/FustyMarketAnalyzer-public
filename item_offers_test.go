package main

import "testing"

func TestBuildItemOffersForLiquidLots(t *testing.T) {
	now := int64(1800000000)
	cfg := defaults()
	item := Item{ID: "w1", Name: "Тестовый предмет", Cat: "weapon"}
	sales := make([]Sale, 0, 20)
	for i := 0; i < 20; i++ {
		sales = append(sales, Sale{Time: now - 300 - int64(i)*1800, Amount: 1, Price: 100000})
	}
	quiet := []Sale{}
	for i := 0; i < 5; i++ {
		quiet = append(quiet, Sale{Time: now - 300 - int64(i)*1800, Amount: 10, Price: 1000000})
	}
	s := Snapshot{
		ID:         item.ID,
		LotChecked: now - 60,
		Sales:      append(append([]Sale{}, sales...), quiet...),
		Lots: []Lot{
			{Start: now - 100, End: now + 1000, Amount: 1, Price: 60000, Variant: ""},
			{Start: now - 90, End: now + 2000, Amount: 1, Price: 120000, Variant: ""},
			{Start: now - 80, End: now + 3000, Amount: 1, Price: 40000, Variant: ""},
			{Start: now - 70, End: now - 1, Amount: 1, Price: 70000, Variant: ""},
			{Start: now - 60, End: now + 4000, Amount: 10, Price: 1000000, Variant: ""},
			{Start: now - 50, End: now + 5000, Amount: 1, Price: 90000, Variant: "?"},
		},
	}
	offers := buildItemOffersForItem(item, s, cfg, now)
	if len(offers) != 2 {
		t.Fatalf("offers = %d, want 2 (%+v)", len(offers), offers)
	}
	byPrice := map[int64]ItemOffer{}
	for _, o := range offers {
		byPrice[o.Price] = o
	}
	cheap := byPrice[60000]
	if cheap.Target.Median != 100000 || cheap.Target.Basis != "24ч" || cheap.Target.Sales24 != 20 || cheap.Target.Sales7 != 20 ||
		cheap.Target.Offers != 3 || cheap.Target.Ask != 40000 {
		t.Fatalf("unexpected target: %+v", cheap.Target)
	}
	if cheap.Above24 != 20 || cheap.Above7 != 20 || cheap.Stale || cheap.Checked != s.LotChecked || cheap.Quality != "" || cheap.QualityRank != -1 {
		t.Fatalf("unexpected cheap offer: %+v", cheap)
	}
	if cheap.RowKey != keyFor(item.ID, bucket("", 1)) {
		t.Fatalf("row key = %q", cheap.RowKey)
	}
	dear := byPrice[120000]
	if dear.Above24 != 0 || dear.Above7 != 0 {
		t.Fatalf("sales above expensive lot = %d/%d, want 0/0", dear.Above24, dear.Above7)
	}
	stale := s
	stale.LotChecked = now - 20*60 - 1
	got := buildItemOffersForItem(item, stale, cfg, now)
	if len(got) != 2 || !got[0].Stale || got[0].Checked != stale.LotChecked {
		t.Fatalf("stale snapshot must stay analyzable with flag: %+v", got)
	}
	artifactItem := Item{ID: "a1", Name: "Артефакт", Cat: "artefact"}
	if got := buildItemOffersForItem(artifactItem, Snapshot{ID: "a1", LotChecked: now}, cfg, now); len(got) != 0 {
		t.Fatalf("artifact must not be handled by item offers: %+v", got)
	}
	all := buildItemOffers(map[string]Item{
		item.ID:        item,
		"artifact":     artifactItem,
		"other-weapon": {ID: "other-weapon", Name: "Другой", Cat: "weapon"},
		"unknown":      {ID: "unknown", Name: "Нет данных", Cat: "weapon"},
	}, []Snapshot{s, {ID: "artifact", LotChecked: now, Lots: s.Lots, Sales: s.Sales}, {ID: "unknown", LotChecked: now}}, cfg, now)
	if len(all) != 2 {
		t.Fatalf("wrapper offers = %d, want 2", len(all))
	}
}

func TestItemOfferQualityForModules(t *testing.T) {
	now := int64(1800000000)
	cfg := defaults()
	item := Item{ID: "m1", Name: "Ядро модуля", Cat: "weapon_modules"}
	v := "Кач. 2 · +0"
	sales := make([]Sale, 0, 20)
	for i := 0; i < 20; i++ {
		sales = append(sales, Sale{Time: now - 300 - int64(i)*1800, Amount: 1, Price: 100000, Variant: v})
	}
	s := Snapshot{ID: item.ID, LotChecked: now - 60, Sales: sales, Lots: []Lot{
		{Start: now - 10, End: now + 1000, Amount: 1, Price: 80000, Variant: v},
	}}
	offers := buildItemOffersForItem(item, s, cfg, now)
	if len(offers) != 1 || offers[0].Quality != "Особый" || offers[0].QualityRank != 2 {
		t.Fatalf("module quality = %+v", offers)
	}
}
