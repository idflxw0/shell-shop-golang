package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := Open(dsn)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	if _, err := MigrateEmbedded(db); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`TRUNCATE users, products RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}

	return db

}

func TestUserRepo_CreateAndFind(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepo(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, domain.NewUser{
		Username:     "alice",
		FirstName:    "Alice",
		LastName:     "Martin",
		Email:        "alice@exemple.com",
		Role:         "client",
		PasswordHash: []byte("hash"),
		PasswordSalt: []byte("salt"),
	})

	if err != nil {
		t.Fatal(err)
	}

	if created.ID == 0 {
		t.Fatal("expected created user to have an ID")
	}
	if created.Confirmed {
		t.Fatal("a new user must not be confirmed")
	}

	byID, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}

	if byID.Email != "alice@exemple.com" {
		t.Errorf("FindByID: got email %q", byID.Email)
	}

	byEmail, err := repo.FindByEmail(ctx, "alice@exemple.com")
	if err != nil {
		t.Fatal(err)
	}

	if byEmail.ID != created.ID {
		t.Errorf("FindByEmail: got id %d, want %d", byEmail.ID, created.ID)
	}

}

func TestUserRepo_FindNotfound(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepo(db)
	ctx := context.Background()

	_, err := repo.FindByID(ctx, 999)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindByID: got %v, want ErrNotFound", err)
	}

	_, err = repo.FindByEmail(ctx, "nobody@example.com")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindByEmail: got %v, want ErrNotFound", err)
	}
}

func TestUserRepo_SetConfirmedAndUpdatePassword(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepo(db)
	ctx := context.Background()

	u, err := repo.Create(ctx, domain.NewUser{
		Username: "bob", FirstName: "Bob", LastName: "Durand",
		Email: "bob@example.com", Role: "client",
		PasswordHash: []byte("old-hash"), PasswordSalt: []byte("old-salt"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.SetConfirmed(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Confirmed {
		t.Error("user should be confirmed")
	}

	if err := repo.UpdatePassword(ctx, u.ID, []byte("new-hash"), []byte("new-salt")); err != nil {
		t.Fatal(err)
	}
	creds, err := repo.FindCredentialsByEmail(ctx, "bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if string(creds.PasswordHash) != "new-hash" || string(creds.PasswordSalt) != "new-salt" {
		t.Errorf("password not updated: %q %q", creds.PasswordHash, creds.PasswordSalt)
	}

	if err := repo.SetConfirmed(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("SetConfirmed on unknown id: got %v, want ErrNotFound", err)
	}
}

func TestUserRepo_CreateDuplicates(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepo(db)
	ctx := context.Background()

	base := domain.NewUser{
		Username: "carol", FirstName: "Carol", LastName: "Petit",
		Email: "carol@example.com", Role: "client",
		PasswordHash: []byte("h"), PasswordSalt: []byte("s"),
	}
	if _, err := repo.Create(ctx, base); err != nil {
		t.Fatal(err)
	}

	sameEmail := base
	sameEmail.Username = "carol2"
	if _, err := repo.Create(ctx, sameEmail); !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("same email: got %v, want ErrEmailTaken", err)
	}

	sameUsername := base
	sameUsername.Email = "other@example.com"
	if _, err := repo.Create(ctx, sameUsername); !errors.Is(err, domain.ErrUsernameTaken) {
		t.Errorf("same username: got %v, want ErrUsernameTaken", err)
	}
}
