package service

import (
	"context"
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
