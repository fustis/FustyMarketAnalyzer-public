package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type roundtrip func(*http.Request) (*http.Response, error)

func (f roundtrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTokenReuseAndCredentialRotation(t *testing.T) {
	original := Credentials{"100", "first-fake-password"}
	replacement := Credentials{"200", "second-fake-password"}
	var calls atomic.Int32
	clientStub := &http.Client{Transport: roundtrip(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		if r.URL.String() != grantURL || r.Method != "POST" || r.FormValue("grant_type") != "client_credentials" {
			t.Error("wrong token request")
		}
		code := 200
		if r.FormValue("client_secret") == "deny-this-test" {
			code = 403
		}
		body := `{"access_token":"fake-access-token","expires_in":3600}`
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	a := Session{http: clientStub, cred: original}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if tok, err := a.access(t.Context()); err != nil || tok != "fake-access-token" {
				t.Errorf("auth failed %v", err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("concurrent token calls %d", calls.Load())
	}
	dir := t.TempDir()
	if err := saveKeys(dir, original); err != nil {
		if runtime.GOOS == "linux" {
			if _, e := protect([]byte("test-only-probe"), true); e != nil {
				t.Skip("systemd-creds user storage unavailable")
			}
		}
		t.Fatal(err)
	}
	path := filepath.Join(dir, credentialsFile)
	b, e := os.ReadFile(path)
	if e != nil || len(b) == 0 || bytes.Contains(b, []byte(original.Secret)) {
		t.Fatal("secret storage is not protected")
	}
	if info, e := os.Stat(path); e != nil || runtime.GOOS == "linux" && info.Mode().Perm() != 0600 {
		t.Fatal("wrong permissions on local credentials")
	}
	got, err := loadKeys(dir)
	if err != nil || got != original {
		t.Fatal("could not restore credentials for current user")
	}
	if err := a.replace(t.Context(), dir, Credentials{"200", "deny-this-test"}, true); err == nil {
		t.Fatal("failed authorization replaced keys")
	}
	if c, e := loadKeys(dir); e != nil || c != original {
		t.Fatal("credentials changed despite a denial")
	}
	if err := a.replace(t.Context(), dir, replacement, true); err != nil {
		t.Fatal(err)
	}
	if c, e := loadKeys(dir); e != nil || c != replacement {
		t.Fatal("credentials were not replaced")
	}
	if err := a.replace(t.Context(), dir, original, false); err != nil || a.cred != original {
		t.Fatal("session-only authorization failed")
	}
	if c, e := loadKeys(dir); e != nil || c != replacement {
		t.Fatal("session-only authorization overwrote saved keys")
	}
	if err = os.WriteFile(path, []byte("damaged record"), 0600); err != nil {
		t.Fatal(err)
	}
	if c, e := loadKeys(dir); e == nil || c != (Credentials{}) {
		t.Fatal("corrupt credentials must not enable collection")
	}
}

func TestSessionOnlyConnection(t *testing.T) {
	a := testApp(t)
	a.enabled = false
	a.warning = "keys unavailable"
	a.src.auth = &Session{http: &http.Client{Transport: roundtrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != grantURL || r.FormValue("client_id") != "123" || r.FormValue("client_secret") != "session-only-test" {
			t.Error("unexpected authorization request")
		}
		body := `{"access_token":"fake-access-token","expires_in":3600}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	const host = "127.0.0.1:48751"
	req := httptest.NewRequest("POST", "http://"+host+"/api/keys",
		strings.NewReader(`{"ClientID":"123","Secret":"session-only-test","SessionOnly":true}`))
	req.Header.Set("X-FMA", "1")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+host)
	w := httptest.NewRecorder()
	a.handler(host, false, func() {}).ServeHTTP(w, req)
	st := a.state()
	if w.Code != 200 || !st.Ready || !a.src.auth.ready() || st.Warning != "" || st.Platform != runtime.GOOS {
		t.Fatal("session-only connection did not enable the market")
	}
	if _, err := os.Stat(filepath.Join(a.dir, credentialsFile)); !os.IsNotExist(err) {
		t.Fatal("session-only connection wrote credentials")
	}
	data, _ := json.Marshal(st)
	if bytes.Contains(data, []byte("session-only-test")) || bytes.Contains(data, []byte("fake-access-token")) {
		t.Fatal("auth data leaked to client state")
	}
}

func testApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	db, err := openStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := fixture(timestamp())
	s.ID = "y3nmw"
	rows := rowsFor(s, Item{ID: s.ID}, defaults(), timestamp())
	events := []Event{{ID: s.ID, Key: rows[0].Key, Time: timestamp(), Kind: "price", Pack: rows[0].Pack}, {ID: "hidden", Key: "hidden", Kind: "sale"}}
	if err = db.update("RU", s, events); err != nil {
		t.Fatal(err)
	}
	src := mockSource(t, func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected outbound request") })
	a, err := newApp(dir, db, src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.close)
	return a
}
func TestLocalRoutesAndStorage(t *testing.T) {
	a := testApp(t)
	const host = "127.0.0.1:48751"
	router := a.handler(host, false, func() {})
	call := func(method, path, data, target, origin, header string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(data))
		req.Host = target
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-FMA", header)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if strings.Contains(w.Body.String(), "test-only-secret") || strings.Contains(w.Body.String(), "mock-only") {
			t.Fatal("credentials leaked")
		}
		return w
	}
	ok := func(path string) *httptest.ResponseRecorder { return call("GET", path, "", host, "", "") }
	for _, p := range []string{"/", "/app.js", "/style.css", "/api/health", "/api/state", "/api/series?key=y3nmw%7C%2350&span=7d", "/api/feed"} {
		w := ok(p)
		if w.Code != 200 || w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s %d", p, w.Code)
		}
	}
	for _, p := range []string{"/api/series?key=unknown", "/client.dpapi", "/client.cred", "/market.db", "/assets/ru.json", "/auth.go"} {
		if w := ok(p); w.Code != 404 {
			t.Errorf("%s became public", p)
		}
	}
	var st State
	if json.Unmarshal(ok("/api/state").Body.Bytes(), &st) != nil || st.Active != 1 || st.Checked != 1 || len(st.Rows) != 2 {
		t.Fatal("state")
	}
	if !st.Ready || st.Paused || st.Config.Region != "RU" {
		t.Fatal("connection")
	}
	var ev []Event
	if json.Unmarshal(ok("/api/feed").Body.Bytes(), &ev) != nil || len(ev) != 1 || ev[0].ID != "y3nmw" {
		t.Fatal("feed must exclude non-liquid rows")
	}
	for _, path := range []string{"/api/feed?kind=sale", "/api/feed?key=hidden", "/api/feed?q=doesnotexist"} {
		if json.Unmarshal(ok(path).Body.Bytes(), &ev) != nil || len(ev) != 0 {
			t.Fatal("feed filter", path)
		}
	}
	if ok("/api/feed?kind=bogus").Code != 400 {
		t.Fatal("invalid feed kind")
	}
	snap, err := a.db.one("RU", "y3nmw")
	if err != nil {
		t.Fatal(err)
	}
	newer := make([]Event, 2001)
	for i := range newer {
		newer[i] = Event{ID: snap.ID, Key: st.Rows[0].Key, Kind: "sale", Time: timestamp()}
	}
	if err = a.db.update("RU", snap, newer); err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal(ok("/api/feed?q=Y3NMW&kind=price").Body.Bytes(), &ev) != nil || len(ev) != 1 || ev[0].Kind != "price" || ev[0].Seq == 0 {
		t.Fatal("price hidden behind busy item")
	}
	if json.Unmarshal(ok("/api/feed?q=y3nmw&kind=sale").Body.Bytes(), &ev) != nil || len(ev) != 150 || ev[0].Seq <= ev[1].Seq {
		t.Fatal("feed limit/order")
	}
	for _, h := range []struct{ host, origin, header string }{{"elsewhere.local", "", "1"}, {host, "https://other.invalid", "1"}, {host, "", ""}} {
		w := call("POST", "/api/control", `{"Action":"pause"}`, h.host, h.origin, h.header)
		if w.Code != 403 || a.state().Paused {
			t.Fatal("origin guard")
		}
	}
	post := func(path, s string) *httptest.ResponseRecorder {
		return call("POST", path, s, host, "http://"+host, "1")
	}
	if w := post("/api/control", `{"Action":"focus","ID":"unknown"}`); w.Code != 400 {
		t.Fatal("non-liquid focus")
	}
	if w := post("/api/control", `{"Action":"pause"}`); w.Code != 200 || !a.state().Paused {
		t.Fatal("pause")
	}
	if _, ok := a.take(); ok {
		t.Fatal("worker ran while paused")
	}
	if w := post("/api/control", `{"Action":"resume"}`); w.Code != 200 || a.state().Paused {
		t.Fatal("resume")
	}
	if w := post("/api/control", `{"Action":"pause","bad":true}`); w.Code != 400 {
		t.Fatal("unknown fields")
	}
	if w := post("/api/keys", `{"ClientID":"?","Secret":"no"}`); w.Code != 400 {
		t.Fatal("invalid credentials")
	}
	cfg := st.Config
	cfg.Budget = 100
	cfg.Favorites = []string{"y3nmw"}
	data, _ := json.Marshal(cfg)
	if w := post("/api/options", string(data)); w.Code != 200 {
		t.Fatal("options")
	}
	for _, r := range a.state().Rows {
		if r.Trade != nil {
			t.Fatal("budget not applied")
		}
	}
	if restored, err := a.db.options(); err != nil || restored.Budget != 100 || len(restored.Favorites) != 1 {
		t.Fatal("options not stored")
	}
	cfg.Region = "EU"
	if e := a.configure(cfg); e != nil || a.state().Active != 0 || a.state().Checked != 0 {
		t.Fatal("regions mixed")
	}
	cfg.Region = "RU"
	if e := a.configure(cfg); e != nil || a.state().Active != 1 {
		t.Fatal("stored market lost")
	}
	cfg.Hours = 0
	if a.configure(cfg) == nil {
		t.Fatal("invalid liquidity options accepted")
	}
}

func TestSchedulerPauseAndLiveAnalysis(t *testing.T) {
	a := testApp(t)
	a.status["y3nmw"].priority = true
	task1, ok := a.take()
	if !ok || task1.item.ID != "y3nmw" {
		t.Fatal("priority ignored")
	}
	a.mu.Lock()
	a.setPaused(true)
	a.mu.Unlock()
	if task1.ctx.Err() != context.Canceled {
		t.Fatal("pause did not cancel pending request")
	}
	a.work(task1)
	if a.status["y3nmw"].busy {
		t.Fatal("stuck worker")
	}
	a.mu.Lock()
	a.setPaused(false)
	a.status["y3nmw"].priority = true
	a.mu.Unlock()
	now := timestamp()
	a.src = mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/history") {
			reply(w, 24, history(now, 50, 200, 24, hour, ""), nil)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/lots") {
			t.Fatal("unexpected request")
		}
		raw := rawBook(book(now, 50, "", 5550, 11900, 13300))
		for k := range raw {
			raw[k].ItemID = "y3nmw"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"total": 3, "lots": raw})
	})
	task2, ok := a.take()
	if !ok || task2.ctx.Err() != nil {
		t.Fatal("not resumed")
	}
	a.work(task2)
	st := a.state()
	if st.Active != 1 || len(st.Rows) != 1 || st.Rows[0].Ask != 111 || st.Rows[0].Trade.Gain <= 0 || st.Rows[0].Pack != 50 {
		t.Fatalf("market update %+v", st.Rows)
	}
	s, err := a.db.one("RU", "y3nmw")
	if err != nil || len(s.Lots) != 3 || s.Changes[bucket("", 50)] == 0 {
		t.Fatal("storage")
	}
}
func TestCatalogAndSettings(t *testing.T) {
	for _, region := range []string{"RU", "EU", "NA", "SEA", "NEA"} {
		items, byID := catalog(region)
		if len(items) < 1000 || len(items) != len(byID) {
			t.Fatal(fmt.Sprintf("catalog %s", region))
		}
		for _, i := range items {
			if strings.HasSuffix(i.State, "_ON_GET") || i.Name == "" || !safeID.MatchString(i.ID) {
				t.Fatalf("invalid item %+v", i)
			}
		}
	}
	c := defaults()
	if !c.valid() {
		t.Fatal("defaults")
	}
	for _, invalid := range []func(*Config){func(c *Config) { c.Region = "?" }, func(c *Config) { c.Buyouts = 1 }, func(c *Config) { c.Fee = 100 }, func(c *Config) { c.Sales = 0 }, func(c *Config) { c.Step = -1 }} {
		bad := c
		invalid(&bad)
		if bad.valid() {
			t.Fatal("bad config allowed")
		}
	}
}

func TestShutdownWaitsForWindow(t *testing.T) {
	for _, closed := range []bool{false, true} {
		done := make(chan struct{})
		ctx, cancel := context.WithCancel(t.Context())
		if closed {
			close(done)
		}
		cancel()
		timedOut := false
		watchWindow(ctx, done, time.Millisecond, func() { timedOut = true })
		if timedOut == closed {
			t.Fatalf("window closed=%v, fallback=%v", closed, timedOut)
		}
	}
}

func TestRetryAmongUntouchedItems(t *testing.T) {
	a := testApp(t)
	a.round = 4
	last := a.order[len(a.order)-1].ID
	a.status[last] = &meta{due: timestamp() - 10, fail: true}
	if tsk, ok := a.take(); !ok || tsk.item.ID != last {
		t.Fatal("eligible retry lost behind discovery")
	}
	a.status[last] = &meta{due: timestamp() + 3600, fail: true}
	a.round = 12
	if tsk, ok := a.take(); !ok || tsk.item.ID == last {
		t.Fatal("must honor backoff and continue discovery")
	}
}

func TestPreviousLiquidItemsAreRecheckedFirst(t *testing.T) {
	a := testApp(t)
	s := fixture(timestamp() - 16*hour)
	s.ID = "y3nmw"
	s.Next = timestamp() - 15*hour
	if err := a.db.update("RU", s, nil); err != nil {
		t.Fatal(err)
	}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	before := a.state()
	if before.Active != 0 || before.Checked != 0 || before.Cached != 1 || len(before.Rows) > 0 {
		t.Fatal("old prices marked current")
	}
	task, ok := a.take()
	if !ok || task.item.ID != "y3nmw" {
		t.Fatal("previous active item should be rechecked before cold discovery")
	}
	src := mockSource(t, func(w http.ResponseWriter, r *http.Request) {
		reply(w, 25, history(timestamp()-3*hour, 1, 100, 2, hour, ""), nil)
	})
	a.src = src
	a.work(task)
	updated, err := a.db.one("RU", s.ID)
	if err != nil || len(updated.Sales) <= len(s.Sales) || updated.LastLiquid == 0 || len(updated.Lots) != 0 || len(a.state().Rows) > 0 {
		t.Fatal("inactive item must retain its prior history only")
	}
}
func TestNetworkPoolSeparatesAuctionTraffic(t *testing.T) {
	c := client()
	split := c.Transport.(*auctionTransport)
	if split.market.Protocols.HTTP2() || !split.market.Protocols.HTTP1() || split.market.MaxConnsPerHost != 48 || split.market.TLSClientConfig != nil {
		t.Fatal("auction pool")
	}
	if split.market == split.service {
		t.Fatal("auction transport shared with other services")
	}
	c.CloseIdleConnections()
}
