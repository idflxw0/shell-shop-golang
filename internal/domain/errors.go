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

	// ErrNotConfirmed is returned when a user tries to log in before confirming their email address.
	ErrNotConfirmed = errors.New("account not confirmed")

	// ErrUnauthorized is returned when a request has no valid session.
	ErrUnauthorized = errors.New("unauthorized")

	// ErrInvalidTransition is returned when an order status change is not allowed.
	ErrInvalidTransition = errors.New("invalid status transition")

	// ErrConflict is returned when a change cannot be applied because the resource was modified in the meantime.
	ErrConflict = errors.New("conflict")

	// ErrInvalidCode is returned when a verification code is wrong, expired, already used or missing.
	// All these cases share one error so a caller cannot tell them apart.
	ErrInvalidCode = errors.New("invalid or expired code")
)
