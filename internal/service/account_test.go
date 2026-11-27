package service

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// Extra methods for the fakes defined in login_test.go.

func (f *fakeUserStore) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	c, ok := f.creds[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return c.User, nil
}

func (f *fakeUserStore) SetConfirmed(ctx context.Context, id int64) error {
	for email, c := range f.creds {
		if c.User.ID == id {
			c.User.Confirmed = true
			f.creds[email] = c
			return nil
		}
	}
	return domain.ErrNotFound
}

func (f *fakeUserStore) UpdatePassword(ctx context.Context, id int64, hash, salt []byte) error {
	for email, c := range f.creds {
		if c.User.ID == id {
			c.PasswordHash, c.PasswordSalt = hash, salt
			f.creds[email] = c
			return nil
		}
	}
	return domain.ErrNotFound
}

func (f *fakeSessionStore) DeleteAllForUser(ctx context.Context, userID int64) error {
	for key, s := range f.sessions {
		if s.UserID == userID {
			delete(f.sessions, key)
		}
	}
	return nil
}

// fakeCodeStore keeps verification codes in memory.
type fakeCodeStore struct {
	domain.VerificationCodeRepository
	codes []domain.VerificationCode
}

func (f *fakeCodeStore) Create(ctx context.Context, userID int64, purpose string, codeHash []byte, expiresAt time.Time) (domain.VerificationCode, error) {
	v := domain.VerificationCode{ID: int64(len(f.codes) + 1), UserID: userID, Purpose: purpose, CodeHash: codeHash, ExpiresAt: expiresAt}
	f.codes = append(f.codes, v)
	return v, nil
}

func (f *fakeCodeStore) FindLatest(ctx context.Context, userID int64, purpose string) (domain.VerificationCode, error) {
	for i := len(f.codes) - 1; i >= 0; i-- {
		if f.codes[i].UserID == userID && f.codes[i].Purpose == purpose {
			return f.codes[i], nil
		}
	}
	return domain.VerificationCode{}, domain.ErrNotFound
}

func (f *fakeCodeStore) MarkUsed(ctx context.Context, id int64) error {
	for i := range f.codes {
		if f.codes[i].ID == id && f.codes[i].UsedAt == nil {
			now := time.Now()
			f.codes[i].UsedAt = &now
			return nil
		}
	}
	return domain.ErrNotFound
}

// accountEnv bundles a service with its fakes.
type accountEnv struct {
	svc      *AuthService
	users    *fakeUserStore
	sessions *fakeSessionStore
	codes    *fakeCodeStore
	mailer   *fakeMailer
}

// newAccountEnv returns a service with one user, alice (password "longenough").
func newAccountEnv(t *testing.T, confirmed bool) *accountEnv {
	t.Helper()
	base, sessions := newTestService(t, confirmed)
	users := base.users.(*fakeUserStore)
	codes := &fakeCodeStore{}
	mailer := &fakeMailer{}
	return &accountEnv{
		svc:      NewAuthService(users, sessions, codes, mailer),
		users:    users,
		sessions: sessions,
		codes:    codes,
		mailer:   mailer,
	}
}

var sixDigits = regexp.MustCompile(`\b(\d{6})\b`)

// lastCode returns the 6-digit code found in the last mail sent.
func (e *accountEnv) lastCode(t *testing.T) string {
	t.Helper()
	if len(e.mailer.sent) == 0 {
		t.Fatal("no mail was sent")
	}
	m := sixDigits.FindStringSubmatch(e.mailer.sent[len(e.mailer.sent)-1].body)
	if m == nil {
		t.Fatal("no 6-digit code in the last mail")
	}
	return m[1]
}

func TestConfirmEmail(t *testing.T) {
	ctx := context.Background()
	e := newAccountEnv(t, false)

	if _, err := e.svc.Login(ctx, "alice@example.com", "longenough"); !errors.Is(err, domain.ErrNotConfirmed) {
		t.Fatalf("login before confirming: got %v, want ErrNotConfirmed", err)
	}

	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	code := e.lastCode(t)

	// A wrong code is refused and does not burn the real one.
	if err := e.svc.ConfirmEmail(ctx, "alice@example.com", "000000"); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("wrong code: got %v, want ErrInvalidCode", err)
	}
	// An unknown email gets the same answer.
	if err := e.svc.ConfirmEmail(ctx, "ghost@example.com", code); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("unknown email: got %v, want ErrInvalidCode", err)
	}

	if err := e.svc.ConfirmEmail(ctx, " ALICE@example.com ", code); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Login(ctx, "alice@example.com", "longenough"); err != nil {
		t.Errorf("login after confirming: %v", err)
	}

	// A code works once.
	if err := e.svc.ConfirmEmail(ctx, "alice@example.com", code); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("reused code: got %v, want ErrInvalidCode", err)
	}
}

