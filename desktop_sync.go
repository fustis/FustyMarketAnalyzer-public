package main

import (
	"errors"
	"time"
)

// Leave room for the remote watchlist (at most 45 auction requests/minute).
// The server headers, Retry-After and shared-budget detection can lower this.
const hybridLocalLimit = 90

// This is the entire cloud status exposed to the UI. Never return CloudConfig.
type CloudStatus struct {
	Hybrid, LocalReady, Busy                                      bool
	Region, Error                                                 string
	Interval, LastAttempt, LastSync, ExportedAt, NewestLots, Next int64
	Requests, Successes, Total, Fresh                             int
}

func (a *App) initCloud(cfg CloudConfig, only bool) {
	a.cloudOnly = only
	a.cloudRefresh = make(chan struct{}, 1)
	a.cloud = CloudStatus{Hybrid: !only, Interval: int64(cfg.pollInterval() / time.Second)}
}

// Called with a.mu held. The cloud and desktop can be on different regions.
func (a *App) cloudFresh(id string, now int64) bool {
	if a.cloud.Region != a.cfg.Region {
		return false
	}
	at := a.cloudTimes[id]
	return at > 0 && now-at <= 20*60
}

// Coalesce concurrent clicks without spawning additional HTTP requests.
func (a *App) requestCloud() {
	select {
	case a.cloudRefresh <- struct{}{}:
	default:
	}
}

func (a *App) startCloud() {
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		for a.ctx.Err() == nil {
			a.syncCloud()
			a.mu.RLock()
			interval := time.Duration(a.cloud.Interval) * time.Second
			a.mu.RUnlock()
			timer := time.NewTimer(interval)
			select {
			case <-a.ctx.Done():
				timer.Stop()
				return
			case <-a.cloudRefresh:
				timer.Stop()
			case <-timer.C:
			}
		}
	}()
}

func (a *App) syncCloud() {
	a.mu.Lock()
	if a.paused || a.ctx.Err() != nil || a.cloud.Busy {
		a.mu.Unlock()
		return
	}
	ctx := a.fetchCtx
	a.cloud.Busy = true
	a.cloud.LastAttempt = timestamp()
	a.cloud.Next = 0
	a.mu.Unlock()

	cfg, found, err := loadCloudConfig(a.dir)
	var bundle SyncBundle
	if err == nil {
		switch {
		case !found:
			err = errors.New("не найден файл cloud.json")
		case cfg.cloudOnly() != a.cloudOnly || cfg.Collect == "local":
			err = errors.New("режим изменился, перезапусти приложение")
		default:
			a.mu.Lock()
			a.cloud.Interval = int64(cfg.pollInterval() / time.Second)
			a.cloud.Requests++
			a.mu.Unlock()
			bundle, err = fetchBundle(ctx, cfg)
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cloud.Busy = false
	a.cloud.Next = timestamp() + a.cloud.Interval
	a.changes++
	if ctx.Err() != nil || a.paused {
		return
	}
	if err == nil {
		err = a.applyCloud(bundle)
	}
	if err != nil {
		if a.cloud.Error == "" {
			lifecycle("cloud sync failed")
		}
		a.cloud.Error = err.Error()
		return
	}
	if a.cloud.LastSync == 0 || a.cloud.Error != "" {
		lifecycle("cloud sync ok")
	} else if bundle.ExportedAt > a.cloud.ExportedAt {
		lifecycle("cloud refresh")
	}
	a.cloud.Error = ""
	a.cloud.Successes++
	a.cloud.LastSync = timestamp()
	a.cloud.ExportedAt = bundle.ExportedAt
}

// The HTTP request is outside the lock. Merge under the same lock as work()
// so a delayed download cannot overwrite a more recent desktop observation.
func (a *App) applyCloud(b SyncBundle) error {
	now := timestamp()
	if b.ExportedAt <= 0 || b.ExportedAt > now+120 {
		return errors.New("неверное время публикации облака")
	}
	if b.Region == a.cloud.Region && b.ExportedAt < a.cloud.ExportedAt {
		return errors.New("облако вернуло старую публикацию")
	}
	if b.Region != a.cfg.Region {
		return errors.New("регион облака отличается от выбранного региона")
	}
	if len(b.Snapshots) == 0 {
		return errors.New("облако ещё не опубликовало данные")
	}
	if len(b.Snapshots) > 5000 || len(b.IDs) > 5000 {
		return errors.New("слишком большой список облака")
	}
	checked := make(map[string]int64, len(b.Snapshots))
	for _, id := range b.IDs {
		if _, ok := a.items[id]; ok {
			checked[id] = 0
		}
	}
	var newest, newestSale, newestLot int64
	for _, s := range b.Snapshots {
		item, ok := a.items[s.ID]
		if !ok || outdated(s, item) {
			continue
		}
		if max(s.HistoryAsOf, s.LotsAsOf, s.Checked, s.LotChecked) > now+120 {
			return errors.New("время данных облака опережает часы компьютера")
		}
		s.normalize(now)
		if len(s.Sales) > 0 && s.Sales[0].Time > newestSale {
			newestSale = s.Sales[0].Time
		}
		for _, l := range s.Lots {
			if l.Start > newestLot {
				newestLot = l.Start
			}
		}
		at := s.HistoryAsOf
		if s.Failure != "" {
			at = 0
		}
		if s.LotChecked > 0 {
			at = min(at, s.LotsAsOf)
			newest = max(newest, at)
		}
		checked[s.ID] = at
	}
	if len(checked) == 0 {
		return errors.New("в облаке нет предметов для выбранного региона")
	}
	if _, err := mergeWithEvents(a.db, b, now, a.cloudEvents); err != nil {
		return errors.New("не удалось сохранить данные облака")
	}
	for id := range checked {
		s, e := a.db.one(b.Region, id)
		if e != nil {
			return errors.New("не удалось прочитать данные облака")
		}
		item := a.items[id]
		if s.ID == "" || outdated(s, item) {
			continue
		}
		// A refresh of the same bundle must not cancel an in-flight local check.
		old := a.status[id]
		if old != nil && (old.busy || old.priority) && !a.cloudOnly && now-checked[id] > 20*60 {
			continue
		}
		s.normalize(now)
		m := metaFor(s, item, a.cfg, now)
		if now-s.Checked > 20*60 && !m.skip {
			m.verified = false
		}
		a.status[id] = m
	}
	a.cloud.Region = b.Region
	a.cloud.NewestLots = newest
	a.cloudTimes = checked
	if newestSale > a.newestSale {
		a.newestSale = newestSale
	}
	if newestLot > a.newestLot {
		a.newestLot = newestLot
	}
	return nil
}

// A repeated download is a no-op. Do not replay all historical trades on
// initial import, or report a stale snapshot as a live signal.
func (a *App) cloudEvents(old, s Snapshot) []Event {
	now := timestamp()
	if s.LotsAsOf == 0 || now-min(s.HistoryAsOf, s.LotsAsOf) > 20*60 || s.Failure != "" {
		return nil
	}
	item, ok := a.items[s.ID]
	if !ok || outdated(s, item) {
		return nil
	}
	var sales []Sale
	var lots []Lot
	if len(old.Sales) > 0 {
		sales = filterNew(available(s.Sales, old.Sales), old.Sales[0].Time)
	}
	if old.LotChecked != 0 {
		lots = available(s.Lots, old.Lots)
	}
	return makeEvents(old, s, rowsFor(s, item, a.cfg, now), sales, lots)
}
