package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func mkUser(t *testing.T, repo *UserRepo, name, role string) domain.User {
	t.Helper()
	u, err := repo.Create(context.Background(), domain.NewUser{
		Username: name, FirstName: "First" + name, LastName: "Last" + name, Email: name + "@example.com",
		Role: role, PasswordHash: []byte("hash"), PasswordSalt: []byte("salt"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func strp(s string) *string { return &s }
func boolp(b bool) *bool    { return &b }

func TestUserRepo_List(t *testing.T) {
	repo := NewUserRepo(newTestDB(t))
	ctx := context.Background()
	alice := mkUser(t, repo, "alice", domain.RoleClient)
	bob := mkUser(t, repo, "bob", domain.RoleAdmin)

	all, err := repo.List(ctx, "")
	if err != nil || len(all) != 2 || all[0].ID != alice.ID || all[1].ID != bob.ID {
		t.Fatalf("all users in id order: %+v, %v", all, err)
	}

	for q, want := range map[string]int{"ALI": 1, "example.com": 2, "lastbob": 1, "  bob ": 1, "nobody": 0, "%": 0, "_": 0} {
		got, err := repo.List(ctx, q)
		if err != nil || len(got) != want {
			t.Errorf("List(%q): got %d users, want %d (%v)", q, len(got), want, err)
		}
	}
}

func TestUserRepo_UpdateChangesOnlyTheGivenFields(t *testing.T) {
	repo := NewUserRepo(newTestDB(t))
	ctx := context.Background()
	u := mkUser(t, repo, "carol", domain.RoleClient)

	got, err := repo.Update(ctx, u.ID, domain.UserUpdate{Role: strp(domain.RoleAdmin), Confirmed: boolp(true), FirstName: strp("Caroline")})
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != domain.RoleAdmin || !got.Confirmed || got.FirstName != "Caroline" {
		t.Errorf("updated fields: %+v", got)
	}
	if got.Email != u.Email || got.Username != u.Username || got.LastName != u.LastName {
		t.Errorf("the other fields must be untouched: %+v", got)
	}

	same, err := repo.Update(ctx, u.ID, domain.UserUpdate{})
	if err != nil || same.ID != u.ID {
		t.Errorf("an empty update returns the user: %+v, %v", same, err)
	}
}

func TestUserRepo_UpdatePassword(t *testing.T) {
	repo := NewUserRepo(newTestDB(t))
	ctx := context.Background()
	u := mkUser(t, repo, "dave", domain.RoleClient)

	if _, err := repo.Update(ctx, u.ID, domain.UserUpdate{PasswordHash: []byte("new-hash"), PasswordSalt: []byte("new-salt")}); err != nil {
		t.Fatal(err)
	}
	creds, err := repo.FindCredentialsByEmail(ctx, u.Email)
	if err != nil || string(creds.PasswordHash) != "new-hash" || string(creds.PasswordSalt) != "new-salt" {
		t.Errorf("credentials: %+v, %v", creds, err)
	}
}

func TestUserRepo_UpdateErrors(t *testing.T) {
	repo := NewUserRepo(newTestDB(t))
	ctx := context.Background()
	erin := mkUser(t, repo, "erin", domain.RoleClient)
	frank := mkUser(t, repo, "frank", domain.RoleClient)

	if _, err := repo.Update(ctx, frank.ID, domain.UserUpdate{Email: &erin.Email}); !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("email taken: got %v", err)
	}
	if _, err := repo.Update(ctx, frank.ID, domain.UserUpdate{Username: &erin.Username}); !errors.Is(err, domain.ErrUsernameTaken) {
		t.Errorf("username taken: got %v", err)
	}
	if _, err := repo.Update(ctx, 99999, domain.UserUpdate{FirstName: strp("x")}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: got %v", err)
	}
	if _, err := repo.Update(ctx, frank.ID, domain.UserUpdate{Role: strp("superuser")}); err == nil {
		t.Error("the database must refuse an unknown role")
	}
	if got, _ := repo.FindByID(ctx, frank.ID); got.Role != domain.RoleClient {
		t.Error("a refused update must change nothing")
	}
}

func TestUserRepo_DeleteRemovesTheirData(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepo(db)
	ctx := context.Background()
	u := mkUser(t, repo, "gina", domain.RoleClient)

	if _, err := NewSessionRepo(db).Create(ctx, []byte("tok"), u.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewVerificationCodeRepo(db).Create(ctx, u.ID, domain.PurposeConfirm, []byte("code"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCartRepo(db).GetOrCreate(ctx, u.ID); err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, u.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("the user must be gone: %v", err)
	}
	for _, table := range []string{"sessions", "verification_codes", "carts"} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s must be empty after the user is deleted: %d, %v", table, n, err)
		}
	}
	if err := repo.Delete(ctx, u.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("deleting again: got %v, want ErrNotFound", err)
	}
}

func TestUserRepo_DeleteIsRefusedWhenOrdersExist(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	users := NewUserRepo(f.db)
	if _, err := f.orders.Create(ctx, f.newOrder(domain.StatusPaid)); err != nil {
		t.Fatal(err)
	}

	if err := users.Delete(ctx, f.client.ID); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("a user with orders: got %v, want ErrConflict", err)
	}
	if _, err := users.FindByID(ctx, f.client.ID); err != nil {
		t.Errorf("the user must still exist: %v", err)
	}

	// An admin who changed an order status is referenced by its history.
	o, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))
	if _, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPaid, domain.StatusShipping, "", f.admin.ID); err != nil {
		t.Fatal(err)
	}
	if err := users.Delete(ctx, f.admin.ID); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("an admin referenced by the order history: got %v, want ErrConflict", err)
	}
}

func TestUserRepo_CountAdmins(t *testing.T) {
	repo := NewUserRepo(newTestDB(t))
	ctx := context.Background()
	mkUser(t, repo, "hal", domain.RoleClient)
	if n, err := repo.CountAdmins(ctx); err != nil || n != 0 {
		t.Errorf("no admin yet: %d, %v", n, err)
	}
	mkUser(t, repo, "ida", domain.RoleAdmin)
	mkUser(t, repo, "jon", domain.RoleAdmin)
	if n, err := repo.CountAdmins(ctx); err != nil || n != 2 {
		t.Errorf("two admins: %d, %v", n, err)
	}
}