func TestConfirmEmailRejectsAnExpiredCode(t *testing.T) {
	ctx := context.Background()
	e := newAccountEnv(t, false)
	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	code := e.lastCode(t)

	e.codes.codes[0].ExpiresAt = time.Now().Add(-time.Minute)

	if err := e.svc.ConfirmEmail(ctx, "alice@example.com", code); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("expired code: got %v, want ErrInvalidCode", err)
	}
}

func TestResendConfirmationIsThrottledAndDiscreet(t *testing.T) {
	ctx := context.Background()
	e := newAccountEnv(t, false)

	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if len(e.mailer.sent) != 1 {
		t.Errorf("a second request within a minute must be ignored, %d mails sent", len(e.mailer.sent))
	}

	// Pretend the first code was created 61 seconds ago.
	e.codes.codes[0].ExpiresAt = time.Now().Add(verificationCodeTTL - 61*time.Second)
	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if len(e.mailer.sent) != 2 {
		t.Errorf("after the cooldown a new mail is expected, %d mails sent", len(e.mailer.sent))
	}

	// Unknown and already confirmed accounts: no error, no mail.
	before := len(e.mailer.sent)
	if err := e.svc.ResendConfirmation(ctx, "ghost@example.com"); err != nil {
		t.Errorf("unknown email must not fail, got %v", err)
	}
	confirmed := newAccountEnv(t, true)
	if err := confirmed.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Errorf("confirmed account must not fail, got %v", err)
	}
	if len(e.mailer.sent) != before || len(confirmed.mailer.sent) != 0 {
		t.Error("no mail may be sent for an unknown or an already confirmed account")
	}
}

func TestForgotAndResetPassword(t *testing.T) {
	ctx := context.Background()
	e := newAccountEnv(t, true)

	oldSession, err := e.svc.Login(ctx, "alice@example.com", "longenough")
	if err != nil {
		t.Fatal(err)
	}

	// Unknown email: same silent success, nothing sent.
	if err := e.svc.ForgotPassword(ctx, "ghost@example.com"); err != nil {
		t.Errorf("unknown email must not fail, got %v", err)
	}
	if len(e.mailer.sent) != 0 {
		t.Fatal("no mail may be sent for an unknown email")
	}

	if err := e.svc.ForgotPassword(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	code := e.lastCode(t)

	if err := e.svc.ResetPassword(ctx, "alice@example.com", code, "short"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("short password: got %v, want ErrInvalidInput", err)
	}
	if err := e.svc.ResetPassword(ctx, "alice@example.com", "000000", "brand-new-pass"); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("wrong code: got %v, want ErrInvalidCode", err)
	}

	// The failed attempts above did not burn the code.
	if err := e.svc.ResetPassword(ctx, "alice@example.com", code, "brand-new-pass"); err != nil {
		t.Fatal(err)
	}

	if _, err := e.svc.Authenticate(ctx, oldSession.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("old session after a reset: got %v, want ErrUnauthorized", err)
	}
	if _, err := e.svc.Login(ctx, "alice@example.com", "longenough"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("old password: got %v, want ErrInvalidCredentials", err)
	}
	if _, err := e.svc.Login(ctx, "alice@example.com", "brand-new-pass"); err != nil {
		t.Errorf("new password: %v", err)
	}
	if err := e.svc.ResetPassword(ctx, "alice@example.com", code, "another-new-pass"); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("reused code: got %v, want ErrInvalidCode", err)
	}
}

func TestAConfirmationCodeCannotResetAPassword(t *testing.T) {
	ctx := context.Background()
	e := newAccountEnv(t, false)
	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	code := e.lastCode(t)

	if err := e.svc.ResetPassword(ctx, "alice@example.com", code, "brand-new-pass"); !errors.Is(err, domain.ErrInvalidCode) {
		t.Errorf("got %v, want ErrInvalidCode", err)
	}
}

func TestCodesAreNeverWrittenToTheServerLog(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ctx := context.Background()

	e := newAccountEnv(t, false)
	if err := e.svc.ResendConfirmation(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	confirmationCode := e.lastCode(t)

	confirmed := newAccountEnv(t, true)
	if err := confirmed.svc.ForgotPassword(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	resetCode := confirmed.lastCode(t)

	for name, code := range map[string]string{"confirmation": confirmationCode, "reset": resetCode} {
		if strings.Contains(logs.String(), code) {
			t.Errorf("the %s code must not be in the log: %q", name, logs.String())
		}
	}
}
