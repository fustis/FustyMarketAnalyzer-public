package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

type meta struct {
	due, checked, attempt                      int64
	busy, verified, skip, fail, priority, warm bool
	restore                                    int
	rows                                       []Row
}
type App struct {
	settingsRevision       uint64
	mu                     sync.RWMutex
	db                     *Storage
	src                    *Source
	dir                    string
	cfg                    Config
	order                  []Item
	items                  map[string]Item
	status                 map[string]*meta
	paused, enabled        bool
	cloudOnly              bool
	cloud                  CloudStatus
	cloudTimes             map[string]int64
	cloudRefresh           chan struct{}
	warning, focus         string
	lastError, lastSuccess int64
	resumedAt              int64
	newestSale, newestLot  int64
	changes                uint64
	completed              int // successful writes in this process, excluding the seed cache
	opened                 sync.Once
	round                  uint64
	workers                sync.WaitGroup
	ctx                    context.Context
	stop                   context.CancelFunc
	fetchCtx               context.Context
	cancelFetch            context.CancelFunc
	artifactOfferCache     responseCache
	itemOfferCache         responseCache
	artifactIndex          offerIndex[artifactPage]
	itemIndex              offerIndex[itemPage]
	artifactTrackRegion    string
	artifactTrackMu        sync.Mutex
	artifactOfferSeen      map[string]trackedArtifactOffer
	artifactOfferGone      map[string]trackedArtifactGone
	push                   *cloudPush
}

func newApp(dir string, db *Storage, src *Source) (*App, error) {
	c, err := db.options()
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.Background())
	a := &App{db: db, src: src, dir: dir, cfg: c, ctx: ctx, stop: stop, enabled: src.auth.ready()}
	a.fetchCtx, a.cancelFetch = context.WithCancel(ctx)
	err = a.load()
	if err != nil {
		stop()
		return nil, err
	}
	return a, nil
}
func metaFor(s Snapshot, item Item, c Config, now int64) *meta {
	rows := rowsFor(s, item, c, now)
	return &meta{due: s.Next, checked: s.Checked, attempt: s.Checked, verified: s.Checked > 0 && (s.Failure == "" || s.Failure == "Не торгуется"), skip: s.Failure == "Не торгуется", fail: s.Failure != "" && s.Failure != "Не торгуется", rows: rows}
}

// Caller holds mu if workers are active.
func (a *App) load() error {
	now := timestamp()
	a.order, a.items = catalog(a.cfg.Region)
	a.newestSale, a.newestLot = 0, 0
	a.status = map[string]*meta{}
	for _, it := range a.order {
		a.status[it.ID] = &meta{}
	}
	return a.db.all(a.cfg.Region, func(s Snapshot) {
		// Older builds stored a server-wide 429 pause as an item failure.
		// It says nothing about the item, so treat it as never checked.
		if s.Failure == "Пауза по лимиту EXBO" {
			s.Failure = ""
		}
		if it, ok := a.items[s.ID]; ok {
			if outdated(s, it) {
				a.status[it.ID] = &meta{}
				return
			}
			s.normalize(now)
			if len(s.Sales) > 0 && s.Sales[0].Time > a.newestSale {
				a.newestSale = s.Sales[0].Time
			}
			for _, l := range s.Lots {
				if l.Start > a.newestLot {
					a.newestLot = l.Start
				}
			}
			m := metaFor(s, it, a.cfg, now)
			if m.due <= now && now-s.Checked > 1200 && !m.skip {
				m.verified = false
			}
			m.warm = s.LotChecked > 0 && now-s.LotChecked < 7*day && !m.verified
			if (len(m.rows) > 0 || s.LotChecked > 0 && now-s.LotChecked < 1200) && m.due > now+90 {
				m.due = now
			}
			if m.fail || (s.LotChecked == 0 && m.verified && s.TotalHistory > 10000 && !m.skip && now-s.Checked < 1200 && slices.Contains(priority, it.ID)) {
				m.due = now
			}
			a.status[it.ID] = m
		}
	})
}

