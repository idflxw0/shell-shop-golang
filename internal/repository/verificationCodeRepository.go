package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

type VerificationCodeRepo struct {
	db *sql.DB
}

func NewVerificationCodeRepo(db *sql.DB) *VerificationCodeRepo {
	return &VerificationCodeRepo{db: db}
}

// Create stores a new hashed code and returns it with its id filled in.
func (r *VerificationCodeRepo) Create(ctx context.Context, userID int64, purpose string, codeHash []byte, expiresAt time.Time) (domain.VerificationCode, error) {
	const query = `INSERT INTO verification_codes 
	  (user_id, purpose, code_hash, expires_at) VALUES ($1, $2, $3, $4) RETURNING id, user_id, purpose, code_hash, expires_at, used_at`

	var v domain.VerificationCode
	err := r.db.QueryRowContext(ctx, query, userID, purpose, codeHash, expiresAt).Scan(
		&v.ID,
		&v.UserID,
		&v.Purpose,
		&v.CodeHash,
		&v.ExpiresAt,
		&v.UsedAt,
	)
	if err != nil {
		return domain.VerificationCode{}, err
	}
	return v, nil
}

// FindLatest returns the newest code of a user for a purpose. It returns ErrNotFound if there is none.
func (r *VerificationCodeRepo) FindLatest(ctx context.Context, userID int64, purpose string) (domain.VerificationCode, error) {
	const query = `SELECT id, user_id, purpose, code_hash, expires_at, used_at FROM verification_codes WHERE user_id = $1 AND purpose = $2 ORDER BY id DESC LIMIT 1`

	var v domain.VerificationCode
	err := r.db.QueryRowContext(ctx, query, userID, purpose).Scan(
		&v.ID,
		&v.UserID,
		&v.Purpose,
		&v.CodeHash,
		&v.ExpiresAt,
		&v.UsedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.VerificationCode{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.VerificationCode{}, err
	}
	return v, nil
}

// MarkUsed marks an unused code as used. It returns ErrNotFound if the code does not exist or was already used.
func (r *VerificationCodeRepo) MarkUsed(ctx context.Context, id int64) error {
	const query = `UPDATE verification_codes SET used_at = now() WHERE id = $1 AND used_at IS NULL`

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

var _ domain.VerificationCodeRepository = (*VerificationCodeRepo)(nil)
