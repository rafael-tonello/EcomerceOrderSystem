package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"orders-service/internal/application/ports"
	"orders-service/internal/domain/order"
)

type Publisher struct {
	conn       *amqp.Connection
	channel    *amqp.Channel
	exchange   string
	queue      string
	routingKey string
}

type statusChangedPayload struct {
	EventType      string `json:"event_type"`
	OrderID        string `json:"order_id"`
	PreviousStatus string `json:"previous_status"`
	NewStatus      string `json:"new_status"`
	ChangedAt      string `json:"changed_at"`
	TraceID        string `json:"trace_id,omitempty"`
}

var _ ports.EventPublisher = (*Publisher)(nil)

func NewPublisher(url, exchange, queue, routingKey string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare exchange: %w", err)
	}

	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare queue: %w", err)
	}

	if err := ch.QueueBind(queue, routingKey, exchange, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("bind queue: %w", err)
	}

	return &Publisher{
		conn:       conn,
		channel:    ch,
		exchange:   exchange,
		queue:      queue,
		routingKey: routingKey,
	}, nil
}

func (p *Publisher) PublishOrderStatusChanged(ctx context.Context, event order.StatusChangedEvent) error {
	if p == nil || p.channel == nil {
		return fmt.Errorf("publish status changed event: publisher channel is not initialized")
	}

	body, err := json.Marshal(toStatusChangedPayload(event))
	if err != nil {
		return fmt.Errorf("marshal status changed payload: %w", err)
	}

	msg := amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Type:         event.EventType,
		Timestamp:    event.ChangedAt,
		Body:         body,
	}

	if err := p.channel.PublishWithContext(ctx, p.exchange, p.routingKey, false, false, msg); err != nil {
		return fmt.Errorf("publish status changed event: %w", err)
	}

	return nil
}

func (p *Publisher) Close() error {
	if p == nil {
		return nil
	}

	var closeErr error
	if p.channel != nil {
		if err := p.channel.Close(); err != nil {
			closeErr = err
		}
	}
	if p.conn != nil {
		if err := p.conn.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
	}

	return closeErr
}

func toStatusChangedPayload(event order.StatusChangedEvent) statusChangedPayload {
	changedAt := event.ChangedAt
	if changedAt.IsZero() {
		changedAt = time.Now().UTC()
	}

	return statusChangedPayload{
		EventType:      event.EventType,
		OrderID:        event.OrderID,
		PreviousStatus: string(event.PreviousStatus),
		NewStatus:      string(event.NewStatus),
		ChangedAt:      changedAt.Format(time.RFC3339),
		TraceID:        event.TraceID,
	}
}
