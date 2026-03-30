package ports

import (
	"context"
	"time"

	"orders-service/internal/domain/order"
)

type OrderRepository interface {
	Create(ctx context.Context, entity *order.Order) error
	GetByID(ctx context.Context, id string) (*order.Order, error)
	ListByStatus(ctx context.Context, status order.Status) ([]*order.Order, error)
	UpdateStatus(ctx context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error)
}
