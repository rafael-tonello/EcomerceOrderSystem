package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"orders-service/internal/application/apperrors"
	"orders-service/internal/domain/order"
)

type mockRepository struct {
	createFn       func(ctx context.Context, entity *order.Order) error
	getByIDFn      func(ctx context.Context, id string) (*order.Order, error)
	listByStatusFn func(ctx context.Context, status order.Status) ([]*order.Order, error)
	updateStatusFn func(ctx context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error)
}

func (m *mockRepository) Create(ctx context.Context, entity *order.Order) error {
	if m.createFn != nil {
		return m.createFn(ctx, entity)
	}
	return nil
}

func (m *mockRepository) GetByID(ctx context.Context, id string) (*order.Order, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *mockRepository) ListByStatus(ctx context.Context, status order.Status) ([]*order.Order, error) {
	if m.listByStatusFn != nil {
		return m.listByStatusFn(ctx, status)
	}
	return nil, nil
}

func (m *mockRepository) UpdateStatus(ctx context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error) {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, newStatus, updatedAt)
	}
	return nil, nil
}

type mockPublisher struct {
	publishFn func(ctx context.Context, event order.StatusChangedEvent) error
	callCount int
	lastEvent order.StatusChangedEvent
}

func (m *mockPublisher) PublishOrderStatusChanged(ctx context.Context, event order.StatusChangedEvent) error {
	m.callCount++
	m.lastEvent = event
	if m.publishFn != nil {
		return m.publishFn(ctx, event)
	}
	return nil
}

