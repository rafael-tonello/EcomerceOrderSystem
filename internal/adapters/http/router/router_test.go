package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
