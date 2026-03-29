package bootstrap

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"sync"
	"time"

	"orders-service/internal/adapters/http/handlers"
	"orders-service/internal/adapters/http/router"
	"orders-service/internal/application/ports"
	"orders-service/internal/application/usecases"
	"orders-service/internal/config"
	"orders-service/internal/domain/order"
)

type App struct {
	httpServer *http.Server
}

func New(cfg config.Config) *App {
	repo := newInMemoryOrderRepository()
	publisher := &noopEventPublisher{}
	service := usecases.NewOrderService(repo, publisher, time.Now)
	orderHandler := handlers.NewOrderHandler(service)

	engine := router.New(orderHandler)
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{httpServer: server}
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
		return a.httpServer.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

type inMemoryOrderRepository struct {
	mu   sync.RWMutex
	data map[string]*order.Order
}

func newInMemoryOrderRepository() *inMemoryOrderRepository {
	return &inMemoryOrderRepository{data: make(map[string]*order.Order)}
}

func (r *inMemoryOrderRepository) Create(_ context.Context, entity *order.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if entity.ID == "" {
		entity.ID = newObjectIDHex()
	}
	r.data[entity.ID] = cloneOrder(entity)
	return nil
}

func (r *inMemoryOrderRepository) GetByID(_ context.Context, id string) (*order.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entity, ok := r.data[id]
	if !ok {
		return nil, nil
	}
	return cloneOrder(entity), nil
}

func (r *inMemoryOrderRepository) UpdateStatus(_ context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	entity, ok := r.data[id]
	if !ok {
		return nil, nil
	}

	entity.Status = newStatus
	entity.UpdatedAt = updatedAt
	r.data[id] = entity
	return cloneOrder(entity), nil
}

type noopEventPublisher struct{}

var _ ports.EventPublisher = (*noopEventPublisher)(nil)

func (p *noopEventPublisher) PublishOrderStatusChanged(_ context.Context, _ order.StatusChangedEvent) error {
	return nil
}

func newObjectIDHex() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		now := time.Now().UTC().UnixNano()
		fallback := make([]byte, 12)
		for i := range fallback {
			shift := uint((i % 8) * 8)
			fallback[i] = byte(now >> shift)
		}
		return hex.EncodeToString(fallback)
	}
	return hex.EncodeToString(buf)
}

func cloneOrder(entity *order.Order) *order.Order {
	if entity == nil {
		return nil
	}

	items := make([]order.Item, len(entity.Items))
	copy(items, entity.Items)

	copyEntity := *entity
	copyEntity.Items = items
	return &copyEntity
}
