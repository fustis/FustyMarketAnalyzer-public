package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func mockSource(t *testing.T, serve http.HandlerFunc) *Source {
	t.Helper()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mock-only" || r.Method != "GET" || !strings.HasPrefix(r.URL.Path, "/RU/auction/") || r.URL.Query().Get("limit") != "200" || r.URL.Query().Get("additional") != "true" {
			t.Errorf("unexpected request %s", r.URL)
		}
		serve(w, r)
	}))
	t.Cleanup(local.Close)
	// All tests use a private loopback endpoint and a synthetic high allowance.
	g := &Limiter{info: RateInfo{Limit: 100000, LastLive: timestamp()}}
	return &Source{base: local.URL, rate: g, auth: &Session{http: local.Client(), token: "mock-only", expires: time.Now().Add(time.Hour), cred: Credentials{"1", "test-only-secret"}}}
}
func rawRows(p []Sale) []rawPrice {
	out := make([]rawPrice, 0, len(p))
	for _, v := range p {
		out = append(out, rawPrice{Time: time.Unix(v.Time, 0), Price: v.Price, Amount: v.Amount})
	}
	return out
}
func rawBook(lots []Lot) []rawLot {
	out := make([]rawLot, 0, len(lots))
	for _, v := range lots {
		out = append(out, rawLot{StartTime: time.Unix(v.Start, 0), EndTime: time.Unix(v.End, 0), BuyoutPrice: v.Price, Amount: v.Amount, ItemID: itemTest.ID})
	}
	return out
}
func reply(w http.ResponseWriter, n int, p []Sale, l []Lot) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"total": n, "prices": rawRows(p), "lots": rawBook(l)})
}
func TestHistoryDeduplicationAndPagination(t *testing.T) {
	for _, repeat := range []bool{false, true} {
		t.Run(fmt.Sprint(repeat), func(t *testing.T) {
			now := timestamp() - 5
			data := history(now, 50, 201, 57, 1200, "")
			source := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "/history") {
					t.Error("wrong endpoint")
				}
				switch r.URL.Query().Get("offset") {
				case "0":
					reply(w, 56, data[:30], nil)
				case "30":
					if repeat {
						reply(w, 56, data[:30], nil)
						return
					}
					reply(w, 56, data[29:55], nil)
				default:
					t.Error("bad offset")
				}
			})
			s, added, err := source.readHistory(t.Context(), "RU", itemTest, Snapshot{}, defaults(), false)
			if err != nil || len(added) > 0 || !s.HistoryPartial || s.HistoryIssue == "" {
				t.Fatalf("history %d, %v", len(added), err)
			}
			want := 55
			if repeat {
				want = 30
				if s.HistoryIssue != repeatedPage {
					t.Fatal(s.HistoryIssue)
				}
			}
			if len(s.Sales) != want || source.rate.state().Requests != 2 {
				t.Fatalf("sales=%d", len(s.Sales))
			}
			s2, added, err := source.readHistory(t.Context(), "RU", itemTest, s, defaults(), false)
			if err != nil || len(added) != 0 || len(s2.Sales) != want {
				t.Fatal("overlap was double-counted")
			}
		})
	}
}
func TestHistoryRejectsStaleReplay(t *testing.T) {
	src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Age", "1234")
		reply(w, 1, history(timestamp(), 1, 50, 1, 60, ""), nil)
	})
	old := fixture(timestamp())
	got, _, err := src.readHistory(t.Context(), "RU", itemTest, old, defaults(), false)
	if err == nil || got.HistoryAsOf != old.HistoryAsOf || len(got.Sales) != len(old.Sales) {
		t.Fatal("replaced history with an older cache entry")
	}
}
func TestBestPriceSupplementAndBidOnly(t *testing.T) {
	now := timestamp() - 120
	offers := book(now, 1, "", 105, 115, 130, 0, 500, 700)
	offers[4].End = now
	offers[5].Amount = 0
	src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch q.Get("sort") {
		case "time_created":
			if q.Get("order") != "desc" {
				t.Error("newest first")
			}
			reply(w, 16, nil, offers)
		case "buyout_price":
			if q.Get("order") != "asc" {
				t.Error("lowest first")
			}
			reply(w, 16, nil, book(now, 1, "", 85, 95))
		default:
			t.Error("wrong sort")
		}
	})
	s, novel, err := src.readLots(t.Context(), "RU", itemTest, Snapshot{})
	if err != nil || len(novel) != 0 || !s.LotsPartial || len(s.Lots) != 5 || s.Lots[0].Price != 85 || s.LotsIssue != repeatedPage || src.rate.state().Requests != 3 {
		t.Fatalf("%+v n=%d %v", s, len(novel), err)
	}
	s2, novel, err := src.readLots(t.Context(), "RU", itemTest, s)
	if err != nil || len(novel) > 0 || len(s2.Lots) != 5 {
		t.Fatal("duplicated lot")
	}
}
func TestTransientFailureRetry(t *testing.T) {
	for _, repeat := range []bool{false, true} {
		var count atomic.Int32
		src := mockSource(t, func(w http.ResponseWriter, req *http.Request) {
			if count.Add(1) == 1 || repeat {
				w.Header().Set("Content-Length", "1000")
				_, _ = io.WriteString(w, "partial")
				return
			}
			reply(w, 1, history(timestamp()-1, 1, 60, 1, 150, ""), nil)
		})
		p, err := src.fetch(t.Context(), "RU", itemTest, "history", 0)
		stat := src.rate.state()
		if count.Load() != 2 || stat.Requests != 2 || stat.Recent != 2 {
			t.Fatalf("A retry must use the shared quota exactly once: %+v", stat)
		}
		if repeat && (err == nil || stat.Recovered != 0 || stat.Errors != 2) {
			t.Fatalf("Unbounded retry or lost failure: %+v", stat)
		}
		if !repeat && (err != nil || stat.Recovered != 1 || stat.Errors != 1 || len(p.sales) != 1) {
			t.Fatalf("Failed recovery: %+v, %v", stat, err)
		}
	}
}

