package domain

import (
	"fmt"
	"strings"
)

// ValidateNewCustomer checks the input for CreateCustomer. The name must be
// non-empty after trimming whitespace.
func ValidateNewCustomer(name, phoneNumber string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: customer name must not be empty", ErrValidation)
	}

	return nil
}

// Validate checks the input for PlaceOrder. Quantity must be greater than
// zero, and price must not be negative.
func (in PlaceOrderInput) Validate() error {
	if in.Quantity <= 0 {
		return fmt.Errorf("%w: quantity must be greater than zero", ErrValidation)
	}

	if in.Price.IsNegative() {
		return fmt.Errorf("%w: price must not be negative", ErrValidation)
	}

	return nil
}
