package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

func send(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, code int, msg string) {
	send(w, code, map[string]string{"error": msg})
}
func receive(w http.ResponseWriter, r *http.Request, target any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil || d.Decode(&struct{}{}) != io.EOF {
		problem(w, 400, "Некорректные данные")
		return false
	}
	return true
}

type assetsServer struct {
	app      *App
	icons    http.FileSystem
	gate     chan struct{}
	mu       sync.Mutex
	fetching map[string]bool
}

func (s *assetsServer) icon(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !safeID.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	s.app.mu.RLock()
	it, ok := s.app.items[id]
	region := realm(s.app.cfg.Region)
	m := s.app.status[id]
	active := m != nil && len(m.rows) > 0
	s.app.mu.RUnlock()
	// A missing icon must stay cacheable only as a miss: an item may become
	// active later or get a local icon, so do not pin 404 for a day.
	sendIcon := func(b []byte) {
		w.Header().Set("Cache-Control", "private, max-age=86400")
		w.Header().Set("Content-Type", "image/png")
		w.Write(b)
	}
	if b, err := files.ReadFile("web/icons/" + id + ".png"); err == nil {
		sendIcon(b)
		return
	}
	if !ok || !active || !strings.HasPrefix(it.Icon, "/icons/") || strings.Contains(it.Icon, "..") || !strings.HasSuffix(it.Icon, ".png") {
		http.NotFound(w, r)
		return
	}
	key := region + "-" + id
	path := filepath.Join(s.app.dir, "icons", key+".png")
	if b, e := os.ReadFile(path); e == nil {
		sendIcon(b)
		return
	}
	s.mu.Lock()
	busy := s.fetching[key]
	s.fetching[key] = true
	s.mu.Unlock()
	if busy {
		http.NotFound(w, r)
		return
	}
	defer func() { s.mu.Lock(); delete(s.fetching, key); s.mu.Unlock() }()
	select {
	case s.gate <- struct{}{}:
		defer func() { <-s.gate }()
	case <-r.Context().Done():
		return
	}
	url := "https://raw.githubusercontent.com/EXBO-Studio/stalzone-database/main/" + region + it.Icon
	req, e := http.NewRequestWithContext(r.Context(), "GET", url, nil)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	req.Header.Set("User-Agent", ua)
	res, e := s.app.src.auth.http.Do(req)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 512*1024))
	if e != nil || res.StatusCode != 200 || len(b) < 8 || len(b) >= 512*1024 || string(b[:8]) != "\x89PNG\r\n\x1a\n" {
		http.NotFound(w, r)
		return
	}
	_ = os.WriteFile(path, b, 0600)
	sendIcon(b)
}
func (a *App) handler(host string, dev bool, exit func()) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, map[string]string{"app": "fusty-market-analyzer", "version": appVersion})
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) { sendR(w, r, 200, a.state()) })
	mux.HandleFunc("GET /api/artifacts", func(w http.ResponseWriter, r *http.Request) {
		a.mu.RLock()
		items := make([]Item, 0, 128)
		for _, item := range a.order {
			if item.Cat == "artefact" {
				items = append(items, item)
			}
		}
		region := a.cfg.Region
		a.mu.RUnlock()
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		sendR(w, r, 200, map[string]any{"region": region, "items": items})
	})
	mux.HandleFunc("GET /api/artifact-ladder", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("item")
		if !safeID.MatchString(id) {
			problem(w, 400, "некорректный ID предмета")
			return
		}
		a.mu.RLock()
		item, ok := a.items[id]
		region := a.cfg.Region
		a.mu.RUnlock()
		if !ok || item.Cat != "artefact" {
			problem(w, 404, "артефакт не найден")
			return
		}
		snap, err := a.db.one(region, id)
		if err != nil || snap.ID == "" {
			problem(w, 404, "нет данных по артефакту")
			return
		}
		ladder := buildArtifactLadder(item, snap, timestamp())
		ladder.Region = region
		ladder.addQuotes(snap)
		a.mu.RLock()
		ladder.Unverified = ladder.Unverified || a.feedStale(timestamp()) || outdated(snap, item)
		a.mu.RUnlock()
		sendR(w, r, 200, ladder)
	})
	mux.HandleFunc("GET /api/artifact-offers", func(w http.ResponseWriter, r *http.Request) {
		a.mu.RLock()
		items := make(map[string]Item)
		for id, item := range a.items {
			if item.Cat == "artefact" {
				items[id] = item
			}
		}
		region, fee, extra := a.cfg.Region, a.cfg.Fee, a.cfg.Extra
		frozen := a.feedStale(timestamp())
		a.mu.RUnlock()
		key := fmt.Sprintf("%s|%g|%d|%t", region, fee, extra, frozen)
		entry, err := a.artifactOfferCache.get(key, offersCacheTTL, func() ([]byte, error) {
			now := timestamp()
			pages, err := a.artifactIndex.read(a.db, region, items, now, func(item Item, s Snapshot) artifactPage {
				return projectArtifacts(item, s, now)
			})
			var offers []ArtifactOffer
			for _, page := range pages {
				offers = append(offers, page.data.offers...)
			}
			if err != nil {
				return nil, fmt.Errorf("не удалось прочитать снимки артефактов")
			}
			sort.SliceStable(offers, func(i, j int) bool {
				a, b := offers[i], offers[j]
				if a.ID != b.ID {
					return a.ID < b.ID
				}
				if a.QualityRank != b.QualityRank {
					return a.QualityRank < b.QualityRank
				}
				if a.Upgrade != b.Upgrade {
					return a.Upgrade < b.Upgrade
				}
				if a.Price != b.Price {
					return a.Price < b.Price
				}
				return a.Key < b.Key
			})
			catalog := make([]ArtifactRef, 0, len(items))
			for _, item := range items {
				catalog = append(catalog, ArtifactRef{ID: item.ID, Name: item.Name})
			}
			sort.Slice(catalog, func(i, j int) bool {
				if catalog[i].Name != catalog[j].Name {
					return catalog[i].Name < catalog[j].Name
				}
				return catalog[i].ID < catalog[j].ID
			})
			if frozen {
				for i := range offers {
					offers[i].Stale = true
				}
				// Neither disappearance nor a sale can be inferred while
				// the exchange has stopped publishing updates.
				pages = nil
			}
			gone := a.reconcileArtifactOffers(region, offers, pages, now)
			return json.Marshal(map[string]any{"region": region, "now": now, "fee": fee, "extra": extra, "catalog_artifacts": len(items), "catalog": catalog, "offers": offers, "gone": gone})
		})
		if err != nil {
			problem(w, 500, err.Error())
			return
		}
		serveCachedJSON(w, r, entry, 200)
	})
	mux.HandleFunc("GET /api/item-offers", func(w http.ResponseWriter, r *http.Request) {
		a.mu.RLock()
		items := make(map[string]Item)
		for id, item := range a.items {
			if item.Cat != "artefact" {
				items[id] = item
			}
		}
		cfg, frozen := a.cfg, a.feedStale(timestamp())
		a.mu.RUnlock()
		catalog := make([]ItemRef, 0, len(items))
		for _, item := range items {
			catalog = append(catalog, ItemRef{ID: item.ID, Name: item.Name, Cat: item.Cat})
		}
		sort.Slice(catalog, func(i, j int) bool {
			if catalog[i].Name != catalog[j].Name {
				return catalog[i].Name < catalog[j].Name
			}
			return catalog[i].ID < catalog[j].ID
		})
		cfgKey, _ := json.Marshal([]any{cfg, frozen})
		entry, err := a.itemOfferCache.get(string(cfgKey), offersCacheTTL, func() ([]byte, error) {
			now := timestamp()
			var offers []ItemOffer
			pages, err := a.itemIndex.read(a.db, cfg.Region, items, now, func(item Item, s Snapshot) itemPage {
				rows, pooled := buildItemReport(item, s, cfg, now)
				checked, stale := offerFreshness(s, now)
				return itemPage{offers: rows, pooled: pooled, checked: checked, stale: stale, partial: s.LotsPartial, read: s.ReadLots, total: s.TotalLots}
			})
			for i, ref := range catalog {
				page := pages[ref.ID].data
				offers = append(offers, page.offers...)
				if page.pooled != nil {
					catalog[i].Pooled = page.pooled
					catalog[i].Checked, catalog[i].Stale, catalog[i].Partial = page.checked, page.stale || frozen, page.partial
					catalog[i].Read, catalog[i].Total = page.read, page.total
				}
			}
			if err != nil {
				return nil, fmt.Errorf("не удалось прочитать снимки предметов")
			}
			if frozen {
				for i := range offers {
					offers[i].Stale = true
				}
			}
			sortItemOffers(offers)
			return json.Marshal(map[string]any{"region": cfg.Region, "now": now, "fee": cfg.Fee, "extra": cfg.Extra, "catalog_items": len(items), "catalog": catalog, "offers": offers})
		})
		if err != nil {
			problem(w, 500, err.Error())
			return
		}
		serveCachedJSON(w, r, entry, 200)
	})
	mux.HandleFunc("GET /api/series", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		span := map[string]int64{"1h": hour, "6h": 6 * hour, "24h": day, "7d": 7 * day, "30d": 30 * day}[q.Get("span")]
		if span == 0 {
			span = day
		}
		d, err := a.detail(q.Get("key"), span)
		if err != nil {
			problem(w, 404, "Предмет пока не проходит фильтр ликвидности.")
			return
		}
		if strings.Contains(r.UserAgent(), "Edg/") {
			a.opened.Do(func() { lifecycle("first item displayed in Edge") })
		}
		sendR(w, r, 200, d)
	})
	mux.HandleFunc("GET /api/feed", func(w http.ResponseWriter, r *http.Request) {
		st := a.state()
		params := r.URL.Query()
		key, kind, query := params.Get("key"), params.Get("kind"), strings.ToLower(strings.TrimSpace(params.Get("q")))
		switch kind {
		case "all", "":
			kind = ""
		case "price", "first", "lot", "sale":
		default:
			problem(w, 400, "Неизвестный вид события")
			return
		}
		allowed := map[string]bool{}
		for _, row := range st.Rows {
			if key != "" && row.Key != key {
				continue
			}
			if query != "" && !strings.Contains(strings.ToLower(row.Name+" "+row.ID+" "+row.Variant), query) {
				continue
			}
			allowed[row.Key] = true
		}
		sendR(w, r, 200, a.db.feed(r.Context(), st.Config.Region, allowed, kind))
	})
	mux.HandleFunc("POST /api/options", func(w http.ResponseWriter, r *http.Request) {
		var c Config
		if !receive(w, r, &c) {
			return
		}
		if err := a.configure(c); err != nil {
			problem(w, 400, err.Error())
			return
		}
		send(w, 200, true)
	})
	mux.HandleFunc("POST /api/keys", func(w http.ResponseWriter, r *http.Request) {
		if a.cloudOnly {
			problem(w, 409, "В режиме облака локальные ключи не используются")
			return
		}
		var c struct {
			Credentials
			SessionOnly bool
		}
		if !receive(w, r, &c) {
			return
		}
		c.ClientID = strings.TrimSpace(c.ClientID)
		c.Secret = strings.TrimSpace(c.Secret)
		if !c.valid() {
			problem(w, 400, "Неверный формат ключей")
			return
		}
		if err := a.src.auth.replace(r.Context(), a.dir, c.Credentials, !c.SessionOnly); err != nil {
			problem(w, 400, err.Error())
			return
		}
		a.mu.Lock()
		a.enabled = true
		a.setPaused(false)
		a.warning = ""
		a.mu.Unlock()
		send(w, 200, true)
	})
	mux.HandleFunc("POST /api/control", func(w http.ResponseWriter, r *http.Request) {
		var control struct{ Action, ID string }
		if !receive(w, r, &control) {
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		switch control.Action {
		case "pause":
			a.setPaused(true)
		case "resume":
			a.setPaused(false)
			a.warning = ""
			a.dropOffersCache()
			if a.cloudRefresh != nil {
				a.requestCloud()
			}
		case "focus", "refresh":
			m := a.status[control.ID]
			if control.ID == "" && control.Action == "focus" {
				a.focus = ""
				break
			}
			if control.Action == "refresh" && a.cloudRefresh != nil && (a.cloudOnly || control.ID == "" || !a.enabled) {
				if a.paused {
					problem(w, 409, "Сначала возобнови синхронизацию")
					return
				}
				if a.cloud.Busy || len(a.cloudRefresh) > 0 {
					send(w, 200, "Уже загружаем данные из облака")
					return
				}
				if left := a.cloud.LastAttempt + 5 - timestamp(); left > 0 {
					send(w, 200, fmt.Sprintf("Повторная проверка через %d с", left))
					return
				}
				a.requestCloud()
				send(w, 200, "Запросили свежий снимок из облака")
				return
			}
			if m == nil || len(m.rows) == 0 {
				problem(w, 400, "Доступны только ликвидные позиции")
				return
			}
			a.focus = control.ID
			if control.Action == "refresh" {
				if a.paused {
					problem(w, 409, "Сначала возобновите сбор данных")
					return
				}
				if m.busy || m.priority {
					send(w, 200, "Уже проверяем")
					return
				}
				if left := m.attempt + 10 - timestamp(); left > 0 {
					send(w, 200, fmt.Sprintf("Повторная проверка через %d с", left))
					return
				}
				m.priority = true
			}
		case "refresh_all":
			if a.paused {
				problem(w, 409, "Сначала возобнови синхронизацию")
				return
			}
			now := timestamp()
			queued := 0
			if !a.cloudOnly && a.enabled {
				for id, m := range a.status {
					it, ok := a.items[id]
					if !ok || m.busy || m.priority || a.cloudFresh(id, now) {
						continue
					}
					if !m.skip && (it.Cat == "artefact" || len(m.rows) > 0 || m.warm || isTrackedGift(id)) {
						// A batch makes the normal queue due. Only a specific
						// user-selected item can jump in front of this queue.
						m.due = min(m.due, now)
						queued++
					}
				}
			}
			cloudRequested := false
			if a.cloudRefresh != nil && !a.cloud.Busy && len(a.cloudRefresh) == 0 && a.cloud.LastAttempt+5 <= now {
				a.requestCloud()
				cloudRequested = true
			}
			a.dropOffersCache()
			send(w, 200, map[string]any{"queued": queued, "cloud": cloudRequested})
			return
		case "exit":
			go func() { time.Sleep(200 * time.Millisecond); exit() }()
		default:
			problem(w, 400, "Неизвестное действие")
			return
		}
		send(w, 200, true)
	})
	icons := assetsServer{app: a, fetching: map[string]bool{}, gate: make(chan struct{}, 3)}
	mux.HandleFunc("GET /icon/{id}", icons.icon)
	web, _ := fs.Sub(files, "web")
	if dev {
		web = os.DirFS("web")
	}
	mux.Handle("GET /", http.FileServer(http.FS(web)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; img-src 'self' data:; script-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'none'; object-src 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		if r.Host != host {
			problem(w, 403, "Локальный доступ")
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
			problem(w, 403, "Только из окна приложения")
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			if r.Header.Get("X-FMA") != "1" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				problem(w, 403, "Откройте приложение локально")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func closeServer(s *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = s.Shutdown(ctx)
}
