package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// The server can set X-RateLimit-Reset a little ahead of our clock.
	resetGuard = 1500 * time.Millisecond
	// Normal server quota windows observed on RU are one minute.
	defaultWindow = time.Minute
)

var errRequestBudget = errors.New("достигнут лимит запросов сборки")

type RateInfo struct {
	ConsecutiveErrors, Recovered                                                      int
	ConnectivityIssue, Shared                                                         bool
	Target                                                                            int
	Limit, Remaining, Cost, PerMinute, Recent, CacheHits, Requests, Errors, Throttled int
	Inflight, Reserve, Foreign                                                        int
	Reset, PausedUntil, Next, LastOK, LastLive                                        int64
}
type Limiter struct {
	queue                                   sync.Mutex
	mu                                      sync.Mutex
	info                                    RateInfo
	next, paused, slowUntil                 time.Time
	sharedUntil, lastThrottle               time.Time
	networkPause, probeUntil, recoveryUntil time.Time
	networkBackoff                          time.Duration
	lastMinute                              []time.Time
	cost, remaining                         int
	inflight, windowIssued                  int
	window                                  time.Duration
	externalRate                            float64
	// Optional ceilings for a finite watchlist build, in addition to the API budget.
	perMinute, maxRequests int
}

func (g *Limiter) maxRate(now time.Time) int {
	rate := 40 // Conservative startup if all headers are cached or absent.
	if g.info.Limit > 0 && now.Unix()-g.info.LastLive < 900 {
		rate = max(1, g.info.Limit/max(g.cost, 2))
	}
	return rate
}
func (g *Limiter) currentWindow() time.Duration {
	if g.window >= 30*time.Second && g.window <= 90*time.Second {
		return g.window
	}
	return defaultWindow
}
func (g *Limiter) shared(now time.Time) bool {
	return !g.sharedUntil.IsZero() && now.Before(g.sharedUntil)
}

func (g *Limiter) expireShared(now time.Time) {
	if !g.sharedUntil.IsZero() && !now.Before(g.sharedUntil) {
		g.sharedUntil = time.Time{}
		g.externalRate = 0
	}
}

func (g *Limiter) issuedInWindow(now time.Time) int {
	if g.info.Reset <= 0 {
		return 0
	}
	reset := time.UnixMilli(g.info.Reset)
	start := reset.Add(-g.currentWindow())
	n := 0
	for _, t := range g.lastMinute {
		if !t.Before(start) && t.Before(reset) {
			n++
		}
	}
	return n
}

// Keep a reserve for the other process using the same quota (a second copy or
// a shared VPN address), for jitter, and for requests already in flight.
func (g *Limiter) reservePoints(now time.Time) int {
	g.expireShared(now)
	cost := max(2, g.cost)
	if g.info.Limit <= 0 {
		return cost * 6
	}
	reserve := g.info.Limit / 8
	if g.shared(now) {
		reserve = g.info.Limit / 4
		// Another consumer keeps spending until the window ends.
		// Reserve what it is likely to use before our next chance,
		// with a safety margin, so its requests do not hit zero.
		if g.externalRate > 0 && g.info.Reset > 0 {
			if remain := time.UnixMilli(g.info.Reset).Sub(now).Seconds(); remain > 0 {
				if need := int(g.externalRate * remain * 1.25); need > reserve {
					reserve = need
				}
			}
		}
	}
	if reserve < cost*6 {
		reserve = cost * 6
	}
	// Never reserve so much that the app cannot spend even a few requests:
	// almost-paused is represented by target() returning 1 per minute.
	if max := max(0, g.info.Limit-cost*4); reserve > max {
		reserve = max
	}
	return reserve
}

