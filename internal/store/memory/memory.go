// Package memory implements store.Store with in-memory slices. It is lost when
// the process exits, which is fine for Phase 1. Phase 3 adds a SQL Server store.
package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/codinci/customerorders/internal/domain"
	"github.com/codinci/customerorders/internal/store"
)

// Store keeps customers and orders in slices guarded by one RWMutex.
// Methods return copies, so callers never hold pointers into the slices.
type Store struct {
	mu        sync.RWMutex
	customers []domain.Customer
	orders    []domain.Order
}

var _ store.Store = (*Store)(nil)

// New returns an empty in-memory store.
func New() *Store {
	return &Store{}
}

// CreateCustomer stores a customer with a new UUIDv7 ID.
func (s *Store) CreateCustomer(ctx context.Context, name, phoneNumber string) (domain.Customer, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return domain.Customer{}, fmt.Errorf("generate customer ID: %w", err)
	}

	customer := domain.Customer{
		ID:          id.String(),
		Name:        name,
		PhoneNumber: phoneNumber,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.customers = append(s.customers, customer)

	return customer, nil
}

// PlaceOrder stores an order for an existing customer. It does not validate
// the input; callers run in.Validate() first.
func (s *Store) PlaceOrder(ctx context.Context, in domain.PlaceOrderInput) (domain.Order, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return domain.Order{}, fmt.Errorf("generate order ID: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.customerExistsLocked(in.CustomerID) {
		return domain.Order{}, fmt.Errorf("customer %s: %w", in.CustomerID, domain.ErrNotFound)
	}

	order := domain.Order{
		ID:         id.String(),
		CustomerID: in.CustomerID,
		Product:    in.Product,
		Quantity:   in.Quantity,
		Price:      in.Price,
		CreatedAt:  time.Now().UTC(),
	}
	s.orders = append(s.orders, order)

	return order, nil
}

// ListCustomers returns a copy of every stored customer.
func (s *Store) ListCustomers(ctx context.Context) ([]domain.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]domain.Customer, len(s.customers))
	copy(out, s.customers)
	return out, nil
}

// ListOrders returns copies of the orders for customerID, or all orders when
// customerID is empty.
func (s *Store) ListOrders(ctx context.Context, customerID string) ([]domain.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]domain.Order, 0, len(s.orders))
	for _, order := range s.orders {
		if customerID == "" || order.CustomerID == customerID {
			out = append(out, order)
		}
	}
	return out, nil
}

// customerExistsLocked reports whether id is a stored customer. The caller must hold mu.
func (s *Store) customerExistsLocked(id string) bool {
	for _, c := range s.customers {
		if c.ID == id {
			return true
		}
	}
	return false
}
