package domain

import (
	"context"
	"time"
)

// VerificationCodeRepository defines the storage operations for confirmation and reset codes.
type VerificationCodeRepository interface {
	// Create stores a new code (already hashed) and returns it with its id filled in.
	Create(ctx context.Context, userID int64, purpose string, codeHash []byte, expiresAt time.Time) (VerificationCode, error)

	// FindLatest finds the latest code for a given user and purpose.
	// Returns ErrNotFound if the user has no code for that purpose. The caller checks UsedAt and ExpiresAt.
	FindLatest(ctx context.Context, userID int64, purpose string) (VerificationCode, error)

	// MarkUsed marks the code as used.
	// Returns ErrNotFound if the code does not exist or has already been used.
	MarkUsed(ctx context.Context, id int64) error
}
