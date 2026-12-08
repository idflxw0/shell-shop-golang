package payment

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/stripe/stripe-go/v86"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// testCards maps Stripe's documented test card numbers to the test payment methods that stand for them.
// Stripe does not accept raw card numbers on its API unless support enables it, so the number typed by the
// customer only selects the test payment method; it is never sent to Stripe.
var testCards = map[string]string{
	"4242424242424242": "pm_card_visa",
	"4000056655665556": "pm_card_visa_debit",
	"5555555555554444": "pm_card_mastercard",
	"378282246310005":  "pm_card_amex",
	"6011111111111117": "pm_card_discover",
	// Cards that Stripe declines on purpose.
	"4000000000000002": "pm_card_chargeDeclined",
	"4000000000009995": "pm_card_chargeDeclinedInsufficientFunds",
	"4000000000000069": "pm_card_chargeDeclinedExpiredCard",
	"4000000000000127": "pm_card_chargeDeclinedIncorrectCvc",
}

// Stripe takes payments in Stripe's test mode with stripe-go.
type Stripe struct {
	client *stripe.Client
}

// NewStripe builds a Stripe gateway. Only a test key (sk_test_...) is accepted, so this program can never take real money.
// Options are for tests (a fake Stripe server).
func NewStripe(secretKey string, opts ...stripe.ClientOption) (*Stripe, error) {
	if !strings.HasPrefix(secretKey, "sk_test_") {
		return nil, errors.New("STRIPE_SECRET_KEY must be a Stripe test key (sk_test_...)")
	}
	return &Stripe{client: stripe.NewClient(secretKey, opts...)}, nil
}

// Charge creates and confirms a PaymentIntent in euros with the test payment method of the card.
func (s *Stripe) Charge(ctx context.Context, c domain.Charge) (string, error) {
	method, ok := testCards[normalizeCard(c.CardNumber)]
	if !ok {
		return "", fmt.Errorf("%w: Stripe test mode only accepts Stripe test cards, for example 4242 4242 4242 4242", domain.ErrInvalidInput)
	}

	pi, err := s.client.V1PaymentIntents.Create(ctx, &stripe.PaymentIntentCreateParams{
		Amount:             stripe.Int64(c.AmountCents),
		Currency:           stripe.String("eur"),
		PaymentMethod:      stripe.String(method),
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		Confirm:            stripe.Bool(true),
		Description:        stripe.String("Shell Shop basket " + c.BasketID),
		Metadata:           map[string]string{"basket_id": c.BasketID, "user_id": strconv.FormatInt(c.UserID, 10)},
	})
	if err != nil {
		return "", paymentError(err)
	}
	if pi.Status != stripe.PaymentIntentStatusSucceeded {
		return "", fmt.Errorf("%w: the payment was not completed (%s)", domain.ErrPaymentDeclined, pi.Status)
	}
	return pi.ID, nil
}

// Refund gives a payment back.
func (s *Stripe) Refund(ctx context.Context, reference string) error {
	_, err := s.client.V1Refunds.Create(ctx, &stripe.RefundCreateParams{PaymentIntent: stripe.String(reference)})
	return err
}

// normalizeCard removes the spaces and dashes people type in a card number.
func normalizeCard(number string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(number)
}

// paymentError separates a card the bank refuses (shown to the customer) from a failure of the service (logged).
func paymentError(err error) error {
	var se *stripe.Error
	if errors.As(err, &se) && se.Type == stripe.ErrorTypeCard {
		return fmt.Errorf("%w: %s", domain.ErrPaymentDeclined, se.Msg)
	}
	log.Printf("stripe: %v", err)
	return domain.ErrPaymentUnavailable
}
