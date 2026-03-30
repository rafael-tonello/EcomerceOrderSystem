package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthEndpointReturnsStableJSONWithRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := New(nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if got := w.Header().Get("X-Request-ID"); got == "" {
		t.Fatalf("expected X-Request-ID response header")
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("expected parseable JSON, got error: %v", err)
	}

	if body["status"] != "ok" {
		t.Fatalf("unexpected health status: %v", body["status"])
	}
	if body["service"] != "orders-api" {
		t.Fatalf("unexpected service value: %v", body["service"])
	}
}

func TestOpenAPISpecEndpointReturnsYAML(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := New(nil)
	req := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if got := w.Header().Get("Content-Type"); !strings.Contains(got, "application/yaml") {
		t.Fatalf("expected yaml content type, got %q", got)
	}

	body := w.Body.String()
	if !strings.Contains(body, "openapi: 3.0.3") {
		t.Fatalf("expected openapi version declaration in body")
	}
	if !strings.Contains(body, "/orders/{id}/status") {
		t.Fatalf("expected status update endpoint in spec")
	}
}

func TestSwaggerUIEndpointReturnsHTML(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := New(nil)
	req := httptest.NewRequest(http.MethodGet, "/swagger", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if got := w.Header().Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Fatalf("expected html content type, got %q", got)
	}

	body := w.Body.String()
	if !strings.Contains(body, "SwaggerUIBundle") {
		t.Fatalf("expected swagger ui bootstrap script")
	}
	if !strings.Contains(body, "url: \"/openapi.yaml\"") {
		t.Fatalf("expected swagger ui to load /openapi.yaml")
	}
}