// The budget pacing below spreads the usable part of the window over its full
// duration. Target is the corresponding conservative minute rate.
func (g *Limiter) target(now time.Time) int {
	limit := g.maxRate(now)
	rate := limit
	if now.Before(g.slowUntil) {
		rate = max(1, limit/2)
	}
	if g.info.Limit > 0 {
		usable := g.info.Limit - g.reservePoints(now)
		if usable < max(2, g.cost) {
			return 1
		}
		if r := usable / max(2, g.cost); r < rate {
			rate = r
		}
	}
	if g.perMinute > 0 {
		rate = min(rate, g.perMinute)
	}
	return max(1, rate)
}
func (g *Limiter) trim(now time.Time) {
	cutoff := now.Add(-time.Minute)
	for len(g.lastMinute) > 0 && !g.lastMinute[0].After(cutoff) {
		g.lastMinute = g.lastMinute[1:]
	}
}
func (g *Limiter) state() RateInfo {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.trim(now)
	g.expireShared(now)
	info := g.info
	info.ConnectivityIssue = g.networkBackoff > 0
	info.PausedUntil = 0
	if now.Before(g.networkPause) {
		info.PausedUntil = g.networkPause.Unix()
	}
	info.Shared = g.shared(now)
	info.PerMinute = g.maxRate(now)
	info.Target = g.target(now)
	info.Recent = len(g.lastMinute)
	info.Cost = max(2, g.cost)
	info.Remaining = g.remaining
	info.Inflight = g.inflight
	info.Reserve = g.reservePoints(now)
	info.Foreign = int(math.Round(g.externalRate * 60 / float64(max(2, g.cost))))
	if g.next.After(now) {
		info.Next = g.next.UnixMilli()
	}
	if g.paused.After(now) {
		info.PausedUntil = max(info.PausedUntil, g.paused.Unix())
	}
	return info
}

// advance rolls the local budget to the new server window once its boundary
// (plus a small clock-skew guard) has passed. EXBO charges requests on arrival
// (responses themselves are held for ~10 seconds), so requests still in flight
// were already charged to the old window and must not be subtracted again from
// the fresh budget.
func (g *Limiter) advance(now time.Time) {
	if g.info.Limit <= 0 || g.info.Reset <= 0 {
		return
	}
	win := g.currentWindow()
	end := time.UnixMilli(g.info.Reset)
	if now.Before(end.Add(resetGuard)) {
		return
	}
	steps := now.Sub(end.Add(resetGuard))/win + 1
	end = end.Add(steps * win)
	g.info.Reset = end.UnixMilli()
	g.remaining = max(0, g.info.Limit)
	g.windowIssued = 0
}

func (g *Limiter) wait(ctx context.Context) error {
	g.queue.Lock()
	defer g.queue.Unlock()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		g.mu.Lock()
		if g.maxRequests > 0 && g.info.Requests >= g.maxRequests {
			g.mu.Unlock()
			return errRequestBudget
		}
		now := time.Now()
		g.trim(now)
		g.advance(now)
		rate := g.target(now)
		cost := max(2, g.cost)
		due := g.next
		if len(g.lastMinute) >= rate {
			cutoff := g.lastMinute[len(g.lastMinute)-rate].Add(time.Minute)
			if cutoff.After(due) {
				due = cutoff
			}
		}
		if g.paused.After(due) {
			due = g.paused
		}
		due = maxTime(due, maxTime(g.networkPause, g.probeUntil))
		budget := g.info.Limit > 0 && g.info.Reset > 0
		if budget {
			at := time.UnixMilli(g.info.Reset)
			if !now.Before(at) {
				// Between the deadline and the guard we already treat the
				// window as finished and wait for the next one.
				if gate := at.Add(resetGuard); gate.After(due) {
					due = gate
				}
			} else if g.remaining-g.reservePoints(now) < cost {
				if gate := at.Add(resetGuard); gate.After(due) {
					due = gate
				}
			}
		}
		if !now.Before(due) {
			delay := (time.Minute + time.Duration(rate-1)) / time.Duration(rate)
			if budget {
				at := time.UnixMilli(g.info.Reset)
				slots := (g.remaining - g.reservePoints(now)) / cost
				if slots > 0 && at.After(now) {
					if spacing := at.Sub(now) / time.Duration(slots); spacing > delay {
						delay = spacing
					}
				}
				g.remaining = max(0, g.remaining-cost)
				g.windowIssued++
			}
			g.lastMinute = append(g.lastMinute, now)
			g.inflight++
			if g.networkBackoff > 0 {
				g.probeUntil = now.Add(50 * time.Second)
			}
			if now.Before(g.recoveryUntil) {
				delay = max(delay, time.Second)
			}
			g.next = now.Add(delay)
			g.info.Requests++
			g.mu.Unlock()
			return nil
		}
		g.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(time.Until(due), time.Second)):
		}
	}
}
func retryDelay(s string, now time.Time) time.Duration {
	if n, err := strconv.ParseFloat(s, 64); err == nil && n > 0 && n < 1e8 {
		return time.Duration(math.Ceil(n)) * time.Second
	}
	if stamp, err := http.ParseTime(s); err == nil && stamp.After(now) {
		return stamp.Sub(now)
	}
	return time.Minute
}
func cachedHeader(h http.Header) bool {
	age, _ := strconv.Atoi(h.Get("Age"))
	v := strings.ToUpper(h.Get("CF-Cache-Status"))
	return age > 0 || v == "HIT" || v == "STALE" || v == "UPDATING"
}
func (g *Limiter) abandoned() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.probeUntil = time.Time{}
	if g.inflight > 0 {
		g.inflight--
	}
}

