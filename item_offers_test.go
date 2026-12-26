package main

import "testing"

func TestBuildItemOffersForAllActiveLots(t *testing.T) {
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
	if len(offers) != 4 {
		t.Fatalf("offers = %d, want 4 (%+v)", len(offers), offers)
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
	cheapLot := byPrice[40000]
	if cheapLot.Target.Offers != 3 || cheapLot.Target.Ask != 40000 || cheapLot.Above24 != 20 || cheapLot.Above7 != 20 {
		t.Fatalf("cheap lot must be included with market data: %+v", cheapLot)
	}
	quietLot := byPrice[1000000]
	if quietLot.Amount != 10 || quietLot.Unit != 100000 || quietLot.Target.Median != 100000 || quietLot.Target.Basis != "24ч" ||
		quietLot.Target.Sales24 != 5 || quietLot.Target.Offers != 1 || quietLot.Target.Ask != 100000 || quietLot.Above24 != 5 {
		t.Fatalf("quiet pack lot must be analyzed too: %+v", quietLot)
	}
	stale := s
	stale.LotChecked = now - 20*60 - 1
	got := buildItemOffersForItem(item, stale, cfg, now)
	if len(got) != 4 || !got[0].Stale || got[0].Checked != stale.LotChecked {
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
	if len(all) != 4 {
		t.Fatalf("wrapper offers = %d, want 4", len(all))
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

func TestItemOfferWithoutSalesIsStillListed(t *testing.T) {
	now := int64(1800000000)
	item := Item{ID: "new1", Name: "Новый предмет", Cat: "misc"}
	s := Snapshot{ID: item.ID, LotChecked: now - 30, Lots: []Lot{
		{Start: now - 20, End: now + 1000, Amount: 3, Price: 9000, Variant: ""},
	}}
	offers := buildItemOffersForItem(item, s, defaults(), now)
	if len(offers) != 1 {
		t.Fatalf("offers = %d, want 1 even without sales history", len(offers))
	}
	o := offers[0]
	if o.Amount != 3 || o.Price != 9000 || o.Unit != 3000 || o.Target.Median != 0 || o.Target.Offers != 1 || o.Target.Ask != 3000 || o.Stale {
		t.Fatalf("unexpected no-history offer: %+v", o)
	}
}

func TestItemOfferIgnoresTinySampleOutlier(t *testing.T) {
	now := int64(1800000000)
	item := Item{ID: "jlll", Name: "Алые минералы", Cat: "misc"}
	s := Snapshot{ID: item.ID, LotChecked: now - 30,
		Sales: []Sale{{Time: now - 3*day, Amount: 14, Price: 19005000}},
		Lots:  []Lot{{Start: now - 20, End: now + 1000, Amount: 14, Price: 21000}},
	}
	offers := buildItemOffersForItem(item, s, defaults(), now)
	if len(offers) != 1 || offers[0].Target.Median != 0 || offers[0].Target.Sales7 != 1 {
		t.Fatalf("single-sale outlier must not become a price target: %+v", offers)
	}
}

func TestGiftMedianPooledByUnitAcrossPacks(t *testing.T) {
	now := int64(1800000000)
	item := Item{ID: "j0gv7", Name: "Огромный подарок", Cat: "misc"}
	sales := []Sale{}
	for i := 0; i < 10; i++ {
		sales = append(sales,
			Sale{Time: now - 300 - int64(i)*120, Amount: 1, Price: 10000},
			Sale{Time: now - 400 - int64(i)*120, Amount: 10, Price: 115000},
			Sale{Time: now - 500 - int64(i)*120, Amount: 100, Price: 1200000},
		)
	}
	sales = append(sales, Sale{Time: now - 60, Amount: 8, Price: 112000})
	s := Snapshot{ID: item.ID, LotChecked: now - 30, Sales: sales, Lots: []Lot{
		{Start: now - 20, End: now + 1000, Amount: 8, Price: 93600},
		{Start: now - 10, End: now + 2000, Amount: 1, Price: 11400},
	}}
	offers := buildItemOffersForItem(item, s, defaults(), now)
	if len(offers) != 2 {
		t.Fatalf("offers = %d, want 2", len(offers))
	}
	for _, o := range offers {
		if o.Target.Median != 11500 || o.Target.Basis != "24ч" || o.Target.Sales24 != 31 || o.Target.Offers != 2 || o.Target.Ask != 11400 {
			t.Fatalf("gift target must use pooled unit median: %+v", o)
		}
		if expected := keyFor(item.ID, bucket(o.Variant, o.Amount)); o.RowKey != expected {
			t.Fatalf("gift row key = %q, want %q", o.RowKey, expected)
		}
	}
	if offers[0].Above24 != 11 || offers[1].Above24 != 21 {
		t.Fatalf("gift above counts = %d/%d, want 11/21", offers[0].Above24, offers[1].Above24)
	}
}
