package domain_test

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/codinci/customerorders/internal/domain"
)

func TestValidateNewCustomer(t *testing.T) {
	tests := []struct {
		name     string
		custName string
		phone    string
		wantErr  bool
	}{
		{name: "valid", custName: "Ada Lovelace", phone: "+15550100", wantErr: false},
		{name: "empty name", custName: "", phone: "+15550100", wantErr: true},
		{name: "whitespace-only name", custName: "   ", phone: "+15550100", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateNewCustomer(tt.custName, tt.phone)
			checkValidation(t, err, tt.wantErr)
		})
	}
}

func TestPlaceOrderInputValidate(t *testing.T) {
	tests := []struct {
		name     string
		quantity int32
		price    string
		wantErr  bool
	}{
		{name: "valid", quantity: 3, price: "19.99", wantErr: false},
		{name: "zero price is allowed", quantity: 1, price: "0", wantErr: false},
		{name: "zero quantity", quantity: 0, price: "5.00", wantErr: true},
		{name: "negative quantity", quantity: -1, price: "5.00", wantErr: true},
		{name: "negative price", quantity: 1, price: "-0.01", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, err := decimal.NewFromString(tt.price)
			if err != nil {
				t.Fatalf("bad test price %q: %v", tt.price, err)
			}
			in := domain.PlaceOrderInput{
				CustomerID: "c-1",
				Product:    "Widget",
				Quantity:   tt.quantity,
				Price:      price,
			}
			checkValidation(t, in.Validate(), tt.wantErr)
		})
	}
}

// checkValidation fails unless err matches wantErr. A rejection must wrap
// domain.ErrValidation. A stub's ErrNotImplemented never counts as a rejection.
func checkValidation(t *testing.T, err error, wantErr bool) {
	t.Helper()
	if errors.Is(err, domain.ErrNotImplemented) {
		t.Fatalf("validation is not implemented yet")
	}
	if !wantErr {
		if err != nil {
			t.Fatalf("got error %v, want nil", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("got nil, want a validation error")
	}
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("got %v, want an error wrapping domain.ErrValidation", err)
	}
}
