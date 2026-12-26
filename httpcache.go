package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	jsonGzipMinSize = 1024
	offersCacheTTL  = 5 * time.Second
)

type cachedResponse struct {
	body []byte
	gz   []byte
	etag string
}

func newCachedResponse(body []byte) *cachedResponse {
	sum := sha256.Sum256(body)
	r := &cachedResponse{body: body, etag: `"` + hex.EncodeToString(sum[:12]) + `"`}
	if len(body) < jsonGzipMinSize {
		return r
	}
	var buf bytes.Buffer
	z, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return r
	}
	if _, err = z.Write(body); err != nil {
		return r
	}
	if err = z.Close(); err != nil {
		return r
	}
	r.gz = buf.Bytes()
	return r
}

// responseCache memoizes one JSON payload for a short TTL. The lock is held
// while building so simultaneous requests share a single calculation.
type responseCache struct {
	generation atomic.Uint64
	built      uint64
	mu         sync.Mutex
	key        string
	entry      *cachedResponse
	at         time.Time
}

func (c *responseCache) get(key string, ttl time.Duration, build func() ([]byte, error)) (*cachedResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gen := c.generation.Load()
	if c.built == gen && c.entry != nil && c.key == key && time.Since(c.at) < ttl {
		return c.entry, nil
	}
	body, err := build()
	if err != nil {
		return nil, err
	}
	c.built = gen
	c.key, c.entry, c.at = key, newCachedResponse(body), time.Now()
	return c.entry, nil
}

func (c *responseCache) drop() {
	// The collector holds App.mu while committing. Do not block it behind
	// a potentially large JSON response. Any in-flight builder recorded
	// the older generation and cannot satisfy the following request.
	c.generation.Add(1)
	if c.mu.TryLock() {
		c.key, c.entry, c.at = "", nil, time.Time{}
		c.mu.Unlock()
	}
}

func (a *App) dropOffersCache() {
	a.artifactOfferCache.drop()
	a.itemOfferCache.drop()
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(fields[0]), "gzip") {
			continue
		}
		q := 1.0
		for _, p := range fields[1:] {
			kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
			if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), "q") {
				if f, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64); err == nil {
					q = f
				}
			}
		}
		return q > 0
	}
	return false
}

func etagMatches(ifNoneMatch, etag string) bool {
	if ifNoneMatch == "" || etag == "" {
		return false
	}
	for _, part := range strings.Split(ifNoneMatch, ",") {
		p := strings.TrimSpace(part)
		if p == "*" || p == etag || strings.TrimPrefix(p, "W/") == etag {
			return true
		}
	}
	return false
}

func serveCachedJSON(w http.ResponseWriter, r *http.Request, e *cachedResponse, status int) {
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("ETag", e.etag)
	h.Set("Vary", "Accept-Encoding")
	if etagMatches(r.Header.Get("If-None-Match"), e.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	var body []byte
	if e.gz != nil && acceptsGzip(r.Header.Get("Accept-Encoding")) {
		h.Set("Content-Encoding", "gzip")
		body = e.gz
	} else {
		body = e.body
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// sendR works like send but compresses large JSON responses and answers
// conditional requests with 304 Not Modified.
func sendR(w http.ResponseWriter, r *http.Request, code int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		problem(w, 500, "не удалось сформировать ответ")
		return
	}
	serveCachedJSON(w, r, newCachedResponse(b), code)
}
