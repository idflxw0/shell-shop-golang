package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

// fakeAuth is a scripted stand-in for the auth service.
type fakeAuth struct {
	registerErr error
	loginRes    service.LoginResult
	loginErr    error
	authUser    domain.User
	authErr     error
	loggedOut   []string
	accountErr  error
	calls       []string
}

func (f *fakeAuth) Register(ctx context.Context, in service.RegisterInput) (domain.User, error) {
	if f.registerErr != nil {
		return domain.User{}, f.registerErr
	}
	return domain.User{ID: 7, Email: in.Email}, nil
}

func (f *fakeAuth) Login(ctx context.Context, email, password string) (service.LoginResult, error) {
	return f.loginRes, f.loginErr
}

func (f *fakeAuth) Logout(ctx context.Context, token string) error {
	f.loggedOut = append(f.loggedOut, token)
	return nil
}

func (f *fakeAuth) ConfirmEmail(ctx context.Context, email, code string) error {
	f.calls = append(f.calls, "confirm:"+email+":"+code)
	return f.accountErr
}

func (f *fakeAuth) ResendConfirmation(ctx context.Context, email string) error {
	f.calls = append(f.calls, "resend:"+email)
	return f.accountErr
}

func (f *fakeAuth) ForgotPassword(ctx context.Context, email string) error {
	f.calls = append(f.calls, "forgot:"+email)
	return f.accountErr
}

func (f *fakeAuth) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	f.calls = append(f.calls, "reset:"+email+":"+code+":"+newPassword)
	return f.accountErr
}

func (f *fakeAuth) Authenticate(ctx context.Context, token string) (domain.User, error) {
	return f.authUser, f.authErr
}

// app is the real router with scripted services behind it.
type app struct {
	auth    *fakeAuth
	catalog *fakeCatalog
	cart    *fakeCart
	orders  *fakeOrders
	admin   *fakeOrderAdmin
	users   *fakeUserAdmin
}

func newApp(auth *fakeAuth, catalog *fakeCatalog, cart *fakeCart) app {
	return app{auth: auth, catalog: catalog, cart: cart, orders: &fakeOrders{}, admin: &fakeOrderAdmin{}, users: &fakeUserAdmin{}}
}

// do sends a request through the router and returns the recorded response.
func (a app) do(t *testing.T, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(NewAuthHandler(a.auth), NewCatalogHandler(a.catalog), NewCartHandler(a.cart), NewOrderHandler(a.orders, a.admin), NewUserAdminHandler(a.users))

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// do is a shortcut for tests that only script the auth service.
func do(t *testing.T, fake *fakeAuth, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	return newApp(fake, &fakeCatalog{}, &fakeCart{}).do(t, method, path, body, token)
}

const registerBody = `{"email":"a@b.co","password":"longenough","username":"al","first_name":"Al","last_name":"Ma"}`

func TestRegisterSuccess(t *testing.T) {
	rec := do(t, &fakeAuth{}, "POST", "/auth/register", registerBody, "")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d, want 201", rec.Code)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["user_id"] != float64(7) {
		t.Errorf("body: got %v", got)
	}
}

func TestRegisterErrors(t *testing.T) {
	tests := []struct {
		name string
		fake *fakeAuth
		body string
		want int
	}{
		{"email taken", &fakeAuth{registerErr: domain.ErrEmailTaken}, registerBody, http.StatusConflict},
		{"invalid input", &fakeAuth{registerErr: domain.ErrInvalidInput}, registerBody, http.StatusBadRequest},
		{"malformed json", &fakeAuth{}, `{not json`, http.StatusBadRequest},
		{"unknown field", &fakeAuth{}, `{"email":"a@b.co","hacker":true}`, http.StatusBadRequest},
		{"unexpected error", &fakeAuth{registerErr: errors.New("boom: table users is locked")}, registerBody, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, tc.fake, "POST", "/auth/register", tc.body, "")
			if rec.Code != tc.want {
				t.Errorf("status: got %d, want %d", rec.Code, tc.want)
			}
			if strings.Contains(rec.Body.String(), "boom") {
				t.Error("internal error details must not reach the client")
			}
		})
	}
}

func TestLogin(t *testing.T) {
	body := `{"email":"a@b.co","password":"longenough"}`

	t.Run("success", func(t *testing.T) {
		fake := &fakeAuth{loginRes: service.LoginResult{Token: "tok123", User: domain.User{Role: domain.RoleClient}}}
		rec := do(t, fake, "POST", "/auth/login", body, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status: got %d, want 200", rec.Code)
		}
		var got map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got["token"] != "tok123" || got["role"] != "client" {
			t.Errorf("body: got %v", got)
		}
	})
	t.Run("bad credentials", func(t *testing.T) {
		rec := do(t, &fakeAuth{loginErr: domain.ErrInvalidCredentials}, "POST", "/auth/login", body, "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status: got %d, want 401", rec.Code)
		}
	})
	t.Run("not confirmed", func(t *testing.T) {
		rec := do(t, &fakeAuth{loginErr: domain.ErrNotConfirmed}, "POST", "/auth/login", body, "")
		if rec.Code != http.StatusForbidden {
			t.Errorf("status: got %d, want 403", rec.Code)
		}
	})
}

