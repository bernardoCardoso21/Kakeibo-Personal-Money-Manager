package http

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	nethttp "net/http"
	"runtime/debug"
	"strings"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
)

// publicPaths are reachable without an access token. Everything else, including unknown paths, needs one.
var publicPaths = map[string]bool{
	"/healthz":      true,
	"/readyz":       true,
	"/docs":         true,
	"/openapi.yaml": true,
	"/auth/login":   true,
	"/auth/refresh": true,
	"/auth/logout":  true,
	"/auth/demo":    true,
	"/config":       true,
}

type userKey struct{}

func withUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userKey{}, id)
}

// userID returns the authenticated user. requireAuth guarantees it is set on every protected route.
func userID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userKey{}).(uuid.UUID)
	return id
}

// jobPath is authenticated by the X-Job-Secret header instead of an access token.
const jobPath = "/internal/jobs/recurring:run"

func requireAuth(tokens *auth.TokenIssuer, jobSecret []byte) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if publicPaths[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}
			if r.URL.Path == jobPath {
				if !validJobSecret(jobSecret, r.Header.Get("X-Job-Secret")) {
					writeUnauthorized(w)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") {
				writeUnauthorized(w)
				return
			}
			id, err := tokens.Verify(strings.TrimSpace(token))
			if err != nil {
				writeUnauthorized(w)
				return
			}
			next.ServeHTTP(w, r.WithContext(withUserID(r.Context(), id)))
		})
	}
}

// validJobSecret compares SHA-256 digests in constant time so neither the content nor the length leaks.
// An empty configured secret disables the endpoint.
func validJobSecret(secret []byte, got string) bool {
	if len(secret) == 0 {
		return false
	}
	want := sha256.Sum256(secret)
	have := sha256.Sum256([]byte(got))
	return subtle.ConstantTimeCompare(want[:], have[:]) == 1
}

func limitLogin(l *auth.Limiter) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.Method == nethttp.MethodPost && r.URL.Path == "/auth/login" {
				if ok, retry := l.Allow(clientIP(r)); !ok {
					writeTooManyRequests(w, retry)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// limitDemo throttles a public demo: POST /auth/demo on its own budget, and every other write
// (outside /auth and the job endpoint) on a shared per-client budget. Reads are never limited.
func limitDemo(logins, writes *auth.Limiter) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			var l *auth.Limiter
			switch {
			case r.Method == nethttp.MethodPost && r.URL.Path == "/auth/demo":
				l = logins
			case isWrite(r.Method) && !strings.HasPrefix(r.URL.Path, "/auth/") && r.URL.Path != jobPath:
				l = writes
			}
			if l != nil {
				if ok, retry := l.Allow(clientIP(r)); !ok {
					writeTooManyRequests(w, retry)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isWrite(method string) bool {
	switch method {
	case nethttp.MethodPost, nethttp.MethodPut, nethttp.MethodPatch, nethttp.MethodDelete:
		return true
	}
	return false
}

// clientIP trusts Fly-Client-IP (set by the Fly.io proxy) and otherwise uses the TCP peer.
// X-Forwarded-For is ignored because clients can forge it.
func clientIP(r *nethttp.Request) string {
	if ip := net.ParseIP(strings.TrimSpace(r.Header.Get("Fly-Client-IP"))); ip != nil {
		return ip.String()
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

const (
	maxBodyBytes = 64 << 10
	// JSON adds overhead to the 2 MiB of CSV text an import may hold.
	maxImportBodyBytes = 4 << 20
)

func limitBody(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		limit := int64(maxBodyBytes)
		if r.Method == nethttp.MethodPost && (r.URL.Path == "/imports/preview" || r.URL.Path == "/imports") {
			limit = maxImportBodyBytes
		}
		r.Body = nethttp.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

// clearCookieOnLogout expires the web refresh cookie on every logout response, whatever its outcome.
func clearCookieOnLogout(secure bool) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.Method == nethttp.MethodPost && r.URL.Path == "/auth/logout" {
				w.Header().Add("Set-Cookie", refreshCookieHeader("", -1, secure))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func recoverer(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if err, ok := rec.(error); ok && errors.Is(err, nethttp.ErrAbortHandler) {
					panic(rec)
				}
				slog.ErrorContext(r.Context(), "panic", "method", r.Method, "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
				writeProblem(w, nethttp.StatusInternalServerError, "")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
