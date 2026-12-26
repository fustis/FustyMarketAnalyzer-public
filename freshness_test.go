package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFrozenSourceInvalidatesOffersAndThenRecovers(t *testing.T) {
	a := testApp(t)
	const host = "127.0.0.1:48751"
	router := a.handler(host, false, func() {})
	check := func(frozen bool) {
		t.Helper()
		get := httptest.NewRequest("GET", "http://"+host+"/api/item-offers", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, get)
		var payload struct{ Offers []ItemOffer }
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || len(payload.Offers) == 0 {
			t.Fatal("missing offers", err)
		}
		for _, o := range payload.Offers {
			if o.Stale != frozen {
				t.Fatalf("cached price stale=%v, expected %v", o.Stale, frozen)
			}
		}
	}
	check(false)
	a.newestSale = timestamp() - staleFeedAfter - 1
	check(true)
	a.newestSale = timestamp()
	check(false)
}

func TestExpiringQuoteDropsOutWithoutChangingStoredTrade(t *testing.T) {
	a := testApp(t)
	m := a.status["y3nmw"]
	now := timestamp()
	r := m.rows[0]
	r.QuoteUntil = now + 50
	r.Trade = &Trade{Best: true}
	m.rows = []Row{r}
	if st := a.state(); len(st.Rows) != 1 || st.Rows[0].Trade.Best || !r.Trade.Best {
		t.Fatal("expiring trade still recommended or cached trade mutated")
	}
	m.rows[0].QuoteUntil = now
	if st := a.state(); len(st.Rows) != 0 || st.Active != 0 {
		t.Fatal("expired quote still visible")
	}
	if _, err := a.detail(r.Key, day); err == nil {
		t.Fatal("expired quote still actionable")
	}
}

func staleContentFixture(now, age int64) Snapshot {
	s := fixture(now)
	for i := range s.Sales {
		s.Sales[i].Time -= age
	}
	for i := range s.Lots {
		s.Lots[i].Start -= age
		s.Lots[i].End -= age
	}
	s.normalize(now)
	return s
}

func TestFeedFreshnessUsesRealDataTimestamps(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	s := staleContentFixture(now, 21*60)
	s.ID = "y3nmw"
	if err := a.db.update("RU", s, nil); err != nil {
		t.Fatal(err)
	}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	st := a.state()
	if st.NewestSale == 0 || now-st.NewestSale <= staleFeedAfter || st.NewestLot == 0 || now-st.NewestLot <= staleFeedAfter {
		t.Fatalf("real timestamps not tracked: sale=%d lot=%d now=%d", st.NewestSale, st.NewestLot, now)
	}
	if len(st.Rows) != 0 || st.Active != 0 || st.Stale == 0 {
		t.Fatalf("stale content stayed visible: rows=%d active=%d stale=%d", len(st.Rows), st.Active, st.Stale)
	}

	fresh := fixture(timestamp())
	fresh.ID = "y3nmw"
	if err := a.db.update("RU", fresh, nil); err != nil {
		t.Fatal(err)
	}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	st = a.state()
	if len(st.Rows) == 0 || st.Active == 0 || st.Stale != 0 {
		t.Fatalf("fresh content did not recover: rows=%d active=%d stale=%d", len(st.Rows), st.Active, st.Stale)
	}
}

func TestEitherStaleFeedHidesRows(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	for _, tc := range []struct {
		name        string
		sale, lot   int64
		wantVisible bool
	}{
		{"fresh", now - 60, now - 60, true},
		{"stale sales", now - staleFeedAfter - 60, now - 60, false},
		{"stale lots", now - 60, now - staleFeedAfter - 60, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a.mu.Lock()
			a.newestSale, a.newestLot = tc.sale, tc.lot
			a.mu.Unlock()
			st := a.state()
			if (len(st.Rows) > 0) != tc.wantVisible || (st.Active > 0) != tc.wantVisible {
				t.Fatalf("rows=%d active=%d stale=%d", len(st.Rows), st.Active, st.Stale)
			}
		})
	}
}

func TestWorkTracksNewestFetchedLot(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	s := fixture(now)
	freshLots := book(now, 50, "", 8100, 10000, 12000)
	freshLots[0].Start = now
	rawLots := rawBook(freshLots)
	for i := range rawLots {
		rawLots[i].ItemID = "y3nmw"
	}
	replyWith := func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/lots") {
			_ = json.NewEncoder(w).Encode(map[string]any{"total": len(rawLots), "lots": rawLots})
			return
		}
		reply(w, len(s.Sales), s.Sales, nil)
	}
	a.src = mockSource(t, replyWith)
	a.mu.Lock()
	a.newestLot = 0
	a.mu.Unlock()
	slot := a.status["y3nmw"]
	slot.busy = true
	a.work(task{ctx: a.fetchCtx, slot: slot, item: a.items["y3nmw"], cfg: a.cfg, fast: true})
	a.mu.RLock()
	got := a.newestLot
	a.mu.RUnlock()
	if got != now {
		t.Fatalf("newestLot=%d want %d", got, now)
	}
}

func TestCloudSyncTracksRealDataTimestamps(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	a.mu.Lock()
	a.newestSale, a.newestLot = 0, 0
	a.mu.Unlock()
	stale := staleContentFixture(now, 21*60)
	stale.ID = "401j"
	raw := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: now, IDs: []string{stale.ID}, Snapshots: []Snapshot{stale}})
	var payload []byte = raw
	desktopCloud(t, a, "hybrid", func(w http.ResponseWriter, r *http.Request) { w.Write(payload) })
	a.syncCloud()
	st := a.state()
	if st.Cloud == nil || st.Cloud.Error != "" {
		t.Fatalf("cloud sync failed: %+v", st.Cloud)
	}
	var wantLot int64
	for _, l := range stale.Lots {
		wantLot = max(wantLot, l.Start)
	}
	if st.NewestSale != stale.Sales[0].Time || st.NewestLot != wantLot {
		t.Fatalf("cloud timestamps not tracked: sale=%d/%d lot=%d/%d", st.NewestSale, stale.Sales[0].Time, st.NewestLot, wantLot)
	}
	if len(st.Rows) != 0 || st.Active != 0 || st.Stale == 0 {
		t.Fatalf("stale cloud content stayed visible: rows=%d active=%d stale=%d", len(st.Rows), st.Active, st.Stale)
	}

	fresh := fixture(timestamp())
	fresh.ID = stale.ID
	fresh.Checked += 2
	fresh.LotChecked += 2
	fresh.HistoryAsOf += 2
	fresh.LotsAsOf += 2
	payload = gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: now + 2, IDs: []string{fresh.ID}, Snapshots: []Snapshot{fresh}})
	a.syncCloud()
	st = a.state()
	if st.Cloud.Error != "" || len(st.Rows) == 0 || st.Active == 0 || st.Stale != 0 {
		t.Fatalf("fresh cloud content did not recover: err=%q rows=%d active=%d stale=%d", st.Cloud.Error, len(st.Rows), st.Active, st.Stale)
	}
}
