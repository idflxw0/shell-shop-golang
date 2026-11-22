package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeUsers records the users it is asked to create. It only implements Create;
// the embedded interface supplies (nil) versions of the other methods.
type fakeUsers struct {
	domain.UserRepository
	created []domain.NewUser
	err     error
}

func (f *fakeUsers) Create(ctx context.Context, nu domain.NewUser) (domain.User, error) {
	if f.err != nil {
		return domain.User{}, f.err
	}
	f.created = append(f.created, nu)
	return domain.User{ID: 1, Username: nu.Username, Email: nu.Email, Role: nu.Role}, nil
}

// fakeCodes records the verification codes it is asked to create.
type fakeCodes struct {
	domain.VerificationCodeRepository
	purposes []string
	hashes   [][]byte
}

func (f *fakeCodes) Create(ctx context.Context, userID int64, purpose string, codeHash []byte, expiresAt time.Time) (domain.VerificationCode, error) {
	f.purposes = append(f.purposes, purpose)
	f.hashes = append(f.hashes, codeHash)
	return domain.VerificationCode{ID: 1, UserID: userID, Purpose: purpose}, nil
}

var goodInput = RegisterInput{
	Email: " Alice@Example.com ", Password: "longenough",
	Username: "alice", FirstName: "Alice", LastName: "Martin",
}

func TestRegister(t *testing.T) {
	users := &fakeUsers{}
	codes := &fakeCodes{}
	svc := NewAuthService(users, nil, codes)

	user, err := svc.Register(context.Background(), goodInput)
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != 1 {
		t.Errorf("got user id %d", user.ID)
	}

	if len(users.created) != 1 {
		t.Fatalf("expected 1 user created, got %d", len(users.created))
	}
	nu := users.created[0]
	if nu.Email != "alice@example.com" {
		t.Errorf("email not normalised: %q", nu.Email)
	}
	if nu.Role != domain.RoleClient {
		t.Errorf("role: got %q, want client", nu.Role)
	}
	if !auth.VerifyPassword("longenough", nu.PasswordHash, nu.PasswordSalt) {
		t.Error("the stored hash must verify against the password")
	}

	if len(codes.purposes) != 1 || codes.purposes[0] != domain.PurposeConfirm {
		t.Errorf("expected one confirm code, got %v", codes.purposes)
	}
}

func TestRegisterPropagatesEmailTaken(t *testing.T) {
	svc := NewAuthService(&fakeUsers{err: domain.ErrEmailTaken}, nil, &fakeCodes{})

	_, err := svc.Register(context.Background(), goodInput)
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("got %v, want ErrEmailTaken", err)
	}
}

func TestRegisterRejectsInvalidInputBeforeTouchingTheStore(t *testing.T) {
	users := &fakeUsers{}
	svc := NewAuthService(users, nil, &fakeCodes{})

	bad := goodInput
	bad.Password = "short"
	_, err := svc.Register(context.Background(), bad)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("got %v, want ErrInvalidInput", err)
	}
	if len(users.created) != 0 {
		t.Error("no user must be created for invalid input")
	}
}
