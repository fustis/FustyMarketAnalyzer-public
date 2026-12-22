package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCredentialsFromEnvironment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("STALZONE_CLIENT_ID", "")
	t.Setenv("STALZONE_CLIENT_SECRET", "")
	if c, ok, err := credentialsFromEnv(); ok || err != nil || c != (Credentials{}) {
		t.Fatal("empty environment must not provide credentials")
	}
	t.Setenv("STALZONE_CLIENT_ID", " 12345 ")
	t.Setenv("STALZONE_CLIENT_SECRET", " secret-value-123 ")
	c, ok, err := credentialsFromEnv()
	if !ok || err != nil || c != (Credentials{"12345", "secret-value-123"}) {
		t.Fatal("valid environment credentials were not parsed")
	}
	if got, err := loadCredentials(dir); err != nil || got != c {
		t.Fatal("loadCredentials must prefer the environment")
	}
	if _, err := os.Stat(filepath.Join(dir, credentialsFile)); !os.IsNotExist(err) {
		t.Fatal("environment credentials must not be saved to disk")
	}
	t.Setenv("STALZONE_CLIENT_ID", "not-a-number")
	if _, _, err := credentialsFromEnv(); err == nil {
		t.Fatal("invalid client id must be rejected")
	}
	if _, err := loadCredentials(dir); err == nil {
		t.Fatal("invalid environment must fail instead of using another source")
	}
}

func TestLatestExportAndSyncMerge(t *testing.T) {
	a := testApp(t)
	now := timestamp()
	st := a.state()
	if len(st.Rows) == 0 {
		t.Fatal("fixture has no active rows")
	}
	dir := t.TempDir()
	if err := exportLatest(dir, st, now); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lf LatestFile
	if err := json.Unmarshal(raw, &lf); err != nil || lf.Version != 1 || lf.Region != "RU" || len(lf.Items) != len(st.Rows) {
		t.Fatal("latest.json is invalid")
	}
	if lf.Items[0].Name == "" || lf.Items[0].Key == "" || lf.Summary.Active != st.Active {
		t.Fatal("latest item fields are incomplete")
	}
	if bytes.Contains(raw, []byte("test-only-secret")) {
		t.Fatal("secret leaked into latest.json")
	}

	if err := exportSyncBundle(dir, a.db, st, now); err != nil {
		t.Fatal(err)
	}
	gz, err := os.ReadFile(filepath.Join(dir, "app-sync.json.gz"))
	if err != nil || len(gz) < 2 || gz[0] != 0x1f || gz[1] != 0x8b {
		t.Fatal("app-sync.json.gz is missing or not gzip")
	}
	z, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatal(err)
	}
	var bundle SyncBundle
	if err := json.NewDecoder(z).Decode(&bundle); err != nil {
		t.Fatal(err)
	}
	z.Close()
	if bundle.Version != 1 || bundle.Region != "RU" || len(bundle.Snapshots) == 0 || bundle.Snapshots[0].ID == "" {
		t.Fatal("sync bundle is invalid")
	}

	target, err := openStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer target.db.Close()
	if n, err := mergeSyncBundle(target, bundle, now); err != nil || n != len(bundle.Snapshots) {
		t.Fatalf("merge into empty database: %d %v", n, err)
	}
	got, err := target.one("RU", bundle.Snapshots[0].ID)
	if err != nil || got.ID == "" || len(got.Sales) == 0 {
		t.Fatal("merged snapshot is missing")
	}
	if n, err := mergeSyncBundle(target, bundle, now); err != nil || n != 0 {
		t.Fatalf("older cloud snapshot must not overwrite local: %d %v", n, err)
	}
	newer := got
	newer.Checked = now + 100
	newer.Sales = nil
	if err := target.update("RU", newer, nil); err != nil {
		t.Fatal(err)
	}
	if n, err := mergeSyncBundle(target, bundle, now); err != nil || n != 0 {
		t.Fatal("newer local snapshot was overwritten")
	}
}

