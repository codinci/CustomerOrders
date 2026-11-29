// Package domain holds the business types, sentinel errors, and validation
// rules for customer orders. It knows nothing about GraphQL or storage.
package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

// ErrNotImplemented is returned by validation rules that have not been written yet.
var ErrNotImplemented = errors.New("not implemented")

// ErrNotFound means a referenced record does not exist.
var ErrNotFound = errors.New("not found")

// ErrValidation means the caller sent input that breaks a business rule.
var ErrValidation = errors.New("validation failed")

// Customer is a person or company that places orders.
type Customer struct {
	ID          string
	Name        string
	PhoneNumber string
}

// Order is a single purchase made by a customer.
type Order struct {
	ID         string
	CustomerID string
	Product    string
	Quantity   int32
	Price      decimal.Decimal
	CreatedAt  time.Time
}

// PlaceOrderInput is what a caller provides to place an order. The store
// assigns ID and CreatedAt.
type PlaceOrderInput struct {
	CustomerID string
	Product    string
	Quantity   int32
	Price      decimal.Decimal
}
