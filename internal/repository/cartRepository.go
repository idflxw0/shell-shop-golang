package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/id"
)

// CartRepo reads and writes the carts and cart_items tables.
type CartRepo struct {
	db *sql.DB
}

// NewCartRepo returns a CartRepo that uses the given connection.
func NewCartRepo(db *sql.DB) *CartRepo {
	return &CartRepo{db: db}
}

// GetOrCreate returns the cart of a user (without its items), creating it if needed.
func (r *CartRepo) GetOrCreate(ctx context.Context, userID int64) (domain.Cart, error) {
	// ON CONFLICT (user_id) DO NOTHING makes the insert harmless when the cart
	// exists, even if two requests race. A collision of the generated BSK- id
	// (a different constraint) is retried with a new id.
	created := false
	for attempt := 0; attempt < maxIDAttempts && !created; attempt++ {
		_, err := conn(ctx, r.db).ExecContext(ctx,
			`INSERT INTO carts (user_id, business_id) VALUES ($1, $2) ON CONFLICT (user_id) DO NOTHING`,
			userID, id.NewCart())
		if isUniqueViolation(err, "carts_business_id_key") {
			continue
		}
		if err != nil {
			return domain.Cart{}, err
		}
		created = true
	}
	if !created {
		return domain.Cart{}, errors.New("could not generate a unique cart id")
	}

	var c domain.Cart
	err := conn(ctx, r.db).QueryRowContext(ctx,
		`SELECT id, user_id, business_id, updated_at FROM carts WHERE user_id = $1`, userID,
	).Scan(&c.ID, &c.UserID, &c.BusinessID, &c.UpdatedAt)
	if err != nil {
		return domain.Cart{}, err
	}
	return c, nil
}

// Lock holds the row of a cart until the transaction ends.
func (r *CartRepo) Lock(ctx context.Context, cartID int64) error {
	var found int64
	err := conn(ctx, r.db).QueryRowContext(ctx, `SELECT id FROM carts WHERE id = $1 FOR UPDATE`, cartID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// WithItems returns a cart with its items, ordered by product name.
func (r *CartRepo) WithItems(ctx context.Context, cartID int64) (domain.Cart, error) {
	var c domain.Cart
	err := conn(ctx, r.db).QueryRowContext(ctx,
		`SELECT id, user_id, business_id, updated_at FROM carts WHERE id = $1`, cartID,
	).Scan(&c.ID, &c.UserID, &c.BusinessID, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Cart{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Cart{}, err
	}

	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT p.id, p.business_id, p.name, p.price_ht_cents, p.price_ttc_cents, ci.qty
		FROM cart_items ci JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY p.name, p.id`, cartID)
	if err != nil {
		return domain.Cart{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var it domain.CartItem
		if err := rows.Scan(&it.ProductID, &it.ProductBusinessID, &it.Name, &it.UnitHTCents, &it.UnitTTCCents, &it.Qty); err != nil {
			return domain.Cart{}, err
		}
		c.Items = append(c.Items, it)
	}
	if err := rows.Err(); err != nil {
		return domain.Cart{}, err
	}
	return c, nil
}

// touch records that the cart changed.
func (r *CartRepo) touch(ctx context.Context, cartID int64) error {
	_, err := conn(ctx, r.db).ExecContext(ctx, `UPDATE carts SET updated_at = now() WHERE id = $1`, cartID)
	return err
}

// change writes to a cart in one transaction. Touching the cart first locks its row, so a change
// made while the cart is being paid waits for the payment to end instead of being cleared with it.
func (r *CartRepo) change(ctx context.Context, cartID int64, write func(ctx context.Context) error) error {
	return NewTransactor(r.db).WithinTx(ctx, func(ctx context.Context) error {
		if err := r.touch(ctx, cartID); err != nil {
			return err
		}
		return write(ctx)
	})
}

// AddItem adds qty units of a product, or increases the quantity of an existing line.
func (r *CartRepo) AddItem(ctx context.Context, cartID, productID int64, qty int) error {
	return r.change(ctx, cartID, func(ctx context.Context) error {
		_, err := conn(ctx, r.db).ExecContext(ctx, `
			INSERT INTO cart_items (cart_id, product_id, qty) VALUES ($1, $2, $3)
			ON CONFLICT (cart_id, product_id) DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty`,
			cartID, productID, qty)
		if isForeignKeyViolation(err) {
			return domain.ErrNotFound // no such product (or cart)
		}
		return err
	})
}

// SetItemQty sets the quantity of a line; 0 or less removes it.
func (r *CartRepo) SetItemQty(ctx context.Context, cartID, productID int64, qty int) error {
	if qty <= 0 {
		return r.RemoveItem(ctx, cartID, productID)
	}
	return r.change(ctx, cartID, func(ctx context.Context) error {
		res, err := conn(ctx, r.db).ExecContext(ctx,
			`UPDATE cart_items SET qty = $3 WHERE cart_id = $1 AND product_id = $2`, cartID, productID, qty)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}

// RemoveItem removes a line. Removing a product that is not in the cart is not an error.
func (r *CartRepo) RemoveItem(ctx context.Context, cartID, productID int64) error {
	return r.change(ctx, cartID, func(ctx context.Context) error {
		_, err := conn(ctx, r.db).ExecContext(ctx,
			`DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2`, cartID, productID)
		return err
	})
}

// Clear removes every line of a cart.
func (r *CartRepo) Clear(ctx context.Context, cartID int64) error {
	if _, err := conn(ctx, r.db).ExecContext(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID); err != nil {
		return err
	}
	return r.touch(ctx, cartID)
}

// RotateBusinessID gives the cart a new BSK- business ID and returns it.
func (r *CartRepo) RotateBusinessID(ctx context.Context, cartID int64) (string, error) {
	for attempt := 0; attempt < maxIDAttempts; attempt++ {
		newID := id.NewCart()
		res, err := conn(ctx, r.db).ExecContext(ctx,
			`UPDATE carts SET business_id = $2, updated_at = now() WHERE id = $1`, cartID, newID)
		if isUniqueViolation(err, "carts_business_id_key") {
			continue
		}
		if err != nil {
			return "", err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", domain.ErrNotFound
		}
		return newID, nil
	}
	return "", errors.New("could not generate a unique cart id")
}

var _ domain.CartRepository = (*CartRepo)(nil)
