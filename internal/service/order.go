package service

import (
	"context"
	"strings"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// PayInput holds the card details given to pay a cart. They are checked and then
// forgotten: never stored, never logged.
type PayInput struct {
	CardNumber string
	ExpMonth   int
	ExpYear    int
	CVC        string
}

// OrderService implements the use cases around orders.
type OrderService struct {
	orders domain.OrderRepository
	carts  domain.CartRepository
	tx     domain.Transactor
	now    func() time.Time // time.Now, replaced in tests so card expiry is testable
}

// NewOrderService builds an OrderService from its repositories and a transactor.
func NewOrderService(orders domain.OrderRepository, carts domain.CartRepository, tx domain.Transactor) *OrderService {
	return &OrderService{orders: orders, carts: carts, tx: tx, now: time.Now}
}

// Pay pays the cart of a user: it checks the card, then, in ONE transaction,
// creates a "payé" order from a snapshot of the cart lines, empties the cart and
// gives it a new BSK- id. If any step fails, nothing is kept. The card details are
// only checked, never stored or logged.
func (s *OrderService) Pay(ctx context.Context, userID int64, in PayInput) (domain.Order, error) {
	if err := domain.ValidateCard(in.CardNumber, in.ExpMonth, in.ExpYear, in.CVC, s.now()); err != nil {
		return domain.Order{}, err
	}

	var order domain.Order
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		// This ctx carries the transaction: every repository call below must use it.
		cart, err := s.carts.GetOrCreate(ctx, userID)
		if err != nil {
			return err
		}
		cart, err = s.carts.WithItems(ctx, cart.ID)
		if err != nil {
			return err
		}
		if len(cart.Items) == 0 {
			return invalidInput("the cart is empty")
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
			UserID:    userID,
			BasketID:  &cart.BusinessID,
			Status:    domain.StatusPaid,
			ChangedBy: userID,
			Items:     items,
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
		return domain.Order{}, err
	}
	return order, nil
}

// ListMine returns the orders of a user, newest first, without their lines.
func (s *OrderService) ListMine(ctx context.Context, userID int64) ([]domain.Order, error) {
	return s.orders.ListForUser(ctx, userID)
}

// GetOrder returns an order with its lines and history. A client can only see
// their own orders; an administrator can see any.
func (s *OrderService) GetOrder(ctx context.Context, actor domain.User, businessID string) (domain.Order, error) {
	id := strings.ToUpper(strings.TrimSpace(businessID))
	order, err := s.orders.FindByBusinessID(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	if actor.Role != domain.RoleAdmin && order.UserID != actor.ID {
		return domain.Order{}, domain.ErrNotFound
	}
	return order, nil
}

// ChangeStatus moves an order to a new status (administrators only, enforced by the route).
func (s *OrderService) ChangeStatus(ctx context.Context, admin domain.User, businessID string, to domain.Status, reason string) (domain.Order, error) {
	order, err := s.orders.FindByBusinessID(ctx, strings.ToUpper(strings.TrimSpace(businessID)))
	if err != nil {
		return domain.Order{}, err
	}

	if err := domain.ValidateStatusChange(order.Status, to, reason); err != nil {
		return domain.Order{}, err
	}

	// "from" makes the update fail with ErrConflict if another admin changed the order first.
	return s.orders.UpdateStatus(ctx, order.ID, order.Status, to, reason, admin.ID)
}