// Called under mu. A pause cancels queued and in-flight calls together.
func (a *App) setPaused(paused bool) {
	a.paused = paused
	if paused {
		a.cancelFetch()
	} else if a.fetchCtx.Err() != nil {
		a.fetchCtx, a.cancelFetch = context.WithCancel(a.ctx)
	}
}
func (a *App) configure(c Config) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	c.Region = strings.ToUpper(c.Region)
	if !c.valid() {
		return errors.New("проверьте границы полей настроек")
	}
	for _, id := range c.Favorites {
		if !safeID.MatchString(id) {
			return errors.New("проверьте избранное")
		}
	}
	if err := a.db.setOptions(c); err != nil {
		return errors.New("не удалось сохранить настройки")
	}
	old := a.cfg
	a.cfg = c
	a.settingsRevision++
	a.changes++
	a.dropOffersCache()
	if old.Region != c.Region {
		a.focus = ""
		a.cancelFetch()
		a.fetchCtx, a.cancelFetch = context.WithCancel(a.ctx)
		return a.load()
	}
	thresholds := old.Sales != c.Sales || old.Buyouts != c.Buyouts || old.FreshHours != c.FreshHours || old.Hours != c.Hours
	if old.Step == c.Step && old.Fee == c.Fee && old.Extra == c.Extra && old.Budget == c.Budget && old.MinProfit == c.MinProfit && old.MinROI == c.MinROI && !thresholds {
		return nil
	}
	now := timestamp()
	for id, m := range a.status {
		if !m.verified || m.skip {
			continue
		}
		if len(m.rows) > 0 || thresholds {
			snap, err := a.db.one(c.Region, id)
			if err != nil {
				continue
			}
			if outdated(snap, a.items[id]) {
				m.due = now
				continue
			}
			m.rows = rowsFor(snap, a.items[id], c, now)
			if thresholds {
				m.due = min(m.due, now+25)
			}
		}
	}
	return nil
}
func (a *App) start(n int) {
	for range n {
		a.workers.Add(1)
		go func() { defer a.workers.Done(); a.loop() }()
	}
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		ticks := time.NewTicker(60 * time.Second)
		persist := time.NewTicker(5 * time.Second)
		defer persist.Stop()
		defer ticks.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-persist.C:
				_ = a.src.rate.save(a.dir)
			case <-ticks.C:
				a.age()
			}
		}
	}()
}
func (a *App) close() {
	a.stop()
	a.workers.Wait()
	_ = a.db.checkpoint()
	a.db.db.Close()
}

// Keep API reads and the collector responsive while aging hundreds of
// rows. Publish each refresh only if no worker or settings change won the
// race while that snapshot was being priced.
func (a *App) age() {
	type job struct {
		item Item
		slot *meta
	}
	a.mu.RLock()
	cfg, rev, now := a.cfg, a.settingsRevision, timestamp()
	jobs := make([]job, 0, len(a.status))
	for id, m := range a.status {
		if len(m.rows) > 0 && !m.busy {
			jobs = append(jobs, job{a.items[id], m})
		}
	}
	a.mu.RUnlock()
	for _, j := range jobs {
		if a.ctx.Err() != nil {
			return
		}
		s, err := a.db.one(cfg.Region, j.item.ID)
		if err != nil {
			continue
		}
		rows := rowsFor(s, j.item, cfg, now)
		a.mu.Lock()
		if rev != a.settingsRevision {
			a.mu.Unlock()
			return
		}
		if m := a.status[j.item.ID]; m == j.slot && !m.busy {
			m.rows = rows
		}
		a.mu.Unlock()
	}
	a.mu.Lock()
	a.changes++
	a.mu.Unlock()
}

type task struct {
	ctx            context.Context
	slot           *meta
	item           Item
	cfg            Config
	fast, selected bool
}