func TestLogout(t *testing.T) {
	t.Run("without a token", func(t *testing.T) {
		fake := &fakeAuth{}
		rec := do(t, fake, "POST", "/auth/logout", "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status: got %d, want 401", rec.Code)
		}
		if len(fake.loggedOut) != 0 {
			t.Error("Logout must not run without authentication")
		}
	})
	t.Run("with an unknown token", func(t *testing.T) {
		fake := &fakeAuth{authErr: domain.ErrUnauthorized}
		rec := do(t, fake, "POST", "/auth/logout", "", "dead-token")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status: got %d, want 401", rec.Code)
		}
		if len(fake.loggedOut) != 0 {
			t.Error("Logout must not run for an invalid token")
		}
	})
	t.Run("with a valid token", func(t *testing.T) {
		fake := &fakeAuth{authUser: domain.User{ID: 1}}
		rec := do(t, fake, "POST", "/auth/logout", "", "good-token")
		if rec.Code != http.StatusNoContent {
			t.Errorf("status: got %d, want 204", rec.Code)
		}
		if len(fake.loggedOut) != 1 || fake.loggedOut[0] != "good-token" {
			t.Errorf("loggedOut: got %v", fake.loggedOut)
		}
	})
}

func TestWrongMethod(t *testing.T) {
	rec := do(t, &fakeAuth{}, "GET", "/auth/login", "", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status: got %d, want 405", rec.Code)
	}
}

func TestAccountEndpoints(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		body     string
		err      error
		wantCode int
		wantCall string
	}{
		{"confirm ok", "/auth/confirm", `{"email":"a@b.co","code":"123456"}`, nil, http.StatusOK, "confirm:a@b.co:123456"},
		{"confirm wrong code", "/auth/confirm", `{"email":"a@b.co","code":"000000"}`, domain.ErrInvalidCode, http.StatusBadRequest, "confirm:a@b.co:000000"},
		{"confirm bad json", "/auth/confirm", `{nope`, nil, http.StatusBadRequest, ""},
		{"resend is always accepted", "/auth/confirm/resend", `{"email":"a@b.co"}`, nil, http.StatusAccepted, "resend:a@b.co"},
		{"resend bad json", "/auth/confirm/resend", `{"email":`, nil, http.StatusBadRequest, ""},
		{"forgot is always ok", "/auth/password/forgot", `{"email":"ghost@b.co"}`, nil, http.StatusOK, "forgot:ghost@b.co"},
		{"reset ok", "/auth/password/reset", `{"email":"a@b.co","code":"123456","new_password":"new-password"}`, nil, http.StatusOK, "reset:a@b.co:123456:new-password"},
		{"reset bad code", "/auth/password/reset", `{"email":"a@b.co","code":"1","new_password":"new-password"}`, domain.ErrInvalidCode, http.StatusBadRequest, "reset:a@b.co:1:new-password"},
		{"reset weak password", "/auth/password/reset", `{"email":"a@b.co","code":"123456","new_password":"x"}`, domain.ErrInvalidInput, http.StatusBadRequest, "reset:a@b.co:123456:x"},
		{"reset unknown field", "/auth/password/reset", `{"email":"a@b.co","password":"x"}`, nil, http.StatusBadRequest, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeAuth{accountErr: tc.err}
			rec := do(t, fake, "POST", tc.path, tc.body, "")
			if rec.Code != tc.wantCode {
				t.Errorf("status: got %d, want %d (body %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			got := ""
			if len(fake.calls) > 0 {
				got = fake.calls[0]
			}
			if got != tc.wantCall {
				t.Errorf("service call: got %q, want %q", got, tc.wantCall)
			}
		})
	}
}

// adminRoutes lists every route that is reserved to administrators.
var adminRoutes = []struct{ method, path, body string }{
	{"POST", "/admin/products", `{"name":"x","price_ht_cents":100}`},
	{"GET", "/admin/orders", ""},
	{"POST", "/admin/orders", `{"user_id":1,"items":[{"product_id":1,"qty":1}]}`},
	{"PATCH", "/admin/orders/CMD-1F2S8B/status", `{"status":"payé"}`},
	{"GET", "/admin/users", ""},
	{"POST", "/admin/users", `{"email":"a@b.c"}`},
	{"PATCH", "/admin/users/5", `{"role":"admin"}`},
	{"DELETE", "/admin/users/5", ""},
	{"POST", "/admin/users/5/confirm", ""},
}

func TestAdminRoutesAreGated(t *testing.T) {
	tests := []struct {
		name  string
		fake  *fakeAuth
		token string
		want  int // 0 = "let through": any answer except 401 and 403
	}{
		{"no token", &fakeAuth{}, "", http.StatusUnauthorized},
		{"unknown token", &fakeAuth{authErr: domain.ErrUnauthorized}, "dead", http.StatusUnauthorized},
		{"client", &fakeAuth{authUser: domain.User{ID: 1, Role: domain.RoleClient}}, "tok", http.StatusForbidden},
		{"admin", &fakeAuth{authUser: domain.User{ID: 2, Role: domain.RoleAdmin}}, "tok", 0},
	}
	for _, tc := range tests {
		for _, rt := range adminRoutes {
			t.Run(tc.name+" "+rt.method+" "+rt.path, func(t *testing.T) {
				rec := do(t, tc.fake, rt.method, rt.path, rt.body, tc.token)
				if tc.want == 0 {
					if rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden {
						t.Errorf("an administrator must get through, got %d", rec.Code)
					}
					return
				}
				if rec.Code != tc.want {
					t.Errorf("status: got %d, want %d", rec.Code, tc.want)
				}
			})
		}
	}
}