func TestCreateOrder_Success(t *testing.T) {
	now := time.Date(2026, 3, 29, 16, 0, 0, 0, time.UTC)
	svc := NewOrderService(
		&mockRepository{},
		&mockPublisher{},
		func() time.Time { return now },
	)

	entity, err := svc.CreateOrder(context.Background(), "customer-1", []order.Item{{SKU: "sku-1", Name: "n", Quantity: 2, UnitPrice: 10}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entity.Status != order.StatusCreated {
		t.Fatalf("status = %q, want %q", entity.Status, order.StatusCreated)
	}
	if entity.TotalAmount != 20 {
		t.Fatalf("total = %v, want 20", entity.TotalAmount)
	}
}

func TestCreateOrder_InvalidPayload(t *testing.T) {
	svc := NewOrderService(&mockRepository{}, &mockPublisher{}, time.Now)

	_, err := svc.CreateOrder(context.Background(), "", nil)
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("err code mismatch: %v", err)
	}
}

func TestGetOrderByID_NotFound(t *testing.T) {
	svc := NewOrderService(&mockRepository{}, &mockPublisher{}, time.Now)

	_, err := svc.GetOrderByID(context.Background(), "order-1")
	if !apperrors.IsCode(err, apperrors.CodeNotFound) {
		t.Fatalf("err code mismatch: %v", err)
	}
}

func TestUpdateOrderStatus_SuccessPublishesEvent(t *testing.T) {
	now := time.Date(2026, 3, 29, 16, 0, 0, 0, time.UTC)
	existing := &order.Order{ID: "order-1", CustomerID: "customer-1", Status: order.StatusCreated}
	publisher := &mockPublisher{}
	repo := &mockRepository{
		getByIDFn: func(ctx context.Context, id string) (*order.Order, error) {
			return existing, nil
		},
		updateStatusFn: func(ctx context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error) {
			return &order.Order{ID: id, CustomerID: "customer-1", Status: newStatus, UpdatedAt: updatedAt}, nil
		},
	}

	svc := NewOrderService(repo, publisher, func() time.Time { return now })
	updated, err := svc.UpdateOrderStatus(context.Background(), "order-1", order.StatusProcessing)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if updated.Status != order.StatusProcessing {
		t.Fatalf("status = %q, want %q", updated.Status, order.StatusProcessing)
	}
	if publisher.callCount != 1 {
		t.Fatalf("publish calls = %d, want 1", publisher.callCount)
	}
	if publisher.lastEvent.EventType != "order.status_changed" {
		t.Fatalf("event type = %q", publisher.lastEvent.EventType)
	}
	if publisher.lastEvent.PreviousStatus != order.StatusCreated || publisher.lastEvent.NewStatus != order.StatusProcessing {
		t.Fatalf("unexpected status event payload: %+v", publisher.lastEvent)
	}
}

func TestUpdateOrderStatus_InvalidTransition(t *testing.T) {
	existing := &order.Order{ID: "order-1", CustomerID: "customer-1", Status: order.StatusCreated}
	repo := &mockRepository{
		getByIDFn: func(ctx context.Context, id string) (*order.Order, error) {
			return existing, nil
		},
	}

	svc := NewOrderService(repo, &mockPublisher{}, time.Now)
	_, err := svc.UpdateOrderStatus(context.Background(), "order-1", order.StatusDelivered)
	if !apperrors.IsCode(err, apperrors.CodeConflict) {
		t.Fatalf("err code mismatch: %v", err)
	}
}

func TestUpdateOrderStatus_PublishFailure(t *testing.T) {
	existing := &order.Order{ID: "order-1", CustomerID: "customer-1", Status: order.StatusCreated}
	repo := &mockRepository{
		getByIDFn: func(ctx context.Context, id string) (*order.Order, error) {
			return existing, nil
		},
		updateStatusFn: func(ctx context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error) {
			return existing, nil
		},
	}
	publisher := &mockPublisher{publishFn: func(ctx context.Context, event order.StatusChangedEvent) error {
		return errors.New("rabbit unavailable")
	}}

	svc := NewOrderService(repo, publisher, time.Now)
	_, err := svc.UpdateOrderStatus(context.Background(), "order-1", order.StatusProcessing)
	if !apperrors.IsCode(err, apperrors.CodeInternal) {
		t.Fatalf("err code mismatch: %v", err)
	}
}

func TestGetOrderByID_RepositoryReturnsAppError(t *testing.T) {
	repo := &mockRepository{
		getByIDFn: func(context.Context, string) (*order.Order, error) {
			return nil, apperrors.NotFound("order not found", nil)
		},
	}

	svc := NewOrderService(repo, &mockPublisher{}, time.Now)
	_, err := svc.GetOrderByID(context.Background(), "order-1")
	if !apperrors.IsCode(err, apperrors.CodeNotFound) {
		t.Fatalf("expected not_found code, got %v", err)
	}
}

func TestGetOrderByID_RepositoryReturnsGenericError(t *testing.T) {
	repo := &mockRepository{
		getByIDFn: func(context.Context, string) (*order.Order, error) {
			return nil, errors.New("db timeout")
		},
	}

	svc := NewOrderService(repo, &mockPublisher{}, time.Now)
	_, err := svc.GetOrderByID(context.Background(), "order-1")
	if !apperrors.IsCode(err, apperrors.CodeInternal) {
		t.Fatalf("expected internal code, got %v", err)
	}
}

func TestListOrdersByStatus_Success(t *testing.T) {
	repo := &mockRepository{
		listByStatusFn: func(context.Context, order.Status) ([]*order.Order, error) {
			return []*order.Order{{ID: "o1", Status: order.StatusCreated}}, nil
		},
	}

	svc := NewOrderService(repo, &mockPublisher{}, time.Now)
	orders, err := svc.ListOrdersByStatus(context.Background(), order.StatusCreated)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(orders) != 1 || orders[0].ID != "o1" {
		t.Fatalf("unexpected orders result: %+v", orders)
	}
}

func TestListOrdersByStatus_InvalidStatus(t *testing.T) {
	svc := NewOrderService(&mockRepository{}, &mockPublisher{}, time.Now)
	_, err := svc.ListOrdersByStatus(context.Background(), order.Status("bad"))
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("expected invalid_argument code, got %v", err)
	}
}