func (a *App) take() (task, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.paused || !a.enabled || a.cloudOnly || a.ctx.Err() != nil {
		return task{}, false
	}
	// Match the bot's current list before starting catalogue discovery.
	if a.cloud.Hybrid && a.cloud.LastSync == 0 && a.cloud.Error == "" {
		return task{}, false
	}
	now := timestamp()
	// Manual checks first. Rotate hot refreshes and discovery so neither queue starves.
	var manual, hot, cold, warm, retry, fresh *Item
	best := int64(-1 << 60)
	unverified := 0
	for i := range a.order {
		it := &a.order[i]
		m := a.status[it.ID]
		if m.busy || a.cloudFresh(it.ID, now) && !m.priority {
			continue
		}
		if !m.verified {
			unverified++
		}
		if m.priority {
			if manual == nil || it.ID == a.focus {
				manual = it
			}
			if it.ID == a.focus {
				break
			}
			continue
		}
		if m.due > now {
			continue
		}
		if m.fail && (retry == nil || m.due < a.status[retry.ID].due) {
			retry = it
		}
		if m.warm {
			if warm == nil || m.restore > a.status[warm.ID].restore ||
				m.restore == a.status[warm.ID].restore && slices.Contains(a.cfg.Favorites, it.ID) && !slices.Contains(a.cfg.Favorites, warm.ID) {
				warm = it
			}
			continue
		}
		if len(m.rows) == 0 && !isTrackedGift(it.ID) {
			if !m.verified && !m.fail && (fresh == nil || m.due < a.status[fresh.ID].due) {
				fresh = it
			}
			if cold == nil || (!m.verified && a.status[cold.ID].verified) ||
				(m.verified == a.status[cold.ID].verified && m.due < a.status[cold.ID].due) {
				cold = it
			}
		} else {
			value := now - m.due
			if a.focus == it.ID {
				value += 600
			} else if slices.Contains(a.cfg.Favorites, it.ID) {
				value += 200
			}
			if isTrackedGift(it.ID) {
				value += 600
			}
			if value > best {
				best = value
				hot = it
			}
		}
	}
	selected := manual
	if selected == nil {
		// A fresh catalogue is filled in minutes if most tasks go to items
		// never checked yet. Previously liquid items (warm) are restored
		// first in turn, and refresh keeps some slots for current prices.
		useRetry := retry != nil && a.round%8 == 4 && (fresh == nil || a.round%16 == 4)
		switch {
		case useRetry:
			selected = retry
		case warm != nil && (fresh == nil && (hot == nil || a.round%4 != 3) || a.round%2 == 0):
			selected = warm
		case fresh != nil && (a.round%4 != 3 || warm == nil && hot == nil):
			selected = fresh
		default:
			if warm != nil && (cold == nil || !a.status[cold.ID].verified || a.round%4 != 3) {
				cold = warm
			}
			discover := cold != nil && !a.status[cold.ID].verified
			chooseCold := a.round%4 == 0 || discover && a.round%2 == 0 && best < 450
			if hot != nil && best >= 90 && unverified < 8 {
				// Once the catalogue has been checked, an overdue refresh queue
				// takes precedence over rechecking non-liquid items.
				chooseCold = a.round%16 == 0
			}
			if cold != nil && (hot == nil || chooseCold && hot.ID != a.focus) {
				selected = cold
			} else {
				selected = hot
			}
		}
	}
	if selected == nil {
		return task{}, false
	}
	m := a.status[selected.ID]
	m.busy = true
	m.priority = false
	m.attempt = now
	a.round++
	return task{a.fetchCtx, m, *selected, a.cfg, slices.Contains(a.cfg.Favorites, selected.ID), a.focus == selected.ID}, true
}
func (a *App) loop() {
	for a.ctx.Err() == nil {
		t, ok := a.take()
		if !ok {
			select {
			case <-a.ctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
			}
			continue
		}
		a.work(t)
	}
}
func makeEvents(old, s Snapshot, rows []Row, sales []Sale, lots []Lot) []Event {
	out := []Event{}
	now := timestamp()
	for _, r := range rows {
		base := Event{Pack: r.Pack, ID: r.ID, Name: r.Name, Variant: r.Variant, Time: now, Key: r.Key}
		prev := 0.0
		for _, l := range old.Lots {
			if l.Amount == r.Pack && l.Variant == r.Variant && (prev == 0 || prev > l.Unit()) {
				prev = l.Unit()
			}
		}
		for i := len(sales) - 1; i >= 0; i-- {
			x := sales[i]
			if x.Amount != r.Pack || x.Variant != r.Variant {
				continue
			}
			e := base
			e.Kind = "sale"
			e.Amount = x.Amount
			e.At = x.Time
			e.Total = x.Price
			e.Price = x.Unit()
			out = append(out, e)
		}
		for i := len(lots) - 1; i >= 0; i-- {
			l := lots[i]
			if l.Amount != r.Pack || l.Variant != r.Variant || l.End <= now || l.Start <= old.LotsAsOf-1800 {
				continue
			}
			e := base
			e.Kind = "lot"
			e.Amount = l.Amount
			e.At = l.Start
			e.Total = l.Price
			e.Price = l.Unit()
			out = append(out, e)
		}
		if prev == 0 || r.Ask != prev {
			e := base
			e.Kind = "price"
			e.Before = prev
			e.Price = r.Ask
			e.At = s.LotsAsOf
			if prev == 0 {
				e.Kind = "first"
			}
			out = append(out, e)
		}
	}
	return out
}

