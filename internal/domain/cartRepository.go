package domain

import "context"

// CartRepository defines the storage operations for carts.
type CartRepository interface {
	// GetOrCreate returns the cart of a user (without its items), creating it
	// with a new BSK- business ID if the user has none yet. Calling it twice returns the same cart.
	GetOrCreate(ctx context.Context, userID int64) (Cart, error)

	// Lock holds a cart until the transaction ends: another transaction that locks it waits.
	// It returns ErrNotFound if there is no such cart.
	Lock(ctx context.Context, cartID int64) error

	// WithItems returns a cart with its items, ordered by product name. It returns ErrNotFound if there is no such cart.
	WithItems(ctx context.Context, cartID int64) (Cart, error)

	// AddItem adds qty units of a product, or increases the quantity if the product is already in the cart.
	// It returns ErrNotFound if the product does not exist.
	AddItem(ctx context.Context, cartID, productID int64, qty int) error

	// SetItemQty sets the quantity of a line. A quantity of 0 or less removes the line.
	// It returns ErrNotFound if the product is not in the cart.
	SetItemQty(ctx context.Context, cartID, productID int64, qty int) error

	// RemoveItem removes a line. Removing a product that is not in the cart is not an error.
	RemoveItem(ctx context.Context, cartID, productID int64) error

	// Clear removes every line of a cart.
	Clear(ctx context.Context, cartID int64) error

	// RotateBusinessID gives the cart a new BSK- business ID, used after each payment, and returns it.
	RotateBusinessID(ctx context.Context, cartID int64) (string, error)
}
