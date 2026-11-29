// Package store defines the storage boundary. Resolvers depend only on the
// Store interface. Implementations live in subpackages such as store/memory.
package store

import (
	"context"

	"github.com/codinci/customerorders/internal/domain"
)

// Store is the persistence API used by the GraphQL layer.
//
// Implementations must be safe for concurrent use. They must return copies of
// stored values, never pointers into their internal state.
type Store interface {
	// CreateCustomer stores a new customer and returns it with its ID set.
	CreateCustomer(ctx context.Context, name, phoneNumber string) (domain.Customer, error)

	// PlaceOrder stores a new order for an existing customer. It returns an
	// error wrapping domain.ErrNotFound if the customer does not exist, and
	// stores nothing in that case.
	PlaceOrder(ctx context.Context, in domain.PlaceOrderInput) (domain.Order, error)

	// ListCustomers returns every customer. It returns an empty slice, not nil,
	// when there are none.
	ListCustomers(ctx context.Context) ([]domain.Customer, error)

	// ListOrders returns the orders for customerID. An empty customerID returns
	// every order. It returns an empty slice, not nil, when there are none.
	ListOrders(ctx context.Context, customerID string) ([]domain.Order, error)
}
