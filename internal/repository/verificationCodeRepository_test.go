package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func TestVerificationCodeRepo_LifeCycle(t *testing.T) {
	db := newTestDB(t)
	users := NewUserRepo(db)
	codes := NewVerificationCodeRepo(db)
	ctx := context.Background()

	u, err := users.Create(ctx, domain.NewUser{
		Username: "fay", FirstName: "Fay", LastName: "Blanc",
		Email: "fay@example.com", Role: "client",
		PasswordHash: []byte("h"), PasswordSalt: []byte("s"),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Nothing stored yet.
	if _, err := codes.FindLatest(ctx, u.ID, "confirm"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("no code yet: got %v, want ErrNotFound", err)
	}

	expires := time.Now().Add(15 * time.Minute)
	first, err := codes.Create(ctx, u.ID, "confirm", []byte("hash-1"), expires)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == 0 {
		t.Error("expected a generated id")
	}
	if first.UsedAt != nil {
		t.Error("a new code must not be used")
	}

	// A second code for the same purpose becomes the latest.
	second, err := codes.Create(ctx, u.ID, "confirm", []byte("hash-2"), expires)
	if err != nil {
		t.Fatal(err)
	}
	latest, err := codes.FindLatest(ctx, u.ID, "confirm")
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != second.ID {
		t.Errorf("FindLatest: got id %d, want %d", latest.ID, second.ID)
	}

	// A code for another purpose is separate.
	if _, err := codes.FindLatest(ctx, u.ID, "reset"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("reset purpose: got %v, want ErrNotFound", err)
	}

	// MarkUsed works once, then fails.
	if err := codes.MarkUsed(ctx, second.ID); err != nil {
		t.Fatal(err)
	}
	got, err := codes.FindLatest(ctx, u.ID, "confirm")
	if err != nil {
		t.Fatal(err)
	}
	if got.UsedAt == nil {
		t.Error("code should be marked as used")
	}
	if err := codes.MarkUsed(ctx, second.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("second MarkUsed: got %v, want ErrNotFound", err)
	}
}
