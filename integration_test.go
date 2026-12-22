//go:build integration

package main

// Opt-in check against the official API. It uses a single existing, authorized
// application. Run only on a local instance that is currently connected.
import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestAuctionSchema(t *testing.T) {
	if os.Getenv("FMA_SCHEMA_CHECK") != "allowed" {
		t.Skip("live schema check disabled")
	}
	const base = "http://127.0.0.1:48751/api/"
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	local := client()
	read := func() State {
		res, err := local.Get(base + "state")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var s State
		if json.NewDecoder(res.Body).Decode(&s) != nil || !s.Ready {
			t.Fatal("not connected")
		}
		return s
	}
	control := func(action string) {
		req, _ := http.NewRequest("POST", base+"control", strings.NewReader(fmt.Sprintf(`{"Action":%q}`, action)))
		req.Header.Set("X-FMA", "1")
		req.Header.Set("Content-Type", "application/json")
		res, err := local.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("status %d", res.StatusCode)
		}
	}
	s := read()
	if s.Paused || s.Rate.PausedUntil > timestamp() || s.Rate.Remaining < 80 || s.Rate.Recent >= 160 || s.Config.Region != "RU" {
		t.Fatal("wait for a quiet moment with quota available")
	}
	control("pause")
	defer control("resume")
	for i := 0; i < 30 && read().Busy > 0; i++ {
		time.Sleep(150 * time.Millisecond)
	}
	if read().Busy > 0 {
		t.Fatal("collector is not idle")
	}
	cred, err := loadKeys(homeDir())
	if err != nil {
		t.Fatal("no credentials")
	}
	httpClient := client()
	inner := httpClient.Transport
	allowedKey := regexp.MustCompile("^[A-Za-z_]{1,28}$")
	httpClient.Transport = roundtrip(func(req *http.Request) (*http.Response, error) {
		started := time.Now()
		res, err := inner.RoundTrip(req)
		if err != nil || !strings.HasPrefix(req.URL.String(), endpoint+"/") {
			return res, err
		}
		t.Logf("%s status=%d latency=%v remaining=%s reset=%s", req.URL.Path, res.StatusCode, time.Since(started).Round(time.Millisecond), res.Header.Get("X-RateLimit-Remaining"), res.Header.Get("X-RateLimit-Reset"))
		if res.StatusCode != 200 {
			return res, nil
		}
		body, e := io.ReadAll(io.LimitReader(res.Body, 5<<20))
		res.Body.Close()
		if e != nil {
			return nil, e
		}
		res.Body = io.NopCloser(bytes.NewReader(body))
		var listing Listing
		if e = json.Unmarshal(body, &listing); e != nil {
			return res, nil
		}
		info := map[string]map[string]bool{}
		observe := func(attrs map[string]any) {
			for k, v := range attrs {
				if !allowedKey.MatchString(k) {
					continue
				}
				field := fmt.Sprintf("%s:%T", k, v)
				if info[field] == nil {
					info[field] = map[string]bool{}
				}
				info[field][fmt.Sprint(v)] = true
			}
		}
		for _, p := range listing.Prices {
			observe(p.Additional)
		}
		for _, p := range listing.Lots {
			observe(p.Additional)
		}
		summary := map[string]int{}
		for k, vals := range info {
			summary[k] = len(vals)
		}
		t.Logf("Distinct values per public field (counts only) %v", summary)
		return res, nil
	})
	src := Source{auth: &Session{http: httpClient, cred: cred}, rate: &Limiter{}, base: endpoint}
	_, items := catalog("RU")
	for _, x := range []struct{ id, kind string }{{"1pyq", "history"}, {"1pyq", "lots"}, {"9yow", "lots"}, {"q10k", "history"}, {"q10k", "lots"}} {
		if _, e := src.fetch(ctx, "RU", items[x.id], x.kind, 0); e != nil {
			t.Fatal(e)
		}
	}
}

func TestMarketConnectivity(t *testing.T) {
	if os.Getenv("FMA_SCHEMA_CHECK") != "allowed" {
		t.Skip("live schema check disabled")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	h := client()
	res, err := client().Get("http://127.0.0.1:48751/api/state")
	if err != nil {
		t.Fatal("the local collector must be paused")
	}
	defer res.Body.Close()
	var st State
	if json.NewDecoder(res.Body).Decode(&st) != nil || !st.Ready || !st.Paused || st.Busy > 0 || st.Rate.PausedUntil > timestamp() || st.Rate.Recent >= 30 {
		t.Fatal("collector not idle")
	}
	k, err := loadKeys(homeDir())
	if err != nil {
		t.Fatal("no credentials")
	}
	transport := h.Transport
	h.Transport = roundtrip(func(req *http.Request) (*http.Response, error) {
		start := time.Now()
		if req.URL.Hostname() != "eapi.stalzone.com" {
			return http.DefaultTransport.RoundTrip(req)
		}
		res, e := transport.RoundTrip(req)
		if e != nil {
			t.Logf("%s network error %T after %s", req.URL.Path, e, time.Since(start).Round(time.Millisecond))
		} else {
			if req.URL.Hostname() == "eapi.stalzone.com" {
				b, rerr := io.ReadAll(io.LimitReader(res.Body, 5<<20))
				res.Body.Close()
				res.Body = io.NopCloser(bytes.NewReader(b))
				t.Logf("%s %s %s HTTP %d got=%d expected=%d valid=%v after %s error=%T", req.URL.Path, res.Proto, res.Header.Get("Content-Type"), res.StatusCode, len(b), res.ContentLength, json.Valid(b), time.Since(start).Round(time.Millisecond), rerr)
			} else {
				t.Logf("%s %s HTTP %d after %s", req.URL.Hostname(), res.Proto, res.StatusCode, time.Since(start).Round(time.Millisecond))
			}
		}
		return res, e
	})
	src := Source{auth: &Session{http: h, cred: k}, rate: &Limiter{}, base: endpoint}
	_, items := catalog("RU")
	run := func(k string) error {
		_, e := src.fetch(ctx, "RU", items[k], "history", 0)
		return e
	}
	if e := run("y3nmw"); e != nil {
		t.Fatal(e)
	}
	results := make(chan error, 4)
	for _, id := range []string{"4q7pl", "9dk7y", "j0w96", "y7po"} {
		go func() { results <- run(id) }()
	}
	for range 4 {
		if e := <-results; e != nil {
			t.Error(e)
		}
	}
}
