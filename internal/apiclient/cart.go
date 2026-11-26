package apiclient

import (
	"context"
	"strconv"
)

// CartItem is one line of the cart. Prices are in cents and computed by the server.
type CartItem struct {
	ProductID    int64  `json:"product_id"`
	BusinessID   string `json:"business_id"`
	Name         string `json:"name"`
	UnitTTCCents int64  `json:"unit_ttc_cents"`
	Qty          int    `json:"qty"`
	LineTTCCents int64  `json:"line_ttc_cents"`
}

// Cart is the basket of the logged-in user.
type Cart struct {
	BusinessID    string     `json:"business_id"`
	Items         []CartItem `json:"items"`
	TotalTTCCents int64      `json:"total_ttc_cents"`
}

func cartItemPath(productID int64) string {
	return "/cart/items/" + strconv.FormatInt(productID, 10)
}

// GetCart returns the cart, which the server creates empty if the user has none.
func (c *Client) GetCart(ctx context.Context) (Cart, error) {
	var cart Cart
	if err := c.do(ctx, "GET", "/cart", nil, &cart); err != nil {
		return Cart{}, err
	}
	return cart, nil
}

// AddCartItem adds qty units of a product (by its internal id) and returns the updated cart.
func (c *Client) AddCartItem(ctx context.Context, productID int64, qty int) (Cart, error) {
	body := map[string]int64{"product_id": productID, "qty": int64(qty)}
	var cart Cart
	if err := c.do(ctx, "POST", "/cart/items", body, &cart); err != nil {
		return Cart{}, err
	}
	return cart, nil
}

// SetCartItemQty sets the quantity of a line (0 or less removes it) and returns the updated cart.
func (c *Client) SetCartItemQty(ctx context.Context, productID int64, qty int) (Cart, error) {
	var cart Cart
	if err := c.do(ctx, "PATCH", cartItemPath(productID), map[string]int{"qty": qty}, &cart); err != nil {
		return Cart{}, err
	}
	return cart, nil
}

// RemoveCartItem removes a line and returns the updated cart.
func (c *Client) RemoveCartItem(ctx context.Context, productID int64) (Cart, error) {
	var cart Cart
	if err := c.do(ctx, "DELETE", cartItemPath(productID), nil, &cart); err != nil {
		return Cart{}, err
	}
	return cart, nil
}
