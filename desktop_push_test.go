package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublishURLDerivation(t *testing.T) {
	cases := map[string]string{
		"https://bot.example:8443/api/sync": "https://bot.example:8443/api/publish",
		"https://bot.example/api/sync/":     "https://bot.example/api/publish",
		"https://bot.example":               "https://bot.example/api/publish",
		"https://bot.example/custom":        "https://bot.example/api/publish",
	}
	for raw, want := range cases {
		got, err := publishURL(raw)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if got != want {
			t.Fatalf("%s -> %s, want %s", raw, got, want)
		}
	}
	if _, err := publishURL("ftp://bad"); err == nil {
		t.Fatal("invalid scheme accepted")
	}
}

func TestCloudConfigPushValidation(t *testing.T) {
	base := CloudConfig{URL: "https://bot.example:8443/api/sync", Token: "tok", Collect: "hybrid"}
	if err := validateCloudConfig(base); err != nil {
		t.Fatal(err)
	}
	c := base
	c.Push, c.PushSeconds = true, 100
	if err := validateCloudConfig(c); err != nil {
		t.Fatal(err)
	}
	c.PushSeconds = 30
	if validateCloudConfig(c) == nil {
		t.Fatal("push faster than KV free write budget allowed")
	}
	c.PushSeconds = 4000
	if validateCloudConfig(c) == nil {
		t.Fatal("too slow push interval allowed")
	}
}

func TestInitCloudCreatesPushOnlyForHybrid(t *testing.T) {
	cfg := CloudConfig{URL: "https://bot.example:8443/api/sync", Token: "tok", Collect: "hybrid", Push: true}
	a := testApp(t)
	a.initCloud(cfg, false)
	if a.push == nil || a.push.URL != "https://bot.example:8443/api/publish" || a.push.Token != "tok" || a.push.Interval != defaultPushSeconds*time.Second {
		t.Fatalf("push config %+v", a.push)
	}
	cfg.PushSeconds = 120
	a.initCloud(cfg, false)
	if a.push == nil || a.push.Interval != 120*time.Second {
		t.Fatalf("custom push interval %+v", a.push)
	}
	a.initCloud(cfg, true)
	if a.push != nil {
		t.Fatal("cloud-only mode must not push")
	}
	cfg.Push = false
	a.initCloud(cfg, false)
	if a.push != nil {
		t.Fatal("push must stay off unless enabled")
	}
}

func TestPushLatestSendsGzipSnapshotWithToken(t *testing.T) {
	a := testApp(t)
	var gotAuth, gotEnc, gotPath string
	var got LatestFile
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotEnc = r.Header.Get("Content-Encoding")
		gotPath = r.URL.Path
		z, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Error("body is not gzip")
			w.WriteHeader(400)
			return
		}
		raw, err := io.ReadAll(z)
		if err != nil || json.Unmarshal(raw, &got) != nil {
			t.Error("body is not latest JSON")
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	pc := cloudPush{URL: srv.URL + "/api/publish", Token: "push-token", Interval: 100 * time.Second}
	if err := a.pushLatest(context.Background(), pc); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer push-token" || gotEnc != "gzip" || gotPath != "/api/publish" {
		t.Fatalf("push request auth=%q enc=%q path=%q", gotAuth, gotEnc, gotPath)
	}
	if got.Region != "RU" || len(got.Items) == 0 || got.Items[0].Name == "" {
		t.Fatalf("pushed snapshot is incomplete: %+v", got)
	}
	if bytes.Contains([]byte(gotAuth), []byte("test-only-secret")) {
		t.Fatal("secret leaked into headers")
	}

	reject := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer reject.Close()
	pc.URL = reject.URL + "/api/publish"
	if err := a.pushLatest(context.Background(), pc); err == nil {
		t.Fatal("HTTP 503 must be reported as push error")
	}
}
