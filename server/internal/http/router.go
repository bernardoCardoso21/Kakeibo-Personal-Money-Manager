package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

type Deps struct {
	// API serves the generated routes; nil leaves them unimplemented and unauthenticated (docs-only tests).
	API    *API
	Tokens *auth.TokenIssuer
	Login  *auth.Limiter
	// JobSecret authenticates POST /internal/jobs/recurring:run; empty disables it.
	JobSecret []byte
	// Ready reports whether dependencies (the database) are reachable; nil means always ready.
	Ready func(context.Context) error
}

func NewRouter(d Deps) nethttp.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(recoverer)
	r.Use(limitBody)
	r.NotFound(func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		writeProblem(w, nethttp.StatusNotFound, "No such endpoint.")
	})
	r.MethodNotAllowed(func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		writeProblem(w, nethttp.StatusMethodNotAllowed, "Method not allowed on this endpoint.")
	})
	if d.Tokens != nil {
		r.Use(requireAuth(d.Tokens, d.JobSecret))
	}
	if d.Login != nil {
		r.Use(limitLogin(d.Login))
	}
	if d.API != nil {
		r.Use(clearCookieOnLogout(d.API.CookieSecure))
	}
	r.Get("/healthz", healthz)
	r.Get("/readyz", readyz(d.Ready))
	r.Get("/openapi.yaml", openAPIDocument)
	r.Get("/docs", docs)

	var api gen.ServerInterface = gen.Unimplemented{}
	if d.API != nil {
		api = gen.NewStrictHandlerWithOptions(d.API, nil,
			gen.StrictHTTPServerOptions{RequestErrorHandlerFunc: requestError, ResponseErrorHandlerFunc: responseError})
	}
	gen.HandlerWithOptions(api, gen.ChiServerOptions{BaseRouter: r, ErrorHandlerFunc: requestError})
	return r
}

func healthz(w nethttp.ResponseWriter, _ *nethttp.Request) {
	writeStatus(w, nethttp.StatusOK, "ok")
}

func readyz(ready func(context.Context) error) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if ready != nil {
			if err := ready(r.Context()); err != nil {
				writeStatus(w, nethttp.StatusServiceUnavailable, "unavailable")
				return
			}
		}
		writeStatus(w, nethttp.StatusOK, "ok")
	}
}

func writeStatus(w nethttp.ResponseWriter, code int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}
