package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// maxItemQty is the largest quantity of one product accepted in a single request.
const maxItemQty = 99

// CartService implements the use cases around the cart of a user.
type CartService struct {
	carts domain.CartRepository
}

// NewCartService builds a CartService from its repository.
func NewCartService(carts domain.CartRepository) *CartService {
	return &CartService{carts: carts}
}

// Get returns the cart of a user with its items, creating an empty cart if there is none.
func (s *CartService) Get(ctx context.Context, userID int64) (domain.Cart, error) {
	cart, err := s.carts.GetOrCreate(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	return s.carts.WithItems(ctx, cart.ID)
}

// AddItem adds qty units of a product (increasing the line if it exists) and returns the updated cart.
func (s *CartService) AddItem(ctx context.Context, userID, productID int64, qty int) (domain.Cart, error) {
	if qty < 1 || qty > maxItemQty {
		return domain.Cart{}, invalidInput("qty must be between 1 and %d", maxItemQty)
	}
	cart, err := s.carts.GetOrCreate(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	if err := s.carts.AddItem(ctx, cart.ID, productID, qty); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Cart{}, fmt.Errorf("product %d: %w", productID, domain.ErrNotFound)
		}
		return domain.Cart{}, err
	}
	return s.carts.WithItems(ctx, cart.ID)
}

// SetItemQty sets the quantity of a line (0 or less removes it) and returns the updated cart.
func (s *CartService) SetItemQty(ctx context.Context, userID, productID int64, qty int) (domain.Cart, error) {
	if qty > maxItemQty {
		return domain.Cart{}, invalidInput("qty must be at most %d", maxItemQty)
	}
	cart, err := s.carts.GetOrCreate(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	if err := s.carts.SetItemQty(ctx, cart.ID, productID, qty); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Cart{}, fmt.Errorf("product %d is not in the cart: %w", productID, domain.ErrNotFound)
		}
		return domain.Cart{}, err
	}
	return s.carts.WithItems(ctx, cart.ID)
}

// RemoveItem removes a line and returns the updated cart.
func (s *CartService) RemoveItem(ctx context.Context, userID, productID int64) (domain.Cart, error) {
	cart, err := s.carts.GetOrCreate(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	if err := s.carts.RemoveItem(ctx, cart.ID, productID); err != nil {
		return domain.Cart{}, err
	}
	return s.carts.WithItems(ctx, cart.ID)
}
