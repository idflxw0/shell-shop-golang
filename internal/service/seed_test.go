package service

import (
	"context"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// Create completes fakeUserStore (defined in login_test.go) for the seed tests.
func (f *fakeUserStore) Create(ctx context.Context, nu domain.NewUser) (domain.User, error) {
	u := domain.User{
		ID: int64(len(f.creds) + 1), Username: nu.Username, FirstName: nu.FirstName,
		LastName: nu.LastName, Email: nu.Email, Role: nu.Role,
	}
	f.creds[nu.Email] = domain.UserCredentials{User: u, PasswordHash: nu.PasswordHash, PasswordSalt: nu.PasswordSalt}
	return u, nil
}

func TestEnsureAdmin(t *testing.T) {
	ctx := context.Background()
	users := &fakeUserStore{creds: map[string]domain.UserCredentials{}}
	svc := NewAuthService(users, nil, nil, nil)

	admin, err := svc.EnsureAdmin(ctx, " Admin@Shop.local ", "first-password")
	if err != nil {
		t.Fatal(err)
	}
	if admin.Role != domain.RoleAdmin || !admin.Confirmed || admin.Email != "admin@shop.local" {
		t.Errorf("unexpected admin: %+v", admin)
	}
	stored := users.creds["admin@shop.local"]
	if !stored.User.Confirmed || !auth.VerifyPassword("first-password", stored.PasswordHash, stored.PasswordSalt) {
		t.Error("the admin must be confirmed and its password must verify")
	}

	// Running it again does not duplicate the account, and it applies the new password.
	if _, err := svc.EnsureAdmin(ctx, "admin@shop.local", "second-password"); err != nil {
		t.Fatal(err)
	}
	if len(users.creds) != 1 {
		t.Errorf("expected 1 user, got %d", len(users.creds))
	}
	stored = users.creds["admin@shop.local"]
	if !auth.VerifyPassword("second-password", stored.PasswordHash, stored.PasswordSalt) {
		t.Error("the password must be updated by a second run")
	}
}

func TestEnsureAdminRefusesToPromoteAClient(t *testing.T) {
	users := &fakeUserStore{creds: map[string]domain.UserCredentials{
		"client@shop.local": {User: domain.User{ID: 1, Email: "client@shop.local", Role: domain.RoleClient}},
	}}
	svc := NewAuthService(users, nil, nil, nil)

	if _, err := svc.EnsureAdmin(context.Background(), "client@shop.local", "long-enough-password"); err == nil {
		t.Error("an existing non-admin account must not be taken over")
	}
	if users.creds["client@shop.local"].User.Role != domain.RoleClient {
		t.Error("the client must stay a client")
	}
}

func TestEnsureAdminValidatesItsInput(t *testing.T) {
	svc := NewAuthService(&fakeUserStore{creds: map[string]domain.UserCredentials{}}, nil, nil, nil)

	if _, err := svc.EnsureAdmin(context.Background(), "not-an-email", "long-enough-password"); err == nil {
		t.Error("a bad email must be rejected")
	}
	if _, err := svc.EnsureAdmin(context.Background(), "admin@shop.local", ""); err == nil {
		t.Error("an empty password must be rejected")
	}
}
