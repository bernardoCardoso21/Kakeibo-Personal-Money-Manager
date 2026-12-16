package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/app"
	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

const (
	authSecret   = "0123456789abcdef0123456789abcdef"
	authEmail    = "owner@example.com"
	authPassword = "correct horse battery staple"
	refreshName  = "kakeibo_refresh"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type authEnv struct {
	t      *testing.T
	srv    *httptest.Server
	clock  *fakeClock
	userID uuid.UUID
	client *http.Client
}

func newAuthEnv(t *testing.T, mutate func(*app.Options)) *authEnv {
	t.Helper()
	pool := testdb.New(t)
	clock := &fakeClock{t: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	opts := app.Options{JWTSecret: []byte(authSecret), Now: clock.Now}
	if mutate != nil {
		mutate(&opts)
	}
	h, err := app.New(pool, opts)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	hash, err := auth.HashPassword(authPassword)
	if err != nil {
		t.Fatal(err)
	}
	u, err := db.New(pool).CreateUser(context.Background(), db.CreateUserParams{Email: authEmail, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	return &authEnv{t: t, srv: srv, clock: clock, userID: u.ID, client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

type reply struct {
	*http.Response
	body []byte
}

func (e *authEnv) do(method, path string, body any, hdr map[string]string, cookies ...*http.Cookie) reply {
	e.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			e.t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return reply{resp, raw}
}

func (e *authEnv) login(client, password string, hdr map[string]string) reply {
	e.t.Helper()
	body := map[string]string{"email": authEmail, "password": password}
	if client != "" {
		body["client"] = client
	}
	return e.do("POST", "/auth/login", body, hdr)
}

type tokens struct {
	AccessToken  string `json:"accessToken"`
	TokenType    string `json:"tokenType"`
	ExpiresIn    int    `json:"expiresIn"`
	RefreshToken string `json:"refreshToken"`
}

func wantStatus(t *testing.T, r reply, want int) {
	t.Helper()
	if r.StatusCode != want {
		t.Fatalf("status = %d, want %d; body=%s", r.StatusCode, want, r.body)
	}
}

func wantProblem(t *testing.T, r reply, want int) {
	t.Helper()
	wantStatus(t, r, want)
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("content-type = %q, want application/problem+json", ct)
	}
}

func decodeTokens(t *testing.T, r reply) tokens {
	t.Helper()
	wantStatus(t, r, 200)
	var tk tokens
	if err := json.Unmarshal(r.body, &tk); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	if tk.AccessToken == "" {
		t.Fatalf("empty access token: %s", r.body)
	}
	return tk
}

func refreshCookie(r reply) *http.Cookie {
	for _, c := range r.Cookies() {
		if c.Name == refreshName {
			return c
		}
	}
	return nil
}

func (e *authEnv) webLogin() (tokens, *http.Cookie) {
	e.t.Helper()
	r := e.login("", authPassword, nil)
	tk := decodeTokens(e.t, r)
	c := refreshCookie(r)
	if c == nil || c.Value == "" {
		e.t.Fatal("no refresh cookie on web login")
	}
	return tk, c
}

func (e *authEnv) mobileLogin() tokens {
	e.t.Helper()
	tk := decodeTokens(e.t, e.login("mobile", authPassword, nil))
	if tk.RefreshToken == "" {
		e.t.Fatal("no refresh token on mobile login")
	}
	return tk
}

func (e *authEnv) mobileRefresh(token string) reply {
	return e.do("POST", "/auth/refresh", map[string]string{"refreshToken": token, "client": "mobile"}, nil)
}

func bearer(tok string) map[string]string { return map[string]string{"Authorization": "Bearer " + tok} }

func TestLoginWebSuccess(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	r := e.login("web", authPassword, nil)
	tk := decodeTokens(t, r)
	if tk.TokenType != "Bearer" || tk.ExpiresIn != 900 {
		t.Fatalf("tokenType/expiresIn = %q/%d", tk.TokenType, tk.ExpiresIn)
	}
	if tk.RefreshToken != "" || bytes.Contains(r.body, []byte("refreshToken")) {
		t.Fatalf("web login leaked refresh token in body: %s", r.body)
	}
	c := refreshCookie(r)
	if c == nil || c.Value == "" {
		t.Fatal("missing kakeibo_refresh cookie")
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/auth" || c.MaxAge != 2592000 {
		t.Fatalf("cookie attrs wrong: %+v", c)
	}
	if c.Secure {
		t.Fatal("cookie must not be Secure when CookieSecure=false")
	}
}

func TestLoginDefaultClientIsWeb(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	r := e.login("", authPassword, nil)
	tk := decodeTokens(t, r)
	if tk.RefreshToken != "" || refreshCookie(r) == nil {
		t.Fatal("default client should behave as web")
	}
}

func TestLoginCookieSecureFlag(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, func(o *app.Options) { o.CookieSecure = true })
	r := e.login("web", authPassword, nil)
	decodeTokens(t, r)
	c := refreshCookie(r)
	if c == nil || !c.Secure {
		t.Fatalf("cookie should be Secure: %+v", c)
	}
}

func TestLoginMobile(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	r := e.login("mobile", authPassword, nil)
	tk := decodeTokens(t, r)
	if tk.RefreshToken == "" {
		t.Fatal("mobile login must return refreshToken")
	}
	if tk.TokenType != "Bearer" || tk.ExpiresIn != 900 {
		t.Fatalf("tokenType/expiresIn = %q/%d", tk.TokenType, tk.ExpiresIn)
	}
	if len(r.Header.Values("Set-Cookie")) != 0 {
		t.Fatalf("mobile login must not set cookies: %v", r.Header.Values("Set-Cookie"))
	}
}

func TestLoginEmailCaseInsensitive(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	r := e.do("POST", "/auth/login", map[string]string{"email": "OWNER@Example.COM", "password": authPassword}, nil)
	decodeTokens(t, r)
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	wrong := e.login("", "wrong password", nil)
	unknown := e.do("POST", "/auth/login", map[string]string{"email": "nobody@example.com", "password": "whatever"}, nil)
	wantProblem(t, wrong, 401)
	wantProblem(t, unknown, 401)
	if !bytes.Equal(wrong.body, unknown.body) {
		t.Fatalf("bodies differ:\n%s\n%s", wrong.body, unknown.body)
	}
	if refreshCookie(wrong) != nil {
		t.Fatal("failed login must not set cookie")
	}
}

func TestLoginMalformedRequests(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	cases := map[string]string{
		"invalid json":   `{"email":`,
		"missing email":  `{"password":"x"}`,
		"invalid email":  `{"email":"not-an-email","password":"x"}`,
		"empty password": `{"email":"owner@example.com","password":""}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.do("POST", "/auth/login", body, nil), 400)
		})
	}
}

func TestLoginRateLimit(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	for i := 1; i <= 5; i++ {
		r := e.login("", "wrong", nil)
		if r.StatusCode != 401 {
			t.Fatalf("attempt %d: status = %d, want 401", i, r.StatusCode)
		}
	}
	r := e.login("", authPassword, nil)
	wantProblem(t, r, 429)
	ra, err := strconv.Atoi(r.Header.Get("Retry-After"))
	if err != nil || ra <= 0 {
		t.Fatalf("Retry-After = %q, want positive integer", r.Header.Get("Retry-After"))
	}

	other := e.login("", authPassword, map[string]string{"Fly-Client-IP": "203.0.113.7"})
	wantStatus(t, other, 200)

	for i, xff := range []string{"198.51.100.1", "198.51.100.2, 10.0.0.1", "198.51.100.3"} {
		r := e.login("", authPassword, map[string]string{"X-Forwarded-For": xff})
		if r.StatusCode != 429 {
			t.Fatalf("XFF variant %d: status = %d, want 429 (XFF must be ignored)", i, r.StatusCode)
		}
	}

	e.clock.Advance(61 * time.Second)
	wantStatus(t, e.login("", authPassword, nil), 200)
}

func TestMe(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	tk := e.mobileLogin()
	r := e.do("GET", "/me", nil, bearer(tk.AccessToken))
	wantStatus(t, r, 200)
	var u struct {
		ID        string    `json:"id"`
		Email     string    `json:"email"`
		CreatedAt time.Time `json:"createdAt"`
	}
	if err := json.Unmarshal(r.body, &u); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	if u.ID != e.userID.String() || u.Email != authEmail || u.CreatedAt.IsZero() {
		t.Fatalf("unexpected user: %+v", u)
	}
}

func TestMeRejectsBadCredentials(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	future := e.clock.Now().Add(time.Hour)
	claims := func() jwt.MapClaims {
		return jwt.MapClaims{"sub": e.userID.String(), "exp": future.Unix(), "iat": e.clock.Now().Unix()}
	}
	wrongSecret, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims()).SignedString([]byte("ffffffffffffffffffffffffffffffff"))
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding
	hdr := enc.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	pl, _ := json.Marshal(claims())
	algNone := hdr + "." + enc.EncodeToString(pl) + "."

	expiredTok := e.mobileLogin().AccessToken

	cases := []struct {
		name string
		h    map[string]string
	}{
		{"no header", nil},
		{"garbage bearer", bearer("garbage")},
		{"basic scheme", map[string]string{"Authorization": "Basic dXNlcjpwYXNz"}},
		{"wrong secret", bearer(wrongSecret)},
		{"alg none", bearer(algNone)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantProblem(t, e.do("GET", "/me", nil, c.h), 401)
		})
	}

	t.Run("expired", func(t *testing.T) {
		wantStatus(t, e.do("GET", "/me", nil, bearer(expiredTok)), 200)
		e.clock.Advance(15*time.Minute + time.Second)
		wantProblem(t, e.do("GET", "/me", nil, bearer(expiredTok)), 401)
	})
}

var (
	pathLine   = regexp.MustCompile(`^  (/[^\s:]*(?::[a-z]+)?):\s*$`)
	methodLine = regexp.MustCompile(`^    (get|post|put|patch|delete):\s*$`)
)

type route struct{ method, path string }

func specRoutes(t *testing.T) []route {
	t.Helper()
	raw, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var out []route
	cur := ""
	inPaths := false
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if line == "paths:" {
			inPaths = true
			continue
		}
		if inPaths && line != "" && line[0] != ' ' && line[0] != '#' {
			break
		}
		if !inPaths {
			continue
		}
		if m := pathLine.FindStringSubmatch(line); m != nil {
			cur = m[1]
			continue
		}
		if m := methodLine.FindStringSubmatch(line); m != nil && cur != "" {
			out = append(out, route{strings.ToUpper(m[1]), cur})
		}
	}
	return out
}

func fillParams(p string) string {
	id := uuid.NewString()
	r := strings.NewReplacer("{id}", id, "{cid}", uuid.NewString(), "{month}", "2026-12", "{date}", "2026-12-14", "{week}", "2026-W51")
	return r.Replace(p)
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	routes := specRoutes(t)
	if len(routes) < 40 {
		t.Fatalf("parsed only %d routes from openapi.yaml", len(routes))
	}
	skip := func(p string) bool {
		return strings.HasPrefix(p, "/auth/") || strings.HasPrefix(p, "/internal/") ||
			p == "/healthz" || p == "/readyz" || p == "/docs" || p == "/openapi.yaml" || p == "/config"
	}
	seen := map[string]bool{}
	for _, rt := range routes {
		if skip(rt.path) {
			continue
		}
		seen[strings.Split(strings.TrimPrefix(rt.path, "/"), "/")[0]] = true
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			var body any
			if rt.method != "GET" && rt.method != "DELETE" {
				body = map[string]any{}
			}
			wantProblem(t, e.do(rt.method, fillParams(rt.path), body, nil), 401)
		})
	}
	for _, g := range []string{"sources", "categories", "transactions", "transfers", "budgets", "summary", "dashboard", "recurring", "goals", "me"} {
		if !seen[g] {
			t.Errorf("no routes covered for %s", g)
		}
	}
}

func TestPublicEndpointsNeedNoAuth(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	for _, p := range []string{"/healthz", "/readyz", "/docs", "/openapi.yaml"} {
		t.Run(p, func(t *testing.T) { wantStatus(t, e.do("GET", p, nil, nil), 200) })
	}
}

func TestRefreshMobileRotates(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	tk := e.mobileLogin()
	r := e.mobileRefresh(tk.RefreshToken)
	tk2 := decodeTokens(t, r)
	if tk2.RefreshToken == "" || tk2.RefreshToken == tk.RefreshToken {
		t.Fatalf("refresh token not rotated: %q -> %q", tk.RefreshToken, tk2.RefreshToken)
	}
	if tk2.TokenType != "Bearer" || tk2.ExpiresIn != 900 {
		t.Fatalf("tokenType/expiresIn = %q/%d", tk2.TokenType, tk2.ExpiresIn)
	}
	wantStatus(t, e.do("GET", "/me", nil, bearer(tk2.AccessToken)), 200)
}

func TestRefreshWebCookieRotates(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]any{"no body": nil, "empty body": "{}"} {
		t.Run(name, func(t *testing.T) {
			e := newAuthEnv(t, nil)
			_, c1 := e.webLogin()
			r := e.do("POST", "/auth/refresh", body, nil, c1)
			tk := decodeTokens(t, r)
			if tk.RefreshToken != "" {
				t.Fatal("web refresh must not return refresh token in body")
			}
			c2 := refreshCookie(r)
			if c2 == nil || c2.Value == "" || c2.Value == c1.Value {
				t.Fatalf("cookie not rotated: %+v", c2)
			}
			if !c2.HttpOnly || c2.Path != "/auth" || c2.SameSite != http.SameSiteStrictMode {
				t.Fatalf("rotated cookie attrs wrong: %+v", c2)
			}
			wantStatus(t, e.do("GET", "/me", nil, bearer(tk.AccessToken)), 200)
		})
	}
}

func TestRefreshReuseRevokesFamily(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, func(o *app.Options) { o.LoginLimit = 100 })
	r1 := e.mobileLogin().RefreshToken
	other := e.mobileLogin().RefreshToken

	r2 := decodeTokens(t, e.mobileRefresh(r1)).RefreshToken
	wantProblem(t, e.mobileRefresh(r1), 401)
	wantProblem(t, e.mobileRefresh(r2), 401)

	wantStatus(t, e.mobileRefresh(other), 200)
}

func TestRefreshExpired(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	tk := e.mobileLogin()
	e.clock.Advance(30*24*time.Hour + time.Minute)
	wantProblem(t, e.mobileRefresh(tk.RefreshToken), 401)
}

func TestRefreshMissingOrUnknown(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	wantProblem(t, e.do("POST", "/auth/refresh", nil, nil), 401)
	wantProblem(t, e.do("POST", "/auth/refresh", map[string]string{"client": "mobile"}, nil), 401)
	wantProblem(t, e.mobileRefresh("not-a-real-token"), 401)
	wantProblem(t, e.do("POST", "/auth/refresh", nil, nil, &http.Cookie{Name: refreshName, Value: "not-a-real-token"}), 401)
}

func TestLogoutMobile(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	tk := e.mobileLogin()
	body := map[string]string{"refreshToken": tk.RefreshToken, "client": "mobile"}
	wantStatus(t, e.do("POST", "/auth/logout", body, nil), 204)
	wantProblem(t, e.mobileRefresh(tk.RefreshToken), 401)
	wantStatus(t, e.do("POST", "/auth/logout", body, nil), 204)
}

func TestLogoutWebClearsCookie(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, c := e.webLogin()
	r := e.do("POST", "/auth/logout", nil, nil, c)
	wantStatus(t, r, 204)
	cleared := refreshCookie(r)
	if cleared == nil {
		t.Fatal("logout must send Set-Cookie for kakeibo_refresh")
	}
	expired := cleared.MaxAge < 0 || (!cleared.Expires.IsZero() && cleared.Expires.Before(time.Now()))
	if !expired || cleared.Path != "/auth" {
		t.Fatalf("cookie not cleared: %+v", cleared)
	}
	wantProblem(t, e.do("POST", "/auth/refresh", nil, nil, c), 401)
	wantStatus(t, e.do("POST", "/auth/logout", nil, nil, c), 204)
}

func TestLogoutWithoutToken(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	wantStatus(t, e.do("POST", "/auth/logout", nil, nil), 204)
}
