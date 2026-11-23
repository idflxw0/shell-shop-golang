package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

const userColumns = `id, username, first_name, last_name, email, role, confirmed, created_at`

func scanUser(row rowScanner) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Username, &u.FirstName, &u.LastName, &u.Email, &u.Role, &u.Confirmed, &u.CreatedAt)
	return u, err
}

// List returns users ordered by id, optionally filtered by a text found in their email, username or names.
func (r *UserRepo) List(ctx context.Context, q string) ([]domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users`
	var args []any
	if q = strings.TrimSpace(q); q != "" {
		query += ` WHERE email ILIKE $1 OR username ILIKE $1 OR first_name ILIKE $1 OR last_name ILIKE $1`
		args = append(args, "%"+likeEscaper.Replace(q)+"%")
	}
	query += fmt.Sprintf(` ORDER BY id LIMIT %d`, maxSearchResults)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Update changes the non-nil fields of a user and returns it.
func (r *UserRepo) Update(ctx context.Context, id int64, u domain.UserUpdate) (domain.User, error) {
	var (
		sets []string
		args []any
	)
	set := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, column+" = $"+strconv.Itoa(len(args)))
	}
	if u.Email != nil {
		set("email", *u.Email)
	}
	if u.Username != nil {
		set("username", *u.Username)
	}
	if u.FirstName != nil {
		set("first_name", *u.FirstName)
	}
	if u.LastName != nil {
		set("last_name", *u.LastName)
	}
	if u.Role != nil {
		set("role", *u.Role)
	}
	if u.Confirmed != nil {
		set("confirmed", *u.Confirmed)
	}
	if u.PasswordHash != nil {
		set("password_hash", u.PasswordHash)
		set("password_salt", u.PasswordSalt)
	}
	if len(sets) == 0 {
		return r.FindByID(ctx, id)
	}
	sets = append(sets, "updated_at = now()")
	args = append(args, id)

	query := `UPDATE users SET ` + strings.Join(sets, ", ") + ` WHERE id = $` + strconv.Itoa(len(args)) + ` RETURNING ` + userColumns
	updated, err := scanUser(r.db.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, translateCreateError(err)
	}
	return updated, nil
}

// Delete removes a user. Their sessions, cart and codes go with them (ON DELETE CASCADE),
// but orders are business records: a user who has orders cannot be deleted.
func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if isForeignKeyViolation(err) {
		return fmt.Errorf("%w: the user has orders or order history and cannot be deleted", domain.ErrConflict)
	}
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
}

// CountAdmins returns how many administrators exist.
func (r *UserRepo) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE role = 'admin'`).Scan(&n)
	return n, err
}
