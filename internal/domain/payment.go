package domain

import (
	"context"
	"errors"
)

var (
	// ErrPaymentDeclined is returned when the payment provider refuses the card.
	ErrPaymentDeclined = errors.New("payment declined")

	// ErrPaymentUnavailable is returned when the payment provider cannot be reached or fails.
	ErrPaymentUnavailable = errors.New("payment service unavailable")
)

// Charge is a request to take money from a card.
type Charge struct {
	CardNumber  string
	AmountCents int64
	BasketID    string // BSK- id, kept by the provider to find the payment again
	UserID      int64
}

// PaymentGateway takes a payment and can give it back. The reference it returns identifies the
// payment at the provider (empty when there is none).
type PaymentGateway interface {
	Charge(ctx context.Context, c Charge) (reference string, err error)
	Refund(ctx context.Context, reference string) error
}