func (g *Limiter) recovered() {
	g.mu.Lock()
	g.info.Recovered++
	g.mu.Unlock()
}

// An interruption can affect many simultaneous requests.
// Stop sending after three failures, then try one request per retry window.
func (g *Limiter) connectivity(code int, now time.Time) {
	if code == 0 || code == 408 || code >= 500 {
		g.info.ConsecutiveErrors++
		if g.info.ConsecutiveErrors >= 3 && !g.networkPause.After(now) {
			g.networkBackoff = min(2*time.Minute, max(10*time.Second, 2*g.networkBackoff))
			g.networkPause = now.Add(g.networkBackoff)
			g.probeUntil = time.Time{}
		}
		return
	}
	if g.networkBackoff > 0 {
		g.recoveryUntil = now.Add(15 * time.Second)
	}
	g.info.ConsecutiveErrors = 0
	g.networkBackoff = 0
	g.networkPause = time.Time{}
	g.probeUntil = time.Time{}
}

// checkShared compares the server's remaining budget with our own issued
// requests in this window. A large unexplained drop means another copy or
// another user behind the same address is spending the same quota.
func (g *Limiter) checkShared(now time.Time, left, cost, inflight int) {
	if g.info.Limit <= 0 || g.info.Reset <= 0 {
		return
	}
	reset := time.UnixMilli(g.info.Reset)
	elapsed := now.Sub(reset.Add(-g.currentWindow())).Seconds()
	if elapsed < 2 {
		return
	}
	// The server charges a request when it arrives, so the part of the used
	// quota not explained by our issued/in-flight requests is caused by
	// someone else.
	used := g.info.Limit - left
	own := max(g.windowIssued, inflight)
	extNow := float64(used - cost*own)
	if extNow < 0 {
		extNow = 0
	}
	if elapsed >= 5 {
		sample := extNow / elapsed
		if g.externalRate == 0 {
			g.externalRate = sample
		} else {
			g.externalRate = 0.8*g.externalRate + 0.2*sample
		}
	}
	if extNow > float64(max(4*cost, g.info.Limit/20)) ||
		(g.externalRate > 1 && extNow > float64(g.info.Limit)/8) {
		g.sharedUntil = now.Add(90 * time.Second)
	}
}

func (g *Limiter) observe(h http.Header, code int, now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.connectivity(code, now)
	inflightBefore := g.inflight
	if g.inflight > 0 {
		g.inflight--
	}
	inf := &g.info
	if code == 200 {
		inf.LastOK = now.Unix()
	} else if code != 400 {
		inf.Errors++
	}
	if cachedHeader(h) {
		inf.CacheHits++
	} else {
		limit, lerr := strconv.Atoi(h.Get("X-RateLimit-Limit"))
		left, rerr := strconv.Atoi(h.Get("X-RateLimit-Remaining"))
		reset, _ := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64)
		if reset > 1e9 && reset < 1e11 {
			reset *= 1000
		}
		// Report headers may arrive out of order. Accept a live window whose
		// reset is ahead of our clock and ignore stale or impossible values.
		if limit >= 2 && limit <= 100000 && lerr == nil && rerr == nil && left >= 0 && left <= limit &&
			reset > now.UnixMilli() && reset < now.Add(10*time.Minute).UnixMilli() {
			if x, _ := strconv.Atoi(h.Get("X-RateLimit-Cost")); x > 0 && x <= limit {
				g.cost = max(g.cost, x)
			}
			cost := max(2, g.cost)
			if inf.Reset == 0 || reset > inf.Reset+1000 {
				if inf.Reset > 0 {
					if d := time.Duration(reset-inf.Reset) * time.Millisecond; d >= 30*time.Second && d <= 90*time.Second {
						g.window = d
					}
				}
				inf.Reset = reset
				// Headers already include ours that reached the server.
				// Do not subtract in-flight twice: responses are held ~10 s
				// while the quota is consumed on arrival.
				g.remaining = max(0, left)
				g.windowIssued = g.issuedInWindow(now)
			} else if reset >= inf.Reset-1000 {
				if left < g.remaining {
					g.remaining = max(0, left)
				}
			}
			inf.Limit = limit
			inf.LastLive = now.Unix()
			if code == 200 {
				g.checkShared(now, left, cost, inflightBefore)
			}
		}
	}
	if code == 429 {
		inf.Throttled++
		until := now.Add(retryDelay(h.Get("Retry-After"), now))
		if inf.Reset > 0 {
			if at := time.UnixMilli(inf.Reset); at.After(until) {
				until = at
			}
		}
		until = until.Add(resetGuard)
		g.paused = maxTime(g.paused, until)
		cooldown := 120 * time.Second
		if !g.lastThrottle.IsZero() && now.Sub(g.lastThrottle) < 5*time.Minute && now.Sub(g.lastThrottle) >= 10*time.Second {
			if current := g.slowUntil.Sub(now); current > cooldown {
				cooldown = min(10*time.Minute, current*2)
			}
		}
		g.lastThrottle = now
		g.slowUntil = maxTime(g.slowUntil, g.paused.Add(cooldown))
	}
	if code == 403 || code == 503 {
		g.paused = maxTime(g.paused, now.Add(retryDelay(h.Get("Retry-After"), now)))
	}
}
func maxTime(t, u time.Time) time.Time {
	if t.After(u) {
		return t
	}
	return u
}

