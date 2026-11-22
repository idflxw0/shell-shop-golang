package service

import (
	"errors"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func TestRegisterInputValidate(t *testing.T) {
	valid := RegisterInput{
		Email: "  Alice@Example.com ", Password: "longenough",
		Username: "alice", FirstName: "Alice", LastName: "Martin",
	}

	cleaned, err := valid.validate()
	if err != nil {
		t.Fatal(err)
	}
	if cleaned.Email != "alice@example.com" {
		t.Errorf("email not normalised: %q", cleaned.Email)
	}

	tests := []struct {
		name   string
		change func(in *RegisterInput)
	}{
		{"bad email", func(in *RegisterInput) { in.Email = "not-an-email" }},
		{"short password", func(in *RegisterInput) { in.Password = "short" }},
		{"empty username", func(in *RegisterInput) { in.Username = "  " }},
		{"empty first name", func(in *RegisterInput) { in.FirstName = "" }},
		{"empty last name", func(in *RegisterInput) { in.LastName = "" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := valid
			tc.change(&in)
			if _, err := in.validate(); !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("got %v, want ErrInvalidInput", err)
			}
		})
	}
}
