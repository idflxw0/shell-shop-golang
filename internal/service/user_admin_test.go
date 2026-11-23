package service

import (
	"context"
	"errors"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// memUsers is an in-memory user repository.
type memUsers struct {
	domain.UserRepository
	users     map[int64]domain.User
	hashes    map[int64][]byte
	hasOrders map[int64]bool
	next      int64
}

func newMemUsers(users ...domain.User) *memUsers {
	m := &memUsers{users: map[int64]domain.User{}, hashes: map[int64][]byte{}, hasOrders: map[int64]bool{}}
	for _, u := range users {
		m.users[u.ID] = u
		m.next = max(m.next, u.ID)
	}
	return m
}

func (m *memUsers) List(ctx context.Context, q string) ([]domain.User, error) {
	var out []domain.User
	for _, u := range m.users {
		out = append(out, u)
	}
	return out, nil
}

func (m *memUsers) Create(ctx context.Context, nu domain.NewUser) (domain.User, error) {
	for _, u := range m.users {
		if u.Email == nu.Email {
			return domain.User{}, domain.ErrEmailTaken
		}
	}
	m.next++
	u := domain.User{ID: m.next, Username: nu.Username, FirstName: nu.FirstName, LastName: nu.LastName, Email: nu.Email, Role: nu.Role}
	m.users[u.ID], m.hashes[u.ID] = u, nu.PasswordHash
	return u, nil
}

func (m *memUsers) FindByID(ctx context.Context, id int64) (domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *memUsers) SetConfirmed(ctx context.Context, id int64) error {
	u, ok := m.users[id]
	if !ok {
		return domain.ErrNotFound
	}
	u.Confirmed = true
	m.users[id] = u
	return nil
}

func (m *memUsers) Update(ctx context.Context, id int64, upd domain.UserUpdate) (domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	if upd.Email != nil {
		u.Email = *upd.Email
	}
	if upd.Username != nil {
		u.Username = *upd.Username
	}
	if upd.FirstName != nil {
		u.FirstName = *upd.FirstName
	}
	if upd.LastName != nil {
		u.LastName = *upd.LastName
	}
	if upd.Role != nil {
		u.Role = *upd.Role
	}
	if upd.Confirmed != nil {
		u.Confirmed = *upd.Confirmed
	}
	if upd.PasswordHash != nil {
		m.hashes[id] = upd.PasswordHash
	}
	m.users[id] = u
	return u, nil
}

func (m *memUsers) Delete(ctx context.Context, id int64) error {
	if m.hasOrders[id] {
		return domain.ErrConflict
	}
	delete(m.users, id)
	return nil
}

func (m *memUsers) CountAdmins(ctx context.Context) (int, error) {
	n := 0
	for _, u := range m.users {
		if u.Role == domain.RoleAdmin {
			n++
		}
	}
	return n, nil
}

var (
	root    = domain.User{ID: 1, Username: "root", Email: "root@shop.local", Role: domain.RoleAdmin}
	second  = domain.User{ID: 2, Username: "second", Email: "second@shop.local", Role: domain.RoleAdmin}
	shopper = domain.User{ID: 3, Username: "shopper", Email: "shopper@shop.local", Role: domain.RoleClient}
)

func TestUserAdminCreate(t *testing.T) {
	ctx := context.Background()
	repo := newMemUsers()
	svc := NewUserAdminService(repo)

	u, err := svc.Create(ctx, AdminUserInput{Email: " New@Shop.local ", Password: "long-enough", Username: "new", FirstName: "N", LastName: "U"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "new@shop.local" || u.Role != domain.RoleClient || u.Confirmed {
		t.Errorf("defaults: %+v", u)
	}
	if h := repo.hashes[u.ID]; len(h) != 32 || string(h) == "long-enough" {
		t.Error("the password must be stored hashed")
	}

	a, err := svc.Create(ctx, AdminUserInput{Email: "boss@shop.local", Password: "long-enough", Username: "boss", FirstName: "B", LastName: "S", Role: domain.RoleAdmin, Confirmed: true})
	if err != nil || a.Role != domain.RoleAdmin || !a.Confirmed || !repo.users[a.ID].Confirmed {
		t.Errorf("admin created confirmed: %+v, %v", a, err)
	}

	bad := map[string]AdminUserInput{
		"unknown role":   {Email: "x@shop.local", Password: "long-enough", Username: "x", FirstName: "X", LastName: "X", Role: "root"},
		"bad email":      {Email: "nope", Password: "long-enough", Username: "x", FirstName: "X", LastName: "X"},
		"short password": {Email: "x@shop.local", Password: "short", Username: "x", FirstName: "X", LastName: "X"},
		"no names":       {Email: "x@shop.local", Password: "long-enough", Username: "x"},
	}
	for name, in := range bad {
		if _, err := svc.Create(ctx, in); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%s: got %v, want ErrInvalidInput", name, err)
		}
	}
	if _, err := svc.Create(ctx, AdminUserInput{Email: "new@shop.local", Password: "long-enough", Username: "dup", FirstName: "D", LastName: "D"}); !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("duplicate email: got %v", err)
	}
}

func TestUserAdminUpdate(t *testing.T) {
	ctx := context.Background()
	repo := newMemUsers(root, second, shopper)
	svc := NewUserAdminService(repo)

	got, err := svc.Update(ctx, root, shopper.ID, AdminUserUpdate{Email: strptr(" Shopper2@Shop.local "), Role: strptr(domain.RoleAdmin), Confirmed: boolptr(true), Password: strptr("another-pass")})
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != "shopper2@shop.local" || got.Role != domain.RoleAdmin || !got.Confirmed || len(repo.hashes[shopper.ID]) != 32 {
		t.Errorf("updated: %+v", got)
	}

	invalid := map[string]AdminUserUpdate{
		"nothing":        {},
		"bad email":      {Email: strptr("nope")},
		"empty name":     {FirstName: strptr("  ")},
		"empty username": {Username: strptr("")},
		"unknown role":   {Role: strptr("root")},
		"short password": {Password: strptr("short")},
	}
	for name, in := range invalid {
		if _, err := svc.Update(ctx, root, shopper.ID, in); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%s: got %v, want ErrInvalidInput", name, err)
		}
	}
	if _, err := svc.Update(ctx, root, 99, AdminUserUpdate{FirstName: strptr("x")}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: got %v", err)
	}
}

