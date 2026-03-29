package order

import "time"

type Status string

const (
	StatusCreated    Status = "created"
	StatusProcessing Status = "processing"
	StatusShipped    Status = "shipped"
	StatusDelivered  Status = "delivered"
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

type StatusChangedEvent struct {
	EventType      string
	OrderID        string
	PreviousStatus Status
	NewStatus      Status
	ChangedAt      time.Time
	TraceID        string
}
