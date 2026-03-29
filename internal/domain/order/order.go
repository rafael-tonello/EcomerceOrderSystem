package order

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	StatusCreated    Status = "created"
	StatusProcessing Status = "processing"
	StatusShipped    Status = "shipped"
	StatusDelivered  Status = "delivered"
)

var (
	ErrInvalidCustomerID = errors.New("customer_id is required")
	ErrInvalidItems      = errors.New("at least one item is required")
	ErrInvalidItemSKU    = errors.New("item sku is required")
	ErrInvalidItemName   = errors.New("item name is required")
	ErrInvalidQuantity   = errors.New("item quantity must be greater than 0")
	ErrInvalidUnitPrice  = errors.New("item unit_price must be greater than or equal to 0")
	ErrInvalidStatus     = errors.New("invalid status")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type Item struct {
	SKU       string
	Name      string
	Quantity  int
	UnitPrice float64
}

type Order struct {
	ID          string
	CustomerID  string
	Items       []Item
	TotalAmount float64
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(customerID string, items []Item, now time.Time) (*Order, error) {
	if strings.TrimSpace(customerID) == "" {
		return nil, ErrInvalidCustomerID
	}

	if len(items) == 0 {
		return nil, ErrInvalidItems
	}

	if err := validateItems(items); err != nil {
		return nil, err
	}

	return &Order{
		CustomerID:  customerID,
		Items:       items,
		TotalAmount: CalculateTotalAmount(items),
		Status:      StatusCreated,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (s Status) IsValid() bool {
	switch s {
	case StatusCreated, StatusProcessing, StatusShipped, StatusDelivered:
		return true
	default:
		return false
	}
}

func CanTransition(from, to Status) bool {
	switch from {
	case StatusCreated:
		return to == StatusProcessing
	case StatusProcessing:
		return to == StatusShipped
	case StatusShipped:
		return to == StatusDelivered
	default:
		return false
	}
}

func (o *Order) UpdateStatus(next Status, now time.Time) error {
	if !next.IsValid() {
		return ErrInvalidStatus
	}

	if !o.Status.IsValid() {
		return ErrInvalidStatus
	}

	if !CanTransition(o.Status, next) {
		return ErrInvalidTransition
	}

	o.Status = next
	o.UpdatedAt = now
	return nil
}

func CalculateTotalAmount(items []Item) float64 {
	total := 0.0
	for _, item := range items {
		total += float64(item.Quantity) * item.UnitPrice
	}
	return total
}

func validateItems(items []Item) error {
	for _, item := range items {
		if strings.TrimSpace(item.SKU) == "" {
			return ErrInvalidItemSKU
		}

		if strings.TrimSpace(item.Name) == "" {
			return ErrInvalidItemName
		}

		if item.Quantity <= 0 {
			return ErrInvalidQuantity
		}

		if item.UnitPrice < 0 {
			return ErrInvalidUnitPrice
		}
	}

	return nil
}

type StatusChangedEvent struct {
	EventType      string
	OrderID        string
	PreviousStatus Status
	NewStatus      Status
	ChangedAt      time.Time
	TraceID        string
}
