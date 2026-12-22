package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func watchOnly(t *testing.T, a *App, ids ...string) {
	t.Helper()
	b, err := json.Marshal(ids)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(a.dir, "watchlist.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPublishWatchlistCompletesAndKeepsWatchScope(t *testing.T) {
	a := testApp(t)
	a.cfg.Favorites = []string{"401j"}
	watchOnly(t, a, "y3nmw", "y3nmw")
	// Force a history refresh before the lot request.
	old := fixture(timestamp() - 3600)
	old.ID = "y3nmw"
	if err := a.db.update("RU", old, nil); err != nil {
		t.Fatal(err)
	}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	a.src = mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/y3nmw/") {
			t.Errorf("item outside the watchlist: %s", r.URL.Path)
		}
		if strings.HasSuffix(r.URL.Path, "/history") {
			reply(w, 10000, history(timestamp()-5, 50, 201, 200, 120, ""), nil)
			return
		}
		lots := rawBook(book(timestamp(), 50, "", 5500, 7000, 8000))
		for i := range lots {
			lots[i].ItemID = "y3nmw"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"total": len(lots), "lots": lots})
	})
	if err := publishWatchlist(t.Context(), a, 12*time.Second, 12, 2); err != nil {
		t.Fatal(err)
	}
	var latest LatestFile
	raw, err := os.ReadFile(filepath.Join(a.dir, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &latest); err != nil {
		t.Fatal(err)
	}
	if latest.Summary.Checked != 1 || latest.Summary.Active != 1 || len(latest.Items) == 0 || latest.Summary.Total != 1 || a.src.rate.state().Requests != 2 {
		t.Fatalf("invalid result: %+v", latest.Summary)
	}
	raw, err = os.ReadFile(filepath.Join(a.dir, "app-sync.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := decodeBundle(raw)
	if err != nil || len(b.IDs) != 1 || len(b.Snapshots) != 1 || b.IDs[0] != "y3nmw" || !b.Snapshots[0].HistoryPartial || b.Snapshots[0].LotChecked <= old.LotChecked {
		t.Fatalf("invalid watchlist snapshot: %v", err)
	}
}

func TestPublishFailedRunDoesNotReplaceGoodSnapshot(t *testing.T) {
	a := testApp(t)
	watchOnly(t, a, "y3nmw")
	path := filepath.Join(a.dir, "latest.json")
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	a.src = mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	if err := publishWatchlist(t.Context(), a, 5*time.Second, 2, 3); err == nil {
		t.Fatal("cached rows hid the failure")
	}
	if b, e := os.ReadFile(path); e != nil || string(b) != "previous" {
		t.Fatalf("overwrote published data: %v", e)
	}
	if _, e := os.Stat(filepath.Join(a.dir, "app-sync.json.gz")); !os.IsNotExist(e) {
		t.Fatal("unexpected sync file")
	}
	if _, e := os.Stat(filepath.Join(a.dir, "quota.json")); e != nil {
		t.Fatal("lost Retry-After")
	}
}

func TestPublishImportsSeedAndHandlesCancelledRun(t *testing.T) {
	a := testApp(t)
	watchOnly(t, a, "401j", "y3nmw")
	s := fixture(timestamp() - 180)
	s.ID = "401j"
	path := filepath.Join(a.dir, "app-sync.json.gz")
	orig := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{s}})
	if err := os.WriteFile(path, orig, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := publishWatchlist(ctx, a, time.Minute, 3, 10); err == nil {
		t.Fatal("cancelled pass was published")
	}
	if len(a.order) != 2 || a.order[0].ID != "401j" || a.status["401j"].checked != s.Checked {
		t.Fatal("previous snapshot was not restored in oldest-first order")
	}
	if b, e := os.ReadFile(path); e != nil || string(b) != string(orig) {
		t.Fatal("overwrote good snapshot after cancellation")
	}
}
