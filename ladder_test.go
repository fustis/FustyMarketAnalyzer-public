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
			{Time: now - 3 * hour, Amount: 1, Price: 150000, Variant: "Кач. 2 · +0 · Набор roll-a"},
			{Time: now - 2 * day, Amount: 1, Price: 130000, Variant: "Кач. 2 · +0 · Набор roll-c"},
			{Time: now - 8 * day, Amount: 1, Price: 90000, Variant: "Кач. 2 · +0 · Набор roll-old"},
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
