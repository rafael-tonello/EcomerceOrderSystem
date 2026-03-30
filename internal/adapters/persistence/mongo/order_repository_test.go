package mongo

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"orders-service/internal/application/apperrors"
	"orders-service/internal/domain/order"
)

func TestToOrderDocumentAndBack(t *testing.T) {
	now := time.Date(2026, 3, 29, 18, 12, 0, 0, time.UTC)
	id := primitive.NewObjectID()
	entity := &order.Order{
		ID:         id.Hex(),
		CustomerID: "customer-1",
		Items: []order.Item{
			{SKU: "sku-1", Name: "item-1", Quantity: 2, UnitPrice: 20.5},
		},
		TotalAmount: 41,
		Status:      order.StatusProcessing,
		CreatedAt:   now.Add(-time.Minute),
		UpdatedAt:   now,
	}

	doc := toOrderDocument(entity, id)
	got, err := toDomainOrder(doc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.ID != entity.ID {
		t.Fatalf("id mismatch: got %s want %s", got.ID, entity.ID)
	}
	if got.Status != entity.Status {
		t.Fatalf("status mismatch: got %s want %s", got.Status, entity.Status)
	}
	if got.TotalAmount != entity.TotalAmount {
		t.Fatalf("total mismatch: got %v want %v", got.TotalAmount, entity.TotalAmount)
	}
	if len(got.Items) != 1 || got.Items[0].SKU != "sku-1" {
		t.Fatalf("items mismatch: %+v", got.Items)
	}
}

func TestToDomainOrderInvalidStatus(t *testing.T) {
	doc := orderDocument{
		ID:          primitive.NewObjectID(),
		CustomerID:  "customer-1",
		Status:      "bad_status",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		TotalAmount: 10,
	}

	_, err := toDomainOrder(doc)
	if !apperrors.IsCode(err, apperrors.CodeInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestGetByIDInvalidID(t *testing.T) {
	repo := &OrderRepository{}

	_, err := repo.GetByID(context.Background(), "invalid-id")
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}

func TestUpdateStatusInvalidID(t *testing.T) {
	repo := &OrderRepository{}

	_, err := repo.UpdateStatus(context.Background(), "invalid-id", order.StatusProcessing, time.Now())
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}

func TestListByStatusInvalidStatus(t *testing.T) {
	repo := &OrderRepository{}

	_, err := repo.ListByStatus(context.Background(), order.Status("bad"))
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}

func TestCreateNilEntity(t *testing.T) {
	repo := &OrderRepository{}
	err := repo.Create(context.Background(), nil)
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}

func TestCreateInvalidProvidedID(t *testing.T) {
	repo := &OrderRepository{}
	err := repo.Create(context.Background(), &order.Order{ID: "invalid-id", CustomerID: "c1"})
	if !apperrors.IsCode(err, apperrors.CodeInvalidArgument) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}
