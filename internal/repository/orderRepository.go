package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/id"
)

// OrderRepo reads and writes the orders, order_items and order_status_history tables.
type OrderRepo struct {
	db *sql.DB
}

// NewOrderRepo returns an OrderRepo that uses the given connection.
func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

const orderColumns = `id, business_id, user_id, basket_id, payment_ref, status, cancel_reason, total_ttc_cents, created_at`

func scanOrder(row rowScanner) (domain.Order, error) {
	var o domain.Order
	err := row.Scan(&o.ID, &o.BusinessID, &o.UserID, &o.BasketID, &o.PaymentRef, &o.Status, &o.CancelReason, &o.TotalTTCCents, &o.CreatedAt)
	return o, err
}

// nullIfEmpty turns a blank string into SQL NULL.
func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}

// Create stores an order, its lines and its first history entry in one
// transaction (the caller's, if the context carries one). The CMD- business ID
// is generated here; on a collision a new one is drawn.
func (r *OrderRepo) Create(ctx context.Context, n domain.NewOrder) (domain.Order, error) {
	if err := n.Validate(); err != nil {
		return domain.Order{}, err
	}

	var created domain.Order
	err := runInTx(ctx, r.db, func(q DBTX) error {
		// ON CONFLICT DO NOTHING (and not an error) matters inside a caller's
		// transaction: a failed statement would abort the whole transaction,
		// so a collision is reported as "no row returned" and retried.
		const insertOrder = `
			INSERT INTO orders (business_id, user_id, basket_id, payment_ref, status, total_ttc_cents)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (business_id) DO NOTHING
			RETURNING ` + orderColumns

		var order domain.Order
		inserted := false
		for attempt := 0; attempt < maxIDAttempts && !inserted; attempt++ {
			o, err := scanOrder(q.QueryRowContext(ctx, insertOrder,
				id.NewOrder(), n.UserID, n.BasketID, n.PaymentRef, string(n.Status), n.TotalTTC()))
			switch {
			case errors.Is(err, sql.ErrNoRows):
				continue // the generated id already exists
			case err != nil:
				return err
			}
			order, inserted = o, true
		}
		if !inserted {
			return errors.New("could not generate a unique order id")
		}

		for _, it := range n.Items {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO order_items (order_id, product_id, name_snapshot, unit_ht_cents, unit_ttc_cents, qty)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				order.ID, it.ProductID, it.NameSnapshot, it.UnitHTCents, it.UnitTTCCents, it.Qty); err != nil {
				return err
			}
		}

		if _, err := q.ExecContext(ctx, `
			INSERT INTO order_status_history (order_id, from_status, to_status, reason, changed_by)
			VALUES ($1, NULL, $2, NULL, $3)`, order.ID, string(n.Status), n.ChangedBy); err != nil {
			return err
		}

		loaded, err := r.load(ctx, q, `id = $1`, order.ID)
		if err != nil {
			return err
		}
		created = loaded
		return nil
	})
	if err != nil {
		return domain.Order{}, err
	}
	return created, nil
}

// FindByBusinessID returns an order with its lines and history.
func (r *OrderRepo) FindByBusinessID(ctx context.Context, businessID string) (domain.Order, error) {
	return r.load(ctx, conn(ctx, r.db), `business_id = $1`, businessID)
}

// load reads one order, selected by a WHERE condition on a single argument, with its lines and history.
func (r *OrderRepo) load(ctx context.Context, q DBTX, where string, arg any) (domain.Order, error) {
	o, err := scanOrder(q.QueryRowContext(ctx, `SELECT `+orderColumns+` FROM orders WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}

	items, err := q.QueryContext(ctx, `
		SELECT id, product_id, name_snapshot, unit_ht_cents, unit_ttc_cents, qty
		FROM order_items WHERE order_id = $1 ORDER BY id`, o.ID)
	if err != nil {
		return domain.Order{}, err
	}
	defer items.Close()
	for items.Next() {
		var it domain.OrderItem
		if err := items.Scan(&it.ID, &it.ProductID, &it.NameSnapshot, &it.UnitHTCents, &it.UnitTTCCents, &it.Qty); err != nil {
			return domain.Order{}, err
		}
		o.Items = append(o.Items, it)
	}
	if err := items.Err(); err != nil {
		return domain.Order{}, err
	}

	history, err := q.QueryContext(ctx, `
		SELECT from_status, to_status, reason, changed_by, changed_at
		FROM order_status_history WHERE order_id = $1 ORDER BY id`, o.ID)
	if err != nil {
		return domain.Order{}, err
	}
	defer history.Close()
	for history.Next() {
		var h domain.StatusChange
		if err := history.Scan(&h.From, &h.To, &h.Reason, &h.ChangedBy, &h.ChangedAt); err != nil {
			return domain.Order{}, err
		}
		o.History = append(o.History, h)
	}
	return o, history.Err()
}

// ListForUser returns the orders of a user, newest first, without lines or history.
func (r *OrderRepo) ListForUser(ctx context.Context, userID int64) ([]domain.Order, error) {
	return r.ListAll(ctx, &userID)
}

// ListAll returns the orders of everybody, or of one user when userID is not nil, newest first, without lines or history.
func (r *OrderRepo) ListAll(ctx context.Context, userID *int64) ([]domain.Order, error) {
	// A nil pointer is sent as NULL, which disables the filter.
	rows, err := conn(ctx, r.db).QueryContext(ctx,
		`SELECT `+orderColumns+` FROM orders WHERE $1::bigint IS NULL OR user_id = $1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// UpdateStatus moves an order from one status to another and records it in the history.
func (r *OrderRepo) UpdateStatus(ctx context.Context, orderID int64, from, to domain.Status, reason string, changedBy int64) (domain.Order, error) {
	if err := domain.ValidateStatusChange(from, to, reason); err != nil {
		return domain.Order{}, err
	}

	var updated domain.Order
	err := runInTx(ctx, r.db, func(q DBTX) error {
		// The status is re-checked in the UPDATE itself (WHERE status = from),
		// so two administrators cannot both apply a change to the same state.
		var cancelReason any
		if to == domain.StatusCancelled {
			cancelReason = nullIfEmpty(reason)
		}
		res, err := q.ExecContext(ctx, `
			UPDATE orders SET status = $3, cancel_reason = $4
			WHERE id = $1 AND status = $2`, orderID, string(from), string(to), cancelReason)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			var exists bool
			if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM orders WHERE id = $1)`, orderID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return domain.ErrNotFound
			}
			return domain.ErrConflict
		}

		if _, err := q.ExecContext(ctx, `
			INSERT INTO order_status_history (order_id, from_status, to_status, reason, changed_by)
			VALUES ($1, $2, $3, $4, $5)`, orderID, string(from), string(to), nullIfEmpty(reason), changedBy); err != nil {
			return err
		}

		updated, err = r.load(ctx, q, `id = $1`, orderID)
		return err
	})
	if err != nil {
		return domain.Order{}, err
	}
	return updated, nil
}

var _ domain.OrderRepository = (*OrderRepo)(nil)
