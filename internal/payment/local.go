// Package payment contains the implementations of domain.PaymentGateway.
package payment

import (
	"context"
	"fmt"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// Local accepts every payment: the card was already checked and there is no payment provider.
type Local struct{}

// Charge accepts the payment without a reference.
func (Local) Charge(context.Context, domain.Charge) (string, error) { return "", nil }

// Refund does nothing: nothing was taken.
func (Local) Refund(context.Context, string) error { return nil }

// New returns the gateway named by the PAYMENT_PROVIDER setting: "local" or "stripe".
func New(provider, stripeKey string) (domain.PaymentGateway, error) {
	switch provider {
	case "local":
		return Local{}, nil
	case "stripe":
		return NewStripe(stripeKey)
	default:
		return nil, fmt.Errorf("unknown PAYMENT_PROVIDER %q (expected local or stripe)", provider)
	}
}
