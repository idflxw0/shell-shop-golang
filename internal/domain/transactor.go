package domain

import "context"

// Transactor runs several repository calls as one database transaction.
type Transactor interface {
	// WithinTx runs fn in a transaction: it commits if fn returns nil and rolls everything
	// back if it returns an error. The repositories join the transaction when they are called
	// with the context that fn receives.
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
