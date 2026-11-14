package repository

import (
	"context"
	"errors"

	"database/sql"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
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
		return domain.User{}, err
	}
	return u, nil
}

// GetById retrieves a user by its id.
func (r *UserRepo) GetById(ctx context.Context, id int64) (domain.User, error) {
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
	return u, nil
}

var _ domain.UserRepository = (*UserRepo)(nil)
