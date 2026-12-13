package http_test

import (
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apphttp "github.com/BernardoCardoso/kakeibo/server/internal/http"
)

func get(t *testing.T, path string) (*nethttp.Response, string) {
	t.Helper()
	srv := httptest.NewServer(apphttp.NewRouter())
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
	return resp, string(body)
}

func TestOpenAPIDocument(t *testing.T) {
	resp, body := get(t, "/openapi.yaml")
	if resp.StatusCode != nethttp.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/yaml") {
		t.Fatalf("content-type = %q", ct)
	}
	if !strings.HasPrefix(body, "openapi: 3.1") {
		t.Fatalf("body does not look like the OpenAPI document: %.40q", body)
	}
}

func TestDocsPage(t *testing.T) {
	resp, body := get(t, "/docs")
	if resp.StatusCode != nethttp.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content-type = %q", ct)
	}
	for _, want := range []string{"@scalar/api-reference", `data-url="/openapi.yaml"`} {
		if !strings.Contains(body, want) {
			t.Errorf("docs page missing %q", want)
		}
	}
}

func TestGeneratedRoutesAreMounted(t *testing.T) {
	resp, _ := get(t, "/sources")
	if resp.StatusCode != nethttp.StatusNotImplemented {
		t.Fatalf("GET /sources status = %d, want 501 until Phase 2", resp.StatusCode)
	}
}
