package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"orders-service/internal/adapters/http/handlers"
	"orders-service/internal/adapters/http/router"
	rabbitmqadapter "orders-service/internal/adapters/messaging/rabbitmq"
	mongoadapter "orders-service/internal/adapters/persistence/mongo"
	"orders-service/internal/application/usecases"
	"orders-service/internal/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type App struct {
	httpServer *http.Server
	mongo      *mongo.Client
	rabbitMQ   *rabbitmqadapter.Publisher
}

func New(cfg config.Config) (*App, error) {
	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoClient, err := mongo.Connect(connectCtx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	if err := mongoClient.Ping(connectCtx, readpref.Primary()); err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	repo := mongoadapter.NewOrderRepository(mongoClient, cfg.MongoDBName)
	publisher, err := rabbitmqadapter.NewPublisher(cfg.RabbitMQURL, cfg.RabbitMQExchange, cfg.RabbitMQQueue, cfg.RabbitMQRoutingKey)
	if err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("init rabbitmq publisher: %w", err)
	}

	service := usecases.NewOrderService(repo, publisher, time.Now)
	orderHandler := handlers.NewOrderHandler(service)

	engine := router.New(orderHandler)
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{httpServer: server, mongo: mongoClient, rabbitMQ: publisher}, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		err := a.httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownErr := a.httpServer.Shutdown(shutdownCtx)

		var rabbitErr error
		if a.rabbitMQ != nil {
			rabbitErr = a.rabbitMQ.Close()
		}

		var disconnectErr error
		if a.mongo != nil {
			disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer disconnectCancel()
			disconnectErr = a.mongo.Disconnect(disconnectCtx)
		}

		if shutdownErr != nil {
			return shutdownErr
		}
		if rabbitErr != nil {
			return rabbitErr
		}
		return disconnectErr
	case err := <-errCh:
		return err
	}
}
