package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

type fakeUserAdmin struct {
	users  []domain.User
	user   domain.User
	err    error
	calls  []string
	create service.AdminUserInput
	update service.AdminUserUpdate
}

func (f *fakeUserAdmin) List(ctx context.Context, q string) ([]domain.User, error) {
	f.calls = append(f.calls, "list:"+q)
	return f.users, f.err
}

func (f *fakeUserAdmin) Create(ctx context.Context, in service.AdminUserInput) (domain.User, error) {
	f.calls = append(f.calls, "create")
	f.create = in
	return f.user, f.err
}

func (f *fakeUserAdmin) Update(ctx context.Context, actor domain.User, id int64, in service.AdminUserUpdate) (domain.User, error) {
	f.calls = append(f.calls, fmt.Sprintf("update:%d:%d", actor.ID, id))
	f.update = in
	return f.user, f.err
}

func (f *fakeUserAdmin) Delete(ctx context.Context, actor domain.User, id int64) error {
	f.calls = append(f.calls, fmt.Sprintf("delete:%d:%d", actor.ID, id))
	return f.err
}

func (f *fakeUserAdmin) Confirm(ctx context.Context, id int64) (domain.User, error) {
	f.calls = append(f.calls, fmt.Sprintf("confirm:%d", id))
	return f.user, f.err
}

func usersApp(auth *fakeAuth, users *fakeUserAdmin) app {
	a := newApp(auth, &fakeCatalog{}, &fakeCart{})
	a.users = users
	return a
}

var someone = domain.User{ID: 5, Username: "sam", FirstName: "Sam", LastName: "Lee", Email: "sam@shop.local", Role: domain.RoleClient}

var userRoutes = []struct{ method, path, body string }{
	{"GET", "/admin/users", ""},
	{"POST", "/admin/users", `{"email":"a@b.co","password":"long-enough","username":"a","first_name":"A","last_name":"B"}`},
	{"PATCH", "/admin/users/5", `{"role":"admin"}`},
	{"DELETE", "/admin/users/5", ""},
	{"POST", "/admin/users/5/confirm", ""},
}

func TestUserRoutesAreAdminOnly(t *testing.T) {
	for _, rt := range userRoutes {
		none := usersApp(&fakeAuth{}, &fakeUserAdmin{}).do(t, rt.method, rt.path, rt.body, "")
		if none.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a token: got %d, want 401", rt.method, rt.path, none.Code)
		}
		users := &fakeUserAdmin{}
		client := usersApp(asClient, users).do(t, rt.method, rt.path, rt.body, "tok")
		if client.Code != http.StatusForbidden || len(users.calls) != 0 {
			t.Errorf("%s %s as a client: got %d, calls %v, want 403 and no call", rt.method, rt.path, client.Code, users.calls)
		}
	}
}

