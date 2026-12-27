package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Leave room for the remote watchlist (at most 70 auction requests/minute).
// 110 + 70 = 180 of the 200 requests/minute in the 400-point server budget,
// keeping a 40-point margin. Server headers, Retry-After and shared-budget
// detection can lower the effective rate further.
const (
	hybridLocalLimit   = 110
	defaultPushSeconds = 100
	minPushSeconds     = 90
)

type cloudPush struct {
	URL      string
	Token    string
	Interval time.Duration
}

// This is the entire cloud status exposed to the UI. Never return CloudConfig.
type CloudStatus struct {
	Hybrid, LocalReady, Busy                                      bool
	Region, Error                                                 string
	Interval, LastAttempt, LastSync, ExportedAt, NewestLots, Next int64
	Requests, Successes, Total, Fresh                             int
	PushAt                                                        int64
	PushError                                                     string
}

func (a *App) initCloud(cfg CloudConfig, only bool) {
	a.cloudOnly = only
	a.cloudRefresh = make(chan struct{}, 1)
	a.push = nil
	a.cloud = CloudStatus{Hybrid: !only, Interval: int64(cfg.pollInterval() / time.Second)}
	if cfg.Push && !only && cfg.URL != "" {
		if u, err := publishURL(cfg.URL); err == nil {
			secs := cfg.PushSeconds
			if secs == 0 {
				secs = defaultPushSeconds
			}
			if secs < minPushSeconds {
				secs = minPushSeconds
			}
			a.push = &cloudPush{URL: u, Token: cfg.Token, Interval: time.Duration(secs) * time.Second}
		}
	}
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
		retried := false
		for a.ctx.Err() == nil {
			networkFailure := a.syncCloud()
			a.mu.Lock()
			interval := time.Duration(a.cloud.Interval) * time.Second
			// Wi-Fi may still be reconnecting after resume. Retry only a
			// transport failure once. Never repeat an HTTP error or a push.
			if networkFailure && !retried {
				retried = true
				interval = min(interval, 8*time.Second)
				a.cloud.Next = timestamp() + int64(interval/time.Second)
			} else {
				retried = false
			}
			a.mu.Unlock()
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
	if a.push != nil {
		a.workers.Add(1)
		go func() {
			defer a.workers.Done()
			a.pushLoop(*a.push)
		}()
	}
}

func (a *App) pushLoop(p cloudPush) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-timer.C:
		}
		a.mu.RLock()
		paused, ctx := a.paused, a.fetchCtx
		a.mu.RUnlock()
		if !paused {
			err := a.pushLatest(ctx, p)
			a.mu.Lock()
			if err == nil {
				a.cloud.PushAt = timestamp()
				a.cloud.PushError = ""
			} else if ctx.Err() == nil {
				a.cloud.PushError = err.Error()
			}
			a.mu.Unlock()
		}
		timer.Reset(p.Interval)
	}
}

// pushLatest sends the current full-catalog snapshot to the Worker so that
// Telegram and the Mini App see fresh prices without waiting for GitHub Actions.
func (a *App) pushLatest(parent context.Context, p cloudPush) error {
	st := a.state()
	// Never let an empty or frozen laptop snapshot suppress the fallback
	// collector. A previous valid publication remains usable during a gap.
	if len(st.Rows) == 0 || st.Paused || (st.LastSuccess > 0 && st.Now-st.LastSuccess > 180) || st.Cloud != nil && !st.Cloud.LocalReady {
		return errors.New("нет свежих локальных цен, работает резервный сбор")
	}
	body, err := json.Marshal(buildLatest(st, st.Now))
	if err != nil {
		return errors.New("не удалось подготовить снимок")
	}
	var buf bytes.Buffer
	z, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return errors.New("не удалось сжать снимок")
	}
	if _, err = z.Write(body); err != nil {
		return errors.New("не удалось сжать снимок")
	}
	if err = z.Close(); err != nil {
		return errors.New("не удалось сжать снимок")
	}
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", p.URL, &buf)
	if err != nil {
		return errors.New("некорректный адрес публикации")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("User-Agent", ua)
	client := cloudClient(20 * time.Second)
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		return errors.New("облако недоступно для публикации")
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode != 200 && res.StatusCode != 204 {
		return fmt.Errorf("облако не приняло снимок: HTTP %d", res.StatusCode)
	}
	return nil
}

func (a *App) syncCloud() bool {
	a.mu.Lock()
	if a.paused || a.ctx.Err() != nil || a.cloud.Busy {
		a.mu.Unlock()
		return false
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
		return false
	}
	if err == nil {
		err = a.applyCloud(bundle)
	}
	if err != nil {
		if a.cloud.Error == "" {
			lifecycle("cloud sync failed")
		}
		a.cloud.Error = err.Error()
		return errors.Is(err, errCloudConnection)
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
	return false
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
	incoming := make([]Snapshot, 0, len(b.Snapshots))
	for _, s := range b.Snapshots {
		item, ok := a.items[s.ID]
		if !ok || outdated(s, item) {
			continue
		}
		if max(s.HistoryAsOf, s.LotsAsOf, s.Checked, s.LotChecked) > now+120 {
			return errors.New("время данных облака опережает часы компьютера")
		}
		// Keep the in-flight task's slot. Replacing it would discard the
		// local HTTP result, even on a manual check requested by the user.
		if m := a.status[s.ID]; !a.cloudOnly && m != nil && (m.busy || m.priority) {
			checked[s.ID] = 0
			continue
		}
		s.normalize(now)
		incoming = append(incoming, s)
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
	b.Snapshots = incoming
	changed, err := mergeWithEvents(a.db, b, now, a.cloudEvents, func(s Snapshot) {
		m := metaFor(s, a.items[s.ID], a.cfg, now)
		if now-s.Checked > staleFeedAfter && !m.skip {
			m.verified = false
		}
		a.status[s.ID] = m
	})
	if changed > 0 {
		a.dropOffersCache()
	}
	if err != nil {
		return errors.New("не удалось сохранить данные облака")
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