func TestUserAdminUpdateGuardsTheAdminRole(t *testing.T) {
	ctx := context.Background()
	client := strptr(domain.RoleClient)

	t.Run("nobody removes their own admin role", func(t *testing.T) {
		svc := NewUserAdminService(newMemUsers(root, second))
		if _, err := svc.Update(ctx, root, root.ID, AdminUserUpdate{Role: client}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("got %v, want ErrInvalidInput", err)
		}
	})
	t.Run("another admin can be demoted while one remains", func(t *testing.T) {
		svc := NewUserAdminService(newMemUsers(root, second))
		if u, err := svc.Update(ctx, root, second.ID, AdminUserUpdate{Role: client}); err != nil || u.Role != domain.RoleClient {
			t.Errorf("got %+v, %v", u, err)
		}
	})
	t.Run("the last admin cannot be demoted", func(t *testing.T) {
		svc := NewUserAdminService(newMemUsers(root, shopper))
		if _, err := svc.Update(ctx, shopper, root.ID, AdminUserUpdate{Role: client}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("got %v, want ErrInvalidInput", err)
		}
	})
	t.Run("a role change that keeps the role is harmless", func(t *testing.T) {
		svc := NewUserAdminService(newMemUsers(root))
		if _, err := svc.Update(ctx, root, root.ID, AdminUserUpdate{Role: strptr(domain.RoleAdmin)}); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestUserAdminDelete(t *testing.T) {
	ctx := context.Background()

	t.Run("deletes a client", func(t *testing.T) {
		repo := newMemUsers(root, shopper)
		if err := NewUserAdminService(repo).Delete(ctx, root, shopper.ID); err != nil {
			t.Fatal(err)
		}
		if _, ok := repo.users[shopper.ID]; ok {
			t.Error("the user must be gone")
		}
	})
	t.Run("not yourself", func(t *testing.T) {
		if err := NewUserAdminService(newMemUsers(root, second)).Delete(ctx, root, root.ID); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("got %v, want ErrInvalidInput", err)
		}
	})
	t.Run("another admin while one remains", func(t *testing.T) {
		if err := NewUserAdminService(newMemUsers(root, second)).Delete(ctx, root, second.ID); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("not the last admin", func(t *testing.T) {
		if err := NewUserAdminService(newMemUsers(root, shopper)).Delete(ctx, shopper, root.ID); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("got %v, want ErrInvalidInput", err)
		}
	})
	t.Run("a user with orders is a conflict", func(t *testing.T) {
		repo := newMemUsers(root, shopper)
		repo.hasOrders[shopper.ID] = true
		if err := NewUserAdminService(repo).Delete(ctx, root, shopper.ID); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("got %v, want ErrConflict", err)
		}
	})
	t.Run("unknown user", func(t *testing.T) {
		if err := NewUserAdminService(newMemUsers(root)).Delete(ctx, root, 99); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("got %v, want ErrNotFound", err)
		}
	})
}

func TestUserAdminConfirm(t *testing.T) {
	ctx := context.Background()
	svc := NewUserAdminService(newMemUsers(root, shopper))

	u, err := svc.Confirm(ctx, shopper.ID)
	if err != nil || !u.Confirmed {
		t.Errorf("got %+v, %v", u, err)
	}
	if _, err := svc.Confirm(ctx, 99); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: got %v", err)
	}
}

func strptr(s string) *string { return &s }
func boolptr(b bool) *bool    { return &b }
