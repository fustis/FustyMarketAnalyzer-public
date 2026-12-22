package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const appTitle = "Fusty's Market Analyzer"

// Only fixed lifecycle events are written. No credential, HTTP response,
// or contents of the user's market or WebView appear here.
func lifecycle(event string) {
	f, e := os.OpenFile(filepath.Join(homeDir(), "session.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if e == nil {
		_, _ = fmt.Fprintln(f, time.Now().Format(time.RFC3339), event)
		_ = f.Close()
	}
}
func run() error {
	minimized := flag.Bool("minimized", false, "Запустить свёрнутым")
	browser := flag.Bool("browser", false, "Открыть в обычном браузере")
	noBrowser := flag.Bool("no-browser", false, "Только локальный сервер")
	dev := flag.Bool("dev", false, "Рабочая версия файлов web")
	collectFor := flag.Duration("collect-for", 0, "Собрать данные и выйти через указанное время")
	exportOnly := flag.Bool("export-only", false, "Экспортировать latest.json и app-sync.json.gz из локальной базы")
	workers := flag.Int("workers", 48, "Число потоков сбора")
	watchlistOnly := flag.Bool("watchlist-only", false, "Собирать только предметы из watchlist.json")
	maxRequests := flag.Int("max-requests", 0, "Остановиться после указанного числа запросов (0 — без лимита)")
	flag.Parse()
	root := homeDir()
	if root == "" {
		return fmt.Errorf("не удалось определить папку данных пользователя")
	}
	if *collectFor > 0 {
		return runCollect(root, *collectFor, *workers, *watchlistOnly, *maxRequests)
	}
	if *exportOnly {
		return runExport(root)
	}
	if !*browser && !*noBrowser && !*minimized && activateWindow() {
		return nil
	}
	const host = "127.0.0.1:48751"
	const base = "http://" + host
	ln, err := net.Listen("tcp4", host)
	if err != nil {
		probe := &http.Client{Timeout: 1800 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		if res, e := probe.Get(base + "/api/health"); e == nil {
			defer res.Body.Close()
			b, _ := io.ReadAll(io.LimitReader(res.Body, 256))
			if strings.Contains(string(b), `"app":"fusty-market-analyzer"`) {
				if !*noBrowser && !*minimized {
					if !*browser {
						if activateWindow() {
							return nil
						}
						if err := runWindow(context.Background(), root, base, *minimized); err == nil {
							return nil
						}
					}
					openUI(base)
				}
				return nil
			}
		}
		return fmt.Errorf("локальный порт %s уже занят", host)
	}
	defer ln.Close()
	if err = os.MkdirAll(filepath.Join(root, "icons"), 0700); err != nil {
		return err
	}
	lifecycle("start")
	defer lifecycle("stop")
	db, err := openStorage(root)
	if err != nil {
		return err
	}
	cloudCfg, hasCloud, cloudCfgErr := loadCloudConfig(root)
	if hasCloud && cloudCfgErr != nil {
		lifecycle("cloud config error")
	}
	cloudOnly := hasCloud && cloudCfgErr == nil && cloudCfg.cloudOnly()
	if hasCloud && cloudCfgErr == nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 4*time.Second)
		if n, syncErr := syncWithConfig(syncCtx, db, cloudCfg); syncErr != nil {
			lifecycle("cloud sync failed")
		} else if n > 0 {
			lifecycle("cloud sync ok")
		}
		syncCancel()
	}
	cred, keyErr := loadCredentials(root)
	lim := loadLimiter(root)
	if cloudOnly {
		// The desktop app does not call EXBO in cloud mode. A fresh limiter
		// keeps old local pauses from appearing in the interface.
		lim = &Limiter{}
		lim.info.LastOK = timestamp()
		lim.info.LastLive = timestamp()
	}
	src := &Source{auth: &Session{http: client(), cred: cred}, rate: lim, base: endpoint}
	app, err := newApp(root, db, src)
	if err != nil {
		db.db.Close()
		return err
	}
	app.cloudOnly = cloudOnly
	if cloudOnly {
		// Price data comes from the cloud worker; local EXBO credentials are unused.
		app.enabled = true
	}
	if keyErr != nil && !os.IsNotExist(keyErr) && !cloudOnly {
		app.warning = "Не удалось открыть ключи EXBO. Проверь ключи или переменные окружения STALZONE_CLIENT_ID и STALZONE_CLIENT_SECRET."
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	srv := &http.Server{Handler: app.handler(host, *dev, cancel), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	// Cancellation must also save data if the native UI thread is blocked.
	finish := sync.OnceFunc(func() {
		app.stop()
		closeServer(srv)
		app.close()
		if !cloudOnly {
			_ = src.rate.save(root)
		}
	})
	defer finish()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln); cancel() }()
	// Most cold reads take around 10 seconds. Network work may overlap,
	// but every request, including extra pages, goes through one limiter.
	if cloudOnly {
		go cloudSyncLoop(ctx, app, app.db, root, cloudCfg.pollInterval())
	} else {
		if *workers < 1 || *workers > 64 {
			*workers = 48
		}
		app.start(*workers)
	}
	if !*noBrowser {
		if !*browser {
			uiDone := make(chan struct{})
			go watchWindow(ctx, uiDone, 5*time.Second, func() {
				lifecycle("window slow to close")
				finish()
				lifecycle("stop")
				os.Exit(0)
			})
			e := runWindow(ctx, root, base, *minimized)
			close(uiDone)
			if e == nil || ctx.Err() != nil {
				return nil
			}
		}
		openUI(base)
	}
	fmt.Println(appTitle + " · " + base)
	select {
	case <-ctx.Done():
		return nil
	case err = <-done:
		return err
	}
}
func watchWindow(ctx context.Context, done <-chan struct{}, grace time.Duration, cleanup func()) {
	select {
	case <-done:
		return
	case <-ctx.Done():
	}
	select {
	case <-done:
		return
	case <-time.After(grace):
		cleanup()
	}
}

func main() {
	if err := run(); err != nil {
		if flag.Lookup("no-browser") != nil && flag.Lookup("no-browser").Value.String() == "true" {
			fmt.Fprintln(os.Stderr, err)
		} else {
			message(appTitle, err.Error())
		}
		os.Exit(1)
	}
}
