package rabbitmq

import (
	"context"
	"strings"
	"testing"
	"time"

	"orders-service/internal/domain/order"
)

func TestToStatusChangedPayload(t *testing.T) {
	changedAt := time.Date(2026, 3, 29, 18, 20, 0, 0, time.UTC)
	event := order.StatusChangedEvent{
		EventType:      "order.status_changed",
		OrderID:        "507f1f77bcf86cd799439011",
		PreviousStatus: order.StatusCreated,
		NewStatus:      order.StatusProcessing,
		ChangedAt:      changedAt,
		TraceID:        "trace-1",
	}

	payload := toStatusChangedPayload(event)
	if payload.EventType != "order.status_changed" {
		t.Fatalf("unexpected event type: %s", payload.EventType)
	}
	if payload.OrderID != event.OrderID {
		t.Fatalf("unexpected order id: %s", payload.OrderID)
	}
	if payload.PreviousStatus != "created" {
		t.Fatalf("unexpected previous status: %s", payload.PreviousStatus)
	}
	if payload.NewStatus != "processing" {
		t.Fatalf("unexpected new status: %s", payload.NewStatus)
	}
	if payload.ChangedAt != "2026-03-29T18:20:00Z" {
		t.Fatalf("unexpected changed_at: %s", payload.ChangedAt)
	}
	if payload.TraceID != "trace-1" {
		t.Fatalf("unexpected trace id: %s", payload.TraceID)
	}
}

func TestToStatusChangedPayloadZeroTimeFallback(t *testing.T) {
	payload := toStatusChangedPayload(order.StatusChangedEvent{EventType: "order.status_changed", OrderID: "id-1"})
	if payload.ChangedAt == "" {
		t.Fatalf("expected non-empty changed_at")
	}
}

func TestNewPublisherFailsForInvalidURL(t *testing.T) {
	_, err := NewPublisher("://bad-url", "ex", "q", "rk")
	if err == nil {
		t.Fatalf("expected dial error")
	}
}

func TestPublishOrderStatusChangedFailsWithoutChannel(t *testing.T) {
	pub := &Publisher{}
	err := pub.PublishOrderStatusChanged(context.Background(), order.StatusChangedEvent{EventType: "order.status_changed"})
	if err == nil {
		t.Fatalf("expected publish error")
	}
	if !strings.Contains(err.Error(), "publisher channel is not initialized") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCloseNilPublisher(t *testing.T) {
	var pub *Publisher
	if err := pub.Close(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}
