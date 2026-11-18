package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func TestSessionRepo_CreateFindDelete(t *testing.T) {
	db := newTestDB(t)
	users := NewUserRepo(db)
	sessions := NewSessionRepo(db)
	ctx := context.Background()

	u, err := users.Create(ctx, domain.NewUser{
		Username: "dave", FirstName: "Dave", LastName: "Roux",
		Email: "dave@example.com", Role: "client",
		PasswordHash: []byte("h"), PasswordSalt: []byte("s"),
	})
	if err != nil {
		t.Fatal(err)
	}

	hash := []byte("token-hash-1")
	created, err := sessions.Create(ctx, hash, u.ID, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if created.UserID != u.ID {
		t.Errorf("Create: got user %d, want %d", created.UserID, u.ID)
	}
	if created.CreatedAt.IsZero() {
		t.Error("Create: created_at should be filled in")
	}

	got, err := sessions.FindByTokenHash(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != u.ID {
		t.Errorf("FindByTokenHash: got user %d, want %d", got.UserID, u.ID)
	}

	if err := sessions.Delete(ctx, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.FindByTokenHash(ctx, hash); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("after Delete: got %v, want ErrNotFound", err)
	}
	if err := sessions.Delete(ctx, hash); err != nil {
		t.Errorf("deleting twice must not fail, got %v", err)
	}
}

func TestSessionRepo_DeleteAllForUser(t *testing.T) {
	db := newTestDB(t)
	users := NewUserRepo(db)
	sessions := NewSessionRepo(db)
	ctx := context.Background()

	u, err := users.Create(ctx, domain.NewUser{
		Username: "erin", FirstName: "Erin", LastName: "Lopez",
		Email: "erin@example.com", Role: "client",
		PasswordHash: []byte("h"), PasswordSalt: []byte("s"),
	})
	if err != nil {
		t.Fatal(err)
	}

	expires := time.Now().Add(time.Hour)
	for _, h := range []string{"a", "b"} {
		if _, err := sessions.Create(ctx, []byte(h), u.ID, expires); err != nil {
			t.Fatal(err)
		}
	}

	if err := sessions.DeleteAllForUser(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"a", "b"} {
		if _, err := sessions.FindByTokenHash(ctx, []byte(h)); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("session %q should be gone, got %v", h, err)
		}
	}
}