// Carry the current rolling window and server pauses across normal restarts.
// This file contains only times and counters. No tokens or HTTP headers.
type quotaRecord struct {
	At, Next, Paused, SlowUntil, SharedUntil time.Time
	Starts                                   []time.Time
	Limit, Remaining, Cost                   int
	Reset, Live                              int64
	Window                                   int64
	ExternalRate                             float64
}

func (g *Limiter) save(dir string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.trim(now)
	g.expireShared(now)
	q := quotaRecord{At: now, Next: g.next, Paused: g.paused, SlowUntil: g.slowUntil,
		SharedUntil: g.sharedUntil, ExternalRate: g.externalRate, Starts: g.lastMinute,
		Limit: g.info.Limit, Remaining: g.remaining, Cost: g.cost, Reset: g.info.Reset, Live: g.info.LastLive,
		Window: g.currentWindow().Milliseconds()}
	b, err := json.Marshal(q)
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "quota.json")
	if err = os.WriteFile(file+".tmp", b, 0600); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}
func loadLimiter(dir string) *Limiter {
	g := &Limiter{}
	b, err := os.ReadFile(filepath.Join(dir, "quota.json"))
	if err != nil || len(b) > 4<<20 {
		return g
	}
	var q quotaRecord
	now := time.Now()
	if json.Unmarshal(b, &q) != nil || q.At.After(now.Add(time.Second)) || q.Limit < 0 || q.Limit > 100000 || q.Cost < 0 || q.Cost > max(q.Limit, 2) || q.Remaining > q.Limit || q.Remaining < 0 || len(q.Starts) > 400 {
		return g
	}
	if q.Paused.After(now) {
		g.paused = q.Paused
	}
	if q.SlowUntil.After(now) {
		g.slowUntil = q.SlowUntil
	}
	if q.SharedUntil.After(now) && q.ExternalRate >= 0 && q.ExternalRate < 1e6 {
		g.sharedUntil = q.SharedUntil
		g.externalRate = q.ExternalRate
	}
	if q.Limit > 0 {
		if q.Reset <= now.UnixMilli() || q.Reset > now.Add(3*time.Minute).UnixMilli() {
			return g
		}
	}
	if q.Window >= 30000 && q.Window <= 90000 {
		g.window = time.Duration(q.Window) * time.Millisecond
	}
	if now.Sub(q.At) > time.Minute {
		return g
	}
	if q.Next.Before(now.Add(time.Minute)) {
		g.next = q.Next
	}
	g.lastMinute = q.Starts
	g.trim(now)
	g.info.Limit = q.Limit
	g.info.LastLive = min(now.Unix(), q.Live)
	g.info.Reset = q.Reset
	g.remaining = q.Remaining
	g.cost = q.Cost
	if q.Limit > 0 && q.Reset > 0 {
		start := q.Reset - g.currentWindow().Milliseconds()
		for _, t := range g.lastMinute {
			if ms := t.UnixMilli(); ms >= start && ms < q.Reset {
				g.windowIssued++
			}
		}
	}
	return g
}
