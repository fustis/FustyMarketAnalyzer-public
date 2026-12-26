package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func desktopCloud(t *testing.T, a *App, mode string, handler http.HandlerFunc) {
	t.Helper()
	t.Setenv("FMA_CLOUD_URL", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := CloudConfig{URL: srv.URL, Token: "private-test-bearer", Collect: mode, PollMinutes: 1}
	if err := validateCloudConfig(cfg); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(cfg)
	if e := os.WriteFile(filepath.Join(a.dir, "cloud.json"), b, 0600); e != nil {
		t.Fatal(e)
	}
	a.initCloud(cfg, cfg.cloudOnly())
}

func cloudControl(t *testing.T, a *App, action string, want int) {
	t.Helper()
	controlItem(t, a, action, "", want)
}

func controlItem(t *testing.T, a *App, action, id string, want int) {
	t.Helper()
	host := "127.0.0.1:48751"
	body, _ := json.Marshal(map[string]string{"Action": action, "ID": id})
	req := httptest.NewRequest("POST", "http://"+host+"/api/control", strings.NewReader(string(body)))
	req.Header.Set("Origin", "http://"+host)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-FMA", "1")
	res := httptest.NewRecorder()
	a.handler(host, false, func() {}).ServeHTTP(res, req)
	if res.Code != want {
		t.Fatalf("%s: %d %s", action, res.Code, res.Body.String())
	}
}

func TestSelectedLotBeatsBatchAndSurvivesCloudPoll(t *testing.T) {
	a := testApp(t)
	a.initCloud(CloudConfig{Collect: "hybrid"}, false)
	now := timestamp()
	s := fixture(now - 60)
	s.ID = "401j"
	b := SyncBundle{Version: 1, Region: "RU", ExportedAt: now, Snapshots: []Snapshot{s}}
	if err := a.applyCloud(b); err != nil {
		t.Fatal(err)
	}
	a.cloud.LastSync = now
	m := a.status[s.ID]
	generation := a.itemOfferCache.generation.Load()
	if err := a.applyCloud(b); err != nil || m != a.status[s.ID] || generation != a.itemOfferCache.generation.Load() {
		t.Fatal("duplicate poll replaced live status or invalidated cached offers")
	}
	controlItem(t, a, "refresh", s.ID, 200)
	if !m.priority || len(a.cloudRefresh) != 0 {
		t.Fatal("selected item reused a cloud download")
	}
	cloudControl(t, a, "refresh_all", 200)
	if a.status["y3nmw"].priority {
		t.Fatal("batch blocked manual requests")
	}
	if err := a.applyCloud(b); err != nil || m != a.status[s.ID] || !m.priority {
		t.Fatal("cloud poll dropped manual request")
	}
	a.status["y3nmw"].priority = true
	task, ok := a.take()
	if !ok || task.item.ID != s.ID || !task.selected {
		t.Fatal("selected lot not next")
	}
	b.Snapshots[0].Checked = now
	if err := a.applyCloud(b); err != nil || m != a.status[s.ID] || !m.busy {
		t.Fatal("cloud replaced in-flight check")
	}
}

func TestSyncDoesNotRewindSourceTimestampsOrHistory(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	base := fixture(now - 100)
	base.ID = "401j"
	if err := a.db.update("RU", base, nil); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"lots", "sales", "failure", "partial"} {
		s := fixture(now - 20)
		s.ID = base.ID
		want := 0
		switch field {
		case "lots":
			s.LotsAsOf = base.LotsAsOf - 100
		case "sales":
			s.HistoryAsOf = base.HistoryAsOf - 100
		case "failure":
			s.Failure = "offline"
		case "partial":
			s.HistoryPartial = true
			s.HistoryFrom = base.Sales[1].Time
			s.Sales = base.Sales[:2]
			want = 1
		}
		b := SyncBundle{Version: 1, Region: "RU", ExportedAt: now, Snapshots: []Snapshot{s}}
		if n, err := mergeSyncBundle(a.db, b, now); err != nil || n != want {
			t.Fatalf("%s changed %d, want %d, err=%v", field, n, want, err)
		}
		got, err := a.db.one("RU", s.ID)
		if err != nil || len(got.Sales) != len(base.Sales) || got.HistoryFrom != base.HistoryFrom {
			t.Fatalf("%s shortened an existing chart", field)
		}
	}
}

