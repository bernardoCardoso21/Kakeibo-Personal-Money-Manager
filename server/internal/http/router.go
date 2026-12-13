package http

import (
	"encoding/json"
	nethttp "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

func NewRouter() nethttp.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Get("/healthz", healthz)
	r.Get("/openapi.yaml", openAPIDocument)
	r.Get("/docs", docs)
	gen.HandlerWithOptions(gen.Unimplemented{}, gen.ChiServerOptions{BaseRouter: r})
	return r
}

func healthz(w nethttp.ResponseWriter, _ *nethttp.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
