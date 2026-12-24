package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Watchlist cloud builds stay well below the shared EXBO quota: the desktop
// collector keeps its own limit and the server headers can lower both.
const cloudWatchlistLimit = 70

// Each build starts from the last published watchlist, not the age of the
// original seed database. Removing an ID in the bot must survive a restart.
func prepareWatchlist(a *App) error {
	path := filepath.Join(a.dir, "app-sync.json.gz")
	if raw, err := os.ReadFile(path); err == nil {
		bundle, err := decodeBundle(raw)
		if err != nil {
			return err
		}
		if n, err := mergeSyncBundle(a.db, bundle, timestamp()); err != nil {
			return err
		} else if n > 0 {
			if err := a.load(); err != nil {
				return err
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	// The desktop favourites in market.db may predate a Telegram /unwatch.
	// Leave them untouched on disk. Only this build uses the bot's list.
	a.cfg.Favorites = nil
	if err := restrictToWatchlist(a.dir, a); err != nil {
		return err
	}
	for _, item := range a.order {
		a.cfg.Favorites = append(a.cfg.Favorites, item.ID)
	}
	sort.SliceStable(a.order, func(i, j int) bool {
		left, right := a.status[a.order[i].ID], a.status[a.order[j].ID]
		if left.fail != right.fail {
			return !left.fail
		}
		return left.checked < right.checked
	})
	return nil
}

// A single pass instead of restarting in the middle of a multi-page request.
// The request ceiling is enforced at dispatch so outstanding responses can finish.
func publishWatchlist(parent context.Context, a *App, duration time.Duration, workers, budget int) error {
	if err := prepareWatchlist(a); err != nil {
		return err
	}
	a.src.compact = true
	a.src.rate.perMinute = cloudWatchlistLimit
	a.src.rate.maxRequests = budget
	ctx, cancel := context.WithTimeout(a.fetchCtx, duration)
	defer cancel()
	stop := context.AfterFunc(parent, cancel)
	defer stop()
	if err := parent.Err(); err != nil {
		return err
	}
	items := make(chan Item, len(a.order))
	for _, item := range a.order {
		items <- item
	}
	close(items)
	var wg sync.WaitGroup
	for range min(workers, len(a.order)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range items {
				if ctx.Err() != nil {
					return
				}
				a.mu.Lock()
				slot := a.status[item.ID]
				slot.busy = true
				t := task{ctx: ctx, slot: slot, item: item, cfg: a.cfg, fast: true}
				a.mu.Unlock()
				a.work(t)
			}
		}()
	}
	wg.Wait()
	if err := a.src.rate.save(a.dir); err != nil {
		return err
	}
	st := a.state()
	// Each ID was scheduled once. A previously cached row is not a new check.
	st.Checked = a.completed
	st.Waiting = max(0, st.Total-st.Checked-st.Failed)
	fmt.Printf("watchlist: total=%d checked=%d active=%d rows=%d requests=%d throttled=%d errors=%d warning=%q\n",
		st.Total, st.Checked, st.Active, len(st.Rows), st.Rate.Requests, st.Rate.Throttled, st.Rate.Errors, st.Warning)
	if err := parent.Err(); err != nil {
		return err
	}
	if st.Paused || st.LastSuccess == 0 || st.Checked == 0 {
		if st.Warning != "" {
			return fmt.Errorf("нет завершённых проверок (%s), предыдущая публикация сохранена", st.Warning)
		}
		return errors.New("нет завершённых проверок, предыдущая публикация сохранена")
	}
	if st.Active == 0 && (st.Checked < st.Total || st.Failed > 0 || st.Stale > 0) {
		return errors.New("неполная проверка без свежих лотов, предыдущая публикация сохранена")
	}
	if err := exportSyncBundle(a.dir, a.db, st, st.Now); err != nil {
		return err
	}
	return exportLatest(a.dir, st, st.Now)
}