func (a *App) work(t task) {
	old, err := a.db.one(t.cfg.Region, t.item.ID)
	if err != nil {
		now := timestamp()
		fmt.Fprintf(os.Stderr, "snapshot %s: %v\n", t.item.ID, err)
		a.mu.Lock()
		t.slot.busy = false
		if t.ctx.Err() != nil || t.cfg.Region != a.cfg.Region || a.status[t.item.ID] != t.slot {
			a.mu.Unlock()
			return
		}
		a.warning = "Не удалось прочитать локальную базу"
		a.lastError = now
		// One unreadable item must not cancel the whole batch. Keep its rows
		// hidden and retry it after a short pause instead of pausing the app.
		s := Snapshot{ID: t.item.ID, Failure: "Не удалось прочитать локальную базу", Checked: now, Next: now + 120}
		a.status[t.item.ID] = metaFor(s, t.item, a.cfg, now)
		a.changes++
		a.mu.Unlock()
		return
	}
	if outdated(old, t.item) {
		old = Snapshot{ID: t.item.ID}
	}
	s := old
	s.ID = t.item.ID
	s.VariantSchema = variantSchema
	var sales []Sale
	var lots []Lot
	var fetchedNewest, fetchedNewestLot int64
	now := timestamp()
	gift := isTrackedGift(t.item.ID)
	// When history is already fresh, priority items can receive a lot-only update.
	skipHistory := old.Checked > 0 && now-old.Checked < 55 && (qualified(old.Sales, t.cfg, now) || gift) && old.Failure == ""
	if !skipHistory {
		s, sales, err = a.src.readHistory(t.ctx, t.cfg.Region, t.item, s, t.cfg, t.fast || t.selected)
		if err == nil && len(s.Sales) > 0 {
			fetchedNewest = s.Sales[0].Time
		}
	}
	if err == nil && (qualified(s.Sales, t.cfg, timestamp()) || gift) && t.ctx.Err() == nil {
		s, lots, err = a.src.readLots(t.ctx, t.cfg.Region, t.item, s)
		if err == nil {
			for _, l := range s.Lots {
				if l.Start > fetchedNewestLot {
					fetchedNewestLot = l.Start
				}
			}
		}
	}
	if a.ctx.Err() != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if t.ctx.Err() != nil || t.cfg.Region != a.cfg.Region || a.status[t.item.ID] != t.slot {
		t.slot.busy = false
		return
	}
	now = timestamp()
	if errors.Is(err, errRequestBudget) {
		// Finishing a batch is not evidence that the item failed.
		t.slot.busy = false
		return
	}
	if err != nil {
		s.Retry = min(s.Retry+1, 6)
		s.Next = now + min(int64(1800), int64(15)<<s.Retry)
		transient := false
		var marketErr *MarketError
		if errors.As(err, &marketErr) {
			switch marketErr.Code {
			case 400:
				if marketErr.Title == "Этот предмет недоступен на аукционе" {
					s = Snapshot{ID: t.item.ID, Failure: "Не торгуется", Checked: now, Next: now + day}
				} else {
					s.Failure = err.Error()
					s.Next = now + 4*hour
					s.Checked = now
				}
			case 401, 403:
				s.Failure = err.Error()
				if a.cloud.Hybrid {
					// A rejected local credential must not pause cloud downloads.
					a.enabled = false
				} else {
					a.setPaused(true)
				}
			case 429, 503:
				// A server-wide quota pause says nothing about this item.
				// Keep its last confirmed rows visible and retry soon.
				transient = true
				s = old
				s.ID = t.item.ID
				s.Next = now + 20
			default:
				// A transport outage must not replace a still valid, paired
				// history and book with a failure or a half-updated snapshot.
				// Retain the original TTL; this is not a successful check.
				temporary := marketErr.Code == 0 || marketErr.Code == 408 || marketErr.Code >= 500 && marketErr.Code <= 599
				if temporary && old.Failure == "" && old.LotChecked > 0 && min(old.LotsAsOf, old.HistoryAsOf) > now-staleFeedAfter {
					transient = true
					s = old
					s.Next = now + 45
				} else {
					s.Failure = err.Error()
				}
			}
		} else {
			s.Failure = err.Error()
		}
		if transient {
			a.warning = err.Error()
			a.lastError = now
			newMeta := metaFor(s, t.item, a.cfg, now)
			newMeta.attempt = now
			newMeta.due = s.Next
			a.status[t.item.ID] = newMeta
			a.changes++
			return
		}
		if s.Failure != "Не торгуется" {
			a.warning = s.Failure
			a.lastError = now
		}
	} else {
		s.Retry = 0
		s.Failure = ""
		a.lastSuccess = now
		if !a.paused && now-a.lastError > 60 {
			a.warning = ""
		}
		if !qualified(s.Sales, a.cfg, now) && !gift {
			// A quiet hour must not erase the existing chart. Never store price
			// history for items that have never passed the activity test.
			if s.LastLiquid == 0 && old.LotChecked > 0 {
				s.LastLiquid = old.LotChecked
			}
			if s.LastLiquid == 0 || now-s.LastLiquid > 30*day {
				s.Sales = nil
				s.LastLiquid = 0
			}
			s.Lots = nil
			s.LotChecked = 0
			s.LotsAsOf = 0
			s.Changes = nil
			s.Next = now + 4*hour
			if s.LastLiquid > now-day {
				s.Next = now + 1800
			}
			if s.TotalHistory == 0 {
				s.Next = now + 12*hour
			}
		} else {
			// The API publishes auction changes with a delay of several
			// minutes. Rows stay visible for 20 minutes, so a ten-minute
			// refresh keeps the list full without spending the quota on
			// re-reading every active item eight times too often. The open
			// item and favorites are still refreshed much faster.
			interval := int64(600)
			if gift {
				interval = 180
			}
			if t.fast {
				interval = 180
			}
			if t.selected {
				interval = 30
			}
			s.Next = now + interval
			s.LotDue = s.Next
		}
	}
	s.ID = t.item.ID
	newMeta := metaFor(s, t.item, a.cfg, now)
	newMeta.attempt = now
	events := makeEvents(old, s, newMeta.rows, sales, lots)
	if err == nil && len(newMeta.rows) > 0 {
		s.LastLiquid = now
		prioritizeDeals(&s, newMeta, old, now)
	}
	if err == nil && len(newMeta.rows) == 0 && s.LotChecked > 0 && !gift {
		s.Next = now + 1800
		newMeta.due = s.Next
	}
	if len(newMeta.rows) > 0 && s.Changes == nil {
		s.Changes = map[string]int64{}
	}
	for _, e := range events {
		if e.Kind == "first" || e.Kind == "price" {
			s.Changes[bucket(e.Variant, e.Pack)] = now
		}
	}
	for i := range newMeta.rows {
		row := &newMeta.rows[i]
		row.Changed = s.Changes[bucket(row.Variant, row.Pack)]
	}
	if e := a.db.update(t.cfg.Region, s, events); e != nil {
		a.warning = "Ошибка записи базы. Проверьте свободное место."
		a.setPaused(true)
	} else {
		a.dropOffersCache()
		if err == nil || newMeta.skip {
			a.completed++
		}
	}
	a.status[t.item.ID] = newMeta
	if fetchedNewest > a.newestSale {
		a.newestSale = fetchedNewest
	}
	if fetchedNewestLot > a.newestLot {
		a.newestLot = fetchedNewestLot
	}
	a.changes++
}