func waitForSync(t *testing.T, a *App, n int) State {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		st := a.state()
		if st.Cloud != nil && !st.Cloud.Busy && st.Cloud.Requests >= n {
			return st
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no cloud request %d: %+v", n, a.state().Cloud)
	return State{}
}

func TestCloudDesktopImmediateManualAndResume(t *testing.T) {
	a := testApp(t)
	s := fixture(timestamp() - 20)
	s.ID = "401j"
	b := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{s}})
	var fail atomic.Bool
	desktopCloud(t, a, "cloud", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer private-test-bearer" {
			t.Error("missing auth")
		}
		if fail.Load() {
			w.WriteHeader(503)
			return
		}
		w.Write(b)
	})
	a.startCloud()
	st := waitForSync(t, a, 1)
	if st.Cloud.Hybrid || st.Cloud.Successes != 1 || st.Cloud.LastSync == 0 || st.Cloud.NewestLots != s.LotsAsOf || st.Cloud.Next <= st.Now || st.Total != 1 || st.Checked != 1 || st.Active != 1 || len(st.Rows) == 0 || st.Rows[0].ID != "401j" {
		t.Fatalf("bad initial sync: %+v total=%d checked=%d active=%d", st.Cloud, st.Total, st.Checked, st.Active)
	}
	if st.Rate.LastOK != 0 || st.Rate.Requests != 0 || st.LastSuccess != s.LotsAsOf {
		t.Fatal("synthetic API activity")
	}
	if _, ok := a.take(); ok {
		t.Fatal("local work issued in cloud-only mode")
	}
	payload, _ := json.Marshal(st)
	if strings.Contains(string(payload), "private-test-bearer") || strings.Contains(string(payload), "http://127.") {
		t.Fatal("secrets leaked to browser")
	}
	if _, err := a.detail("y3nmw|#50", day); err == nil {
		t.Fatal("out-of-scope detail was visible")
	}
	fail.Store(true)
	a.mu.Lock()
	a.cloud.LastAttempt -= 10
	a.mu.Unlock()
	cloudControl(t, a, "refresh", 200)
	after := waitForSync(t, a, 2)
	if !strings.Contains(after.Cloud.Error, "503") || after.Cloud.Successes != 1 || after.Cloud.LastSync != st.Cloud.LastSync || after.Active != 1 {
		t.Fatalf("failed poll discarded valid rows or claimed success: %+v", after.Cloud)
	}
	cloudControl(t, a, "pause", 200)
	cloudControl(t, a, "refresh", 409)
	a.syncCloud()
	if a.state().Cloud.Requests != 2 {
		t.Fatal("request while paused")
	}
	fail.Store(false)
	cloudControl(t, a, "resume", 200)
	final := waitForSync(t, a, 3)
	if final.Cloud.Error != "" || final.Cloud.Successes != 2 || final.Cloud.Fresh != 1 {
		t.Fatalf("resume did not recover: %+v", final.Cloud)
	}
}

func TestCloudHybridSkipsFreshItemsAndRecoversWhenStale(t *testing.T) {
	a := testApp(t)
	s := fixture(timestamp() - 10)
	s.ID = "401j"
	b := SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), IDs: []string{s.ID}, Snapshots: []Snapshot{s}}
	raw := gzipFixture(t, b)
	desktopCloud(t, a, "hybrid", func(w http.ResponseWriter, r *http.Request) { w.Write(raw) })
	if _, ok := a.take(); ok {
		t.Fatal("raced startup cloud import")
	}
	a.syncCloud()
	st := a.state()
	if st.Cloud == nil || !st.Cloud.Hybrid || !st.Cloud.LocalReady || st.Total < 100 || st.Active != 2 || st.Cloud.Fresh != 1 {
		t.Fatalf("not hybrid: %+v active=%d", st.Cloud, st.Active)
	}
	for _, m := range a.status {
		m.due = timestamp() + 3600
	}
	a.status["401j"].due = 0
	if _, ok := a.take(); ok {
		t.Fatal("duplicate automatic check while cloud is current")
	}
	a.status["y3nmw"].due = 0
	local, ok := a.take()
	if !ok || local.item.ID != "y3nmw" {
		t.Fatal("the rest of the catalogue did not run")
	}
	a.cloudTimes["401j"] = timestamp() - 1201
	fallback, ok := a.take()
	if !ok || fallback.item.ID != "401j" {
		t.Fatal("stale cloud item never returned to local queue")
	}
	if a.state().Cloud.Fresh != 0 {
		t.Fatal("stale publication counted as current")
	}
}

func TestCloudUnavailableNeverBlocksHybridDiscovery(t *testing.T) {
	a := testApp(t)
	desktopCloud(t, a, "hybrid", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) })
	a.syncCloud()
	st := a.state()
	if st.Cloud.LastSync > 0 || st.Cloud.Successes != 0 || st.Cloud.Error == "" || st.Active != 1 {
		t.Fatalf("bad offline fallback: %+v", st.Cloud)
	}
	if _, ok := a.take(); !ok {
		t.Fatal("cloud error blocked desktop collection")
	}
}

func TestCloudFeedIsIdempotentAndRejectsRollback(t *testing.T) {
	a := testApp(t)
	a.initCloud(CloudConfig{Collect: "hybrid"}, false)
	s := fixture(timestamp() - 60)
	s.ID = "401j"
	b := SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{s}}
	if err := a.applyCloud(b); err != nil {
		t.Fatal(err)
	}
	var events int
	count := func() int {
		if err := a.db.db.QueryRow("SELECT count(*) FROM events WHERE item=?", s.ID).Scan(&events); err != nil {
			t.Fatal(err)
		}
		return events
	}
	before := count()
	if before == 0 {
		t.Fatal("new prices absent from feed")
	}
	if err := a.applyCloud(b); err != nil || count() != before {
		t.Fatal("repeated download duplicated events")
	}
	a.cloud.ExportedAt = b.ExportedAt
	b.ExportedAt--
	if err := a.applyCloud(b); err == nil {
		t.Fatal("accepted old publication")
	}
	b.ExportedAt = timestamp()
	b.Region = "EU"
	if err := a.applyCloud(b); err == nil {
		t.Fatal("wrong region")
	}
}

func TestCloudCredentialsAreNotRedirected(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("followed cloud redirect") }))
	defer target.Close()
	from := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, 302)
	}))
	defer from.Close()
	if _, err := fetchBundle(t.Context(), CloudConfig{URL: from.URL, Token: "private-test-bearer"}); err == nil || !strings.Contains(err.Error(), "302") {
		t.Fatalf("bad redirect response: %v", err)
	}
}