func gzipFixture(t *testing.T, bundle SyncBundle) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	if err := json.NewEncoder(z).Encode(bundle); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCloudSyncHTTPAndConfig(t *testing.T) {
	a := testApp(t)
	st := a.state()
	snap, err := a.db.one("RU", st.Rows[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	body := gzipFixture(t, SyncBundle{Version: 1, Region: "RU", ExportedAt: timestamp(), Snapshots: []Snapshot{snap}})
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if gotAuth != "Bearer sync-token" {
			http.Error(w, "no", 401)
			return
		}
		w.Header().Set("Content-Type", "application/gzip")
		w.Write(body)
	}))
	defer server.Close()

	dir := t.TempDir()
	cfg := CloudConfig{URL: server.URL, Token: "sync-token"}
	b, _ := json.Marshal(cfg)
	if err := os.WriteFile(filepath.Join(dir, "cloud.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	target, err := openStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer target.db.Close()
	n, err := syncFromCloud(context.Background(), target, dir)
	if err != nil || n != 1 || gotAuth != "Bearer sync-token" {
		t.Fatalf("sync failed: %d %v", n, err)
	}
	if n, err := syncFromCloud(context.Background(), target, dir); err != nil || n != 0 {
		t.Fatalf("second sync should be a no-op: %d %v", n, err)
	}
	cfg.Token = "wrong"
	b, _ = json.Marshal(cfg)
	os.WriteFile(filepath.Join(dir, "cloud.json"), b, 0600)
	if _, err := syncFromCloud(context.Background(), target, dir); err == nil {
		t.Fatal("unauthorized sync must fail")
	}
	os.WriteFile(filepath.Join(dir, "cloud.json"), []byte(`{"url":"ftp://x"}`), 0600)
	if _, err := syncFromCloud(context.Background(), target, dir); err == nil {
		t.Fatal("invalid URL must fail")
	}
	os.Remove(filepath.Join(dir, "cloud.json"))
	if n, err := syncFromCloud(context.Background(), target, dir); err != nil || n != 0 {
		t.Fatal("missing cloud config must be a silent no-op")
	}
}

func TestWatchlistAppliedToConfig(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(a.dir, "watchlist.json")
	if err := os.WriteFile(path, []byte(`["y3nmw","bad id","401j","y3nmw"]`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := applyWatchlist(a.dir, a); err != nil {
		t.Fatal(err)
	}
	cfg, err := a.db.options()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Favorites) != 2 || cfg.Favorites[0] != "y3nmw" || cfg.Favorites[1] != "401j" {
		t.Fatalf("unexpected favourites: %v", cfg.Favorites)
	}
	if err := applyWatchlist(a.dir, a); err != nil {
		t.Fatal(err)
	}
	if cfg2, _ := a.db.options(); len(cfg2.Favorites) != 2 {
		t.Fatal("re-applying watchlist duplicated entries")
	}
	os.WriteFile(path, []byte(`{"favorites":["9dk7y"]}`), 0600)
	if err := applyWatchlist(a.dir, a); err != nil {
		t.Fatal(err)
	}
	if cfg3, _ := a.db.options(); len(cfg3.Favorites) != 3 {
		t.Fatal("object watchlist was not merged")
	}
	os.WriteFile(path, []byte(`not json`), 0600)
	if err := applyWatchlist(a.dir, a); err == nil || !strings.Contains(err.Error(), "watchlist") {
		t.Fatal("invalid watchlist must be rejected")
	}
}

func TestRunExportCreatesCloudFiles(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	root := homeDir()
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := openStorage(root)
	if err != nil {
		t.Fatal(err)
	}
	s := fixture(timestamp())
	s.ID = "y3nmw"
	if err := db.update("RU", s, nil); err != nil {
		t.Fatal(err)
	}
	if err := db.checkpoint(); err != nil {
		t.Fatal(err)
	}
	db.db.Close()
	if err := runExport(root); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lf LatestFile
	if err := json.Unmarshal(raw, &lf); err != nil || len(lf.Items) == 0 {
		t.Fatal("runExport produced no latest items")
	}
	if _, err := os.Stat(filepath.Join(root, "app-sync.json.gz")); err != nil {
		t.Fatal("runExport produced no sync bundle")
	}
}

func TestRestrictToWatchlist(t *testing.T) {
	a := testApp(t)
	if err := os.WriteFile(filepath.Join(a.dir, "watchlist.json"), []byte(`["y3nmw"]`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := restrictToWatchlist(a.dir, a); err != nil {
		t.Fatal(err)
	}
	st := a.state()
	if st.Total != 1 || len(a.order) != 1 || a.order[0].ID != "y3nmw" || st.Active != 1 {
		t.Fatalf("watchlist filter kept %d items (total %d, active %d)", len(a.order), st.Total, st.Active)
	}
	if _, ok := a.status["401j"]; ok {
		t.Fatal("unwatched item remained in status map")
	}
	if err := os.WriteFile(filepath.Join(a.dir, "watchlist.json"), []byte(`[]`), 0600); err != nil {
		t.Fatal(err)
	}
	fresh := testApp(t)
	if err := restrictToWatchlist(fresh.dir, fresh); err != nil {
		t.Fatal(err)
	}
	st = fresh.state()
	if st.Total != len(priority) || len(fresh.order) != len(priority) {
		t.Fatalf("empty watchlist must fall back to priority list, got %d", len(fresh.order))
	}
}

func TestCloudConfigModes(t *testing.T) {
	dir := t.TempDir()
	if _, ok, err := loadCloudConfig(dir); ok || err != nil {
		t.Fatal("missing config must be a no-op")
	}
	cases := []struct {
		body    string
		cloud   bool
		poll    time.Duration
		wantErr bool
	}{
		{`{"url":"https://x.workers.dev/api/sync","token":"t"}`, true, 5 * time.Minute, false},
		{`{"url":"https://x.workers.dev/api/sync","collect":"cloud"}`, true, 5 * time.Minute, false},
		{`{"url":"https://x.workers.dev/api/sync","collect":"local","poll_minutes":10}`, false, 10 * time.Minute, false},
		{`{"url":"https://x.workers.dev/api/sync","collect":"bogus"}`, false, 0, true},
		{`{"url":"https://x.workers.dev/api/sync","poll_minutes":-1}`, false, 0, true},
	}
	for _, tc := range cases {
		if err := os.WriteFile(filepath.Join(dir, "cloud.json"), []byte(tc.body), 0600); err != nil {
			t.Fatal(err)
		}
		c, ok, err := loadCloudConfig(dir)
		if !ok || (err != nil) != tc.wantErr {
			t.Fatalf("case %s: ok=%v err=%v", tc.body, ok, err)
		}
		if err == nil && (c.cloudOnly() != tc.cloud || (tc.poll > 0 && c.pollInterval() != tc.poll)) {
			t.Fatalf("case %s: cloudOnly=%v poll=%v", tc.body, c.cloudOnly(), c.pollInterval())
		}
	}
}

func TestReloadPicksUpSyncedSnapshot(t *testing.T) {
	a := testApp(t)
	before := a.state()
	now := timestamp()
	s := fixture(now)
	s.ID = "401j"
	if err := a.db.update("RU", s, nil); err != nil {
		t.Fatal(err)
	}
	a.reload()
	after := a.state()
	if after.Checked <= before.Checked && after.Total == before.Total {
		// The fixture is still expected to add a second liquid status.
		t.Fatal("reload did not rebuild statuses")
	}
	found := false
	for _, r := range after.Rows {
		if r.ID == "401j" {
			found = true
		}
	}
	if !found {
		t.Fatal("reloaded status is missing the new snapshot")
	}
}
