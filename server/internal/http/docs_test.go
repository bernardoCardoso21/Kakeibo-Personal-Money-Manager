package http_test

import (
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apphttp "github.com/BernardoCardoso/kakeibo/server/internal/http"
)

func get(t *testing.T, path string) (int, nethttp.Header, string) {
	t.Helper()
	srv := httptest.NewServer(apphttp.NewRouter(apphttp.Deps{}))
	t.Cleanup(srv.Close)
	resp, err := nethttp.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, string(body)
}

func TestOpenAPIDocument(t *testing.T) {
	status, header, body := get(t, "/openapi.yaml")
	if status != nethttp.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if ct := header.Get("Content-Type"); !strings.HasPrefix(ct, "application/yaml") {
		t.Fatalf("content-type = %q", ct)
	}
	if !strings.HasPrefix(body, "openapi: 3.1") {
		t.Fatalf("body does not look like the OpenAPI document: %.40q", body)
	}
}

func TestDocsPage(t *testing.T) {
	status, header, body := get(t, "/docs")
	if status != nethttp.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if ct := header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content-type = %q", ct)
	}
	for _, want := range []string{"@scalar/api-reference", `data-url="/openapi.yaml"`} {
		if !strings.Contains(body, want) {
			t.Errorf("docs page missing %q", want)
		}
	}
}

func TestGeneratedRoutesAreMounted(t *testing.T) {
	status, _, _ := get(t, "/sources")
	if status != nethttp.StatusNotImplemented {
		t.Fatalf("GET /sources status = %d, want 501 until Phase 2", status)
	}
}