type State struct {
	Cloud                                                                 *CloudStatus `json:",omitempty"`
	Platform                                                              string
	Config                                                                Config
	Rate                                                                  RateInfo
	Now, LastSuccess                                                      int64
	ResumedAt                                                             int64
	Restoring                                                             int
	NewestSale, NewestLot                                                 int64
	Version                                                               uint64
	Ready, Paused                                                         bool
	Warning                                                               string
	Total, Checked, Active, Busy, Skipped, Failed, Waiting, Cached, Stale int
	Rows                                                                  []Row
}

const staleFeedAfter = 20 * 60

// Data freshness comes from the newest sale and lot timestamps themselves,
// not only from when the last HTTP response arrived (CF cache may be bypassed
// while the origin keeps returning a frozen page).
func (a *App) feedStale(now int64) bool {
	return (a.newestSale > 0 && now-a.newestSale > staleFeedAfter) ||
		(a.newestLot > 0 && now-a.newestLot > staleFeedAfter)
}

// Cached rows can outlive a supporting transaction or the rival ask by
// part of an age cycle. Invalidate recommendations without touching shared
// pointers. The next recalculation can restore them with fresh evidence.
func timedRow(r Row, now int64) Row {
	if r.Trade == nil || r.QuoteUntil > now+60 && r.Trade.ConfirmedUntil > now {
		return r
	}
	if r.Trade.Best {
		t := *r.Trade
		t.Best = false
		r.Trade = &t
	}
	if r.Scenario != nil && r.Scenario.MeetsGoal {
		s := *r.Scenario
		s.MeetsGoal = false
		r.Scenario = &s
	}
	r.DayNight.TimingOK, r.DayNight.MeetsGoal = false, false
	r.DayNight.Watch = nil
	r.DayNight.PlanBuy, r.DayNight.PlanGain = 0, 0
	return r
}

