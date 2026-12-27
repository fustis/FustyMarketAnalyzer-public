package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const ua = "FustyMarketAnalyzer/" + appVersion + " (STALZONE auction; local)"
const endpoint = "https://eapi.stalzone.com"
const grantURL = "https://exbo.net/oauth/token"

type Credentials struct{ ClientID, Secret string }

func (c Credentials) valid() bool {
	return regexp.MustCompile(`^[0-9]{1,14}$`).MatchString(c.ClientID) && len(c.Secret) >= 10 && len(c.Secret) <= 256 && !strings.ContainsAny(c.Secret, " \t\r\n")
}
func loadKeys(dir string) (c Credentials, err error) {
	b, err := os.ReadFile(filepath.Join(dir, credentialsFile))
	if err != nil {
		return
	}
	data, err := protect(b, false)
	if err != nil {
		return
	}
	defer clear(data)
	if json.Unmarshal(data, &c) != nil || !c.valid() {
		return Credentials{}, errors.New("неверный формат ключей")
	}
	return c, nil
}
func saveKeys(dir string, c Credentials) error {
	if !c.valid() {
		return errors.New("проверьте Client ID и Client Secret")
	}
	data, _ := json.Marshal(c)
	defer clear(data)
	b, err := protect(data, true)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, credentialsFile+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(b)
	closeErr := tmp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, credentialsFile))
}

// The auction server can hold a response for ten seconds. Keep HTTP/1.1
// requests independent and cap concurrency so a single failure on an
// unreliable link does not interrupt all of the other market requests.
// OAuth, the icon catalogue and local traffic use the default negotiation.
type auctionTransport struct{ service, market *http.Transport }

func (a *auctionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme == "https" && req.URL.Host == "eapi.stalzone.com" {
		return a.market.RoundTrip(req)
	}
	return a.service.RoundTrip(req)
}
func (a *auctionTransport) CloseIdleConnections() {
	a.service.CloseIdleConnections()
	a.market.CloseIdleConnections()
}
func client() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxConnsPerHost = 8
	t.MaxIdleConnsPerHost = 8
	market := &http.Transport{Proxy: http.ProxyFromEnvironment,
		MaxConnsPerHost: 48, MaxIdleConnsPerHost: 48, IdleConnTimeout: 60 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 22 * time.Second, Protocols: new(http.Protocols)}
	market.Protocols.SetHTTP1(true)
	return &http.Client{Timeout: 28 * time.Second, Transport: &auctionTransport{service: t, market: market}, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
}

type Session struct {
	mu       sync.Mutex
	http     *http.Client
	cred     Credentials
	token    string
	expires  time.Time
	retry    time.Time
	last     string
	lastCode int
}

func (a *Session) ready() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.cred.valid() }
func (a *Session) clearToken(t string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if t == a.token {
		a.token = ""
	}
}
func (a *Session) access(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Linux monotonic time stops during suspend. EXBO expiry is wall time.
	now := time.Now().Round(0)
	if a.token != "" && a.expires.Sub(now) > time.Minute {
		return a.token, nil
	}
	if now.Before(a.retry) {
		return "", &MarketError{a.lastCode, a.last}
	}
	if !a.cred.valid() {
		return "", &MarketError{401, "подключите приложение EXBO в настройках"}
	}
	form := url.Values{"client_id": {a.cred.ClientID}, "client_secret": {a.cred.Secret}, "scope": {""}, "grant_type": {"client_credentials"}}
	req, err := http.NewRequestWithContext(ctx, "POST", grantURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	fail := func(code int, msg string) (string, error) {
		a.last = msg
		a.lastCode = code
		a.retry = time.Now().Add(time.Minute)
		return "", &MarketError{code, msg}
	}
	res, err := a.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return fail(503, "Сервер входа EXBO не ответил. Повтор через минуту.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		if res.StatusCode == 400 || res.StatusCode == 401 || res.StatusCode == 403 {
			return fail(401, fmt.Sprintf("EXBO отклонил доступ (HTTP %d). Проверьте ключи в настройках.", res.StatusCode))
		}
		return fail(503, fmt.Sprintf("Вход в EXBO временно недоступен (HTTP %d). Повтор через минуту.", res.StatusCode))
	}
	var auth struct {
		Token   string `json:"access_token"`
		Expires int    `json:"expires_in"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64000)).Decode(&auth) != nil || len(auth.Token) < 12 {
		return fail(503, "Неожиданный ответ EXBO при авторизации")
	}
	a.token = auth.Token
	if auth.Expires <= 0 {
		auth.Expires = 3600
	}
	a.expires = time.Now().Add(time.Second * time.Duration(auth.Expires))
	a.retry = time.Time{}
	a.last = ""
	return a.token, nil
}
func (a *Session) replace(ctx context.Context, dir string, c Credentials, persist bool) error {
	candidate := &Session{http: a.http, cred: c}
	if _, err := candidate.access(ctx); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if persist {
		if err := saveKeys(dir, c); err != nil {
			return errors.New(keySaveError)
		}
	}
	a.cred = c
	a.token = candidate.token
	a.expires = candidate.expires
	a.retry = time.Time{}
	a.last = ""
	return nil
}
