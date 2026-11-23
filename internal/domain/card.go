package domain

import (
	"fmt"
	"strings"
	"time"
)

// cardSeparators removes the spaces and dashes people type in a card number.
var cardSeparators = strings.NewReplacer(" ", "", "-", "")

// ValidateCard checks the details of a payment card: the number (13 to 19 digits,
// spaces and dashes allowed), the expiry (a real month, a 4-digit year, not in the
// past: a card is valid through the end of its expiry month) and the CVC (3 or 4
// digits). Nothing is charged, this is a simulation of a payment.
//
// The details are only checked, never stored and never logged. It returns an error
// wrapping ErrInvalidInput, with a message that is safe to show to the user.
func ValidateCard(number string, expMonth, expYear int, cvc string, now time.Time) error {
	number = cardSeparators.Replace(number)
	if !allDigits(number) || len(number) < 13 || len(number) > 19 {
		return fmt.Errorf("%w: the card number must have 13 to 19 digits", ErrInvalidInput)
	}

	if expMonth < 1 || expMonth > 12 {
		return fmt.Errorf("%w: the expiry month must be between 1 and 12", ErrInvalidInput)
	}
	if expYear < 2000 || expYear > 2100 {
		return fmt.Errorf("%w: the expiry year must have 4 digits", ErrInvalidInput)
	}
	// The card works until the end of its expiry month, that is until the first
	// day of the next month (time.Date turns month 13 into January of the next year).
	expiresAt := time.Date(expYear, time.Month(expMonth)+1, 1, 0, 0, 0, 0, time.UTC)
	if !now.UTC().Before(expiresAt) {
		return fmt.Errorf("%w: the card has expired", ErrInvalidInput)
	}

	if !allDigits(cvc) || len(cvc) < 3 || len(cvc) > 4 {
		return fmt.Errorf("%w: the CVC must have 3 or 4 digits", ErrInvalidInput)
	}
	return nil
}

// allDigits reports whether s is not empty and contains only the characters 0 to 9.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
