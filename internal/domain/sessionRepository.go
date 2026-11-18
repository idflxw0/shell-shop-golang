package domain

import (
	"context"
	"time"
)

// SessionRepository defines the storage operations for login sessions.
type SessionRepository interface {

	//Create stores a new session and returns it with its creation time filled in.
	Create(ctx context.Context, tokenHash []byte, userId int64, expiresAt time.Time) (Session, error)

	//FindByTokenHash retrieves a session by its token hash. It returns ErrNotFound if the session does not exist.
	FindByTokenHash(ctx context.Context, tokenHash []byte) (Session, error)

	// Delete removes a session by its token hash. Deleting a missing session is not an error.
	Delete(ctx context.Context, tokenHash []byte) error

	// DeleteAllForUser removes every session of a user. Having none is not an error.
	DeleteAllForUser(ctx context.Context, userId int64) error
}
