package domain

import "context"

// NewUser hold the data needed to create a new user.
type NewUser struct {
	Username     string
	FirstName    string
	LastName     string
	Email        string
	Role         string
	PasswordHash []byte
	PasswordSalt []byte
}

// UserCredentials is a user plus the secrets needed to verify a login.
// It must only be used for authencation nad never sent to a client.
type UserCredentials struct {
	User         User
	PasswordHash []byte
	PasswordSalt []byte
}

// UserRepository defines the interface for user-related database operations.
type UserRepository interface {

	// CreateUser creates a new user in the database.
	Create(ctx context.Context, user NewUser) (User, error)

	// FindByID retrieves a user by their ID. It returns ErrNotFound if the user does not exist.
	FindByID(ctx context.Context, id int64) (User, error)

	// FindByEmail retrieves a user by their email. It returns ErrNotFound if the user does not exist.
	FindByEmail(ctx context.Context, email string) (User, error)

	// FindCredentialsByEmail retrieves a user's credentials by their email. It returns ErrNotFound if the user does not exist.
	FindCredentialsByEmail(ctx context.Context, email string) (UserCredentials, error)

	// SetConfirmed marks a user's account as confirmed in the database.
	SetConfirmed(ctx context.Context, id int64) error

	// UpdatePassword updates a user's password hash and salt in the database.
	UpdatePassword(ctx context.Context, id int64, hash, salt []byte) error
}
