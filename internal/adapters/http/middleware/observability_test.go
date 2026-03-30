package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestIDGeneratesWhenMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RequestID())
	r.GET("/health", func(c *gin.Context) {
		requestID, exists := c.Get("request_id")
		if !exists {
			t.Fatalf("expected request_id in context")
		}
		if requestID == "" {
			t.Fatalf("expected non-empty request_id")
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if got := w.Header().Get(RequestIDHeader); got == "" {
		t.Fatalf("expected %s response header", RequestIDHeader)
	}
}

func TestRequestIDReusesIncomingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RequestID())
	r.GET("/health", func(c *gin.Context) {
		requestID, _ := c.Get("request_id")
		if requestID != "trace-123" {
			t.Fatalf("expected request_id trace-123, got %v", requestID)
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set(RequestIDHeader, "trace-123")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if got := w.Header().Get(RequestIDHeader); got != "trace-123" {
		t.Fatalf("expected echoed request id trace-123, got %s", got)
	}
}

func TestStructuredLoggerWritesJSONLog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	originalWriter := log.Writer()
	originalFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer log.SetOutput(originalWriter)
	defer log.SetFlags(originalFlags)

	r := gin.New()
	r.Use(RequestID(), StructuredLogger())
	r.GET("/orders", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/orders?status=created", nil)
	req.Header.Set("User-Agent", "coverage-test")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	logged := buf.String()
	if !strings.Contains(logged, "\"request_id\"") {
		t.Fatalf("expected request_id in log: %s", logged)
	}
	if !strings.Contains(logged, "\"path\":\"/orders\"") {
		t.Fatalf("expected path in log: %s", logged)
	}
	if !strings.Contains(logged, "\"status\":200") {
		t.Fatalf("expected status in log: %s", logged)
	}
}
