package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

// Create stores a new session and returns it with its creation time filled in.
func (r *SessionRepo) Create(ctx context.Context, tokenHash []byte, userId int64, expiresAt time.Time) (domain.Session, error) {
	const query = `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3) RETURNING token_hash, user_id, created_at, expires_at`

	var s domain.Session
	err := r.db.QueryRowContext(ctx, query,
		tokenHash,
		userId,
		expiresAt).Scan(
		&s.TokenHash,
		&s.UserID,
		&s.CreatedAt,
		&s.ExpiresAt,
	)

	if err != nil {
		return domain.Session{}, err
	}

	return s, nil
}

// FindByTokenHash returns the session stored for a token hash. It returns ErrNotFound if there is none.
func (r *SessionRepo) FindByTokenHash(ctx context.Context, tokenHash []byte) (domain.Session, error) {
	const query = `SELECT token_hash, user_id, created_at, expires_at FROM sessions WHERE token_hash = $1`

	var s domain.Session
	err := r.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&s.TokenHash,
		&s.UserID,
		&s.CreatedAt,
		&s.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	return s, nil
}

// Delete removes a session by its token hash. Deleting a missing session is not an error.
func (r *SessionRepo) Delete(ctx context.Context, tokenHash []byte) error {
	const query = `DELETE FROM sessions WHERE token_hash = $1`
	_, err := r.db.ExecContext(ctx, query, tokenHash)
	return err
}

// DeleteAllForUser removes every session of a user. Having none is not an error.
func (r *SessionRepo) DeleteAllForUser(ctx context.Context, userId int64) error {
	const query = `DELETE FROM sessions WHERE user_id = $1`
	_, err := r.db.ExecContext(ctx, query, userId)
	return err
}

var _ domain.SessionRepository = (*SessionRepo)(nil)
