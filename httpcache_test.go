package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestJSONGzipAndNotModified(t *testing.T) {
	payload := map[string]any{"items": strings.Repeat("данные ", 500), "n": 1}
	raw, _ := json.Marshal(payload)
	entry := newCachedResponse(raw)
	if entry.etag == "" || entry.gz == nil {
		t.Fatal("large JSON must be compressed and tagged")
	}

	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	serveCachedJSON(w, req, entry, 200)
	if w.Code != 200 || w.Header().Get("Content-Encoding") != "gzip" || w.Header().Get("ETag") != entry.etag {
		t.Fatalf("gzip response headers: %d %v", w.Code, w.Header())
	}
	z, err := gzip.NewReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if json.Unmarshal(got, &decoded) != nil || decoded["n"].(float64) != 1 {
		t.Fatal("gzip body is not the original JSON")
	}

	cond := httptest.NewRequest("GET", "/api/test", nil)
	cond.Header.Set("Accept-Encoding", "gzip")
	cond.Header.Set("If-None-Match", entry.etag)
	cw := httptest.NewRecorder()
	serveCachedJSON(cw, cond, entry, 200)
	if cw.Code != http.StatusNotModified || cw.Body.Len() != 0 {
		t.Fatalf("conditional request: %d len=%d", cw.Code, cw.Body.Len())
	}

	plain := httptest.NewRequest("GET", "/api/test", nil)
	pw := httptest.NewRecorder()
	serveCachedJSON(pw, plain, entry, 200)
	if pw.Header().Get("Content-Encoding") != "" || !bytes.Equal(pw.Body.Bytes(), raw) {
		t.Fatal("plain response must stay uncompressed")
	}
	small := newCachedResponse([]byte(`{"ok":true}`))
	if small.gz != nil {
		t.Fatal("tiny responses must not be compressed")
	}
}

func TestResponseCacheReusesAndDrops(t *testing.T) {
	var c responseCache
	builds := 0
	build := func() ([]byte, error) {
		builds++
		return []byte(`{"v":1}`), nil
	}
	if _, err := c.get("a", time.Minute, build); err != nil {
		t.Fatal(err)
	}
	if _, err := c.get("a", time.Minute, build); err != nil || builds != 1 {
		t.Fatalf("cache miss within TTL: builds=%d", builds)
	}
	if _, err := c.get("b", time.Minute, build); err != nil || builds != 2 {
		t.Fatalf("different key must rebuild: builds=%d", builds)
	}
	c.drop()
	if _, err := c.get("b", time.Minute, build); err != nil || builds != 3 {
		t.Fatalf("dropped cache must rebuild: builds=%d", builds)
	}
	if _, err := c.get("b", time.Nanosecond, build); err != nil || builds != 4 {
		t.Fatalf("expired cache must rebuild: builds=%d", builds)
	}
}

func TestOffersEndpointsAreCompressedConditionalAndInvalidated(t *testing.T) {
	a := testApp(t)
	const host = "127.0.0.1:48751"
	router := a.handler(host, false, func() {})
	for _, path := range []string{"/api/state", "/api/item-offers", "/api/artifact-offers"} {
		req := httptest.NewRequest("GET", "http://"+host+path, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != 200 || w.Header().Get("ETag") == "" {
			t.Fatalf("%s: want JSON with ETag, got %d %v", path, w.Code, w.Header())
		}
		if entry := map[string]*cachedResponse{
			"/api/item-offers":     a.itemOfferCache.entry,
			"/api/artifact-offers": a.artifactOfferCache.entry,
		}[path]; entry != nil && len(entry.body) >= jsonGzipMinSize && entry.gz == nil {
			t.Fatalf("%s: cached offers payload was not gzipped", path)
		}
		if path == "/api/state" {
			continue
		}
		cond := httptest.NewRequest("GET", "http://"+host+path, nil)
		cond.Header.Set("Accept-Encoding", "gzip")
		cond.Header.Set("If-None-Match", w.Header().Get("ETag"))
		cw := httptest.NewRecorder()
		router.ServeHTTP(cw, cond)
		if cw.Code != http.StatusNotModified {
			t.Fatalf("%s conditional retry: %d", path, cw.Code)
		}
	}
	if a.itemOfferCache.entry == nil && a.artifactOfferCache.entry == nil {
		t.Fatal("offers were not cached")
	}
	control := httptest.NewRequest("POST", "http://"+host+"/api/control", strings.NewReader(`{"Action":"refresh_all"}`))
	control.Header.Set("Origin", "http://"+host)
	control.Header.Set("Content-Type", "application/json")
	control.Header.Set("X-FMA", "1")
	rw := httptest.NewRecorder()
	router.ServeHTTP(rw, control)
	if rw.Code != 200 {
		t.Fatalf("refresh_all: %d %s", rw.Code, rw.Body.String())
	}
	if a.itemOfferCache.entry != nil || a.artifactOfferCache.entry != nil {
		t.Fatal("manual refresh must drop cached offers")
	}
}
