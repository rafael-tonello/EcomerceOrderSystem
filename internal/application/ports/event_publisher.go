package ports
package ports

import (
	"context"

	"orders-service/internal/domain/order"
)

type EventPublisher interface {
	PublishOrderStatusChanged(ctx context.Context, event order.StatusChangedEvent) error
}
