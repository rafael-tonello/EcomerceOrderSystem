package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthHandlerHandle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewHealthHandler()
	r := gin.New()
	r.GET("/health", h.Handle)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if body["status"] != "ok" || body["service"] != "orders-api" {
		t.Fatalf("unexpected body: %v", body)
	}
}
