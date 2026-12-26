package main

import (
	"slices"
	"testing"
	"time"
)

func TestOfferIndexReusesOnlyCurrentPrices(t *testing.T) {
	db, e := openStorage(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.db.Close()
	s := fixture(anchor)
	s.Lots[0].End = anchor + 10
	save := func() {
		t.Helper()
		if err := db.update("RU", s, nil); err != nil {
			t.Fatal(err)
		}
	}
	save()
	var idx offerIndex[int64]
	calls := 0
	read := func(region string, now int64) int64 {
		t.Helper()
		m, err := idx.read(db, region, map[string]Item{s.ID: itemTest}, now, func(i Item, b Snapshot) int64 {
			calls++
			b.normalize(now)
			if len(b.Lots) == 0 {
				return 0
			}
			return b.Lots[0].Price
		})
		if err != nil {
			t.Fatal(err)
		}
		return m[s.ID].data
	}
	if read("RU", anchor) != 8000 || read("RU", anchor+9) != 8000 || calls != 1 {
		t.Fatal("unchanged pages recalculated")
	}
	if read("RU", anchor+10) != 10005 || calls != 2 {
		t.Fatal("expired lot in cache")
	}
	s.Lots[0].Price = 7500
	s.Lots[0].End = anchor + 120
	save()
	if read("RU", anchor+11) != 7500 || calls != 3 {
		t.Fatal("same timestamp with changed body")
	}
	if read("EU", anchor+12) != 0 || read("RU", anchor+13) != 7500 || calls != 4 {
		t.Fatal("region leak")
	}
	if read("RU", anchor+5) != 7500 || calls != 5 {
		t.Fatal("clock rollback")
	}
	s.LotsAsOf = anchor - staleFeedAfter - 1
	if _, stale := offerFreshness(s, anchor); !stale {
		t.Fatal("recent local request hid stale source")
	}
	s.LotsAsOf = anchor
	s.Sales = []Sale{{Time: anchor - day + 2, Amount: 1, Price: 100}}
	if x := nextOfferChange(s, anchor); x != anchor+2 {
		t.Fatalf("missed sliding window: %d", x-anchor)
	}
}

func TestDuplicateLotKeysSurviveReordering(t *testing.T) {
	s := fixture(anchor)
	s.Lots = append(s.Lots, s.Lots[0])
	keys := func() []string {
		var out []string
		for _, o := range buildItemOffersForItem(itemTest, s, defaults(), anchor) {
			out = append(out, o.Key)
			if o.Price == 8000 && o.Target.Rival != o.Unit {
				t.Fatal("missed equal priced rival")
			}
		}
		slices.Sort(out)
		return out
	}
	before := keys()
	if len(before) != 7 || len(slices.Compact(slices.Clone(before))) != len(before) {
		t.Fatal("indistinguishable listings need different keys")
	}
	slices.Reverse(s.Lots)
	if !slices.Equal(before, keys()) {
		t.Fatal("keys changed with page order")
	}
}

func TestInvalidationDuringBuildDoesNotBlockOrReviveCache(t *testing.T) {
	var c responseCache
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		c.get("RU", time.Minute, func() ([]byte, error) { close(started); <-release; return []byte("old"), nil })
	}()
	<-started
	dropped := make(chan struct{})
	go func() { c.drop(); close(dropped) }()
	select {
	case <-dropped:
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("collector blocked behind response builder")
	}
	close(release)
	<-done
	x, err := c.get("RU", time.Minute, func() ([]byte, error) { return []byte("fresh"), nil })
	if err != nil || string(x.body) != "fresh" {
		t.Fatal("response started before drop was retained")
	}
}
