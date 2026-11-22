package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// AuthService implements registration, login and logout
type AuthService struct {
	users    domain.UserRepository
	sessions domain.SessionRepository
	codes    domain.VerificationCodeRepository
}

// NewAuthService builds an AuthService from its repositories
func NewAuthService(
	users domain.UserRepository,
	sessions domain.SessionRepository,
	codes domain.VerificationCodeRepository,
) *AuthService {
	return &AuthService{users: users, sessions: sessions, codes: codes}
}

const (
	minPasswordLength   = 8
	verificationCodeTTL = 24 * time.Hour
)

// RegisterInput holds the data needed to register a new client.
type RegisterInput struct {
	Email     string
	Password  string
	Username  string
	FirstName string
	LastName  string
}

// LoginResult is what a successful login returns.
type LoginResult struct {
	Token string
	User  domain.User
}

// validate cleans the input (trims spaces, lower-cases the email) and returns
// an error wrapping ErrInvalidatedInput if somehting is not accepatable.
func (in RegisterInput) validate() (RegisterInput, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Username = strings.TrimSpace(in.Username)
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)

	addr, err := mail.ParseAddress(in.Email)
	if err != nil || addr.Address != in.Email {
		return RegisterInput{}, fmt.Errorf("%w: email is not valid", domain.ErrInvalidInput)
	}
	if len(in.Password) < minPasswordLength {
		return RegisterInput{}, fmt.Errorf("%w: password must have at least %d characters", domain.ErrInvalidInput, minPasswordLength)
	}

	if in.Username == "" || in.FirstName == "" || in.LastName == "" {
		return RegisterInput{}, fmt.Errorf("%w: username, first name and last name are required", domain.ErrInvalidInput)
	}

	return in, nil

}

// Register creates an unconfirmed client account and issues its confirmaiton code
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (domain.User, error) {
	clean, err := in.validate()
	if err != nil {
		return domain.User{}, err
	}
	hash, salt, err := auth.HashPassword(clean.Password)
	if err != nil {
		return domain.User{}, err
	}

	user, err := s.users.Create(ctx, domain.NewUser{
		Username:     clean.Username,
		FirstName:    clean.FirstName,
		LastName:     clean.LastName,
		Email:        clean.Email,
		Role:         domain.RoleClient,
		PasswordHash: hash,
		PasswordSalt: salt,
	})
	if err != nil {
		return domain.User{}, err
	}

	code, codeHash, err := auth.NewVerificationCode()
	if err != nil {
		return domain.User{}, err
	}

	expires := time.Now().Add(verificationCodeTTL)
	if _, err := s.codes.Create(ctx, user.ID, domain.PurposeConfirm, codeHash, expires); err != nil {
		return domain.User{}, err
	}

	// Until the mailer exists (Task 06), the code is only logged.
	log.Printf("confirmation code for %s: %s", user.Email, code)

	return user, nil
}

// Login checks the credentials and opens a session. The returned token is the
// only copy; only its hash is stored.
func (s *AuthService) Login(ctx context.Context, email, password string) (LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	creds, err := s.users.FindCredentialsByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		// Do the same work as for a real user, so the response time does not reveal
		// whether the email exists.
		auth.VerifyPassword(password, make([]byte, 32), make([]byte, 16))
		return LoginResult{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}

	if !auth.VerifyPassword(password, creds.PasswordHash, creds.PasswordSalt) {
		return LoginResult{}, domain.ErrInvalidCredentials
	}
	if !creds.User.Confirmed {
		return LoginResult{}, domain.ErrNotConfirmed
	}

	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		return LoginResult{}, err
	}
	expires := time.Now().Add(auth.SessionTTL)
	if _, err := s.sessions.Create(ctx, tokenHash, creds.User.ID, expires); err != nil {
		return LoginResult{}, err
	}

	return LoginResult{Token: token, User: creds.User}, nil
}

// Logout closes the session of a token. Logging out an unknown token is not an error.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.sessions.Delete(ctx, auth.HashToken(token))
}

// Authenticate returns the user that owns a token. It returns ErrUnauthorized
// if the token is unknown or expired.
func (s *AuthService) Authenticate(ctx context.Context, token string) (domain.User, error) {
	session, err := s.sessions.FindByTokenHash(ctx, auth.HashToken(token))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.ErrUnauthorized
	}
	if err != nil {
		return domain.User{}, err
	}

	if time.Now().After(session.ExpiresAt) {
		// Clean up the dead session; ignore a failure, the caller is rejected anyway.
		_ = s.sessions.Delete(ctx, session.TokenHash)
		return domain.User{}, domain.ErrUnauthorized
	}

	user, err := s.users.FindByID(ctx, session.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.ErrUnauthorized
	}
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}
