package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"orders-service/internal/application/apperrors"
	"orders-service/internal/domain/order"
)

type stubOrderService struct {
	createFn func(ctx context.Context, customerID string, items []order.Item) (*order.Order, error)
	getFn    func(ctx context.Context, id string) (*order.Order, error)
	listFn   func(ctx context.Context, status order.Status) ([]*order.Order, error)
	updateFn func(ctx context.Context, id string, next order.Status) (*order.Order, error)
}

func (s *stubOrderService) CreateOrder(ctx context.Context, customerID string, items []order.Item) (*order.Order, error) {
	if s.createFn == nil {
		return nil, errors.New("not implemented")
	}
	return s.createFn(ctx, customerID, items)
}

func (s *stubOrderService) GetOrderByID(ctx context.Context, id string) (*order.Order, error) {
	if s.getFn == nil {
		return nil, errors.New("not implemented")
	}
	return s.getFn(ctx, id)
}

func (s *stubOrderService) ListOrdersByStatus(ctx context.Context, status order.Status) ([]*order.Order, error) {
	if s.listFn == nil {
		return nil, errors.New("not implemented")
	}
	return s.listFn(ctx, status)
}

func (s *stubOrderService) UpdateOrderStatus(ctx context.Context, id string, next order.Status) (*order.Order, error) {
	if s.updateFn == nil {
		return nil, errors.New("not implemented")
	}
	return s.updateFn(ctx, id, next)
}

func TestCreateOrderReturns201(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 3, 29, 17, 0, 0, 0, time.UTC)

	service := &stubOrderService{
		createFn: func(_ context.Context, _ string, _ []order.Item) (*order.Order, error) {
			return &order.Order{
				ID:          "507f1f77bcf86cd799439011",
				CustomerID:  "customer-1",
				Items:       []order.Item{{SKU: "sku-1", Name: "item-1", Quantity: 2, UnitPrice: 10}},
				TotalAmount: 20,
				Status:      order.StatusCreated,
				CreatedAt:   now,
				UpdatedAt:   now,
			}, nil
		},
	}

	r := gin.New()
	h := NewOrderHandler(service)
	r.POST("/orders", h.CreateOrder)

	body := []byte(`{"customer_id":"customer-1","items":[{"sku":"sku-1","name":"item-1","quantity":2,"unit_price":10}]}`)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["status"] != "created" {
		t.Fatalf("expected status created, got %v", resp["status"])
	}
}

func TestCreateOrderReturns400ForInvalidPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &stubOrderService{}
	r := gin.New()
	h := NewOrderHandler(service)
	r.POST("/orders", h.CreateOrder)

	body := []byte(`{"customer_id":"","items":[]}`)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetOrderReturns400ForMalformedID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &stubOrderService{}
	r := gin.New()
	h := NewOrderHandler(service)
	r.GET("/orders/:id", h.GetOrderByID)

	req := httptest.NewRequest(http.MethodGet, "/orders/not-a-valid-id", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetOrderReturns404WhenNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &stubOrderService{
		getFn: func(_ context.Context, _ string) (*order.Order, error) {
			return nil, apperrors.NotFound("order not found", nil)
		},
	}
	r := gin.New()
	h := NewOrderHandler(service)
	r.GET("/orders/:id", h.GetOrderByID)

	req := httptest.NewRequest(http.MethodGet, "/orders/507f1f77bcf86cd799439011", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestListOrdersByStatusReturns400ForInvalidStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	h := NewOrderHandler(&stubOrderService{})
	r.GET("/orders", h.ListOrdersByStatus)

	req := httptest.NewRequest(http.MethodGet, "/orders?status=bad", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListOrdersByStatusReturns200(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 3, 30, 2, 0, 0, 0, time.UTC)

	service := &stubOrderService{
		listFn: func(_ context.Context, status order.Status) ([]*order.Order, error) {
			return []*order.Order{{
				ID:          "507f1f77bcf86cd799439011",
				CustomerID:  "customer-1",
				Items:       []order.Item{{SKU: "sku-1", Name: "item-1", Quantity: 1, UnitPrice: 10}},
				TotalAmount: 10,
				Status:      status,
				CreatedAt:   now.Add(-time.Minute),
				UpdatedAt:   now,
			}}, nil
		},
	}

	r := gin.New()
	h := NewOrderHandler(service)
	r.GET("/orders", h.ListOrdersByStatus)

	req := httptest.NewRequest(http.MethodGet, "/orders?status=created", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp) != 1 {
		t.Fatalf("expected one order, got %d", len(resp))
	}
	if resp[0]["status"] != "created" {
		t.Fatalf("expected created status, got %v", resp[0]["status"])
	}
}

func TestUpdateOrderStatusReturns409OnInvalidTransition(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &stubOrderService{
		updateFn: func(_ context.Context, _ string, _ order.Status) (*order.Order, error) {
			return nil, apperrors.Conflict("invalid order status transition", order.ErrInvalidTransition)
		},
	}
	r := gin.New()
	h := NewOrderHandler(service)
	r.PATCH("/orders/:id/status", h.UpdateOrderStatus)

	body := []byte(`{"status":"delivered"}`)
	req := httptest.NewRequest(http.MethodPatch, "/orders/507f1f77bcf86cd799439011/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}
}

func TestUpdateOrderStatusReturns200(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 3, 29, 17, 0, 0, 0, time.UTC)

	service := &stubOrderService{
		updateFn: func(_ context.Context, id string, next order.Status) (*order.Order, error) {
			return &order.Order{
				ID:          id,
				CustomerID:  "customer-1",
				Items:       []order.Item{{SKU: "sku-1", Name: "item-1", Quantity: 2, UnitPrice: 10}},
				TotalAmount: 20,
				Status:      next,
				CreatedAt:   now.Add(-time.Hour),
				UpdatedAt:   now,
			}, nil
		},
	}
	r := gin.New()
	h := NewOrderHandler(service)
	r.PATCH("/orders/:id/status", h.UpdateOrderStatus)

	body := []byte(`{"status":"processing"}`)
	req := httptest.NewRequest(http.MethodPatch, "/orders/507f1f77bcf86cd799439011/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["status"] != "processing" {
		t.Fatalf("expected status processing, got %v", resp["status"])
	}
}
