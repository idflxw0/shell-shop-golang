package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// EnsureAdmin makes sure an administrator account exists for the given email and
// password: it creates a confirmed admin, or, if the account already exists as an
// admin, resets its password and confirms it. It is safe to run many times.
// An existing account that is not an admin is left alone and reported as an error.
func (s *AuthService) EnsureAdmin(ctx context.Context, email, password string) (domain.User, error) {
	clean, err := RegisterInput{
		Email: email, Password: password,
		Username: "admin", FirstName: "Admin", LastName: "Shop",
	}.validate()
	if err != nil {
		return domain.User{}, err
	}

	hash, salt, err := auth.HashPassword(clean.Password)
	if err != nil {
		return domain.User{}, err
	}

	user, err := s.users.FindByEmail(ctx, clean.Email)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		user, err = s.users.Create(ctx, domain.NewUser{
			Username:     clean.Username,
			FirstName:    clean.FirstName,
			LastName:     clean.LastName,
			Email:        clean.Email,
			Role:         domain.RoleAdmin,
			PasswordHash: hash,
			PasswordSalt: salt,
		})
		if err != nil {
			return domain.User{}, err
		}
	case err != nil:
		return domain.User{}, err
	case user.Role != domain.RoleAdmin:
		return domain.User{}, fmt.Errorf("%s already exists and is not an administrator", clean.Email)
	default:
		if err := s.users.UpdatePassword(ctx, user.ID, hash, salt); err != nil {
			return domain.User{}, err
		}
	}

	if err := s.users.SetConfirmed(ctx, user.ID); err != nil {
		return domain.User{}, err
	}
	user.Confirmed = true
	return user, nil
}
