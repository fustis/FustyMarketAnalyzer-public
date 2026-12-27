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
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"
)

const appVersion = "1.9.1"

// Secrets are accepted from the environment for headless CI runs and never
// written to disk. Local desktop runs keep using the protected credentials file.
func credentialsFromEnv() (Credentials, bool, error) {
	id := strings.TrimSpace(os.Getenv("STALZONE_CLIENT_ID"))
	secret := strings.TrimSpace(os.Getenv("STALZONE_CLIENT_SECRET"))
	if id == "" && secret == "" {
		return Credentials{}, false, nil
	}
	c := Credentials{ClientID: id, Secret: secret}
	if !c.valid() {
		return Credentials{}, true, errors.New("неверный формат STALZONE_CLIENT_ID или STALZONE_CLIENT_SECRET")
	}
	return c, true, nil
}

func loadCredentials(root string) (Credentials, error) {
	if c, present, err := credentialsFromEnv(); present {
		return c, err
	}
	return loadKeys(root)
}

type CloudConfig struct {
	URL         string `json:"url"`
	Token       string `json:"token"`
	Collect     string `json:"collect,omitempty"`
	PollMinutes int    `json:"poll_minutes,omitempty"`
	Push        bool   `json:"push,omitempty"`
	PushSeconds int    `json:"push_seconds,omitempty"`
}

// By default a configured cloud feed puts the desktop app into read-only cloud
// mode: only one collector (the scheduled cloud job) uses the EXBO credentials.
func (c CloudConfig) cloudOnly() bool { return c.Collect != "local" && c.Collect != "hybrid" }
func (c CloudConfig) pollInterval() time.Duration {
	n := c.PollMinutes
	if n < 1 {
		n = 5
	}
	if n > 1440 {
		n = 1440
	}
	return time.Duration(n) * time.Minute
}

func loadCloudConfig(dir string) (CloudConfig, bool, error) {
	if raw := strings.TrimSpace(os.Getenv("FMA_CLOUD_URL")); raw != "" {
		c := CloudConfig{URL: raw, Token: os.Getenv("FMA_CLOUD_TOKEN")}
		return c, true, validateCloudConfig(c)
	}
	b, err := os.ReadFile(filepath.Join(dir, "cloud.json"))
	if errors.Is(err, os.ErrNotExist) {
		return CloudConfig{}, false, nil
	}
	if err != nil {
		return CloudConfig{}, true, errors.New("не удалось открыть cloud.json")
	}
	if len(b) > 4096 {
		return CloudConfig{}, true, errors.New("cloud.json слишком большой")
	}
	var c CloudConfig
	if err = json.Unmarshal(b, &c); err != nil {
		return CloudConfig{}, true, errors.New("некорректный cloud.json")
	}
	c.URL = strings.TrimSpace(c.URL)
	c.Token = strings.TrimSpace(c.Token)
	return c, true, validateCloudConfig(c)
}

func validateCloudConfig(c CloudConfig) error {
	u, err := url.Parse(c.URL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("в cloud.json нужен адрес http(s)://...")
	}
	if u.Scheme == "http" {
		host := strings.ToLower(u.Hostname())
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return errors.New("в cloud.json для внешнего адреса нужен https://")
		}
	}
	if len(c.Token) > 4096 || strings.ContainsAny(c.Token, "\r\n") {
		return errors.New("некорректный токен в cloud.json")
	}
	if c.Collect != "" && c.Collect != "cloud" && c.Collect != "local" && c.Collect != "hybrid" {
		return errors.New("укажи cloud, hybrid или local в поле collect файла cloud.json")
	}
	if c.PollMinutes < 0 || c.PollMinutes > 1440 {
		return errors.New("poll_minutes в cloud.json должно быть от 0 до 1440")
	}
	if c.PushSeconds < 0 || c.PushSeconds > 3600 {
		return errors.New("push_seconds в cloud.json должно быть от 0 до 3600")
	}
	if c.PushSeconds > 0 && c.PushSeconds < minPushSeconds {
		return errors.New("push_seconds в cloud.json должно быть не меньше 90")
	}
	return nil
}

