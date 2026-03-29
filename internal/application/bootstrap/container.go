package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"orders-service/internal/adapters/http/handlers"
	"orders-service/internal/adapters/http/router"
	mongoadapter "orders-service/internal/adapters/persistence/mongo"
	"orders-service/internal/application/ports"
	"orders-service/internal/application/usecases"
	"orders-service/internal/config"
	"orders-service/internal/domain/order"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type App struct {
	httpServer *http.Server
	mongo      *mongo.Client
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
	publisher := &noopEventPublisher{}
	service := usecases.NewOrderService(repo, publisher, time.Now)
	orderHandler := handlers.NewOrderHandler(service)

	engine := router.New(orderHandler)
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{httpServer: server, mongo: mongoClient}, nil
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

		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer disconnectCancel()
		disconnectErr := a.mongo.Disconnect(disconnectCtx)

		if shutdownErr != nil {
			return shutdownErr
		}
		return disconnectErr
	case err := <-errCh:
		return err
	}
}

type noopEventPublisher struct{}

var _ ports.EventPublisher = (*noopEventPublisher)(nil)

func (p *noopEventPublisher) PublishOrderStatusChanged(_ context.Context, _ order.StatusChangedEvent) error {
	return nil
}
