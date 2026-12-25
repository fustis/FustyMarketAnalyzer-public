package main

import (
	"net/http"
	"testing"
)

func TestLocalSnapshotReadErrorDoesNotPauseRun(t *testing.T) {
	a := testApp(t)
	if _, err := a.db.db.Exec(`UPDATE snapshots SET body=? WHERE region='RU' AND item='y3nmw'`, []byte("corrupt")); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	slot := a.status["y3nmw"]
	slot.busy = true
	a.mu.Unlock()
	requests := 0
	a.src = mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(500)
	})
	a.work(task{ctx: a.fetchCtx, slot: slot, item: a.items["y3nmw"], cfg: a.cfg, fast: true})
	if a.paused {
		t.Fatal("single item read error paused the whole run")
	}
	if requests != 0 {
		t.Fatalf("unreadable local snapshot still made %d requests", requests)
	}
	a.mu.RLock()
	m := a.status["y3nmw"]
	paused := a.paused
	a.mu.RUnlock()
	if m == nil || !m.fail || m.busy || len(m.rows) != 0 || paused {
		t.Fatalf("bad item state after local read error: %+v paused=%v", m, paused)
	}
	st := a.state()
	if st.Failed != 1 || st.Paused || st.Warning == "" || st.Active != 0 {
		t.Fatalf("unexpected state after local read error: failed=%d paused=%v active=%d warning=%q", st.Failed, st.Paused, st.Active, st.Warning)
	}
}

func TestOld429FailureIsNotAnItemFault(t *testing.T) {
	a := testApp(t)
	s := fixture(timestamp() - 2*hour)
	s.ID = "y3nmw"
	s.Failure = "Пауза по лимиту EXBO"
	s.Next = timestamp() + 3600
	if err := a.db.update("RU", s, nil); err != nil {
		t.Fatal(err)
	}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	m := a.status["y3nmw"]
	if m == nil || m.fail {
		t.Fatalf("old 429 failure kept as item fault: %+v", m)
	}
	if st := a.state(); st.Failed != 0 {
		t.Fatalf("failed count %d", st.Failed)
	}
}

func TestTransient429KeepsLiquidRows(t *testing.T) {
	a := testApp(t)
	before := a.state()
	if len(before.Rows) == 0 {
		t.Fatal("fixture has no visible rows")
	}
	a.src = mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "10")
		w.WriteHeader(429)
	})
	slot := a.status["y3nmw"]
	slot.busy = true
	a.work(task{ctx: a.fetchCtx, slot: slot, item: a.items["y3nmw"], cfg: a.cfg})
	st := a.state()
	if len(st.Rows) == 0 || st.Failed != 0 || st.Warning == "" {
		t.Fatalf("429 hid the row or lost the warning: rows=%d failed=%d warning=%q", len(st.Rows), st.Failed, st.Warning)
	}
	if m := a.status["y3nmw"]; m == nil || m.fail || m.busy || m.due <= timestamp() {
		t.Fatalf("bad retry slot: %+v", m)
	}
	snap, err := a.db.one("RU", "y3nmw")
	if err != nil || snap.Failure != "" {
		t.Fatalf("transient 429 wrote a failure: %q %v", snap.Failure, err)
	}
}

func TestDiscoveryGetsMostTasks(t *testing.T) {
	a := testApp(t)
	// New tracked gifts are hot-prioritized; park them to test discovery share.
	a.status["465r"].busy = true
	a.status["j0gv7"].busy = true
	fresh, refresh := 0, 0
	for i := range 8 {
		tsk, ok := a.take()
		if !ok {
			t.Fatalf("no task on round %d", i)
		}
		if tsk.item.ID == "y3nmw" {
			refresh++
		} else {
			fresh++
		}
		a.status[tsk.item.ID].busy = false
	}
	if fresh != 6 || refresh != 2 {
		t.Fatalf("discovery share: fresh=%d refresh=%d", fresh, refresh)
	}
}

func TestHistoryDiscoveryDepth(t *testing.T) {
	now := timestamp() - 60
	// 200 сделок за 27 часов уже покрывают сутки: вторая страница не нужна.
	dayData := history(now, 1, 100, 200, 500, "")
	src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") != "0" {
			t.Error("extra history page fetched after full 24h coverage")
		}
		reply(w, 1000, dayData, nil)
	})
	s, _, err := src.readHistory(t.Context(), "RU", itemTest, Snapshot{}, defaults(), false)
	if err != nil || len(s.Sales) != 200 || src.rate.state().Requests != 1 {
		t.Fatalf("full day: sales=%d requests=%d err=%v", len(s.Sales), src.rate.state().Requests, err)
	}
	// Свежие 200 сделок покрывают лишь 2 часа: для полных суток читается вторая страница.
	hot := history(now, 1, 100, 400, 36, "")
	other := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("offset") {
		case "0":
			reply(w, 400, hot[:200], nil)
		case "200":
			reply(w, 400, hot[200:], nil)
		default:
			t.Errorf("unexpected offset %s", r.URL.Query().Get("offset"))
		}
	})
	h, _, err := other.readHistory(t.Context(), "RU", itemTest, Snapshot{}, defaults(), false)
	if err != nil || len(h.Sales) != 400 || other.rate.state().Requests != 2 {
		t.Fatalf("hot item: sales=%d requests=%d err=%v", len(h.Sales), other.rate.state().Requests, err)
	}
	// Открытый предмет читает глубже (до 7 дней), даже если сутки уже есть.
	deep := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("offset") {
		case "0":
			reply(w, 400, hot[:200], nil)
		case "200":
			reply(w, 400, hot[200:], nil)
		default:
			t.Errorf("unexpected offset %s", r.URL.Query().Get("offset"))
		}
	})
	d, _, err := deep.readHistory(t.Context(), "RU", itemTest, Snapshot{}, defaults(), true)
	if err != nil || len(d.Sales) != 400 || deep.rate.state().Requests != 2 {
		t.Fatalf("deep item: sales=%d requests=%d err=%v", len(d.Sales), deep.rate.state().Requests, err)
	}
}

func TestCheckedHotQueueGetsPriorityOverColdRechecks(t *testing.T) {
	a := testApp(t)
	for _, m := range a.status {
		m.verified = true
		m.due = 0
	}
	a.status["465r"].busy = true
	a.status["j0gv7"].busy = true
	hot, cold := 0, 0
	for i := 0; i < 16; i++ {
		tsk, ok := a.take()
		if !ok {
			t.Fatalf("no task on round %d", i)
		}
		if tsk.item.ID == "y3nmw" {
			hot++
		} else {
			cold++
		}
		a.status[tsk.item.ID].busy = false
		a.status[tsk.item.ID].due = 0
	}
	if hot != 15 || cold != 1 {
		t.Fatalf("checked hot queue share: hot=%d cold=%d, want 15/1", hot, cold)
	}
}
