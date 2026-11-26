package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoginStoresTheTokenAndSendsTheCredentials(t *testing.T) {
	var gotPath string
	var gotBody map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Write([]byte(`{"token":"tok-123","role":"admin"}`))
	}))
	defer server.Close()

	c := New(server.URL)
	res, err := c.Login(context.Background(), "me@shop.local", "secret-pass")
	if err != nil {
		t.Fatal(err)
	}

	if gotPath != "/auth/login" || gotBody["email"] != "me@shop.local" || gotBody["password"] != "secret-pass" {
		t.Errorf("request: %s %v", gotPath, gotBody)
	}
	if res.Token != "tok-123" || res.Role != "admin" {
		t.Errorf("result: %+v", res)
	}
	if c.Token() != "tok-123" {
		t.Errorf("the client must keep the token for later calls, got %q", c.Token())
	}
}

func TestLoginFailureKeepsNoToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid credentials"}`))
	}))
	defer server.Close()

	c := New(server.URL)
	res, err := c.Login(context.Background(), "me@shop.local", "wrong")

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Message != "invalid credentials" {
		t.Errorf("got %v", err)
	}
	if res != (LoginResult{}) || c.Token() != "" {
		t.Errorf("a failed login must not leave a result (%+v) or a token (%q)", res, c.Token())
	}
}

func TestLaterCallsUseTheTokenFromLogin(t *testing.T) {
	var auth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/login" {
			w.Write([]byte(`{"token":"abc","role":"client"}`))
			return
		}
		auth = r.Header.Get("Authorization")
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := New(server.URL)
	if _, err := c.Login(context.Background(), "a@b.co", "pw"); err != nil {
		t.Fatal(err)
	}
	if err := c.do(context.Background(), "GET", "/cart", nil, nil); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer abc" {
		t.Errorf("Authorization after login: got %q, want \"Bearer abc\"", auth)
	}
}

func TestRegisterSendsTheFieldsWithTheServerNamesAndReturnsTheUserID(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"user_id":42}`))
	}))
	defer server.Close()

	c := New(server.URL)
	id, err := c.Register(context.Background(), RegisterRequest{
		Email: "a@b.co", Password: "long-enough", Username: "al", FirstName: "Al", LastName: "Ma",
	})
	if err != nil || id != 42 {
		t.Fatalf("got %d, %v", id, err)
	}
	if gotPath != "/auth/register" {
		t.Errorf("path: %s", gotPath)
	}
	for key, want := range map[string]string{
		"email": "a@b.co", "password": "long-enough", "username": "al", "first_name": "Al", "last_name": "Ma",
	} {
		if gotBody[key] != want {
			t.Errorf("%s: got %v, want %q (the JSON names must match the server's)", key, gotBody[key], want)
		}
	}
	if c.Token() != "" {
		t.Error("registering must not log in")
	}
}

func TestRegisterReportsTheServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":"email already taken"}`))
	}))
	defer server.Close()

	id, err := New(server.URL).Register(context.Background(), RegisterRequest{Email: "a@b.co"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 409 || id != 0 {
		t.Errorf("got %d, %v", id, err)
	}
}

func TestLogoutSendsTheTokenAndForgetsIt(t *testing.T) {
	var gotAuth, gotMethod, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotMethod, gotPath = r.Header.Get("Authorization"), r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	c := New(server.URL)
	c.SetToken("tok")
	if err := c.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotMethod != "POST" || gotPath != "/auth/logout" || gotAuth != "Bearer tok" {
		t.Errorf("request: %s %s %q", gotMethod, gotPath, gotAuth)
	}
	if c.Token() != "" {
		t.Error("the client must forget the token after a logout")
	}
}

func TestLogoutForgetsTheTokenEvenWhenTheServerRefuses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer server.Close()

	c := New(server.URL)
	c.SetToken("expired")
	err := c.Logout(context.Background())

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 401 {
		t.Errorf("the error must still be reported: %v", err)
	}
	if c.Token() != "" {
		t.Error("a dead token must not be kept")
	}
}

func TestAccountCallsSendTheRightRequests(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		call     func(c *Client) error
		wantPath string
		wantBody map[string]string
	}{
		{"Confirm", func(c *Client) error { return c.Confirm(ctx, "a@b.co", "123456") },
			"/auth/confirm", map[string]string{"email": "a@b.co", "code": "123456"}},
		{"ResendConfirmation", func(c *Client) error { return c.ResendConfirmation(ctx, "a@b.co") },
			"/auth/confirm/resend", map[string]string{"email": "a@b.co"}},
		{"ForgotPassword", func(c *Client) error { return c.ForgotPassword(ctx, "a@b.co") },
			"/auth/password/forgot", map[string]string{"email": "a@b.co"}},
		{"ResetPassword", func(c *Client) error { return c.ResetPassword(ctx, "a@b.co", "123456", "new-secret") },
			"/auth/password/reset", map[string]string{"email": "a@b.co", "code": "123456", "new_password": "new-secret"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotBody map[string]string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				json.NewDecoder(r.Body).Decode(&gotBody)
				w.Write([]byte(`{"message":"ok"}`))
			}))
			defer server.Close()

			if err := tc.call(New(server.URL)); err != nil {
				t.Fatal(err)
			}
			if gotMethod != "POST" || gotPath != tc.wantPath {
				t.Errorf("request: %s %s, want POST %s", gotMethod, gotPath, tc.wantPath)
			}
			if len(gotBody) != len(tc.wantBody) {
				t.Errorf("body: got %v, want %v", gotBody, tc.wantBody)
			}
			for k, want := range tc.wantBody {
				if gotBody[k] != want {
					t.Errorf("body[%q]: got %q, want %q", k, gotBody[k], want)
				}
			}
		})
	}
}

func TestAccountCallsReturnTheServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid or expired code"}`))
	}))
	defer server.Close()

	err := New(server.URL).Confirm(context.Background(), "a@b.co", "000000")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Message != "invalid or expired code" {
		t.Errorf("got %v", err)
	}
}
