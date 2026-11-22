package domain

import "time"

// Cart is the basket of a user. There is one active cart per user, and its
// business ID changes after every payment.
type Cart struct {
	ID         int64
	UserID     int64
	BusinessID string // BSK-XXXXXX
	UpdatedAt  time.Time
	Items      []CartItem
}

// CartItem is one line of a cart, with the product data needed to display and price it.
type CartItem struct {
	ProductID         int64
	ProductBusinessID string
	Name              string
	UnitHTCents       int64
	UnitTTCCents      int64
	Qty               int
}

// LineTTC returns the TTC total of the line.
func (i CartItem) LineTTC() int64 {
	return i.UnitTTCCents * int64(i.Qty)
}

// TotalTTC returns the TTC total of the cart. Shipping is always free.
func (c Cart) TotalTTC() int64 {
	var total int64
	for _, item := range c.Items {
		total += item.LineTTC()
	}
	return total
}
