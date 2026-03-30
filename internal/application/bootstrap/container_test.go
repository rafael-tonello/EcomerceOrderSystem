package bootstrap

import (
	"context"
	"net/http"
	"testing"
	"time"

	"orders-service/internal/config"
)

func TestNewReturnsErrorForInvalidMongoURI(t *testing.T) {
	cfg := config.Config{
		AppPort:            "8080",
		MongoURI:           "://bad-uri",
		MongoDBName:        "orders",
		RabbitMQURL:        "amqp://guest:guest@localhost:5672/",
		RabbitMQExchange:   "orders.events",
		RabbitMQQueue:      "orders.status-changed",
		RabbitMQRoutingKey: "order.status_changed",
	}

	_, err := New(cfg)
	if err == nil {
		t.Fatalf("expected bootstrap init error for invalid mongo uri")
	}
}

func TestRunReturnsOnContextCancelWithoutExternalDeps(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	app := &App{
		httpServer: &http.Server{Addr: ":0", Handler: http.NewServeMux()},
	}

	err := app.Run(ctx)
	if err != nil && err != http.ErrServerClosed {
		t.Fatalf("unexpected run error: %v", err)
	}
}

func TestRunReturnsServerError(t *testing.T) {
	app := &App{
		httpServer: &http.Server{Addr: "bad:addr", Handler: http.NewServeMux()},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := app.Run(ctx)
	if err == nil {
		t.Fatalf("expected server error")
	}
}
