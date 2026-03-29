package rabbitmq

import (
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
