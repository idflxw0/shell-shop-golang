package apiclient

import (
	"context"
	"net/url"
	"time"
)

// Order statuses, as the server sends them.
const (
	StatusPending   = "en attente"
	StatusPaid      = "payé"
	StatusShipping  = "en cours de livraison"
	StatusDelivered = "livré"
	StatusCancelled = "annulé"
)

// Card holds payment card details. They are only sent, never stored.
type Card struct {
	Number   string `json:"card_number"`
	ExpMonth int    `json:"exp_month"`
	ExpYear  int    `json:"exp_year"`
	CVC      string `json:"cvc"`
}

// String hides the card, so printing or logging a Card by accident does not leak it.
func (c Card) String() string {
	last4 := ""
	if len(c.Number) >= 4 {
		last4 = c.Number[len(c.Number)-4:]
	}
	return "card ending " + last4
}

// OrderItem is one line of an order, frozen at purchase time.
type OrderItem struct {
	NameSnapshot string `json:"name_snapshot"`
	UnitHTCents  int64  `json:"unit_ht_cents"`
	UnitTTCCents int64  `json:"unit_ttc_cents"`
	Qty          int    `json:"qty"`
}

// StatusChange is one entry of the history of an order; From is nil for its creation.
type StatusChange struct {
	From      *string   `json:"from"`
	To        string    `json:"to"`
	Reason    *string   `json:"reason"`
	ChangedBy int64     `json:"changed_by"`
	ChangedAt time.Time `json:"changed_at"`
}

// Order is a purchase with its lines and its history.
type Order struct {
	BusinessID    string         `json:"business_id"`
	BasketID      *string        `json:"basket_id"`
	PaymentRef    *string        `json:"payment_ref"`
	UserID        int64          `json:"user_id"`
	Status        string         `json:"status"`
	CancelReason  *string        `json:"cancel_reason"`
	TotalTTCCents int64          `json:"total_ttc_cents"`
	CreatedAt     time.Time      `json:"created_at"`
	Items         []OrderItem    `json:"items"`
	History       []StatusChange `json:"history"`
}

// OrderSummary is a line of the list of orders.
type OrderSummary struct {
	BusinessID    string    `json:"business_id"`
	UserID        int64     `json:"user_id"`
	Status        string    `json:"status"`
	TotalTTCCents int64     `json:"total_ttc_cents"`
	CreatedAt     time.Time `json:"created_at"`
}

// Pay pays the cart: the server creates a paid order, empties the cart and gives it a new id.
func (c *Client) Pay(ctx context.Context, card Card) (Order, error) {
	var order Order
	if err := c.do(ctx, "POST", "/cart/pay", card, &order); err != nil {
		return Order{}, err
	}
	return order, nil
}

// ListOrders returns the orders of the logged-in user, newest first.
func (c *Client) ListOrders(ctx context.Context) ([]OrderSummary, error) {
	var res struct {
		Orders []OrderSummary `json:"orders"`
	}
	if err := c.do(ctx, "GET", "/orders", nil, &res); err != nil {
		return nil, err
	}
	return res.Orders, nil
}

// GetOrder returns an order by its CMD- id. A client only sees their own orders; an admin sees any.
func (c *Client) GetOrder(ctx context.Context, businessID string) (Order, error) {
	var order Order
	if err := c.do(ctx, "GET", "/orders/"+url.PathEscape(businessID), nil, &order); err != nil {
		return Order{}, err
	}
	return order, nil
}
