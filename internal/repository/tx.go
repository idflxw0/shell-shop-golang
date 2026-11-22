package repository

import (
	"context"
	"database/sql"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// DBTX is what both *sql.DB and *sql.Tx provide, so the same query code runs
// inside or outside a transaction.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// txKey is the context key under which the current transaction travels.
type txKey struct{}

func txFrom(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	return tx, ok
}

// conn returns the transaction carried by ctx, or db if there is none. A
// repository that calls it joins the transaction of its caller.
func conn(ctx context.Context, db *sql.DB) DBTX {
	if tx, ok := txFrom(ctx); ok {
		return tx
	}
	return db
}

// runInTx runs fn in the transaction of ctx, or, if there is none, in a new
// transaction that commits when fn succeeds and rolls back when it fails.
func runInTx(ctx context.Context, db *sql.DB, fn func(q DBTX) error) error {
	if tx, ok := txFrom(ctx); ok {
		return fn(tx)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // a no-op after a successful Commit

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Transactor implements domain.Transactor on top of a *sql.DB.
type Transactor struct {
	db *sql.DB
}

// NewTransactor returns a Transactor that uses the given connection.
func NewTransactor(db *sql.DB) *Transactor {
	return &Transactor{db: db}
}

// WithinTx runs fn in a transaction. If the context already carries one, fn simply joins it.
func (t *Transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := txFrom(ctx); ok {
		return fn(ctx)
	}
	return runInTx(ctx, t.db, func(q DBTX) error {
		return fn(context.WithValue(ctx, txKey{}, q.(*sql.Tx)))
	})
}

var _ domain.Transactor = (*Transactor)(nil)