// publishURL derives the Worker publish endpoint from the cloud sync URL.
func publishURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("некорректный адрес облака")
	}
	p := strings.TrimSuffix(u.Path, "/")
	if strings.HasSuffix(p, "/api/sync") {
		u.Path = strings.TrimSuffix(p, "/api/sync") + "/api/publish"
	} else {
		u.Path = "/api/publish"
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

type SyncBundle struct {
	Version    int        `json:"version"`
	Region     string     `json:"region"`
	ExportedAt int64      `json:"exported_at"`
	IDs        []string   `json:"ids,omitempty"`
	Snapshots  []Snapshot `json:"snapshots"`
}

type LatestConfig struct {
	Region     string   `json:"region"`
	Sales      int      `json:"sales"`
	Hours      int      `json:"hours"`
	FreshHours int      `json:"fresh_hours"`
	Buyouts    int      `json:"buyouts"`
	Fee        float64  `json:"fee"`
	MinROI     float64  `json:"min_roi"`
	Extra      int64    `json:"extra"`
	Step       int64    `json:"step"`
	Budget     int64    `json:"budget"`
	MinProfit  int64    `json:"min_profit"`
	Favorites  []string `json:"favorites"`
}

type LatestSummary struct {
	Total       int    `json:"total"`
	Checked     int    `json:"checked"`
	Active      int    `json:"active"`
	Cached      int    `json:"cached"`
	Failed      int    `json:"failed"`
	Skipped     int    `json:"skipped"`
	Waiting     int    `json:"waiting"`
	Paused      bool   `json:"paused"`
	Ready       bool   `json:"ready"`
	Warning     string `json:"warning"`
	LastSuccess int64  `json:"last_success"`
	NewestSale  int64  `json:"newest_sale,omitempty"`
	NewestLot   int64  `json:"newest_lot,omitempty"`
}

type LatestTrend struct {
	Reference     float64 `json:"reference"`
	Latest        float64 `json:"latest"`
	ModelError    float64 `json:"model_error"`
	BaselineError float64 `json:"baseline_error"`
	MedianError   float64 `json:"median_error"`
	Rebound       float64 `json:"rebound"`
	Direction     string  `json:"direction"`
	ChangePct     float64 `json:"change_pct"`
	Target        float64 `json:"target"`
	ProjectedPct  float64 `json:"projected_pct"`
	Window        int64   `json:"window"`
	Trials        int     `json:"trials"`
	Hits          int     `json:"hits"`
	Previous      int     `json:"previous"`
	Recent        int     `json:"recent"`
	Why           string  `json:"why"`
}

type LatestTrade struct {
	ConfirmedUntil int64   `json:"confirmed_until"`
	RecentMoments  int     `json:"recent_moments"`
	Best           bool    `json:"best"`
	StressGross    int64   `json:"stress_gross"`
	StressGain     int64   `json:"stress_gain"`
	BuyLimit       int64   `json:"buy_limit"`
	Qty            int64   `json:"qty"`
	Cost           int64   `json:"cost"`
	Gross          int64   `json:"gross"`
	Fee            int64   `json:"fee"`
	Gain           int64   `json:"gain"`
	ROI            float64 `json:"roi"`
	Resell         float64 `json:"resell"`
	BreakEven      float64 `json:"break_even"`
	Qualifies      bool    `json:"qualifies"`
	SoldAtTarget   int     `json:"sold_at_target"`
	RecentAtTarget int     `json:"recent_at_target"`
	RecentSales    int     `json:"recent_sales"`
	Start          int64   `json:"start"`
	End            int64   `json:"end"`
}

type LatestPeriod struct {
	Watch        *WatchPrice `json:"watch,omitempty"`
	PlanBuy      int64       `json:"plan_buy"`
	PlanGain     int64       `json:"plan_gain"`
	ForwardPairs int         `json:"forward_pairs"`
	NetWins      int         `json:"net_wins"`
	TimingOK     bool        `json:"timing_ok"`
	Capped       bool        `json:"capped"`
	Day          float64     `json:"day"`
	Night        float64     `json:"night"`
	DaySales     int         `json:"day_sales"`
	NightSales   int         `json:"night_sales"`
	Buy          string      `json:"buy"`
	Partial      bool        `json:"partial"`
	Enough       bool        `json:"enough"`
	Paired       int         `json:"paired"`
	Matches      int         `json:"matches"`
	Spread       float64     `json:"spread"`
	Cost         int64       `json:"cost"`
	Gross        int64       `json:"gross"`
	Gain         int64       `json:"gain"`
	ROI          float64     `json:"roi"`
	BuyLimit     int64       `json:"buy_limit"`
	MeetsGoal    bool        `json:"meets_goal"`
}

type LatestScenario struct {
	Capped    bool    `json:"capped"`
	Cost      int64   `json:"cost"`
	Gross     int64   `json:"gross"`
	Fee       int64   `json:"fee"`
	Gain      int64   `json:"gain"`
	ROI       float64 `json:"roi"`
	BuyLimit  int64   `json:"buy_limit"`
	MeetsGoal bool    `json:"meets_goal"`
}

type LatestItem struct {
	Exit        *ExitLimits     `json:"exit,omitempty"`
	QuoteUntil  int64           `json:"quote_until,omitempty"`
	DayNight    *LatestPeriod   `json:"day_night,omitempty"`
	Scenario    *LatestScenario `json:"scenario,omitempty"`
	Key         string          `json:"key"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Category    string          `json:"category"`
	Pack        int64           `json:"pack"`
	Variant     string          `json:"variant,omitempty"`
	Quality     string          `json:"quality,omitempty"`
	QualityRank int             `json:"quality_rank,omitempty"`
	Ask         float64         `json:"ask"`
	Median      float64         `json:"median"`
	Mean        float64         `json:"mean"`
	Min         float64         `json:"min"`
	Max         float64         `json:"max"`
	Sales       int             `json:"sales"`
	Hours       int             `json:"hours"`
	Volume      int64           `json:"volume"`
	Stock       int64           `json:"stock"`
	Offers      int             `json:"offers"`
	TotalLots   int64           `json:"total_lots"`
	ReadLots    int64           `json:"read_lots"`
	ChangePct   float64         `json:"change_pct"`
	Chart       []float64       `json:"chart,omitempty"`
	Trend       LatestTrend     `json:"trend"`
	Trade       *LatestTrade    `json:"trade,omitempty"`
	Reason      string          `json:"reason,omitempty"`
	Checked     int64           `json:"checked"`
	LotChecked  int64           `json:"lot_checked"`
	HistoryAsOf int64           `json:"history_as_of"`
	LotsAsOf    int64           `json:"lots_as_of"`
	LastSale    int64           `json:"last_sale"`
	LastLot     int64           `json:"last_lot"`
	Partial     bool            `json:"partial"`
	PartialLots bool            `json:"partial_lots"`
	ActiveBurst bool            `json:"active_burst"`
	Stale       bool            `json:"stale"`
}

type LatestFile struct {
	Version   int           `json:"version"`
	Region    string        `json:"region"`
	Generated int64         `json:"generated_at"`
	Config    LatestConfig  `json:"config"`
	Summary   LatestSummary `json:"summary"`
	Items     []LatestItem  `json:"items"`
}

func buildLatest(st State, now int64) LatestFile {
	lf := LatestFile{
		Version:   1,
		Region:    st.Config.Region,
		Generated: now,
		Config: LatestConfig{
			Region: st.Config.Region, Sales: st.Config.Sales, Hours: st.Config.Hours,
			FreshHours: st.Config.FreshHours, Buyouts: st.Config.Buyouts, Fee: st.Config.Fee,
			MinROI: st.Config.MinROI, Extra: st.Config.Extra, Step: st.Config.Step,
			Budget: st.Config.Budget, MinProfit: st.Config.MinProfit,
			Favorites: append([]string{}, st.Config.Favorites...),
		},
		Summary: LatestSummary{
			Total: st.Total, Checked: st.Checked, Active: st.Active, Cached: st.Cached,
			Failed: st.Failed, Skipped: st.Skipped, Waiting: st.Waiting,
			Paused: st.Paused, Ready: st.Ready, Warning: st.Warning, LastSuccess: st.LastSuccess,
			NewestSale: st.NewestSale, NewestLot: st.NewestLot,
		},
		Items: make([]LatestItem, 0, len(st.Rows)),
	}
	for _, r := range st.Rows {
		it := LatestItem{
			QuoteUntil: r.QuoteUntil, Exit: r.Exit,
			Key: r.Key, ID: r.ID, Name: r.Name, Category: r.Cat, Pack: r.Pack, Variant: r.Variant,
			Quality: r.Quality, QualityRank: r.QualityRank,
			Ask: r.Ask, Median: r.Median, Mean: r.Mean, Min: r.Min, Max: r.Max,
			Sales: r.Sales, Hours: r.Hours, Volume: r.Volume, Stock: r.Stock, Offers: r.Offers,
			TotalLots: r.TotalLots, ReadLots: r.ReadLots, ChangePct: r.Change, Chart: r.Chart,
			Trend: LatestTrend{
				Reference: r.Trend.Reference, Latest: r.Trend.Latest, Rebound: r.Trend.Rebound,
				ModelError: r.Trend.ModelError, BaselineError: r.Trend.BaselineError, MedianError: r.Trend.MedianError,
				Direction: r.Trend.Direction, ChangePct: r.Trend.Change, Target: r.Trend.Target,
				ProjectedPct: r.Trend.Projected, Window: r.Trend.Window, Trials: r.Trend.Trials,
				Hits: r.Trend.Hits, Previous: r.Trend.Previous, Recent: r.Trend.Recent, Why: r.Trend.Why,
			},
			Reason: r.Reason, Checked: r.Checked, LotChecked: r.LotChecked,
			HistoryAsOf: r.HistoryAsOf, LotsAsOf: r.LotsAsOf, LastSale: r.Last, LastLot: r.LastLot,
			Partial: r.Partial, PartialLots: r.PartialLots, ActiveBurst: r.ActiveBurst, Stale: r.Stale,
		}
		if d := r.DayNight; d.Day.Count+d.Night.Count > 0 {
			it.DayNight = &LatestPeriod{
				Watch: d.Watch, PlanBuy: d.PlanBuy, PlanGain: d.PlanGain, ForwardPairs: d.ForwardPairs, NetWins: d.NetWins, TimingOK: d.TimingOK, Capped: d.Capped,
				Day: d.Day.Median, Night: d.Night.Median, DaySales: d.Day.Count, NightSales: d.Night.Count,
				Buy: d.BuyPeriod, Partial: d.Partial, Enough: d.Enough, Paired: d.Paired, Matches: d.Matches, Spread: d.Spread,
				Cost: d.Cost, Gross: d.Gross, Gain: d.Gain, ROI: d.ROI, BuyLimit: d.BuyLimit, MeetsGoal: d.MeetsGoal,
			}
		}
		if x := r.Scenario; x != nil {
			it.Scenario = &LatestScenario{Capped: x.Capped, Cost: x.Cost, Gross: x.Gross, Fee: x.Fee, Gain: x.Gain, ROI: x.ROI, BuyLimit: x.BuyLimit, MeetsGoal: x.MeetsGoal}
		}
		if r.Trade != nil {
			it.Trade = &LatestTrade{
				ConfirmedUntil: r.Trade.ConfirmedUntil, RecentMoments: r.Trade.RecentMoments,
				Best: r.Trade.Best, StressGross: r.Trade.StressGross, StressGain: r.Trade.StressGain, BuyLimit: r.Trade.BuyLimit,
				Qty: r.Trade.Qty, Cost: r.Trade.Cost, Gross: r.Trade.Gross, Fee: r.Trade.Fee,
				Gain: r.Trade.Gain, ROI: r.Trade.ROI, Resell: r.Trade.Resell, BreakEven: r.Trade.BreakEven,
				Qualifies: r.Trade.Qualifies, SoldAtTarget: r.Trade.SoldAtTarget,
				RecentAtTarget: r.Trade.RecentAtTarget, RecentSales: r.Trade.RecentSales,
				Start: r.Trade.Start, End: r.Trade.End,
			}
		}
		lf.Items = append(lf.Items, it)
	}
	return lf
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func exportLatest(dir string, st State, now int64) error {
	b, err := json.Marshal(buildLatest(st, now))
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "latest.json"), append(b, '\n'), 0644)
}

func writeGzipJSON(path string, v any) error {
	var buf bytes.Buffer
	z, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err := json.NewEncoder(z).Encode(v); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	return writeAtomic(path, buf.Bytes(), 0644)
}

// Only current liquid positions and favourites are included: the desktop app
// can show them immediately, while the full history stays in market.db.
func exportSyncBundle(dir string, db *Storage, st State, now int64) error {
	seen := map[string]bool{}
	for _, r := range st.Rows {
		if safeID.MatchString(r.ID) {
			seen[r.ID] = true
		}
	}
	for _, id := range st.Config.Favorites {
		if safeID.MatchString(id) {
			seen[id] = true
		}
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	bundle := SyncBundle{Version: 1, Region: st.Config.Region, ExportedAt: now, IDs: ids, Snapshots: make([]Snapshot, 0, len(ids))}
	for _, id := range ids {
		s, err := db.one(st.Config.Region, id)
		if err != nil {
			return err
		}
		if s.ID == "" {
			continue
		}
		s.normalize(now)
		bundle.Snapshots = append(bundle.Snapshots, s)
	}
	return writeGzipJSON(filepath.Join(dir, "app-sync.json.gz"), bundle)
}

func mergeSyncBundle(db *Storage, b SyncBundle, now int64) (int, error) {
	return mergeWithEvents(db, b, now, nil, nil)
}

func mergeWithEvents(db *Storage, b SyncBundle, now int64, events func(Snapshot, Snapshot) []Event, committed func(Snapshot)) (int, error) {
	if b.Version != 1 {
		return 0, errors.New("неизвестная версия облачных данных")
	}
	if !map[string]bool{"RU": true, "EU": true, "NA": true, "SEA": true, "NEA": true}[b.Region] {
		return 0, errors.New("неизвестный регион в облачных данных")
	}
	if len(b.Snapshots) > 5000 || len(b.IDs) > 5000 {
		return 0, errors.New("слишком много снимков в облачных данных")
	}
	changed := 0
	for _, s := range b.Snapshots {
		if !safeID.MatchString(s.ID) {
			continue
		}
		s.normalize(now)
		local, err := db.one(b.Region, s.ID)
		if err != nil {
			return changed, err
		}
		if local.ID != "" {
			// A later download can still be an older EXBO response. Never
			// replace a newer book or history just because the other half
			// was checked recently, or overwrite usable data with a failure.
			if max(local.Checked, local.LotChecked) >= max(s.Checked, s.LotChecked) ||
				s.HistoryAsOf < local.HistoryAsOf ||
				s.LotChecked > 0 && s.LotsAsOf < local.LotsAsOf ||
				s.Failure != "" && local.Failure == "" && local.Checked > 0 {
				continue
			}
		}
		// A partial page must not shorten a chart that was already collected
		// on this machine. Only merge compatible records, never old live lots.
		if s.HistoryPartial && len(local.Sales) > 0 && s.VariantSchema == local.VariantSchema {
			var overlap bool
			s.Sales, _, overlap = mergeSales(s.Sales, local.Sales)
			if overlap && local.HistoryFrom > 0 && local.HistoryAsOf > 0 {
				s.HistoryFrom = min(local.HistoryFrom, s.HistoryFrom)
			}
			s.normalize(now)
		}
		var feed []Event
		if events != nil {
			feed = events(local, s)
		}
		if err := db.update(b.Region, s, feed); err != nil {
			return changed, err
		}
		changed++
		if committed != nil {
			committed(s)
		}
	}
	return changed, nil
}

func syncFromCloud(ctx context.Context, db *Storage, dir string) (int, error) {
	cfg, ok, err := loadCloudConfig(dir)
	if err != nil || !ok {
		return 0, err
	}
	return syncWithConfig(ctx, db, cfg)
}

func syncWithConfig(ctx context.Context, db *Storage, cfg CloudConfig) (int, error) {
	bundle, err := fetchBundle(ctx, cfg)
	if err != nil {
		return 0, err
	}
	return mergeSyncBundle(db, bundle, timestamp())
}

var errCloudConnection = errors.New("облако недоступно")

// Downloads and uploads are minutes apart. A shared, half-open HTTP/2
// connection left behind after sleep can otherwise stall both indefinitely.
// Each operation has its own pool and never follows a redirect with a key.
func cloudClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true,
			DisableKeepAlives: true, TLSHandshakeTimeout: 10 * time.Second,
		},
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func fetchBundle(ctx context.Context, cfg CloudConfig) (SyncBundle, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", cfg.URL, nil)
	if err != nil {
		return SyncBundle{}, errors.New("проверь адрес облака в cloud.json")
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/gzip, application/json")
	if cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
	}
	client := cloudClient(15 * time.Second)
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		return SyncBundle{}, errCloudConnection
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return SyncBundle{}, fmt.Errorf("облако вернуло HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, (32<<20)+1))
	if err != nil || len(raw) > 32<<20 {
		return SyncBundle{}, errors.New("не удалось скачать облачные данные")
	}
	return decodeBundle(raw)
}

func decodeBundle(raw []byte) (SyncBundle, error) {
	var bundle SyncBundle
	if len(raw) >= 2 && raw[0] == 0x1f && raw[1] == 0x8b {
		z, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return bundle, errors.New("повреждённые облачные данные")
		}
		defer z.Close()
		raw, err = io.ReadAll(io.LimitReader(z, (64<<20)+1))
		if err != nil || len(raw) > 64<<20 {
			return bundle, errors.New("повреждённые облачные данные")
		}
	}
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return bundle, errors.New("некорректный формат облачных данных")
	}
	return bundle, nil
}

func readWatchlistIDs(dir string) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "watchlist.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) > 64*1024 {
		return nil, errors.New("watchlist.json слишком большой")
	}
	var ids []string
	if json.Unmarshal(b, &ids) != nil {
		var obj struct {
			Favorites []string `json:"favorites"`
		}
		if json.Unmarshal(b, &obj) != nil {
			return nil, errors.New("некорректный watchlist.json")
		}
		ids = obj.Favorites
	}
	clean := make([]string, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if safeID.MatchString(id) && !seen[id] && !slices.Contains(clean, id) {
			clean = append(clean, id)
			seen[id] = true
		}
	}
	return clean, nil
}

func applyWatchlist(dir string, a *App) error {
	ids, err := readWatchlistIDs(dir)
	if err != nil {
		return err
	}
	cfg := a.cfg
	seen := map[string]bool{}
	for _, id := range cfg.Favorites {
		seen[id] = true
	}
	for _, id := range ids {
		if safeID.MatchString(id) && !seen[id] && len(cfg.Favorites) < 200 {
			cfg.Favorites = append(cfg.Favorites, id)
			seen[id] = true
		}
	}
	if len(cfg.Favorites) == len(a.cfg.Favorites) {
		return nil
	}
	return a.configure(cfg)
}

// In polite cloud mode only watched items are polled. If the watchlist is empty
// the app's small priority list is used instead of scanning the whole catalogue.
func restrictToWatchlist(dir string, a *App) error {
	ids, err := readWatchlistIDs(dir)
	if err != nil {
		return err
	}
	set := map[string]bool{}
	for _, id := range ids {
		if safeID.MatchString(id) {
			set[id] = true
		}
	}
	for _, id := range a.cfg.Favorites {
		if safeID.MatchString(id) {
			set[id] = true
		}
	}
	if len(set) == 0 {
		for _, id := range priority {
			set[id] = true
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	order := make([]Item, 0, len(set))
	for _, it := range a.order {
		if set[it.ID] {
			order = append(order, it)
		}
	}
	if len(order) == 0 {
		for _, it := range a.order {
			if slices.Contains(priority, it.ID) {
				order = append(order, it)
			}
		}
	}
	status := make(map[string]*meta, len(order))
	for _, it := range order {
		if m, ok := a.status[it.ID]; ok {
			status[it.ID] = m
		} else {
			status[it.ID] = &meta{}
		}
	}
	a.order = order
	a.status = status
	a.focus = ""
	a.changes++
	a.dropOffersCache()
	return nil
}

func (a *App) reload() {
	a.mu.Lock()
	_ = a.load()
	a.changes++
	a.dropOffersCache()
	a.mu.Unlock()
}

func runExport(root string) error {
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	db, err := openStorage(root)
	if err != nil {
		return err
	}
	src := &Source{auth: &Session{http: client()}, rate: loadLimiter(root), base: endpoint}
	app, err := newApp(root, db, src)
	if err != nil {
		db.db.Close()
		return err
	}
	now := timestamp()
	st := app.state()
	if err := exportSyncBundle(root, app.db, st, now); err != nil {
		app.close()
		return err
	}
	if err := exportLatest(root, st, now); err != nil {
		app.close()
		return err
	}
	app.close()
	fmt.Printf("exported: checked=%d active=%d\n", st.Checked, st.Active)
	return nil
}

func runCollect(root string, duration time.Duration, workers int, onlyWatchlist bool, maxRequests int) error {
	if duration <= 0 {
		return errors.New("укажите положительное время в -collect-for")
	}
	if workers <= 0 {
		workers = 48
	}
	if workers > 64 {
		return errors.New("слишком много потоков сбора")
	}
	if maxRequests < 0 {
		return errors.New("max-requests не может быть отрицательным")
	}
	if err := os.MkdirAll(filepath.Join(root, "icons"), 0700); err != nil {
		return err
	}
	lifecycle("collect start")
	db, err := openStorage(root)
	if err != nil {
		return err
	}
	cred, keyErr := loadCredentials(root)
	if keyErr != nil {
		db.db.Close()
		return keyErr
	}
	src := &Source{auth: &Session{http: client(), cred: cred}, rate: loadLimiter(root), base: endpoint}
	app, err := newApp(root, db, src)
	if err != nil {
		db.db.Close()
		return err
	}
	if !app.enabled {
		app.close()
		return errors.New("нет ключей EXBO: задайте STALZONE_CLIENT_ID и STALZONE_CLIENT_SECRET")
	}
	if onlyWatchlist {
		defer app.close()
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		return publishWatchlist(ctx, app, duration, workers, maxRequests)
	}
	if watchErr := applyWatchlist(root, app); watchErr != nil {
		fmt.Fprintln(os.Stderr, "watchlist:", watchErr)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	deadline := time.Now().Add(duration)
	app.start(workers)
	stopProgress := make(chan struct{})
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stopProgress:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				st := app.state()
				fmt.Printf("collect: checked=%d active=%d requests=%d throttled=%d remaining=%d warning=%q\n",
					st.Checked, st.Active, st.Rate.Requests, st.Rate.Throttled, st.Rate.Remaining, st.Warning)
			}
		}
	}()
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	check := time.NewTicker(200 * time.Millisecond)
	defer check.Stop()
waitLoop:
	for {
		if maxRequests > 0 && app.state().Rate.Requests >= maxRequests {
			break
		}
		select {
		case <-ctx.Done():
			break waitLoop
		case <-timer.C:
			break waitLoop
		case <-check.C:
		}
	}
	close(stopProgress)
	app.stop()
	app.workers.Wait()
	now := timestamp()
	st := app.state()
	var exportErr error
	if err := exportSyncBundle(root, app.db, st, now); err != nil {
		fmt.Fprintln(os.Stderr, "export sync:", err)
		exportErr = err
	}
	if err := exportLatest(root, st, now); err != nil {
		fmt.Fprintln(os.Stderr, "export latest:", err)
		exportErr = err
	}
	_ = app.src.rate.save(root)
	_ = app.db.checkpoint()
	closeErr := app.db.db.Close()
	lifecycle("collect stop")
	fmt.Printf("collect done: checked=%d active=%d requests=%d throttled=%d errors=%d warning=%q\n",
		st.Checked, st.Active, st.Rate.Requests, st.Rate.Throttled, st.Rate.Errors, st.Warning)
	if exportErr != nil {
		return exportErr
	}
	return closeErr
}
