package main

import (
	"context"
	"slices"
	"time"
)

// time.Ticker may stop during suspend. Compare wall-clock samples, not
// monotonic durations or buffered tick timestamps. A clock correction also
// merits a fresh check when the gap is large enough to outlive a request.
func (a *App) watchResume() {
	last := timestamp()
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-t.C:
				now := timestamp()
				a.afterGap(last, now)
				last = now
			}
		}
	}()
}

func (a *App) afterGap(last, now int64) {
	if last <= 0 || now-last < 45 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ctx.Err() != nil || a.resumedAt >= now {
		return
	}
	a.resumedAt = now
	a.changes++
	a.dropOffersCache()
	// Do not touch the user's pause setting, credentials or quota. Existing
	// workers release their own busy slots and cannot publish canceled fetches.
	a.cancelFetch()
	a.src.auth.http.CloseIdleConnections()
	a.src.rate.afterGap(time.Unix(now, 0))
	if a.paused {
		return
	}
	a.fetchCtx, a.cancelFetch = context.WithCancel(a.ctx)
	if a.cloudRefresh != nil {
		a.requestCloud()
	}
	if !a.enabled || a.cloudOnly {
		return
	}
	for id, m := range a.status {
		if m.skip || m.fail && m.due > now || a.cloudFresh(id, now) {
			continue
		}
		// Keep the previous ranking for the recovery queue only. Old prices
		// are still hidden by the normal freshness and demand checks.
		rank := 0
		if len(m.rows) > 0 {
			rank = 1
			for _, r := range m.rows {
				if r.Trade != nil && r.Trade.Best {
					rank = 4
					break
				}
				if r.DayNight.Watch != nil {
					rank = 2
				}
			}
		}
		if slices.Contains(a.cfg.Favorites, id) {
			rank = max(rank, 3)
		}
		if a.focus == id {
			rank = 5
		}
		if rank == 0 || (now-last < 120 && m.due > now && rank < 4) {
			continue
		}
		m.warm = true
		m.restore = rank
		m.due = min(m.due, now)
	}
}

// Switch old deadlines to wall time once. This releases expired pacing
// slots after sleep without ignoring a future Retry-After or an in-flight call.
func (g *Limiter) afterGap(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, v := range []*time.Time{&g.next, &g.paused, &g.slowUntil, &g.sharedUntil, &g.lastThrottle, &g.networkPause, &g.probeUntil, &g.recoveryUntil} {
		*v = v.Round(0)
	}
	for i := range g.lastMinute {
		g.lastMinute[i] = g.lastMinute[i].Round(0)
	}
	g.trim(now)
	g.expireShared(now)
	g.advance(now)
}
