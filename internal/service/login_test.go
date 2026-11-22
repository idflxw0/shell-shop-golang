package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeUserStore holds known users, keyed by email.
type fakeUserStore struct {
	domain.UserRepository
	creds map[string]domain.UserCredentials
}

func (f *fakeUserStore) FindCredentialsByEmail(ctx context.Context, email string) (domain.UserCredentials, error) {
	c, ok := f.creds[email]
	if !ok {
		return domain.UserCredentials{}, domain.ErrNotFound
	}
	return c, nil
}

func (f *fakeUserStore) FindByID(ctx context.Context, id int64) (domain.User, error) {
	for _, c := range f.creds {
		if c.User.ID == id {
			return c.User, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

// fakeSessionStore keeps sessions in memory, keyed by the token hash.
type fakeSessionStore struct {
	domain.SessionRepository
	sessions map[string]domain.Session
}

func (f *fakeSessionStore) Create(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time) (domain.Session, error) {
	s := domain.Session{TokenHash: tokenHash, UserID: userID, CreatedAt: time.Now(), ExpiresAt: expiresAt}
	f.sessions[string(tokenHash)] = s
	return s, nil
}

func (f *fakeSessionStore) FindByTokenHash(ctx context.Context, tokenHash []byte) (domain.Session, error) {
	s, ok := f.sessions[string(tokenHash)]
	if !ok {
		return domain.Session{}, domain.ErrNotFound
	}
	return s, nil
}

func (f *fakeSessionStore) Delete(ctx context.Context, tokenHash []byte) error {
	delete(f.sessions, string(tokenHash))
	return nil
}

// newTestService returns a service with one user, alice, whose password is "longenough".
func newTestService(t *testing.T, confirmed bool) (*AuthService, *fakeSessionStore) {
	t.Helper()
	hash, salt, err := auth.HashPassword("longenough")
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUserStore{creds: map[string]domain.UserCredentials{
		"alice@example.com": {
			User:         domain.User{ID: 1, Email: "alice@example.com", Role: domain.RoleClient, Confirmed: confirmed},
			PasswordHash: hash,
			PasswordSalt: salt,
		},
	}}
	sessions := &fakeSessionStore{sessions: map[string]domain.Session{}}
	return NewAuthService(users, sessions, nil, nil), sessions
}

func TestLoginSuccess(t *testing.T) {
	svc, sessions := newTestService(t, true)

	res, err := svc.Login(context.Background(), "  ALICE@example.com ", "longenough")
	if err != nil {
		t.Fatal(err)
	}
	if res.Token == "" || res.User.ID != 1 {
		t.Errorf("unexpected result: %+v", res)
	}
	if _, ok := sessions.sessions[string(auth.HashToken(res.Token))]; !ok {
		t.Error("the session must be stored under the hash of the token")
	}
	if _, ok := sessions.sessions[res.Token]; ok {
		t.Error("the raw token must never be stored")
	}
}

func TestLoginFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("unknown email", func(t *testing.T) {
		svc, _ := newTestService(t, true)
		_, err := svc.Login(ctx, "nobody@example.com", "longenough")
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("got %v, want ErrInvalidCredentials", err)
		}
	})
	t.Run("wrong password", func(t *testing.T) {
		svc, _ := newTestService(t, true)
		_, err := svc.Login(ctx, "alice@example.com", "wrong-password")
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("got %v, want ErrInvalidCredentials", err)
		}
	})
	t.Run("not confirmed", func(t *testing.T) {
		svc, _ := newTestService(t, false)
		_, err := svc.Login(ctx, "alice@example.com", "longenough")
		if !errors.Is(err, domain.ErrNotConfirmed) {
			t.Errorf("got %v, want ErrNotConfirmed", err)
		}
	})
}

func TestAuthenticateAndLogout(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t, true)

	res, err := svc.Login(ctx, "alice@example.com", "longenough")
	if err != nil {
		t.Fatal(err)
	}

	user, err := svc.Authenticate(ctx, res.Token)
	if err != nil || user.ID != 1 {
		t.Fatalf("Authenticate: got %+v, %v", user, err)
	}

	if err := svc.Logout(ctx, res.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, res.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("after logout: got %v, want ErrUnauthorized", err)
	}
	if err := svc.Logout(ctx, res.Token); err != nil {
		t.Errorf("logging out twice must not fail, got %v", err)
	}
}

func TestAuthenticateRejectsExpiredSession(t *testing.T) {
	ctx := context.Background()
	svc, sessions := newTestService(t, true)

	hash := auth.HashToken("old-token")
	sessions.sessions[string(hash)] = domain.Session{
		TokenHash: hash, UserID: 1, ExpiresAt: time.Now().Add(-time.Hour),
	}

	if _, err := svc.Authenticate(ctx, "old-token"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("got %v, want ErrUnauthorized", err)
	}
	if _, ok := sessions.sessions[string(hash)]; ok {
		t.Error("the expired session should have been deleted")
	}
}
