//go:build desktoptest && (windows || (linux && desktop && cgo))

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Exercise the bundled client on a temporary profile with local market
// fixtures. No requests to EXBO and no access to the user's market data.
func windowLifecycle(t *testing.T, minimized bool) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	if e := os.MkdirAll(homeDir(), 0700); e != nil {
		t.Fatal(e)
	}
	a := testApp(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	var gotDetail atomic.Bool
	srv := httptest.NewUnstartedServer(nil)
	handler := a.handler(srv.Listener.Addr().String(), false, cancel)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
		if r.URL.Path == "/api/series" && strings.HasPrefix(r.URL.Query().Get("key"), "y3nmw|") && gotDetail.CompareAndSwap(false, true) {
			// Exercise the second-launch path inside the isolated session
			// without starting another process or opening another window.
			if runtime.GOOS == "linux" && !activateWindow() {
				t.Error("could not activate the existing Linux window over D-Bus")
			}
			time.AfterFunc(500*time.Millisecond, cancel)
		}
	})
	srv.Start()
	defer srv.Close()
	if e := runWindow(ctx, homeDir(), srv.URL, minimized); e != nil {
		t.Fatal(e)
	}
	if !gotDetail.Load() {
		t.Fatal("the embedded client did not request the selected item")
	}
	s, err := os.ReadFile(filepath.Join(homeDir(), "session.log"))
	if err != nil || strings.Count(string(s), "navigation complete") != 1 || !strings.Contains(string(s), "window closed") {
		t.Fatalf("window lifecycle %q %v", s, err)
	}
	if _, e := os.Stat(filepath.Join(homeDir(), "window.json")); e != nil {
		t.Fatalf("window geometry was not saved: %v", e)
	}
}
