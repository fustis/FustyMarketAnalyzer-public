package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCloudPollDoesNotReuseSleepingSocket(t *testing.T) {
	b := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{fixture(timestamp())}})
	remotes := make(chan string, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remotes <- r.RemoteAddr
		_, _ = w.Write(b)
	}))
	defer srv.Close()
	for range 2 {
		if _, err := fetchBundle(t.Context(), CloudConfig{URL: srv.URL}); err != nil {
			t.Fatal(err)
		}
	}
	if <-remotes == <-remotes {
		t.Fatal("two independent polls reused the same connection")
	}
}

func TestWakeCancelsPreSleepDownloadAndRestoresLiveData(t *testing.T) {
	a := testApp(t)
	s := fixture(timestamp() - 8)
	s.ID = "401j"
	b := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{s}})
	var n atomic.Int32
	started, stopped := make(chan struct{}), make(chan struct{})
	desktopCloud(t, a, "cloud", func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			close(started)
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
				t.Error("sleeping poll did not close")
			}
			close(stopped)
			return
		}
		_, _ = w.Write(b)
	})
	a.startCloud()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("poll did not start")
	}
	now := timestamp()
	a.afterGap(now-6*hour, now)
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("request still using old connection")
	}
	st := waitForSync(t, a, 2)
	if st.Paused || st.ResumedAt != now || st.Cloud.Error != "" || st.Cloud.Fresh != 1 || st.Cloud.Successes != 1 || st.Active != 1 || len(st.Rows) != 2 || st.Rows[0].ID != "401j" || st.Rows[1].ID != "401j" || st.Rate.Requests != 0 || n.Load() != 2 {
		t.Fatalf("bad recovery: %+v, active=%d variants=%d", st.Cloud, st.Active, len(st.Rows))
	}
}

func TestWakeKeepsPauseAndManualRefresh(t *testing.T) {
	a := testApp(t)
	a.initCloud(CloudConfig{Collect: "hybrid"}, false)
	now := timestamp()
	old := a.fetchCtx
	a.afterGap(now-4, now)
	if old.Err() != nil || len(a.cloudRefresh) != 0 || a.resumedAt != 0 {
		t.Fatal("normal timer tick triggered a reload")
	}
	cloudControl(t, a, "pause", 200)
	a.afterGap(now-200, now)
	if !a.paused || a.fetchCtx.Err() == nil || len(a.cloudRefresh) != 0 {
		t.Fatal("user pause overridden")
	}
	cloudControl(t, a, "resume", 200)
	if a.paused || a.fetchCtx.Err() != nil || len(a.cloudRefresh) != 1 {
		t.Fatal("manual resume lost")
	}
}

func TestWakeRestoresFavoritesAndCurrentQuotesBeforeDiscovery(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	a.initCloud(CloudConfig{Collect: "hybrid"}, false)
	a.cloud.LastSync = now - 6*hour
	a.cfg.Favorites = []string{"401j"}
	a.focus = "y3nmw"
	m := a.status[a.focus]
	m.due = now + 300
	m.rows[0].LotsAsOf = now - 6*hour
	m.rows[0].HistoryAsOf = now - 6*hour
	a.status["465r"].skip = true
	a.status["j0gv7"].busy = true
	previous := a.fetchCtx
	a.afterGap(now-6*hour, now)
	st := a.state()
	if previous.Err() != context.Canceled || a.fetchCtx.Err() != nil || len(a.cloudRefresh) != 1 || st.Restoring != 2 || st.ResumedAt != now || len(st.Rows) != 0 {
		t.Fatalf("wrong restore state (restoring=%d rows=%d)", st.Restoring, len(st.Rows))
	}
	if m.priority || a.status["401j"].priority || a.status["465r"].warm {
		t.Fatal("restore must respect manual priority and skipped items")
	}
	next, ok := a.take()
	if !ok || next.item.ID != "y3nmw" || !next.selected || next.ctx != a.fetchCtx {
		t.Fatal("focused item did not recover first")
	}
	a.round = 2
	next, ok = a.take()
	if !ok || next.item.ID != "401j" || !next.fast {
		t.Fatal("favorite lost behind discovery")
	}
	fresh := a.fetchCtx
	a.afterGap(now-6*hour, now)
	if fresh.Err() != nil || len(a.cloudRefresh) != 1 {
		t.Fatal("duplicate resume")
	}
}

func TestWakePreservesServerBudgetAndExpiresOldPacing(t *testing.T) {
	now := time.Now().Round(0)
	until := now.Add(50 * time.Second)
	g := &Limiter{paused: until, remaining: 34, inflight: 5, info: RateInfo{Limit: 400, Reset: until.UnixMilli()}, lastMinute: []time.Time{now.Add(-3 * time.Hour), now.Add(-5 * time.Second)}, sharedUntil: now.Add(-time.Hour), externalRate: 10}
	g.afterGap(now)
	if !g.paused.Equal(until) || g.remaining != 34 || g.inflight != 5 || len(g.lastMinute) != 1 || g.externalRate != 0 {
		t.Fatalf("changed valid server limits or retained obsolete requests: %+v", g.info)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if err := g.wait(ctx); err != context.DeadlineExceeded || g.info.Requests != 0 {
		t.Fatal("request issued before Retry-After")
	}
}

func TestTemporaryBookFailureKeepsOriginalClock(t *testing.T) {
	for _, code := range []int{408, 525} {
		a := testApp(t)
		now := timestamp()
		base := fixture(now - 3*60)
		base.ID = "y3nmw"
		if err := a.db.update("RU", base, nil); err != nil {
			t.Fatal(err)
		}
		if err := a.load(); err != nil {
			t.Fatal(err)
		}
		a.src = mockSource(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/RU/auction/y3nmw/history" {
				reply(w, len(base.Sales), base.Sales, nil)
				return
			}
			w.WriteHeader(code)
		})
		m := a.status[base.ID]
		m.busy = true
		a.work(task{ctx: a.fetchCtx, slot: m, item: a.items[base.ID], cfg: a.cfg})
		st := a.state()
		if st.LastSuccess != 0 || a.completed != 0 || st.Warning == "" || len(st.Rows) == 0 || st.Rate.Requests != 2 || st.Rate.Errors != 1 {
			t.Fatalf("HTTP %d: unexpectedly refreshed or lost the book: success=%d rows=%d requests=%d", code, st.LastSuccess, len(st.Rows), st.Rate.Requests)
		}
		for _, r := range st.Rows {
			if r.Checked != base.Checked || r.HistoryAsOf != base.HistoryAsOf || r.LotChecked != base.LotChecked || r.LotsAsOf != base.LotsAsOf || r.Next <= now {
				t.Fatalf("HTTP %d replaced a timestamp", code)
			}
		}
		s, err := a.db.one("RU", base.ID)
		if err != nil || s.Failure != "" || s.Checked != base.Checked || s.LotsAsOf != base.LotsAsOf {
			t.Fatal("temporary outage persisted as a new snapshot")
		}
		for i := range a.status[base.ID].rows {
			a.status[base.ID].rows[i].LotsAsOf = now - staleFeedAfter - 1
		}
		if len(a.state().Rows) != 0 {
			t.Fatal("old quote remained visible after its original expiry")
		}
	}
}
