// Package storetest holds the behaviour tests every store.Store implementation
// must pass. Each implementation calls RunStoreTests from its own test file.
package storetest

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/codinci/customerorders/internal/domain"
	"github.com/codinci/customerorders/internal/store"
)

// RunStoreTests runs the shared suite against the store returned by newStore.
// newStore is called once per subtest, so each subtest starts empty.
func RunStoreTests(t *testing.T, newStore func() store.Store) {
	t.Helper()

	t.Run("ListCustomersEmptyIsNotNil", func(t *testing.T) {
		s := newStore()
		got, err := s.ListCustomers(context.Background())
		if err != nil {
			t.Fatalf("ListCustomers: %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("ListCustomers on empty store = %#v, want empty non-nil slice", got)
		}
	})

	t.Run("CreateCustomerThenList", func(t *testing.T) {
		s := newStore()
		ctx := context.Background()

		created, err := s.CreateCustomer(ctx, "Ada Lovelace", "+15550100")
		if err != nil {
			t.Fatalf("CreateCustomer: %v", err)
		}
		if id, err := uuid.Parse(created.ID); err != nil || id.Version() != 7 {
			t.Fatalf("customer ID %q is not a UUIDv7 (err=%v)", created.ID, err)
		}
		if created.Name != "Ada Lovelace" || created.PhoneNumber != "+15550100" {
			t.Fatalf("CreateCustomer returned %+v, want the input name and phone", created)
		}

		got, err := s.ListCustomers(ctx)
		if err != nil {
			t.Fatalf("ListCustomers: %v", err)
		}
		if len(got) != 1 || got[0] != created {
			t.Fatalf("ListCustomers = %+v, want [%+v]", got, created)
		}
	})

	t.Run("PlaceOrderUnknownCustomerIsNotFound", func(t *testing.T) {
		s := newStore()
		ctx := context.Background()

		_, err := s.PlaceOrder(ctx, domain.PlaceOrderInput{
			CustomerID: uuid.NewString(),
			Product:    "Widget",
			Quantity:   1,
			Price:      decimal.RequireFromString("5.00"),
		})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("PlaceOrder for unknown customer: got %v, want an error wrapping domain.ErrNotFound", err)
		}

		orders, err := s.ListOrders(ctx, "")
		if err != nil {
			t.Fatalf("ListOrders: %v", err)
		}
		if len(orders) != 0 {
			t.Fatalf("a failed PlaceOrder stored %d orders, want 0", len(orders))
		}
	})

	t.Run("PlaceOrderThenListOrdersFiltersByCustomer", func(t *testing.T) {
		s := newStore()
		ctx := context.Background()

		ada, err := s.CreateCustomer(ctx, "Ada Lovelace", "+15550100")
		if err != nil {
			t.Fatalf("CreateCustomer(ada): %v", err)
		}
		grace, err := s.CreateCustomer(ctx, "Grace Hopper", "+15550199")
		if err != nil {
			t.Fatalf("CreateCustomer(grace): %v", err)
		}

		order, err := s.PlaceOrder(ctx, domain.PlaceOrderInput{
			CustomerID: ada.ID,
			Product:    "Widget",
			Quantity:   3,
			Price:      decimal.RequireFromString("19.99"),
		})
		if err != nil {
			t.Fatalf("PlaceOrder: %v", err)
		}
		if order.CustomerID != ada.ID || order.Product != "Widget" || order.Quantity != 3 {
			t.Fatalf("PlaceOrder returned %+v, want the input fields", order)
		}
		if !order.Price.Equal(decimal.RequireFromString("19.99")) {
			t.Fatalf("PlaceOrder price = %s, want 19.99", order.Price)
		}
		if order.CreatedAt.IsZero() {
			t.Fatalf("PlaceOrder did not set CreatedAt")
		}
		if id, err := uuid.Parse(order.ID); err != nil || id.Version() != 7 {
			t.Fatalf("order ID %q is not a UUIDv7 (err=%v)", order.ID, err)
		}

		all, err := s.ListOrders(ctx, "")
		if err != nil {
			t.Fatalf("ListOrders(all): %v", err)
		}
		if len(all) != 1 || all[0].ID != order.ID {
			t.Fatalf("ListOrders(all) = %+v, want only the placed order", all)
		}

		forAda, err := s.ListOrders(ctx, ada.ID)
		if err != nil {
			t.Fatalf("ListOrders(ada): %v", err)
		}
		if len(forAda) != 1 || forAda[0].ID != order.ID {
			t.Fatalf("ListOrders(ada) = %+v, want the placed order", forAda)
		}

		forGrace, err := s.ListOrders(ctx, grace.ID)
		if err != nil {
			t.Fatalf("ListOrders(grace): %v", err)
		}
		if forGrace == nil || len(forGrace) != 0 {
			t.Fatalf("ListOrders(grace) = %#v, want empty non-nil slice", forGrace)
		}
	})
}
