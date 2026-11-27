package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/uitest"
)

// usersAPI is a fake user API with state. Like the real server, it refuses to touch the admin with id 1.
type usersAPI struct {
	mu     sync.Mutex
	users  []map[string]any
	calls  []string
	bodies []map[string]any // bodies of POST and PATCH
	nextID int
}

func newUsersAPI(t *testing.T) (*apiclient.Client, *usersAPI) {
	t.Helper()
	mk := func(id int, name, role string, confirmed bool) map[string]any {
		return map[string]any{"id": id, "username": name, "first_name": strings.ToUpper(name[:1]) + name[1:], "last_name": "Test",
			"email": name + "@shop.local", "role": role, "confirmed": confirmed, "created_at": "2026-11-23T10:00:00Z"}
	}
	f := &usersAPI{nextID: 20, users: []map[string]any{
		mk(1, "boss", "admin", true), mk(7, "mia", "client", true), mk(8, "omar", "client", true), mk(9, "zoe", "client", false),
	}}
	find := func(id int) map[string]any {
		for _, u := range f.users {
			if u["id"] == id {
				return u
			}
		}
		return nil
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, r.Method+" "+r.URL.RequestURI())
		fail := func(status int, msg string) {
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"error":%q}`, msg)
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/") // admin users [id [confirm]]
		var target map[string]any
		if len(parts) >= 3 {
			id, _ := strconv.Atoi(parts[2])
			if target = find(id); target == nil {
				fail(404, "not found")
				return
			}
		}
		var body map[string]any
		if r.Method == "POST" || r.Method == "PATCH" {
			json.NewDecoder(r.Body).Decode(&body)
		}
		switch {
		case r.Method == "GET":
			json.NewEncoder(w).Encode(map[string]any{"users": filtered(f.users, r.URL.Query().Get("q"), "username", "email")})
		case r.Method == "POST" && len(parts) == 2:
			f.bodies = append(f.bodies, body)
			for _, u := range f.users {
				if u["email"] == body["email"] {
					fail(409, "email already taken")
					return
				}
			}
			u := map[string]any{"id": f.nextID, "username": body["username"], "first_name": body["first_name"], "last_name": body["last_name"],
				"email": body["email"], "role": body["role"], "confirmed": body["confirmed"], "created_at": "2026-11-27T09:00:00Z"}
			f.nextID++
			f.users = append(f.users, u)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(u)
		case r.Method == "POST" && len(parts) == 4:
			target["confirmed"] = true
			json.NewEncoder(w).Encode(target)
		case r.Method == "PATCH":
			f.bodies = append(f.bodies, body)
			if target["id"] == 1 && body["role"] != nil {
				fail(400, "you cannot remove your own admin role")
				return
			}
			for k, v := range body {
				if k != "password" {
					target[k] = v
				}
			}
			json.NewEncoder(w).Encode(target)
		case r.Method == "DELETE":
			if target["id"] == 1 {
				fail(400, "you cannot delete your own account")
				return
			}
			for i, u := range f.users {
				if u["id"] == target["id"] {
					f.users = append(f.users[:i], f.users[i+1:]...)
				}
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			fail(404, "not found")
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), f
}

// usersScreen opens the users screen from the menu, with the list loaded.
func usersScreen(t *testing.T) (tea.Model, *usersAPI) {
	t.Helper()
	api, f := newUsersAPI(t)
	m := New(api)
	m.screen, m.cursor = screenMenu, 3
	return uitest.Press(m, "enter"), f
}

func enters(m tea.Model, n int) tea.Model {
	for i := 0; i < n; i++ {
		m = uitest.Press(m, "enter")
	}
	return m
}

// createUser fills the new user form: five typed answers, then the role and the confirmed switch left as they are.
func createUser(m tea.Model, email, username, first, last, password string) tea.Model {
	for _, a := range []string{email, username, first, last, password} {
		m = uitest.Type(m, a)
		m = uitest.Press(m, "enter")
	}
	return enters(m, 2)
}

func TestUsersScreenListsTheAccounts(t *testing.T) {
	m, f := usersScreen(t)
	if len(f.calls) != 1 || f.calls[0] != "GET /admin/users" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "Users", "> 1", "boss", "boss@shop.local", "admin", "mia", "client", "zoe", "not confirmed", "n: new  e: edit  c: confirm  d: delete")
}

func TestSearchingUsers(t *testing.T) {
	m, f := usersScreen(t)
	m = search(m, "omar")
	if f.calls[len(f.calls)-1] != "GET /admin/users?q=omar" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "omar@shop.local")
	refuse(t, m, "mia@shop.local")
	m = search(m, "nobody")
	expect(t, m, "No user found.")
}

func TestCreatingAUser(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "n")
	expect(t, m, "New user", "Email", "Username", "First name", "Last name", "Password", "Role", "Account confirmed?")

	m = createUser(m, "ana@shop.local", "ana", "Ana", "Lopez", "ana-password-1")
	if len(f.bodies) != 1 {
		t.Fatalf("calls: %v", f.calls)
	}
	b := f.bodies[0]
	if b["email"] != "ana@shop.local" || b["username"] != "ana" || b["first_name"] != "Ana" || b["last_name"] != "Lopez" ||
		b["password"] != "ana-password-1" || b["role"] != "client" || b["confirmed"] != true {
		t.Errorf("body: %v", b)
	}
	expect(t, m, "ana created (client, confirmed).", "> 20", "ana@shop.local")
	refuse(t, m, "ana-password-1", "New user")
}

func TestCreatingAnAdministratorAndANotConfirmedAccount(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "n")
	for _, a := range []string{"adm@shop.local", "adm", "Adm", "In", "adm-password-1"} {
		m = uitest.Type(m, a)
		m = uitest.Press(m, "enter")
	}
	m = uitest.Press(m, "down") // role: admin
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "n") // "No" answers and submits at once, like y
	b := f.bodies[len(f.bodies)-1]
	if b["role"] != "admin" || b["confirmed"] != false {
		t.Errorf("body: %v", b)
	}
	expect(t, m, "adm created (admin, not confirmed).")
}

func TestTheUserFormChecksTheAnswers(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "n")
	m = uitest.Type(m, "not-an-email")
	m = uitest.Press(m, "enter")
	expect(t, m, "email must contain @")
	m = uitest.Type(m, "@shop.local")
	m = uitest.Press(m, "enter")
	for _, a := range []string{"x", "X", "Y"} {
		m = uitest.Type(m, a)
		m = uitest.Press(m, "enter")
	}
	m = uitest.Type(m, "short")
	m = uitest.Press(m, "enter")
	expect(t, m, "at least 8 characters")
	if len(f.bodies) != 0 {
		t.Errorf("nothing is sent: %v", f.bodies)
	}
}

func TestARefusedUserKeepsTheAnswersButNotThePassword(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "n")
	m = createUser(m, "mia@shop.local", "mia2", "Mia", "Two", "secret-password-9") // the email is taken
	expect(t, m, "email already taken", "New user")
	v := m.(Model).users.values
	if v == nil || v.email != "mia@shop.local" || v.username != "mia2" || v.firstName != "Mia" || v.lastName != "Two" {
		t.Errorf("the answers are kept: %+v", v)
	}
	if v.password != "" || strings.Contains(view(m), "secret-password-9") {
		t.Error("the password must not stay in the model")
	}
	if len(f.bodies) != 1 {
		t.Errorf("one attempt: %v", f.bodies)
	}
}

func TestThePasswordIsWipedFromTheModelOnSubmit(t *testing.T) {
	m, _ := usersScreen(t)
	m = uitest.Press(m, "n")
	for _, a := range []string{"ana@shop.local", "ana", "Ana", "Lopez", "ana-password-1"} {
		m = uitest.Type(m, a)
		m = uitest.Press(m, "enter")
	}
	m = uitest.Press(m, "enter") // role
	m2, cmd := m.Update(uitest.Enter)
	// Deliver everything except the answer of the API: the request is still running.
	m2, held := uitest.Settle(m2, cmd, func(msg tea.Msg) bool { _, ok := msg.(userSavedMsg); return ok })
	if len(held) != 1 || !m2.(Model).users.loading {
		t.Fatalf("the request must be in progress: held %v", held)
	}
	if got := m2.(Model).users.values; got != nil && got.password != "" {
		t.Errorf("the password is gone while the request runs: %q", got.password)
	}
	if strings.Contains(view(m2), "ana-password-1") {
		t.Error("the password is not on screen")
	}
	uitest.Deliver(m2, held)
}

func TestEditingSendsOnlyWhatChanged(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "down") // omar
	m = uitest.Press(m, "e")
	expect(t, m, "Edit omar", "omar@shop.local", "New password (empty = keep the current one)")

	m = enters(m, 1)        // email unchanged
	m = uitest.Type(m, "2") // username: omar2
	m = enters(m, 6)        // username, first name, last name, password, role and the switch: unchanged
	if len(f.bodies) != 1 || len(f.bodies[0]) != 1 || f.bodies[0]["username"] != "omar2" {
		t.Fatalf("only the username is sent: %v", f.bodies)
	}
	if f.calls[len(f.calls)-2] != "PATCH /admin/users/8" {
		t.Errorf("calls: %v", f.calls)
	}
	expect(t, m, "omar2 updated (client, confirmed).", "> 8")
}

func TestEditingTheRoleAndThePassword(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "e") // mia
	m = enters(m, 4)
	m = uitest.Type(m, "brand-new-pass-1")
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "down") // admin
	m = enters(m, 2)
	b := f.bodies[len(f.bodies)-1]
	if len(b) != 2 || b["role"] != "admin" || b["password"] != "brand-new-pass-1" {
		t.Errorf("body: %v", b)
	}
}

func TestEditingWithoutChangesSendsNothing(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "e")
	before := len(f.calls)
	m = enters(m, 7)
	expect(t, m, "Nothing changed.", "Users")
	if len(f.calls) != before {
		t.Errorf("no request: %v", f.calls[before:])
	}
}

func TestAServerRefusalWhileEditingStaysInTheForm(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "e") // boss, the admin of the fake server: cannot be demoted
	m = enters(m, 5)
	m = uitest.Press(m, "down") // client
	m = enters(m, 2)
	expect(t, m, "you cannot remove your own admin role", "Edit boss")
	if len(f.bodies) != 1 {
		t.Errorf("bodies: %v", f.bodies)
	}
}

func TestConfirmingAnAccount(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "c") // boss is already confirmed
	expect(t, m, "boss is already confirmed.")
	if len(f.calls) != 1 {
		t.Errorf("no request for a confirmed account: %v", f.calls)
	}

	for i := 0; i < 3; i++ {
		m = uitest.Press(m, "down")
	}
	m = uitest.Press(m, "c") // zoe
	if f.calls[len(f.calls)-2] != "POST /admin/users/9/confirm" {
		t.Errorf("calls: %v", f.calls)
	}
	expect(t, m, "zoe is confirmed.", "> 9")
	refuse(t, m, "not confirmed")
}

func TestDeletingAsksFirst(t *testing.T) {
	m, f := usersScreen(t)
	m = uitest.Press(m, "down") // mia
	m = uitest.Press(m, "d")
	expect(t, m, "Delete mia (mia@shop.local)? y: yes, any other key: no")

	m = uitest.Press(m, "n")
	refuse(t, m, "Delete mia")
	expect(t, m, "mia@shop.local")
	if len(f.calls) != 1 {
		t.Errorf("a refused prompt requests nothing: %v", f.calls)
	}

	m = uitest.Press(m, "d")
	m = uitest.Press(m, "y")
	if f.calls[len(f.calls)-2] != "DELETE /admin/users/7" {
		t.Errorf("calls: %v", f.calls)
	}
	expect(t, m, "mia was deleted.")
	refuse(t, m, "mia@shop.local", "Delete mia")
	if m.(Model).users.cursor != 1 {
		t.Errorf("the cursor stays in place: %d", m.(Model).users.cursor)
	}
}

func TestDeletingTheLastLineMovesTheCursorUp(t *testing.T) {
	m, _ := usersScreen(t)
	for i := 0; i < 3; i++ {
		m = uitest.Press(m, "down")
	}
	m = uitest.Press(m, "d")
	m = uitest.Press(m, "y")
	expect(t, m, "zoe was deleted.", "> 8")
}

func TestAServerRefusalWhileDeleting(t *testing.T) {
	m, _ := usersScreen(t)
	m = uitest.Press(m, "d") // boss
	m = uitest.Press(m, "y")
	expect(t, m, "you cannot delete your own account", "boss@shop.local")
}

func TestUsersEscAndErrors(t *testing.T) {
	m, _ := usersScreen(t)
	m = uitest.Press(m, "n")
	m = uitest.Type(m, "half")
	m = uitest.Press(m, "esc")
	expect(t, m, "Users", "n: new")
	refuse(t, m, "half")
	m = uitest.Press(m, "esc")
	expect(t, m, "What would you like to manage?")

	down := New(apiclient.New("http://127.0.0.1:1"))
	down.screen, down.cursor = screenMenu, 3
	expect(t, uitest.Press(down, "enter"), "cannot reach the server", "No user found.")
}

func TestUsersKeysAreIgnoredWhileLoading(t *testing.T) {
	m, f := usersScreen(t)
	for i := 0; i < 3; i++ {
		m = uitest.Press(m, "down")
	}
	m, cmd := m.Update(uitest.Key("c")) // zoe is not confirmed: this starts a request
	before := len(f.calls)
	m, other := m.Update(uitest.Key("d"))
	if other != nil || len(f.calls) != before || m.(Model).users.confirmDelete {
		t.Error("keys must be ignored while a request runs")
	}
	uitest.Settle(m, cmd, nil)
}
