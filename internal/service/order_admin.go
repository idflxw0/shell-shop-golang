package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// OrderAdminService implements the use cases of an administrator around orders.
// Its routes are protected by RequireAdmin, so it does not check the role itself.
type OrderAdminService struct {
	orders   domain.OrderRepository
	users    domain.UserRepository
	products domain.ProductRepository
}

// AdminOrderInput describes an order created by an administrator for a user.
type AdminOrderInput struct {
	UserID int64
	Status domain.Status // optional, "en attente" by default
	Items  []AdminOrderItem
}

// AdminOrderItem is one requested line: the price and name come from the product.
type AdminOrderItem struct {
	ProductID int64
	Qty       int
}

// NewOrderAdminService builds an OrderAdminService from its repositories.
func NewOrderAdminService(orders domain.OrderRepository, users domain.UserRepository, products domain.ProductRepository) *OrderAdminService {
	return &OrderAdminService{orders: orders, users: users, products: products}
}

// Get returns any order with its lines and history.
func (s *OrderAdminService) Get(ctx context.Context, businessID string) (domain.Order, error) {
	return s.orders.FindByBusinessID(ctx, normalizeBusinessID(businessID))
}

// List returns the orders of everybody, newest first, or of one user when userID is not nil.
func (s *OrderAdminService) List(ctx context.Context, userID *int64) ([]domain.Order, error) {
	return s.orders.ListAll(ctx, userID)
}

// ChangeStatus moves an order to a new status (administrators only, enforced by the route).
func (s *OrderAdminService) ChangeStatus(ctx context.Context, admin domain.User, businessID string, to domain.Status, reason string) (domain.Order, error) {
	order, err := s.orders.FindByBusinessID(ctx, normalizeBusinessID(businessID))
	if err != nil {
		return domain.Order{}, err
	}

	if err := domain.ValidateStatusChange(order.Status, to, reason); err != nil {
		return domain.Order{}, err
	}

	// "from" makes the update fail with ErrConflict if another admin changed the order first.
	return s.orders.UpdateStatus(ctx, order.ID, order.Status, to, reason, admin.ID)
}

// CreateForUser creates an order for a user without a cart or a payment, from the current products.
func (s *OrderAdminService) CreateForUser(ctx context.Context, admin domain.User, in AdminOrderInput) (domain.Order, error) {
	if in.Status == "" {
		in.Status = domain.StatusPending
	}
	if len(in.Items) == 0 {
		return domain.Order{}, invalidInput("an order needs at least one item")
	}

	if _, err := s.users.FindByID(ctx, in.UserID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Order{}, fmt.Errorf("user %d: %w", in.UserID, domain.ErrNotFound)
		}
		return domain.Order{}, err
	}

	ids := make([]int64, len(in.Items))
	for i, it := range in.Items {
		if it.Qty < 1 || it.Qty > maxItemQty {
			return domain.Order{}, invalidInput("qty must be between 1 and %d", maxItemQty)
		}
		ids[i] = it.ProductID
	}
	found, err := s.products.FindByIDs(ctx, ids)
	if err != nil {
		return domain.Order{}, err
	}
	byID := make(map[int64]domain.Product, len(found))
	for _, p := range found {
		byID[p.ID] = p
	}

	items := make([]domain.NewOrderItem, 0, len(in.Items))
	for _, it := range in.Items {
		p, ok := byID[it.ProductID]
		if !ok {
			return domain.Order{}, fmt.Errorf("product %d: %w", it.ProductID, domain.ErrNotFound)
		}
		items = append(items, domain.NewOrderItem{
			ProductID: p.ID, NameSnapshot: p.Name, UnitHTCents: p.PriceHTCents, UnitTTCCents: p.PriceTTCCents, Qty: it.Qty,
		})
	}

	n := domain.NewOrder{UserID: in.UserID, Status: in.Status, ChangedBy: admin.ID, Items: items}
	if err := n.Validate(); err != nil {
		return domain.Order{}, err
	}
	return s.orders.Create(ctx, n)
}
