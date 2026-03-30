package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"orders-service/internal/config"
)

type statusChangedEvent struct {
	EventType      string `json:"event_type"`
	OrderID        string `json:"order_id"`
	PreviousStatus string `json:"previous_status"`
	NewStatus      string `json:"new_status"`
	ChangedAt      string `json:"changed_at"`
	TraceID        string `json:"trace_id,omitempty"`
}

func main() {
	cfg := config.Load()

	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("rabbitmq dial failed: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("rabbitmq channel failed: %v", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(cfg.RabbitMQExchange, "topic", true, false, false, false, nil); err != nil {
		log.Fatalf("exchange declare failed: %v", err)
	}

	q, err := ch.QueueDeclare(cfg.RabbitMQQueue, true, false, false, false, nil)
	if err != nil {
		log.Fatalf("queue declare failed: %v", err)
	}

	if err := ch.QueueBind(q.Name, cfg.RabbitMQRoutingKey, cfg.RabbitMQExchange, false, nil); err != nil {
		log.Fatalf("queue bind failed: %v", err)
	}

	if err := ch.Qos(20, 0, false); err != nil {
		log.Fatalf("qos setup failed: %v", err)
	}

	messages, err := ch.Consume(q.Name, "orders-notify-consumer", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("consume setup failed: %v", err)
	}

	log.Printf("consumer connected | queue=%s exchange=%s routing_key=%s", q.Name, cfg.RabbitMQExchange, cfg.RabbitMQRoutingKey)
	log.Printf("waiting for status change notifications... press Ctrl+C to stop")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	for {
		select {
		case msg, ok := <-messages:
			if !ok {
				log.Printf("consumer channel closed")
				return
			}
			handleMessage(msg)
		case sig := <-sigCh:
			log.Printf("received signal: %s", sig)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = ch.Cancel("orders-notify-consumer", false)
			<-ctx.Done()
			cancel()
			return
		}
	}
}

func handleMessage(msg amqp.Delivery) {
	var event statusChangedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("raw message (unmarshal failed): %s", string(msg.Body))
		_ = msg.Ack(false)
		return
	}

	fmt.Printf("[%s] %s | order=%s | %s -> %s | changed_at=%s", time.Now().UTC().Format(time.RFC3339), event.EventType, event.OrderID, event.PreviousStatus, event.NewStatus, event.ChangedAt)
	if event.TraceID != "" {
		fmt.Printf(" | trace_id=%s", event.TraceID)
	}
	fmt.Println()

	_ = msg.Ack(false)
}
