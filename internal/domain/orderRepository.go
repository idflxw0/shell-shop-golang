package domain

import "context"

// OrderRepository defines the storage operations for orders.
type OrderRepository interface {
	// Create stores an order with its lines and a first history entry (from nil to the initial
	// status), generating its CMD- business ID, and returns it as stored. The order is validated first.
	// If the context carries a transaction (see Transactor), the writes join it.
	Create(ctx context.Context, n NewOrder) (Order, error)

	// FindByBusinessID returns an order with its lines and history. It returns ErrNotFound if there is none.
	FindByBusinessID(ctx context.Context, businessID string) (Order, error)

	// ListForUser returns the orders of a user, newest first, without lines or history.
	ListForUser(ctx context.Context, userID int64) ([]Order, error)

	// ListAll returns the orders of everybody, newest first, without lines or history.
	// With a user id, only the orders of that user.
	ListAll(ctx context.Context, userID *int64) ([]Order, error)

	// UpdateStatus moves an order from one status to another and records the change in its history.
	// The change is validated with ValidateStatusChange. It returns ErrNotFound if the order does not exist,
	// and ErrConflict if its status is no longer 'from' (someone else changed it first).
	// It returns the updated order with its lines and history.
	UpdateStatus(ctx context.Context, orderID int64, from, to Status, reason string, changedBy int64) (Order, error)
}
