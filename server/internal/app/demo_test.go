package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/app"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

type demoEnv struct {
	t   *testing.T
	srv *httptest.Server
}

func newDemoEnv(t *testing.T, demoMode bool, tweak func(*app.Options)) *demoEnv {
	t.Helper()
	pool := testdb.New(t)
	clock := &fakeClock{t: time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)}
	if demoMode {
		if err := service.NewDemo(pool, clock.Now, nil2lisbon()).Reset(context.Background()); err != nil {
			t.Fatal(err)
		}
	} else if _, err := service.BootstrapOwner(context.Background(), pool, "owner@example.com", "s3cret-pass"); err != nil {
		t.Fatal(err)
	}
	opts := app.Options{JWTSecret: []byte(authSecret), Now: clock.Now, DemoMode: demoMode, LoginLimit: 1000}
	if tweak != nil {
		tweak(&opts)
	}
	h, err := app.New(pool, opts)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &demoEnv{t: t, srv: srv}
}

func nil2lisbon() *time.Location {
	l, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		panic(err)
	}
	return l
}

type demoResponse struct {
	StatusCode int
	Header     http.Header
	cookies    []*http.Cookie
}

func (r demoResponse) Cookies() []*http.Cookie { return r.cookies }

func (e *demoEnv) do(tok, method, path string, body any, hdr ...string) (demoResponse, []byte) {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	}
	rq, err := http.NewRequest(method, e.srv.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	if body != nil {
		rq.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		rq.Header.Set("Authorization", "Bearer "+tok)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		rq.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(rq)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return demoResponse{resp.StatusCode, resp.Header, resp.Cookies()}, raw
}

func (e *demoEnv) demoToken() string {
	e.t.Helper()
	resp, raw := e.do("", "POST", "/auth/demo", map[string]string{"client": "mobile"})
	if resp.StatusCode != 200 {
		e.t.Fatalf("POST /auth/demo = %d %s", resp.StatusCode, raw)
	}
	var tk struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.Unmarshal(raw, &tk); err != nil || tk.AccessToken == "" || tk.RefreshToken == "" {
		e.t.Fatalf("token body: %v %s", err, raw)
	}
	return tk.AccessToken
}

func TestConfigReportsDemoMode(t *testing.T) {
	for _, demoMode := range []bool{false, true} {
		e := newDemoEnv(t, demoMode, nil)
		resp, raw := e.do("", "GET", "/config", nil)
		if resp.StatusCode != 200 {
			t.Fatalf("demoMode=%v: GET /config = %d %s", demoMode, resp.StatusCode, raw)
		}
		var cfg struct {
			DemoMode bool `json:"demoMode"`
		}
		if err := json.Unmarshal(raw, &cfg); err != nil || cfg.DemoMode != demoMode {
			t.Fatalf("demoMode=%v: body %s", demoMode, raw)
		}
	}
}

func TestDemoLoginOpensTheSeededDemoAccount(t *testing.T) {
	e := newDemoEnv(t, true, nil)
	tok := e.demoToken()

	_, raw := e.do(tok, "GET", "/me", nil)
	var me struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(raw, &me); err != nil || me.Email != service.DemoEmail {
		t.Fatalf("/me = %s", raw)
	}
	resp, raw := e.do(tok, "GET", "/sources", nil)
	var list struct {
		Items []struct{ Name string } `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); resp.StatusCode != 200 || err != nil || len(list.Items) != 4 {
		t.Fatalf("/sources = %d %s", resp.StatusCode, raw)
	}

	resp, _ = e.do("", "POST", "/auth/demo", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("web demo login = %d, want 200", resp.StatusCode)
	}
	var cookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "kakeibo_refresh" {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly {
		t.Fatal("web demo login did not set the httpOnly refresh cookie")
	}
}

func TestDemoLoginIsNotFoundOutsideDemoMode(t *testing.T) {
	e := newDemoEnv(t, false, nil)
	resp, raw := e.do("", "POST", "/auth/demo", nil)
	if resp.StatusCode != 404 {
		t.Fatalf("POST /auth/demo = %d %s, want 404", resp.StatusCode, raw)
	}
	if bytes.Contains(raw, []byte("accessToken")) {
		t.Fatal("a token was returned")
	}
}

func TestDemoLoginIsRateLimited(t *testing.T) {
	e := newDemoEnv(t, true, func(o *app.Options) { o.DemoLoginLimit = 2 })
	for i := 0; i < 2; i++ {
		if resp, _ := e.do("", "POST", "/auth/demo", nil); resp.StatusCode != 200 {
			t.Fatalf("attempt %d = %d, want 200", i+1, resp.StatusCode)
		}
	}
	resp, _ := e.do("", "POST", "/auth/demo", nil)
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("third attempt = %d (Retry-After %q), want 429 with Retry-After", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
}

func TestDemoWritesAreRateLimitedPerClient(t *testing.T) {
	e := newDemoEnv(t, true, func(o *app.Options) { o.WriteLimit = 3 })
	tok := e.demoToken()
	post := func(ip string) int {
		resp, _ := e.do(tok, "POST", "/sources", map[string]string{"name": "Spare", "kind": "cash"}, "Fly-Client-IP", ip)
		return resp.StatusCode
	}
	for i := 0; i < 3; i++ {
		if got := post("203.0.113.1"); got != 201 {
			t.Fatalf("write %d = %d, want 201", i+1, got)
		}
	}
	resp, _ := e.do(tok, "POST", "/sources", map[string]string{"name": "Spare", "kind": "cash"}, "Fly-Client-IP", "203.0.113.1")
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("fourth write = %d, want 429 with Retry-After", resp.StatusCode)
	}
	for i := 0; i < 10; i++ {
		if resp, _ := e.do(tok, "GET", "/sources", nil, "Fly-Client-IP", "203.0.113.1"); resp.StatusCode != 200 {
			t.Fatalf("read %d while limited = %d, want 200", i+1, resp.StatusCode)
		}
	}
	if got := post("203.0.113.2"); got != 201 {
		t.Fatalf("write from another client = %d, want 201", got)
	}
}

func TestWritesAreNotLimitedOutsideDemoMode(t *testing.T) {
	e := newDemoEnv(t, false, func(o *app.Options) { o.WriteLimit = 1 })
	_, raw := e.do("", "POST", "/auth/login", map[string]string{"email": "owner@example.com", "password": "s3cret-pass", "client": "mobile"})
	var tk struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.Unmarshal(raw, &tk); err != nil || tk.AccessToken == "" {
		t.Fatalf("login: %v %s", err, raw)
	}
	for i := 0; i < 3; i++ {
		resp, _ := e.do(tk.AccessToken, "POST", "/sources", map[string]string{"name": "Spare", "kind": "cash"})
		if resp.StatusCode != 201 {
			t.Fatalf("write %d = %d, want 201", i+1, resp.StatusCode)
		}
	}
}
