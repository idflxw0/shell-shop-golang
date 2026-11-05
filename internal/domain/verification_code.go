package domain

import "time"

// VerificationCode represents a verification code in the system.
type VerificationCode struct {
	ID        int64
	UserID    int64
	Purpose   string
	CodeHash  []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
}
