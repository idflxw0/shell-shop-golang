package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidateCard(t *testing.T) {
	// The current date is fixed, so the expiry cases do not depend on when the test runs.
	now := time.Date(2026, time.November, 23, 14, 30, 0, 0, time.UTC)

	tests := []struct {
		name     string
		number   string
		month    int
		year     int
		cvc      string
		ok       bool
		contains string // a word expected in the error message
	}{
		{"valid card", "4111111111111111", 12, 2028, "123", true, ""},
		{"spaces and dashes are allowed", "4111 1111-1111 1111", 12, 2028, "123", true, ""},
		{"13 digits is the minimum", "4111111111111", 12, 2028, "123", true, ""},
		{"19 digits is the maximum", "4111111111111111111", 12, 2028, "123", true, ""},
		{"a 4-digit CVC is allowed", "378282246310005", 12, 2028, "1234", true, ""},

		{"number too short", "411111111111", 12, 2028, "123", false, "number"},
		{"number too long", "41111111111111111111", 12, 2028, "123", false, "number"},
		{"letters in the number", "4111abcd11111111", 12, 2028, "123", false, "number"},
		{"empty number", "", 12, 2028, "123", false, "number"},

		{"month 0", "4111111111111111", 0, 2028, "123", false, "month"},
		{"month 13", "4111111111111111", 13, 2028, "123", false, "month"},
		{"2-digit year", "4111111111111111", 12, 28, "123", false, "year"},

		{"expired last month", "4111111111111111", 10, 2026, "123", false, "expired"},
		{"expired last year", "4111111111111111", 12, 2025, "123", false, "expired"},
		{"valid through the end of the current month", "4111111111111111", 11, 2026, "123", true, ""},
		{"valid next month", "4111111111111111", 12, 2026, "123", true, ""},
		{"December works across the year boundary", "4111111111111111", 12, 2026, "123", true, ""},

		{"CVC too short", "4111111111111111", 12, 2028, "12", false, "CVC"},
		{"CVC too long", "4111111111111111", 12, 2028, "12345", false, "CVC"},
		{"CVC with letters", "4111111111111111", 12, 2028, "12a", false, "CVC"},
		{"empty CVC", "4111111111111111", 12, 2028, "", false, "CVC"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCard(tc.number, tc.month, tc.year, tc.cvc, now)
			if tc.ok {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("got %v, want ErrInvalidInput", err)
			}
			if !strings.Contains(err.Error(), tc.contains) {
				t.Errorf("the message %q should mention %q", err.Error(), tc.contains)
			}
		})
	}
}

func TestValidateCardNeverEchoesTheCardDetails(t *testing.T) {
	err := ValidateCard("4111-secret-1111", 13, 1999, "9x", time.Now())
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, secret := range []string{"4111", "secret", "9x"} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("the error message must not contain the card details: %q", err.Error())
		}
	}
}
