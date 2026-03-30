package config

import "testing"

func TestLoadUsesFallbacks(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_PORT", "")
	t.Setenv("MONGO_URI", "")
	t.Setenv("MONGO_DATABASE", "")
	t.Setenv("RABBITMQ_URL", "")
	t.Setenv("RABBITMQ_EXCHANGE", "")
	t.Setenv("RABBITMQ_QUEUE", "")
	t.Setenv("RABBITMQ_ROUTING_KEY", "")

	cfg := Load()
	if cfg.AppEnv != "development" || cfg.AppPort != "8080" {
		t.Fatalf("unexpected app defaults: %+v", cfg)
	}
	if cfg.MongoDBName != "orders" {
		t.Fatalf("unexpected mongo db default: %s", cfg.MongoDBName)
	}
	if cfg.RabbitMQExchange != "orders.events" || cfg.RabbitMQQueue != "orders.status-changed" || cfg.RabbitMQRoutingKey != "order.status_changed" {
		t.Fatalf("unexpected rabbit defaults: %+v", cfg)
	}
}

func TestLoadUsesEnvironmentOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("MONGO_URI", "mongodb://example")
	t.Setenv("MONGO_DATABASE", "orders_test")
	t.Setenv("RABBITMQ_URL", "amqp://example")
	t.Setenv("RABBITMQ_EXCHANGE", "ex")
	t.Setenv("RABBITMQ_QUEUE", "q")
	t.Setenv("RABBITMQ_ROUTING_KEY", "rk")

	cfg := Load()
	if cfg.AppEnv != "test" || cfg.AppPort != "9090" {
		t.Fatalf("unexpected app overrides: %+v", cfg)
	}
	if cfg.MongoURI != "mongodb://example" || cfg.MongoDBName != "orders_test" {
		t.Fatalf("unexpected mongo overrides: %+v", cfg)
	}
	if cfg.RabbitMQURL != "amqp://example" || cfg.RabbitMQExchange != "ex" || cfg.RabbitMQQueue != "q" || cfg.RabbitMQRoutingKey != "rk" {
		t.Fatalf("unexpected rabbit overrides: %+v", cfg)
	}
}
