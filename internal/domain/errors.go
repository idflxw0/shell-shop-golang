package domain

import "errors"

var (
	// ErrNotFound is returned when a requested resource is not found in the database.
	ErrNotFound = errors.New("not found")

	// ErrInvalidCredentials is returned when a user provides invalid login credentials.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrEmailTaken is returned when a user tries to register with an email that is already in use.
	ErrEmailTaken = errors.New("email already taken")

	// ErrUsernameTaken is returned when a user tries to register with a username that is already in use.
	ErrUsernameTaken = errors.New("username already taken")

	// ErrInvalidInput is returned when a request contains data that is not acceptable.
	ErrInvalidInput = errors.New("invalid input")

	
)
