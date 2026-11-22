package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// issueCode creates a code of the given purpose for a user, stores its hash and mails it.
// A mail failure is logged, not returned: the code is also in the log, and the user can ask for a new one.
func (s *AuthService) issueCode(ctx context.Context, user domain.User, purpose, subject, intro string) error {
	code, codeHash, err := auth.NewVerificationCode()
	if err != nil {
		return err
	}

	expires := time.Now().Add(verificationCodeTTL)
	if _, err := s.codes.Create(ctx, user.ID, purpose, codeHash, expires); err != nil {
		return err
	}

	// The code is always logged too, so a demo never depends on mail delivery.
	log.Printf("%s code for %s: %s", purpose, user.Email, code)

	body := fmt.Sprintf("%s\n\nYour code is %s.\nIt is valid for %d minutes.\n",
		intro, code, int(verificationCodeTTL.Minutes()))
	if err := s.mailer.Send(ctx, user.Email, subject, body); err != nil {
		log.Printf("could not send the %s mail to %s: %v", purpose, user.Email, err)
	}
	return nil
}

// consumeCode checks that code is the latest code of the given purpose for the user,
// that it is unused and not expired, then marks it as used.
// Every failure returns ErrInvalidCode, so a caller cannot tell the reasons apart.
func (s *AuthService) consumeCode(ctx context.Context, userID int64, purpose, code string) error {
	latest, err := s.codes.FindLatest(ctx, userID, purpose)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrInvalidCode
	}
	if err != nil {
		return err
	}

	if latest.UsedAt != nil || time.Now().After(latest.ExpiresAt) || !auth.CodeMatches(code, latest.CodeHash) {
		return domain.ErrInvalidCode
	}

	if err := s.codes.MarkUsed(ctx, latest.ID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrInvalidCode // used by a concurrent request in the meantime
		}
		return err
	}
	return nil
}

// recentlyIssued reports whether a code of this purpose was created less than resendCooldown ago.
// The table has no creation time, so it is derived from the expiry (created = expires - TTL).
func (s *AuthService) recentlyIssued(ctx context.Context, userID int64, purpose string) (bool, error) {
	latest, err := s.codes.FindLatest(ctx, userID, purpose)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	created := latest.ExpiresAt.Add(-verificationCodeTTL)
	return time.Since(created) < resendCooldown, nil
}

// ConfirmEmail confirms an account with the code that was mailed at registration.
func (s *AuthService) ConfirmEmail(ctx context.Context, email, code string) error {
	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrInvalidCode
	}
	if err != nil {
		return err
	}

	if err := s.consumeCode(ctx, user.ID, domain.PurposeConfirm, code); err != nil {
		return err
	}
	return s.users.SetConfirmed(ctx, user.ID)
}

// ResendConfirmation mails a new confirmation code. It never reveals whether the
// account exists, and it silently does nothing for a confirmed account or when a
// code was issued less than a minute ago.
func (s *AuthService) ResendConfirmation(ctx context.Context, email string) error {
	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if user.Confirmed {
		return nil
	}

	recent, err := s.recentlyIssued(ctx, user.ID, domain.PurposeConfirm)
	if err != nil || recent {
		return err
	}

	intro := fmt.Sprintf("Hello %s, here is a new confirmation code.", user.FirstName)
	return s.issueCode(ctx, user, domain.PurposeConfirm, "Your Shell Shop confirmation code", intro)
}

// ForgotPassword mails a password reset code. It never reveals whether the
// account exists, and it is throttled like ResendConfirmation.
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	recent, err := s.recentlyIssued(ctx, user.ID, domain.PurposeReset)
	if err != nil || recent {
		return err
	}

	intro := fmt.Sprintf("Hello %s, you asked to reset your password.", user.FirstName)
	return s.issueCode(ctx, user, domain.PurposeReset, "Your Shell Shop password reset code", intro)
}

// ResetPassword sets a new password using a reset code, then closes every session of the user.
func (s *AuthService) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	// Checked first so that a too-short password does not burn the code.
	if len(newPassword) < minPasswordLength {
		return fmt.Errorf("%w: password must have at least %d characters", domain.ErrInvalidInput, minPasswordLength)
	}

	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrInvalidCode
	}
	if err != nil {
		return err
	}

	if err := s.consumeCode(ctx, user.ID, domain.PurposeReset, code); err != nil {
		return err
	}

	hash, salt, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(ctx, user.ID, hash, salt); err != nil {
		return err
	}
	return s.sessions.DeleteAllForUser(ctx, user.ID)
}
