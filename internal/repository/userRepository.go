package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func translateCreateError(err error) error {
	var se interface{ SQLState() string }
	if errors.As(err, &se) && se.SQLState() == "23505" {
		switch {
		case strings.Contains(err.Error(), "users_email_key"):
			return domain.ErrEmailTaken
		case strings.Contains(err.Error(), "users_username_key"):
			return domain.ErrUsernameTaken
		}
	}
	return err
}

// Create inserts a new user and returns it as stored (id, confirmed and created_at filled in).
func (r *UserRepo) Create(ctx context.Context, nu domain.NewUser) (domain.User, error) {

	const query = `INSERT INTO users (username, first_name, last_name, email, role, password_hash, password_salt) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, username, first_name, last_name, email, role, confirmed, created_at`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query,
		nu.Username,
		nu.FirstName,
		nu.LastName,
		nu.Email,
		nu.Role,
		nu.PasswordHash, nu.PasswordSalt).Scan(
		&u.ID,
		&u.Username,
		&u.FirstName,
		&u.LastName,
		&u.Email,
		&u.Role,
		&u.Confirmed,
		&u.CreatedAt,
	)

	if err != nil {
		return domain.User{}, translateCreateError(err)
	}

	return u, nil
}

// FindByID retrieves a user by its id.
func (r *UserRepo) FindByID(ctx context.Context, id int64) (domain.User, error) {
	const query = `SELECT id, username, first_name, last_name, email, role, confirmed, created_at FROM users WHERE id = $1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Username,
		&u.FirstName,
		&u.LastName,
		&u.Email,
		&u.Role,
		&u.Confirmed,
		&u.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.User{}, err
	}

	return u, nil
}

// FindByEmail retrieves a user by its email.
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT id, username, first_name, last_name, email, role, confirmed, created_at FROM users WHERE email = $1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID,
		&u.Username,
		&u.FirstName,
		&u.LastName,
		&u.Email,
		&u.Role,
		&u.Confirmed,
		&u.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return u, nil
}

// FindCredentialsByEmail returns a user with the secrets needed to verify a login.
func (r *UserRepo) FindCredentialsByEmail(ctx context.Context, email string) (domain.UserCredentials, error) {
	const query = `SELECT id, username, first_name, last_name, email, role, confirmed, created_at, password_hash, password_salt FROM users WHERE email = $1`

	var c domain.UserCredentials
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&c.User.ID,
		&c.User.Username,
		&c.User.FirstName,
		&c.User.LastName,
		&c.User.Email,
		&c.User.Role,
		&c.User.Confirmed,
		&c.User.CreatedAt,
		&c.PasswordHash,
		&c.PasswordSalt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.UserCredentials{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.UserCredentials{}, err
	}
	return c, nil
}

// SetConfirmed marks a user's account as confirmed. It returns ErrNotFound if the user does not exist.
func (r *UserRepo) SetConfirmed(ctx context.Context, id int64) error {
	const query = `UPDATE users SET confirmed = true WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)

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

// UpdatePassword replaces a user's password hash and salt. It returns ErrNotFound if the user does not exist.
func (r *UserRepo) UpdatePassword(ctx context.Context, id int64, hash, salt []byte) error {
	const query = `UPDATE users SET password_hash = $1, password_salt = $2 WHERE id = $3`

	res, err := r.db.ExecContext(ctx, query, hash, salt, id)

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

var _ domain.UserRepository = (*UserRepo)(nil)
