package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	nethttp "net/http"
	"strconv"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

var errNotImplemented = errors.New("not implemented")

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type problem struct {
	Type   string       `json:"type"`
	Title  string       `json:"title"`
	Status int          `json:"status"`
	Detail string       `json:"detail,omitempty"`
	Errors []fieldError `json:"errors,omitempty"`
}

func writeProblem(w nethttp.ResponseWriter, status int, detail string, errs ...fieldError) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problem{
		Type: "about:blank", Title: nethttp.StatusText(status), Status: status, Detail: detail, Errors: errs,
	})
}

func writeUnauthorized(w nethttp.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="kakeibo"`)
	writeProblem(w, nethttp.StatusUnauthorized, "Missing or invalid credentials.")
}

func writeTooManyRequests(w nethttp.ResponseWriter, retryAfter time.Duration) {
	secs := int((retryAfter + time.Second - 1) / time.Second)
	w.Header().Set("Retry-After", strconv.Itoa(max(secs, 1)))
	writeProblem(w, nethttp.StatusTooManyRequests, "Too many login attempts; try again later.")
}

// requestError handles undecodable bodies and parameters.
func requestError(w nethttp.ResponseWriter, _ *nethttp.Request, err error) {
	var tooLarge *nethttp.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeProblem(w, nethttp.StatusRequestEntityTooLarge, "The request body is too large.")
		return
	}
	writeProblem(w, nethttp.StatusBadRequest, err.Error())
}

// responseError maps service errors returned by handlers to Problem Details.
func responseError(w nethttp.ResponseWriter, r *nethttp.Request, err error) {
	var conflict *service.ConflictError
	var invalid *service.ValidationError
	switch {
	case errors.Is(err, service.ErrUnauthorized):
		writeUnauthorized(w)
	case errors.Is(err, service.ErrNotFound):
		writeProblem(w, nethttp.StatusNotFound, "The resource does not exist.")
	case errors.As(err, &conflict):
		writeProblem(w, nethttp.StatusConflict, conflict.Detail)
	case errors.As(err, &invalid):
		writeProblem(w, nethttp.StatusBadRequest, "The request is invalid.", fieldError{invalid.Field, invalid.Message})
	case errors.Is(err, errNotImplemented):
		writeProblem(w, nethttp.StatusNotImplemented, "This endpoint is not implemented yet.")
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		writeProblem(w, nethttp.StatusInternalServerError, "")
	}
}
