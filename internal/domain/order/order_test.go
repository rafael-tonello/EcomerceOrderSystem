package order

import (
	"errors"
	"testing"
	"time"
)

func TestCanTransition_Matrix(t *testing.T) {
	cases := []struct {
		name string
		from Status
		to   Status
		want bool
	}{
		{name: "created_to_processing", from: StatusCreated, to: StatusProcessing, want: true},
		{name: "created_to_shipped", from: StatusCreated, to: StatusShipped, want: false},
		{name: "created_to_delivered", from: StatusCreated, to: StatusDelivered, want: false},
		{name: "created_to_created", from: StatusCreated, to: StatusCreated, want: false},

		{name: "processing_to_shipped", from: StatusProcessing, to: StatusShipped, want: true},
		{name: "processing_to_created", from: StatusProcessing, to: StatusCreated, want: false},
		{name: "processing_to_delivered", from: StatusProcessing, to: StatusDelivered, want: false},
		{name: "processing_to_processing", from: StatusProcessing, to: StatusProcessing, want: false},

		{name: "shipped_to_delivered", from: StatusShipped, to: StatusDelivered, want: true},
		{name: "shipped_to_created", from: StatusShipped, to: StatusCreated, want: false},
		{name: "shipped_to_processing", from: StatusShipped, to: StatusProcessing, want: false},
		{name: "shipped_to_shipped", from: StatusShipped, to: StatusShipped, want: false},

		{name: "delivered_to_created", from: StatusDelivered, to: StatusCreated, want: false},
		{name: "delivered_to_processing", from: StatusDelivered, to: StatusProcessing, want: false},
		{name: "delivered_to_shipped", from: StatusDelivered, to: StatusShipped, want: false},
		{name: "delivered_to_delivered", from: StatusDelivered, to: StatusDelivered, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CanTransition(tc.from, tc.to)
			if got != tc.want {
				t.Fatalf("CanTransition(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestNew_ValidationAndDefaults(t *testing.T) {
	now := time.Date(2026, 3, 29, 15, 0, 0, 0, time.UTC)
	validItems := []Item{{SKU: "sku-1", Name: "item", Quantity: 2, UnitPrice: 10.5}}

	t.Run("valid_order", func(t *testing.T) {
		order, err := New("customer-1", validItems, now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if order.Status != StatusCreated {
			t.Fatalf("status = %q, want %q", order.Status, StatusCreated)
		}
		if order.TotalAmount != 21.0 {
			t.Fatalf("total_amount = %v, want 21", order.TotalAmount)
		}
		if !order.CreatedAt.Equal(now) || !order.UpdatedAt.Equal(now) {
			t.Fatalf("timestamps not initialized with now")
		}
	})

	t.Run("empty_customer", func(t *testing.T) {
		_, err := New("", validItems, now)
		if !errors.Is(err, ErrInvalidCustomerID) {
			t.Fatalf("err = %v, want %v", err, ErrInvalidCustomerID)
		}
	})

	t.Run("empty_items", func(t *testing.T) {
		_, err := New("customer-1", nil, now)
		if !errors.Is(err, ErrInvalidItems) {
			t.Fatalf("err = %v, want %v", err, ErrInvalidItems)
		}
	})

	t.Run("invalid_item_quantity", func(t *testing.T) {
		_, err := New("customer-1", []Item{{SKU: "sku-1", Name: "item", Quantity: 0, UnitPrice: 10}}, now)
		if !errors.Is(err, ErrInvalidQuantity) {
			t.Fatalf("err = %v, want %v", err, ErrInvalidQuantity)
		}
	})

	t.Run("invalid_item_price", func(t *testing.T) {
		_, err := New("customer-1", []Item{{SKU: "sku-1", Name: "item", Quantity: 1, UnitPrice: -1}}, now)
		if !errors.Is(err, ErrInvalidUnitPrice) {
			t.Fatalf("err = %v, want %v", err, ErrInvalidUnitPrice)
		}
	})
}

func TestOrderUpdateStatus(t *testing.T) {
	now := time.Date(2026, 3, 29, 15, 0, 0, 0, time.UTC)
	later := now.Add(2 * time.Minute)

	entity, err := New("customer-1", []Item{{SKU: "sku-1", Name: "item", Quantity: 1, UnitPrice: 20}}, now)
	if err != nil {
		t.Fatalf("unexpected setup error: %v", err)
	}

	t.Run("valid_transition", func(t *testing.T) {
		err := entity.UpdateStatus(StatusProcessing, later)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if entity.Status != StatusProcessing {
			t.Fatalf("status = %q, want %q", entity.Status, StatusProcessing)
		}
		if !entity.UpdatedAt.Equal(later) {
			t.Fatalf("updated_at not changed")
		}
	})

	t.Run("invalid_transition", func(t *testing.T) {
		err := entity.UpdateStatus(StatusDelivered, later.Add(time.Minute))
		if !errors.Is(err, ErrInvalidTransition) {
			t.Fatalf("err = %v, want %v", err, ErrInvalidTransition)
		}
	})

	t.Run("invalid_target_status", func(t *testing.T) {
		err := entity.UpdateStatus(Status("invalid"), later.Add(2*time.Minute))
		if !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("err = %v, want %v", err, ErrInvalidStatus)
		}
	})
}