func TestListUsersNeverExposesSecrets(t *testing.T) {
	users := &fakeUserAdmin{users: []domain.User{someone}}
	rec := usersApp(asAdmin, users).do(t, "GET", "/admin/users?q=sam", "", "tok")
	if rec.Code != http.StatusOK || users.calls[0] != "list:sam" {
		t.Fatalf("got %d, calls %v", rec.Code, users.calls)
	}
	var got struct {
		Users []map[string]any `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Users) != 1 {
		t.Fatalf("body %s (%v)", rec.Body.String(), err)
	}
	u := got.Users[0]
	if u["email"] != "sam@shop.local" || u["role"] != "client" || u["first_name"] != "Sam" {
		t.Errorf("user: %v", u)
	}
	for key := range u {
		if strings.Contains(key, "password") || strings.Contains(key, "hash") || strings.Contains(key, "salt") {
			t.Errorf("the response must not contain %q", key)
		}
	}

	empty := usersApp(asAdmin, &fakeUserAdmin{}).do(t, "GET", "/admin/users", "", "tok")
	if strings.TrimSpace(empty.Body.String()) != `{"users":[]}` {
		t.Errorf("no users must give an empty list, got %s", empty.Body.String())
	}
}

func TestCreateUserRoute(t *testing.T) {
	body := `{"email":"sam@shop.local","password":"long-enough","username":"sam","first_name":"Sam","last_name":"Lee","role":"admin","confirmed":true}`
	users := &fakeUserAdmin{user: someone}
	rec := usersApp(asAdmin, users).do(t, "POST", "/admin/users", body, "tok")
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
	}
	if in := users.create; in.Email != "sam@shop.local" || in.Role != "admin" || !in.Confirmed || in.Password != "long-enough" {
		t.Errorf("input: %+v", in)
	}
	if strings.Contains(rec.Body.String(), "long-enough") {
		t.Error("the password must not come back")
	}

	for name, tc := range map[string]struct {
		body string
		err  error
		want int
	}{
		"invalid input":  {body, domain.ErrInvalidInput, http.StatusBadRequest},
		"email taken":    {body, domain.ErrEmailTaken, http.StatusConflict},
		"username taken": {body, domain.ErrUsernameTaken, http.StatusConflict},
		"malformed":      {`{nope`, nil, http.StatusBadRequest},
		"unknown field":  {`{"email":"a@b.co","is_root":true}`, nil, http.StatusBadRequest},
	} {
		rec := usersApp(asAdmin, &fakeUserAdmin{err: tc.err}).do(t, "POST", "/admin/users", tc.body, "tok")
		if rec.Code != tc.want {
			t.Errorf("%s: got %d, want %d", name, rec.Code, tc.want)
		}
	}
}

func TestUpdateUserRoute(t *testing.T) {
	users := &fakeUserAdmin{user: someone}
	rec := usersApp(asAdmin, users).do(t, "PATCH", "/admin/users/5", `{"role":"admin","confirmed":false}`, "tok")
	if rec.Code != http.StatusOK || users.calls[0] != "update:2:5" {
		t.Fatalf("got %d, calls %v", rec.Code, users.calls)
	}
	u := users.update
	if u.Role == nil || *u.Role != "admin" || u.Confirmed == nil || *u.Confirmed != false {
		t.Errorf("present fields must be passed: %+v", u)
	}
	if u.Email != nil || u.Password != nil || u.Username != nil {
		t.Errorf("absent fields must stay nil: %+v", u)
	}

	for name, tc := range map[string]struct {
		path string
		body string
		err  error
		want int
	}{
		"guard or invalid input": {"/admin/users/5", `{"role":"client"}`, domain.ErrInvalidInput, http.StatusBadRequest},
		"email taken":            {"/admin/users/5", `{"email":"x@y.co"}`, domain.ErrEmailTaken, http.StatusConflict},
		"unknown user":           {"/admin/users/5", `{"role":"client"}`, domain.ErrNotFound, http.StatusNotFound},
		"id is not a number":     {"/admin/users/abc", `{"role":"client"}`, nil, http.StatusBadRequest},
		"malformed":              {"/admin/users/5", `[`, nil, http.StatusBadRequest},
	} {
		rec := usersApp(asAdmin, &fakeUserAdmin{err: tc.err}).do(t, "PATCH", tc.path, tc.body, "tok")
		if rec.Code != tc.want {
			t.Errorf("%s: got %d, want %d", name, rec.Code, tc.want)
		}
	}
}

func TestDeleteUserRoute(t *testing.T) {
	users := &fakeUserAdmin{}
	rec := usersApp(asAdmin, users).do(t, "DELETE", "/admin/users/5", "", "tok")
	if rec.Code != http.StatusNoContent || users.calls[0] != "delete:2:5" || rec.Body.Len() != 0 {
		t.Errorf("got %d, calls %v, body %q", rec.Code, users.calls, rec.Body.String())
	}

	for name, tc := range map[string]struct {
		path string
		err  error
		want int
	}{
		"has orders":         {"/admin/users/5", domain.ErrConflict, http.StatusConflict},
		"yourself or last":   {"/admin/users/5", domain.ErrInvalidInput, http.StatusBadRequest},
		"unknown":            {"/admin/users/5", domain.ErrNotFound, http.StatusNotFound},
		"id is not a number": {"/admin/users/x", nil, http.StatusBadRequest},
	} {
		rec := usersApp(asAdmin, &fakeUserAdmin{err: tc.err}).do(t, "DELETE", tc.path, "", "tok")
		if rec.Code != tc.want {
			t.Errorf("%s: got %d, want %d", name, rec.Code, tc.want)
		}
	}
}

func TestConfirmUserRoute(t *testing.T) {
	users := &fakeUserAdmin{user: someone}
	rec := usersApp(asAdmin, users).do(t, "POST", "/admin/users/5/confirm", "", "tok")
	if rec.Code != http.StatusOK || users.calls[0] != "confirm:5" {
		t.Errorf("got %d, calls %v", rec.Code, users.calls)
	}
	if rec := usersApp(asAdmin, &fakeUserAdmin{err: domain.ErrNotFound}).do(t, "POST", "/admin/users/5/confirm", "", "tok"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown user: got %d", rec.Code)
	}
}
