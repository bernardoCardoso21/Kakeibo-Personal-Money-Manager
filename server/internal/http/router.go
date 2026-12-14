package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

type Deps struct {
	// API serves the generated routes; nil leaves them unimplemented.
	API gen.ServerInterface
	// Ready reports whether dependencies (the database) are reachable; nil means always ready.
	Ready func(context.Context) error
}

func NewRouter(d Deps) nethttp.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Get("/healthz", healthz)
	r.Get("/readyz", readyz(d.Ready))
	r.Get("/openapi.yaml", openAPIDocument)
	r.Get("/docs", docs)
	api := d.API
	if api == nil {
		api = gen.Unimplemented{}
	}
	gen.HandlerWithOptions(api, gen.ChiServerOptions{BaseRouter: r})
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
