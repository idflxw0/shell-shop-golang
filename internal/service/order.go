package service

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// payTimeout bounds a payment once it has started.
const payTimeout = 30 * time.Second

// PayInput holds the card details given to pay a cart. They are never stored or logged.
type PayInput struct {
	CardNumber string
	ExpMonth   int
	ExpYear    int
	CVC        string
}

// OrderService implements the use cases of a customer around orders.
type OrderService struct {
	orders domain.OrderRepository
	carts  domain.CartRepository
	tx     domain.Transactor
	pay    domain.PaymentGateway
	now    func() time.Time // replaced in tests so card expiry is testable
}

// NewOrderService builds an OrderService from its repositories, a transactor and the payment gateway.
func NewOrderService(orders domain.OrderRepository, carts domain.CartRepository, tx domain.Transactor, pay domain.PaymentGateway) *OrderService {
	return &OrderService{orders: orders, carts: carts, tx: tx, pay: pay, now: time.Now}
}

// normalizeBusinessID makes an id typed by a user comparable: no spaces, upper case.
func normalizeBusinessID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}

// Pay pays the cart of a user: it checks the card, then, in ONE transaction, locks the cart, charges
// the card through the payment gateway, creates a "payé" order from a snapshot of the cart lines, empties the cart and
// gives it a new BSK- id. If the card is declined, or any step fails, nothing is kept (and a payment
// already taken is refunded). The card details are only checked and passed on, never stored or logged.
func (s *OrderService) Pay(ctx context.Context, userID int64, in PayInput) (domain.Order, error) {
	if err := domain.ValidateCard(in.CardNumber, in.ExpMonth, in.ExpYear, in.CVC, s.now()); err != nil {
		return domain.Order{}, err
	}

	// Once the money is taken the work must be finished, even if the client hangs up.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), payTimeout)
	defer cancel()

	var order domain.Order
	var charged string // the payment reference, once the money is taken
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		// This ctx carries the transaction: every repository call below must use it.
		cart, err := s.carts.GetOrCreate(ctx, userID)
		if err != nil {
			return err
		}
		// Two payments of one cart must not both charge: the second waits here, then finds it empty.
		if err := s.carts.Lock(ctx, cart.ID); err != nil {
			return err
		}
		cart, err = s.carts.WithItems(ctx, cart.ID)
		if err != nil {
			return err
		}
		if len(cart.Items) == 0 {
			return invalidInput("the cart is empty")
		}

		// Take the money first: a declined card stops here and nothing is written.
		reference, err := s.pay.Charge(ctx, domain.Charge{
			CardNumber: in.CardNumber, AmountCents: cart.TotalTTC(), BasketID: cart.BusinessID, UserID: userID,
		})
		if err != nil {
			return err
		}
		charged = reference
		var paymentRef *string
		if reference != "" {
			paymentRef = &reference
		}

		// The snapshot: what was bought, at today's name and prices.
		items := make([]domain.NewOrderItem, 0, len(cart.Items))
		for _, it := range cart.Items {
			items = append(items, domain.NewOrderItem{
				ProductID:    it.ProductID,
				NameSnapshot: it.Name,
				UnitHTCents:  it.UnitHTCents,
				UnitTTCCents: it.UnitTTCCents,
				Qty:          it.Qty,
			})
		}

		// "=" and not ":=": the order must be stored in the variable declared outside the closure.
		order, err = s.orders.Create(ctx, domain.NewOrder{
			UserID:     userID,
			BasketID:   &cart.BusinessID,
			PaymentRef: paymentRef,
			Status:     domain.StatusPaid,
			ChangedBy:  userID,
			Items:      items,
		})
		if err != nil {
			return err
		}

		if err := s.carts.Clear(ctx, cart.ID); err != nil {
			return err
		}
		_, err = s.carts.RotateBusinessID(ctx, cart.ID)
		return err
	})
	if err != nil {
		// The money was taken but the order could not be stored: give it back.
		if charged != "" {
			// A new context: the one above may have timed out, which is why we are here.
			refundCtx, cancelRefund := context.WithTimeout(context.WithoutCancel(ctx), payTimeout)
			defer cancelRefund()
			if refundErr := s.pay.Refund(refundCtx, charged); refundErr != nil {
				log.Printf("payment %s was taken but the order failed and the refund failed: %v", charged, refundErr)
			}
		}
		return domain.Order{}, err
	}
	return order, nil
}

// ListMine returns the orders of a user, newest first, without their lines.
func (s *OrderService) ListMine(ctx context.Context, userID int64) ([]domain.Order, error) {
	return s.orders.ListForUser(ctx, userID)
}

// GetMine returns one of the user's orders. Someone else's order is reported as
// not found, so a user cannot discover which order ids exist.
func (s *OrderService) GetMine(ctx context.Context, userID int64, businessID string) (domain.Order, error) {
	order, err := s.orders.FindByBusinessID(ctx, normalizeBusinessID(businessID))
	if err != nil {
		return domain.Order{}, err
	}
	if order.UserID != userID {
		return domain.Order{}, domain.ErrNotFound
	}
	return order, nil
}
