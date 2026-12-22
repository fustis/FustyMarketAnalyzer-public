package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// A watchlist build must publish a partial snapshot first: one history page
// even for a hot item that normally needs a second page.
func TestCompactHistoryReadsOnlyFirstPage(t *testing.T) {
	now := timestamp() - 60
	hot := history(now, 1, 100, 400, 36, "")
	old := Snapshot{ID: itemTest.ID, HistoryAsOf: now - 1200, HistoryFrom: now - day}
	old.Sales = []Sale{{Time: now - 8000, Amount: 1, Price: 55}}
	for _, tc := range []struct {
		name    string
		compact bool
		pages   int
	}{
		{"compact", true, 1},
		{"full", false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var offsets []string
			src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "/history") {
					t.Errorf("unexpected endpoint %s", r.URL.Path)
					return
				}
				mu.Lock()
				offsets = append(offsets, r.URL.Query().Get("offset"))
				mu.Unlock()
				// Same page for every offset: any extra fetch is visible below.
				reply(w, 400, hot[:200], nil)
			})
			src.compact = tc.compact
			s, added, err := src.readHistory(t.Context(), "RU", itemTest, old, defaults(), false)
			if err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			got := append([]string(nil), offsets...)
			mu.Unlock()
			if len(got) != tc.pages || src.rate.state().Requests != tc.pages {
				t.Fatalf("%s: history pages=%v requests=%d, want %d", tc.name, got, src.rate.state().Requests, tc.pages)
			}
			if got[0] != "0" || (tc.pages == 2 && got[1] != "200") {
				t.Fatalf("%s: unexpected offsets %v", tc.name, got)
			}
			// Cached old sale plus the single page; all 200 page rows pass filterNew.
			if s.TotalHistory != 400 || len(s.Sales) != 201 || len(added) != 200 {
				t.Fatalf("%s: sales=%d added=%d total=%d", tc.name, len(s.Sales), len(added), s.TotalHistory)
			}
			if !s.HistoryPartial || s.HistoryIssue == "" {
				t.Fatalf("%s: truncated history not marked partial: partial=%t issue=%q", tc.name, s.HistoryPartial, s.HistoryIssue)
			}
			if s.HistoryFrom != hot[199].Time {
				t.Fatalf("%s: history from %d, want %d", tc.name, s.HistoryFrom, hot[199].Time)
			}
			if tc.compact && s.HistoryIssue == repeatedPage {
				t.Fatalf("compact issue looks like a repeated page: %q", s.HistoryIssue)
			}
			if !tc.compact && s.HistoryIssue != repeatedPage {
				t.Fatalf("full mode issue %q, want %q", s.HistoryIssue, repeatedPage)
			}
		})
	}
}

// Compact mode reads the newest lots page and the best-price page, keeps the
// partial marker and never duplicates overlapping lots.
func TestCompactLotsReadsNewestAndBestWithoutDuplicates(t *testing.T) {
	now := timestamp() - 120
	newest := book(now, 1, "", 110, 105, 130, 140, 150, 160)
	best := book(now, 1, "", 90, 105, 120)
	var mu sync.Mutex
	var calls []string
	src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/lots") {
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			return
		}
		q := r.URL.Query()
		mu.Lock()
		calls = append(calls, q.Get("sort")+":"+q.Get("offset"))
		mu.Unlock()
		switch q.Get("sort") {
		case "time_created":
			if q.Get("offset") != "0" {
				t.Errorf("compact mode fetched an older lots page: offset=%s", q.Get("offset"))
				return
			}
			reply(w, 400, nil, newest)
		case "buyout_price":
			if q.Get("order") != "asc" {
				t.Errorf("best page order %q", q.Get("order"))
			}
			reply(w, 400, nil, best)
		default:
			t.Errorf("unexpected sort %q", q.Get("sort"))
		}
	})
	src.compact = true
	s, novel, err := src.readLots(t.Context(), "RU", itemTest, Snapshot{})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	got := append([]string(nil), calls...)
	mu.Unlock()
	want := []string{"time_created:0", "buyout_price:0"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || src.rate.state().Requests != 2 {
		t.Fatalf("lots calls=%v requests=%d, want %v", got, src.rate.state().Requests, want)
	}
	if !s.LotsPartial || s.LotsIssue == "" {
		t.Fatalf("truncated lots not marked partial: partial=%t issue=%q", s.LotsPartial, s.LotsIssue)
	}
	if s.TotalLots != 400 || s.ReadLots != 8 || len(s.Lots) != 8 {
		t.Fatalf("lots=%d read=%d total=%d, want 8/8/400", len(s.Lots), s.ReadLots, s.TotalLots)
	}
	if len(novel) != 0 {
		t.Fatalf("novel lots for an empty cache: %d", len(novel))
	}
	seen := map[Lot]bool{}
	for _, l := range s.Lots {
		if seen[l] {
			t.Fatalf("duplicate lot %+v", l)
		}
		seen[l] = true
	}
	if s.Lots[0].Price != 90 {
		t.Fatalf("cheapest lot first: %+v", s.Lots[0])
	}
}

// A finite build stops issuing through the limiter once maxRequests is spent.
func TestRequestBudgetStopsDispatch(t *testing.T) {
	g := &Limiter{maxRequests: 2}
	g.info = RateInfo{Limit: 100000, LastLive: timestamp()}
	for i := 0; i < 2; i++ {
		if err := g.wait(t.Context()); err != nil {
			t.Fatalf("wait %d: %v", i+1, err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := g.wait(ctx); !errors.Is(err, errRequestBudget) {
		t.Fatalf("over budget error %v, want %v", err, errRequestBudget)
	}
	if st := g.state(); st.Requests != 2 || st.Inflight != 2 {
		t.Fatalf("budget exceeded: %+v", st)
	}
}