// Bring the few actionable opportunities back through the normal quota-
// controlled queue sooner. Do not retry an unchanged cached page on a fast
// loop, override failure backoff or delay an existing earlier refresh.
func prioritizeDeals(s *Snapshot, m *meta, previous Snapshot, now int64) {
	if s.Failure != "" || s.Next <= now+120 || s.LotsAsOf <= previous.LotsAsOf && s.HistoryAsOf <= previous.HistoryAsOf {
		return
	}
	for _, r := range m.rows {
		if r.Trade == nil || !r.Trade.Best || r.Stale || r.QuoteUntil <= now+60 || r.Trade.ConfirmedUntil <= now {
			continue
		}
		s.Next = now + 120
		s.LotDue = s.Next
		m.due = s.Next
		for i := range m.rows {
			m.rows[i].Next, m.rows[i].LotDue = s.Next, s.Next
		}
		return
	}
}
func (a *App) state() State {
	a.mu.RLock()
	defer a.mu.RUnlock()
	st := State{Config: a.cfg, Rate: a.src.rate.state(), Now: timestamp(), Version: a.changes, Ready: a.enabled, Paused: a.paused, Warning: a.warning, LastSuccess: a.lastSuccess, NewestSale: a.newestSale, NewestLot: a.newestLot, Total: len(a.order), Rows: []Row{}}
	st.Platform = runtime.GOOS
	st.ResumedAt = a.resumedAt
	if a.cloudRefresh != nil {
		c := a.cloud
		c.LocalReady = !a.cloudOnly && a.enabled
		c.Total = len(a.cloudTimes)
		for _, at := range a.cloudTimes {
			if at > 0 && st.Now-at <= 20*60 {
				c.Fresh++
			}
		}
		st.Cloud = &c
		st.Ready = true
		if a.cloudOnly {
			st.Total = c.Total
			st.LastSuccess = c.NewestLots
		}
	}
	feedStale := a.feedStale(st.Now)
	for id, m := range a.status {
		_, watched := a.cloudTimes[id]
		if a.cloudOnly && (!watched || a.cfg.Region != a.cloud.Region) {
			continue
		}
		if m.checked > 0 {
			st.Cached++
		}
		if m.verified && (!a.cloudOnly || a.cloudFresh(id, st.Now)) {
			st.Checked++
		}
		if m.fail {
			st.Failed++
		}
		if m.skip {
			st.Skipped++
		}
		if m.busy {
			st.Busy++
		}
		if m.restore > 0 && !a.cloudFresh(id, st.Now) {
			st.Restoring++
		}
		if m.priority || m.due <= st.Now && !m.busy && !a.cloudFresh(id, st.Now) {
			st.Waiting++
		}
		if len(m.rows) > 0 {
			if feedStale || m.rows[0].Stale || st.Now-min(m.rows[0].LotsAsOf, m.rows[0].HistoryAsOf) > staleFeedAfter {
				st.Stale++
				continue
			}
			before := len(st.Rows)
			for _, r := range m.rows {
				if r.QuoteUntil > 0 && r.QuoteUntil <= st.Now {
					continue
				}
				r = timedRow(r, st.Now)
				st.Rows = append(st.Rows, r)
			}
			if len(st.Rows) > before {
				st.Active++
			}
		}
	}
	sort.Slice(st.Rows, func(i, j int) bool {
		x, y := st.Rows[i], st.Rows[j]
		if x.Stale != y.Stale {
			return !x.Stale
		}
		if x.Sales != y.Sales {
			return x.Sales > y.Sales
		}
		return x.Key < y.Key
	})
	return st
}
func (a *App) detail(key string, span int64) (Detail, error) {
	a.mu.RLock()
	region := a.cfg.Region
	id, _, _ := strings.Cut(key, "|")
	m, ok := a.status[id]
	if _, watched := a.cloudTimes[id]; a.cloudOnly && (!watched || region != a.cloud.Region) {
		ok = false
	}
	var row Row
	if ok {
		for _, r := range m.rows {
			if r.Key == key && !r.Stale && !a.feedStale(timestamp()) && (r.QuoteUntil == 0 || r.QuoteUntil > timestamp()) && timestamp()-min(r.LotsAsOf, r.HistoryAsOf) <= staleFeedAfter {
				row = timedRow(r, timestamp())
				break
			}
		}
	}
	if row.ID == "" {
		a.mu.RUnlock()
		return Detail{}, fmt.Errorf("предмет не проходит фильтр ликвидности")
	}
	snap, err := a.db.one(region, id)
	a.mu.RUnlock()
	if err != nil {
		return Detail{}, err
	}
	return detailFor(snap, row, timestamp(), span), nil
}
