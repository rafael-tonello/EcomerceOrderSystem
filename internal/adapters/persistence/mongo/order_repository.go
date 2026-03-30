package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"orders-service/internal/application/apperrors"
	"orders-service/internal/application/ports"
	"orders-service/internal/domain/order"
)

const ordersCollectionName = "orders"

type OrderRepository struct {
	collection *mongo.Collection
}

type orderDocument struct {
	ID          primitive.ObjectID `bson:"_id"`
	CustomerID  string             `bson:"customer_id"`
	Items       []itemDocument     `bson:"items"`
	TotalAmount float64            `bson:"total_amount"`
	Status      string             `bson:"status"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

type itemDocument struct {
	SKU       string  `bson:"sku"`
	Name      string  `bson:"name"`
	Quantity  int     `bson:"quantity"`
	UnitPrice float64 `bson:"unit_price"`
}

var _ ports.OrderRepository = (*OrderRepository)(nil)

func NewOrderRepository(client *mongo.Client, database string) *OrderRepository {
	return &OrderRepository{collection: client.Database(database).Collection(ordersCollectionName)}
}

func (r *OrderRepository) Create(ctx context.Context, entity *order.Order) error {
	if entity == nil {
		return apperrors.InvalidArgument("order is required", nil)
	}

	var objectID primitive.ObjectID
	if entity.ID == "" {
		objectID = primitive.NewObjectID()
		entity.ID = objectID.Hex()
	} else {
		parsedID, err := primitive.ObjectIDFromHex(entity.ID)
		if err != nil {
			return apperrors.InvalidArgument("invalid order id", err)
		}
		objectID = parsedID
	}

	doc := toOrderDocument(entity, objectID)
	if _, err := r.collection.InsertOne(ctx, doc); err != nil {
		return apperrors.Internal("failed to create order", err)
	}

	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id string) (*order.Order, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, apperrors.InvalidArgument("invalid order id", err)
	}

	var doc orderDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, apperrors.Internal("failed to fetch order", err)
	}

	entity, err := toDomainOrder(doc)
	if err != nil {
		return nil, err
	}

	return entity, nil
}

func (r *OrderRepository) ListByStatus(ctx context.Context, status order.Status) ([]*order.Order, error) {
	if !status.IsValid() {
		return nil, apperrors.InvalidArgument("invalid status", order.ErrInvalidStatus)
	}

	opts := options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"status": string(status)}, opts)
	if err != nil {
		return nil, apperrors.Internal("failed to list orders by status", err)
	}
	defer cursor.Close(ctx)

	results := make([]*order.Order, 0)
	for cursor.Next(ctx) {
		var doc orderDocument
		if err := cursor.Decode(&doc); err != nil {
			return nil, apperrors.Internal("failed to decode order", err)
		}

		entity, err := toDomainOrder(doc)
		if err != nil {
			return nil, err
		}

		results = append(results, entity)
	}

	if err := cursor.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate orders", err)
	}

	return results, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id string, newStatus order.Status, updatedAt time.Time) (*order.Order, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, apperrors.InvalidArgument("invalid order id", err)
	}

	update := bson.M{"$set": bson.M{"status": string(newStatus), "updated_at": updatedAt}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var doc orderDocument
	err = r.collection.FindOneAndUpdate(ctx, bson.M{"_id": objectID}, update, opts).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, apperrors.Internal("failed to update order status", err)
	}

	entity, err := toDomainOrder(doc)
	if err != nil {
		return nil, err
	}

	return entity, nil
}

func toOrderDocument(entity *order.Order, objectID primitive.ObjectID) orderDocument {
	items := make([]itemDocument, 0, len(entity.Items))
	for _, item := range entity.Items {
		items = append(items, itemDocument{
			SKU:       item.SKU,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	return orderDocument{
		ID:          objectID,
		CustomerID:  entity.CustomerID,
		Items:       items,
		TotalAmount: entity.TotalAmount,
		Status:      string(entity.Status),
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

func toDomainOrder(doc orderDocument) (*order.Order, error) {
	status := order.Status(doc.Status)
	if !status.IsValid() {
		return nil, apperrors.Internal(fmt.Sprintf("invalid status stored for order %s", doc.ID.Hex()), order.ErrInvalidStatus)
	}

	items := make([]order.Item, 0, len(doc.Items))
	for _, item := range doc.Items {
		items = append(items, order.Item{
			SKU:       item.SKU,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	return &order.Order{
		ID:          doc.ID.Hex(),
		CustomerID:  doc.CustomerID,
		Items:       items,
		TotalAmount: doc.TotalAmount,
		Status:      status,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}