func TestMalformedAndRestrictedResponses(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		code   int
	}{
		{200, "{}", 502}, {200, `{"total":-1,"lots":[]}`, 502}, {200, "bad", 502},
		{400, `{"title":"Item is unavailable"}`, 400}, {401, "", 401}, {403, "", 403}, {429, "rate", 429}, {500, "private-error-details", 500},
	} {
		src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		})
		_, err := src.fetch(t.Context(), "RU", itemTest, "lots", 0)
		me, ok := err.(*MarketError)
		if !ok || me.Code != tc.code || strings.Contains(me.Error(), "private-error-details") {
			t.Errorf("status=%d error=%v", tc.status, err)
		}
		if src.rate.state().Requests != 1 {
			t.Fatal("Only a dropped connection can trigger a retry")
		}
		if tc.status == 400 && me.Title != "Этот предмет недоступен на аукционе" {
			t.Error(me.Title)
		}
		if tc.status == 429 && (src.rate.state().Throttled != 1 || src.rate.state().PausedUntil <= timestamp()) {
			t.Error("missing backoff")
		}
	}
}
func TestQuotaReadsLiveHeadersAndPersists(t *testing.T) {
	now := time.Now()
	h := http.Header{}
	h.Set("X-RateLimit-Limit", "400")
	h.Set("X-RateLimit-Remaining", "180")
	h.Set("X-RateLimit-Reset", fmt.Sprint(now.Add(20*time.Second).UnixMilli()))
	g := &Limiter{}
	if g.state().PerMinute != 40 {
		t.Fatal("missing startup guard")
	}
	g.observe(h, 200, now)
	if err := g.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	h.Set("X-RateLimit-Remaining", "390")
	g.observe(h, 200, time.Now())
	h.Set("CF-Cache-Status", "HIT")
	h.Set("X-RateLimit-Limit", "20000")
	g.observe(h, 200, time.Now())
	st := g.state()
	if st.Limit != 400 || st.PerMinute != 200 || st.Target < 130 || st.Target > 150 || !st.Shared || st.Cost != 2 || st.Recent != 1 || st.Remaining != 178 || st.CacheHits != 1 || st.Inflight != 0 {
		t.Fatalf("%+v", st)
	}
	h.Set("Retry-After", "35")
	g.observe(h, 429, now)
	st = g.state()
	if st.PausedUntil < now.Unix()+35 || st.Target != 100 {
		t.Fatal(st)
	}
	tmp := t.TempDir()
	if err := g.save(tmp); err != nil {
		t.Fatal(err)
	}
	g2 := loadLimiter(tmp)
	r := g2.state()
	if r.PausedUntil != st.PausedUntil || r.Recent != 1 || r.Target != 100 || r.Remaining != 178 {
		t.Fatalf("restart %+v", r)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if g2.wait(ctx) == nil || g2.state().Requests != 0 {
		t.Fatal("pause ignored")
	}
	if retryDelay("bad", now) != time.Minute || retryDelay("1.2", now) != 2*time.Second {
		t.Fatal("retry delay")
	}
}
func TestQuotaStopsWhenExhausted(t *testing.T) {
	for _, rolling := range []bool{false, true} {
		g := &Limiter{info: RateInfo{Limit: 400, LastLive: timestamp()}, remaining: 0}
		if rolling {
			g.lastMinute = make([]time.Time, 198)
			for k := range g.lastMinute {
				g.lastMinute[k] = time.Now()
			}
		} else {
			g.info.Reset = time.Now().Add(time.Minute).UnixMilli()
		}
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		err := g.wait(ctx)
		cancel()
		if err == nil || g.state().Requests != 0 {
			t.Fatal("exhausted rate allowed a request")
		}
	}
}

func TestNetworkFailurePauseAndSingleProbe(t *testing.T) {
	now := time.Now()
	g := &Limiter{}
	for range 24 {
		g.observe(http.Header{}, 0, now)
	}
	info := g.state()
	if !info.ConnectivityIssue || info.PausedUntil != now.Add(10*time.Second).Unix() || info.ConsecutiveErrors != 24 {
		t.Fatalf("pause %+v", info)
	}
	g.networkPause = time.Now().Add(-1 * time.Second)
	if err := g.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if g.probeUntil.Before(time.Now()) {
		t.Fatal("probe not reserved")
	}
	g.observe(http.Header{}, 502, time.Now())
	if g.networkBackoff != 20*time.Second {
		t.Fatalf("wrong delay %v", g.networkBackoff)
	}
	g.observe(http.Header{}, 200, time.Now())
	if info := g.state(); info.ConnectivityIssue || info.ConsecutiveErrors != 0 || info.PausedUntil > 0 {
		t.Errorf("recovery %+v", info)
	}
}
