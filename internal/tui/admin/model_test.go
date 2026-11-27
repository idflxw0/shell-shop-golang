package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/uitest"
)

// fakeAPI answers login (one admin, one customer) and logout, and records the calls.
type fakeAPI struct {
	calls []string
	auth  []string
}

func newFakeAPI(t *testing.T) (*apiclient.Client, *fakeAPI) {
	t.Helper()
	f := &fakeAPI{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		f.auth = append(f.auth, r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/auth/login":
			var body map[string]string
			json.NewDecoder(r.Body).Decode(&body)
			switch {
			case body["email"] == "boss@shop.local" && body["password"] == "boss-password":
				w.Write([]byte(`{"token":"admin-token","role":"admin"}`))
			case body["email"] == "mia@shop.local" && body["password"] == "mia-password":
				w.Write([]byte(`{"token":"client-token","role":"client"}`))
			default:
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"invalid credentials"}`))
			}
		case "/auth/logout":
			w.Write([]byte(`{"message":"logged out"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), f
}

func isLoginDone(msg tea.Msg) bool {
	_, ok := msg.(loginDoneMsg)
	return ok
}

// logIn types the credentials, submits them and returns the model while the request is in progress.
func logIn(t *testing.T, m tea.Model, email, password string) (tea.Model, []tea.Msg) {
	t.Helper()
	m = uitest.Type(m, email)
	m = uitest.Press(m, "enter")
	m = uitest.Type(m, password)
	m, cmd := m.Update(uitest.Enter)
	return uitest.Settle(m, cmd, isLoginDone)
}

func loggedInAsAdmin(t *testing.T) (tea.Model, *fakeAPI, *apiclient.Client) {
	t.Helper()
	api, f := newFakeAPI(t)
	m := uitest.Start(New(api))
	m, held := logIn(t, m, "boss@shop.local", "boss-password")
	return uitest.Deliver(m, held), f, api
}

func TestLoginScreenShowsTheFormAndTheHints(t *testing.T) {
	api, _ := newFakeAPI(t)
	view := uitest.Content(uitest.Start(New(api)))
	for _, want := range []string{"Administration", "Email", "Password", "up: previous field", "ctrl+c: quit"} {
		if !strings.Contains(view, want) {
			t.Errorf("the login view must contain %q:\n%s", want, view)
		}
	}
}

func TestAnAdministratorReachesTheMenu(t *testing.T) {
	api, f := newFakeAPI(t)
	m := uitest.Start(New(api))
	m, held := logIn(t, m, "boss@shop.local", "boss-password")
	if !strings.Contains(uitest.Content(m), "Logging in") {
		t.Errorf("a spinner shows while logging in:\n%s", uitest.Content(m))
	}
	if strings.Contains(uitest.Content(m), "boss-password") {
		t.Error("the password must not stay on screen")
	}
	m = uitest.Deliver(m, held)

	view := uitest.Content(m)
	for _, want := range []string{"> Orders", "Products", "Users", "Log out"} {
		if !strings.Contains(view, want) {
			t.Errorf("the menu must contain %q:\n%s", want, view)
		}
	}
	if api.Token() != "admin-token" || len(f.calls) != 1 {
		t.Errorf("token %q, calls %v", api.Token(), f.calls)
	}
}

func TestACustomerIsRefusedAndLoggedOut(t *testing.T) {
	api, f := newFakeAPI(t)
	m := uitest.Start(New(api))
	m, held := logIn(t, m, "mia@shop.local", "mia-password")
	m = uitest.Deliver(m, held)

	view := uitest.Content(m)
	if !strings.Contains(view, notAdminMessage) || !strings.Contains(view, "Email") || strings.Contains(view, "Log out") {
		t.Errorf("a customer stays on the login screen with a banner:\n%s", view)
	}
	if api.Token() != "" {
		t.Errorf("the customer's session must be closed, token %q", api.Token())
	}
	if len(f.calls) != 2 || f.calls[1] != "POST /auth/logout" || f.auth[1] != "Bearer client-token" {
		t.Errorf("the session is closed on the server too: %v %v", f.calls, f.auth)
	}
}

func TestWrongCredentialsShowABannerAndAFreshForm(t *testing.T) {
	api, _ := newFakeAPI(t)
	m := uitest.Start(New(api))
	m, held := logIn(t, m, "boss@shop.local", "wrong-password")
	m = uitest.Deliver(m, held)
	view := uitest.Content(m)
	if !strings.Contains(view, "invalid credentials") || !strings.Contains(view, "Email") {
		t.Errorf("view:\n%s", view)
	}
	if strings.Contains(view, "wrong-password") || strings.Contains(view, "boss@shop.local") {
		t.Error("the form must be empty again")
	}
}

func TestEmptyFormShowsAValidationError(t *testing.T) {
	api, f := newFakeAPI(t)
	m := uitest.Start(New(api))
	m = uitest.Press(m, "enter")
	if !strings.Contains(uitest.Content(m), "email is required") || len(f.calls) != 0 {
		t.Errorf("nothing is sent:\n%s", uitest.Content(m))
	}
}

func TestMenuMovesAndStopsAtTheEnds(t *testing.T) {
	m, _, _ := loggedInAsAdmin(t)
	m = uitest.Press(m, "up")
	if !strings.Contains(uitest.Content(m), "> Orders") {
		t.Error("up on the first entry stays")
	}
	for i := 0; i < 8; i++ {
		m = uitest.Press(m, "down")
	}
	if !strings.Contains(uitest.Content(m), "> Log out") {
		t.Errorf("down stops on the last entry:\n%s", uitest.Content(m))
	}
}

func TestQuitKeys(t *testing.T) {
	m, _, _ := loggedInAsAdmin(t)
	for _, k := range []tea.KeyPressMsg{uitest.Key("q"), {Code: 'c', Mod: tea.ModCtrl}} {
		_, cmd := m.Update(k)
		if cmd == nil {
			t.Fatalf("%q must quit", k.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("%q must quit", k.String())
		}
	}
}

func TestLogoutClosesTheSessionAndShowsTheLoginForm(t *testing.T) {
	m, f, api := loggedInAsAdmin(t)
	for i := 0; i < len(menuItems)-1; i++ {
		m = uitest.Press(m, "down")
	}
	m = uitest.Press(m, "enter")
	if f.calls[len(f.calls)-1] != "POST /auth/logout" || f.auth[len(f.auth)-1] != "Bearer admin-token" {
		t.Errorf("calls %v", f.calls)
	}
	if api.Token() != "" || !strings.Contains(uitest.Content(m), "Email") {
		t.Errorf("token %q:\n%s", api.Token(), uitest.Content(m))
	}
}

func TestLogoutStillLeavesWhenTheServerIsUnreachable(t *testing.T) {
	api := apiclient.New("http://127.0.0.1:1")
	api.SetToken("tok")
	m := New(api)
	m.screen, m.cursor = screenMenu, len(menuItems)-1
	next := uitest.Press(m, "enter")
	if next.(Model).screen != screenLogin || api.Token() != "" {
		t.Errorf("the user must be logged out locally anyway")
	}
}

func TestUnbuiltEntriesSayTheyAreNotAvailable(t *testing.T) {
	m, _, _ := loggedInAsAdmin(t)
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "enter")
	if !strings.Contains(uitest.Content(m), "Products is not available yet.") {
		t.Errorf("view:\n%s", uitest.Content(m))
	}
}
