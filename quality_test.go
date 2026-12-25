package main

import "testing"

func TestArtifactQualityLabels(t *testing.T) {
	cases := []struct {
		variant string
		rank    int
		name    string
	}{
		{"Кач. 0 · +15 · Набор abc", 0, "Обычный"},
		{"Кач. 1 · +10", 1, "Необычный"},
		{"Кач. 2 · +15", 2, "Особый"},
		{"Кач. 3 · +0", 3, "Редкий"},
		{"Кач. 4 · +15", 4, "Исключительный"},
		{"Кач. 5 · +15 · Набор abc", 5, "Легендарный"},
		{"Кач. 6 · +15", 6, "Уникальный"},
		{"Кач. 9", 9, "Кач. 9"},
		{"", 0, ""},
	}
	for _, tc := range cases {
		rank, name := artifactQuality(tc.variant)
		if rank != tc.rank || name != tc.name {
			t.Fatalf("artifactQuality(%q) = (%d, %q), want (%d, %q)", tc.variant, rank, name, tc.rank, tc.name)
		}
	}
}

func TestCatalogIncludesLargeAndHugeGifts(t *testing.T) {
	for _, region := range []string{"RU", "EU"} {
		_, byID := catalog(region)
		for id, name := range map[string]string{"465r": "Большой подарок", "j0gv7": "Огромный подарок"} {
			it, ok := byID[id]
			if !ok || it.Name != name || it.Cat != "misc" || !isTrackedGift(id) {
				t.Fatalf("%s: gift %s = %+v, ok=%v", region, id, it, ok)
			}
		}
	}
}
