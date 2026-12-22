package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func rateHeaders(limit, remaining int, reset time.Time) http.Header {
	h := http.Header{}
	h.Set("X-RateLimit-Limit", strconv.Itoa(limit))
	h.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	h.Set("X-RateLimit-Reset", strconv.FormatInt(reset.UnixMilli(), 10))
	return h
}

func TestSharedQuotaPacing(t *testing.T) {
	now := time.Now()
	g := &Limiter{}
	h := rateHeaders(400, 390, now.Add(30*time.Second))
	g.observe(h, 200, now)
	st := g.state()
	if st.Shared || st.Target != 175 || st.Remaining != 390 || st.Inflight != 0 {
		t.Fatalf("initial state: %+v", st)
	}
	if err := g.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	st = g.state()
	if st.Requests != 1 || st.Inflight != 1 || st.Remaining != 388 || st.Recent != 1 {
		t.Fatalf("after issue: %+v", st)
	}
	if d := time.Until(time.UnixMilli(st.Next)); d <= 0 || d > time.Second {
		t.Fatalf("pacing next: %v", d)
	}
	g.observe(rateHeaders(400, 360, now.Add(30*time.Second)), 200, time.Now())
	st = g.state()
	if !st.Shared || st.Target != 150 || st.Remaining != 360 || st.Inflight != 0 {
		t.Fatalf("after shared burn: %+v", st)
	}
}

func TestWindowRolloverDoesNotDoubleCountInflight(t *testing.T) {
	now := time.Now()
	g := &Limiter{cost: 2, inflight: 3, window: time.Minute}
	g.info = RateInfo{Limit: 400, LastLive: now.Unix(), Reset: now.Add(-5 * time.Second).UnixMilli()}
	if err := g.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	st := g.state()
	// The server charges on arrival: in-flight responses from the old window
	// were already paid there, so the fresh window starts with full limit
	// minus the one request issued right now.
	if st.Requests != 1 || st.Inflight != 4 || st.Remaining != 398 {
		t.Fatalf("after rollover: %+v", st)
	}
	reset := time.UnixMilli(st.Reset)
	if reset.Before(now.Add(50*time.Second)) || reset.After(now.Add(61*time.Second)) {
		t.Fatalf("new reset %v", reset)
	}
}

func TestSharedReserveStopsBeforeWindowEnd(t *testing.T) {
	now := time.Now()
	g := &Limiter{cost: 2, remaining: 60, window: time.Minute, sharedUntil: now.Add(time.Minute)}
	g.info = RateInfo{Limit: 400, LastLive: now.Unix(), Reset: now.Add(20 * time.Second).UnixMilli()}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
	defer cancel()
	if err := g.wait(ctx); err == nil || g.state().Requests != 0 {
		t.Fatal("shared reserve must stop issues before the window ends")
	}
	// Без общего расхода тот же остаток ещё доступен.
	alone := &Limiter{cost: 2, remaining: 60, window: time.Minute}
	alone.info = RateInfo{Limit: 400, LastLive: now.Unix(), Reset: now.Add(20 * time.Second).UnixMilli()}
	if err := alone.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if alone.state().Requests != 1 || alone.state().Remaining != 58 {
		t.Fatalf("alone: %+v", alone.state())
	}
}

func TestExternalConsumptionRateFromHeaders(t *testing.T) {
	now := time.Now()
	reset := now.Add(50 * time.Second)
	g := &Limiter{}
	g.observe(rateHeaders(400, 380, reset), 200, now)
	// Через 5 секунд мы выдали ещё 2 запроса (4 ед.), а остаток упал на 32:
	// 28 ед. израсходовал другой потребитель.
	g.windowIssued = 3
	g.observe(rateHeaders(400, 348, reset), 200, now.Add(5*time.Second))
	if g.externalRate < 1.5 || g.externalRate > 4.5 {
		t.Fatalf("external rate %v", g.externalRate)
	}
	if !g.shared(now.Add(5 * time.Second)) {
		t.Fatal("shared quota not detected")
	}
	// Свои запросы «в полёте» не должны выглядеть чужим расходом.
	clean := &Limiter{cost: 2, inflight: 35}
	clean.observe(rateHeaders(400, 330, reset), 200, now)
	if clean.shared(now) || clean.state().Shared {
		t.Fatalf("own in-flight requests flagged as foreign: %+v", clean.state())
	}
}

