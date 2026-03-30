package usecases

import (
	"context"
	"errors"
	"strings"
	"time"

	"orders-service/internal/application/apperrors"
	"orders-service/internal/application/ports"
	"orders-service/internal/domain/order"
)

type OrderService struct {
	repo      ports.OrderRepository
	publisher ports.EventPublisher
	now       func() time.Time
}

func NewOrderService(repo ports.OrderRepository, publisher ports.EventPublisher, now func() time.Time) *OrderService {
	if now == nil {
		now = time.Now
	}
	return &OrderService{repo: repo, publisher: publisher, now: now}
}

func (s *OrderService) CreateOrder(ctx context.Context, customerID string, items []order.Item) (*order.Order, error) {
	entity, err := order.New(customerID, items, s.now())
	if err != nil {
		return nil, mapDomainError(err)
	}

	if err := s.repo.Create(ctx, entity); err != nil {
		return nil, mapRepositoryError(err)
	}

	return entity, nil
}

func (s *OrderService) GetOrderByID(ctx context.Context, id string) (*order.Order, error) {
	if strings.TrimSpace(id) == "" {
		return nil, apperrors.InvalidArgument("order id is required", nil)
	}

	entity, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	if entity == nil {
		return nil, apperrors.NotFound("order not found", nil)
	}

	return entity, nil
}

func (s *OrderService) ListOrdersByStatus(ctx context.Context, status order.Status) ([]*order.Order, error) {
	if !status.IsValid() {
		return nil, apperrors.InvalidArgument("invalid status", order.ErrInvalidStatus)
	}

	entities, err := s.repo.ListByStatus(ctx, status)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	if entities == nil {
		return make([]*order.Order, 0), nil
	}

	return entities, nil
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, id string, next order.Status) (*order.Order, error) {
	if strings.TrimSpace(id) == "" {
		return nil, apperrors.InvalidArgument("order id is required", nil)
	}

	if !next.IsValid() {
		return nil, apperrors.InvalidArgument("invalid target status", order.ErrInvalidStatus)
	}

	entity, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	if entity == nil {
		return nil, apperrors.NotFound("order not found", nil)
	}

	previous := entity.Status
	now := s.now()
	if err := entity.UpdateStatus(next, now); err != nil {
		return nil, mapDomainError(err)
	}

	updated, err := s.repo.UpdateStatus(ctx, id, next, now)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if updated == nil {
		updated = entity
	}

	event := order.StatusChangedEvent{
		EventType:      "order.status_changed",
		OrderID:        id,
		PreviousStatus: previous,
		NewStatus:      next,
		ChangedAt:      now,
	}
	if err := s.publisher.PublishOrderStatusChanged(ctx, event); err != nil {
		return nil, apperrors.Internal("failed to publish order status changed event", err)
	}

	return updated, nil
}

func mapDomainError(err error) error {
	switch {
	case errors.Is(err, order.ErrInvalidTransition):
		return apperrors.Conflict("invalid order status transition", err)
	case errors.Is(err, order.ErrInvalidStatus):
		return apperrors.InvalidArgument("invalid order status", err)
	case errors.Is(err, order.ErrInvalidCustomerID),
		errors.Is(err, order.ErrInvalidItems),
		errors.Is(err, order.ErrInvalidItemSKU),
		errors.Is(err, order.ErrInvalidItemName),
		errors.Is(err, order.ErrInvalidQuantity),
		errors.Is(err, order.ErrInvalidUnitPrice):
		return apperrors.InvalidArgument("invalid order payload", err)
	default:
		return apperrors.Internal("unexpected domain error", err)
	}
}

func mapRepositoryError(err error) error {
	var appErr *apperrors.Error
	if errors.As(err, &appErr) {
		return err
	}
	return apperrors.Internal("repository operation failed", err)
}