func TestHeavySharedConsumptionBlocksIssues(t *testing.T) {
	now := time.Now()
	g := &Limiter{cost: 2, window: time.Minute, remaining: 100, sharedUntil: now.Add(time.Minute), externalRate: 6}
	g.info = RateInfo{Limit: 400, LastLive: now.Unix(), Reset: now.Add(30 * time.Second).UnixMilli()}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
	defer cancel()
	if err := g.wait(ctx); err == nil || g.state().Requests != 0 {
		t.Fatal("heavy external burn must keep the shared reserve intact")
	}
	alone := &Limiter{cost: 2, window: time.Minute, remaining: 100}
	alone.info = g.info
	if err := alone.wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if alone.state().Requests != 1 {
		t.Fatal("without shared consumption the same budget is usable")
	}
}

func TestThrottleBackoffEscalatesOnRepeated429(t *testing.T) {
	now := time.Now()
	g := &Limiter{}
	h := rateHeaders(400, 0, now.Add(20*time.Second))
	h.Set("Retry-After", "35")
	g.observe(h, 429, now)
	st := g.state()
	if st.Throttled != 1 || st.Target != 100 || st.PausedUntil < now.Add(35*time.Second).Unix() {
		t.Fatalf("first 429: %+v", st)
	}
	if d := g.slowUntil.Sub(g.paused); d != 120*time.Second {
		t.Fatalf("first cooldown: %v", d)
	}
	now2 := now.Add(30 * time.Second)
	h2 := rateHeaders(400, 0, now2.Add(20*time.Second))
	h2.Set("Retry-After", "5")
	g.observe(h2, 429, now2)
	if d := g.slowUntil.Sub(g.paused); d < 180*time.Second {
		t.Fatalf("repeated 429 did not prolong cooldown: %v", d)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if err := g.wait(ctx); err == nil || g.state().Requests != 0 {
		t.Fatal("pause after 429 ignored")
	}
}

func TestObserveDoesNotDoubleCountInflight(t *testing.T) {
	now := time.Now()
	reset := now.Add(30 * time.Second)
	g := &Limiter{cost: 2, inflight: 5, windowIssued: 10, window: time.Minute}
	for i := 0; i < 10; i++ {
		g.lastMinute = append(g.lastMinute, now.Add(-time.Duration(10-i)*time.Second))
	}
	g.info = RateInfo{Limit: 400, LastLive: now.Unix()}
	g.observe(rateHeaders(400, 380, reset), 200, now)
	st := g.state()
	if st.Remaining != 380 || st.Shared {
		t.Fatalf("headers already include our arrived requests: %+v", st)
	}
	if st.Target != 175 {
		t.Fatalf("target %d, want 175", st.Target)
	}
}

func TestThrottle429DoesNotLookLikeSharedQuota(t *testing.T) {
	now := time.Now()
	g := &Limiter{}
	h := rateHeaders(400, 0, now.Add(20*time.Second))
	h.Set("Retry-After", "5")
	g.observe(h, 429, now)
	st := g.state()
	if st.Shared || st.Target != 100 {
		t.Fatalf("429 should not be classified as another consumer: %+v", st)
	}
}

func TestSharedExpiresAndRestoresTarget(t *testing.T) {
	now := time.Now()
	g := &Limiter{cost: 2, sharedUntil: now.Add(-time.Second), externalRate: 5}
	g.info = RateInfo{Limit: 400, LastLive: now.Unix(), Reset: now.Add(30 * time.Second).UnixMilli(), LastOK: now.Unix()}
	st := g.state()
	if st.Shared || st.Foreign != 0 || st.Target != 175 || st.Reserve != 50 {
		t.Fatalf("expired shared state must restore full pace: %+v", st)
	}
}

func TestLoadLimiterKeepsPauseWithStaleReset(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	q := quotaRecord{At: now, Paused: now.Add(time.Minute), SlowUntil: now.Add(2 * time.Minute),
		Limit: 400, Remaining: 0, Cost: 2, Reset: now.Add(-time.Second).UnixMilli()}
	b, _ := json.Marshal(q)
	if err := os.WriteFile(filepath.Join(dir, "quota.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	g := loadLimiter(dir)
	st := g.state()
	if st.PausedUntil < now.Add(50*time.Second).Unix() || !g.slowUntil.After(now) {
		t.Fatalf("pause lost with stale reset: %+v", st)
	}
}

func TestThrottleBurstDoesNotEscalateCooldown(t *testing.T) {
	now := time.Now()
	g := &Limiter{}
	h := rateHeaders(400, 0, now.Add(20*time.Second))
	g.observe(h, 429, now)
	first := g.slowUntil.Sub(g.paused)
	g.observe(h, 429, now.Add(2*time.Second))
	if got := g.slowUntil.Sub(g.paused); got != first {
		t.Fatalf("same burst escalated cooldown: %v -> %v", first, got)
	}
}
