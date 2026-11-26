package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

func newModel() Model {
	return New(apiclient.New("http://example.invalid"))
}

// atLogin puts a model on the login screen, which is one step after the welcome menu.
func atLogin(m Model) Model {
	m.screen = screenLogin
	return m
}

func loginModel() Model {
	return atLogin(newModel())
}

// settle behaves like the Bubble Tea runtime for a command: it runs it, delivers the messages it
// produces to Update (and so on, for the commands those return), and returns the final model.
// Timers (spinner, cursor blink) are dropped. The answer of the login command is not delivered
// but returned, so a test can look at the model while the login is still in progress.
func settle(m Model, cmd tea.Cmd) (Model, *loginDoneMsg) {
	m, held := settleHolding(m, cmd)
	for _, msg := range held {
		if d, ok := msg.(loginDoneMsg); ok {
			return m, &d
		}
	}
	return m, nil
}

// settleHolding is settle, but it returns every held-back answer (login and payment) instead of delivering it.
func settleHolding(m Model, cmd tea.Cmd) (Model, []tea.Msg) {
	var held []tea.Msg
	pending := []tea.Cmd{cmd}
	for round := 0; round < 5 && len(pending) > 0; round++ {
		var next []tea.Cmd
		for _, msg := range runAll(pending...) {
			switch msg.(type) {
			case loginDoneMsg, payDoneMsg, accountDoneMsg:
				held = append(held, msg)
				continue
			case spinner.TickMsg:
				continue
			}
			var nc tea.Cmd
			m, nc = update(m, msg)
			if nc != nil {
				next = append(next, nc)
			}
		}
		pending = next
	}
	return m, held
}

// start does what the program does at startup: run Init and deliver its messages.
func start(m Model) Model {
	m, _ = settle(m, m.Init())
	return m
}

// pressEnter sends the enter key and delivers what follows.
func pressEnter(m Model) (Model, *loginDoneMsg) {
	m, cmd := update(m, enter)
	return settle(m, cmd)
}

func update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func typeText(t *testing.T, m Model, text string) Model {
	t.Helper()
	for _, r := range text {
		m, _ = update(m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return m
}

var enter = tea.KeyPressMsg{Code: tea.KeyEnter}

// runAll runs commands concurrently, expands batches, and returns the messages produced within a
// moment. A command that waits for a timer (cursor blink, spinner) is simply abandoned.
func runAll(cmds ...tea.Cmd) []tea.Msg {
	results := make(chan tea.Msg, 256)
	var inflight atomic.Int32
	var spawn func(c tea.Cmd)
	spawn = func(c tea.Cmd) {
		if c == nil {
			return
		}
		inflight.Add(1)
		go func() {
			defer inflight.Add(-1)
			msg := c()
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, child := range batch {
					spawn(child)
				}
			} else if msg != nil {
				results <- msg
			}
		}()
	}
	for _, c := range cmds {
		spawn(c)
	}

	deadline := time.Now().Add(40 * time.Millisecond)
	for inflight.Load() > 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	var out []tea.Msg
	for {
		select {
		case msg := <-results:
			out = append(out, msg)
		default:
			return out
		}
	}
}

func loginServer(t *testing.T, status int, answer string) (*apiclient.Client, *map[string]string) {
	t.Helper()
	got := map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		w.Write([]byte(answer))
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), &got
}

func TestCtrlCQuitsOnEveryScreen(t *testing.T) {
	for _, s := range []screen{screenLogin, screenHome} {
		m := newModel()
		m.screen = s
		_, cmd := update(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		if cmd == nil {
			t.Fatalf("screen %d: ctrl+c must return a command", s)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("screen %d: ctrl+c must quit", s)
		}
	}
}

func TestQTypesInTheFormButQuitsOnTheHomeScreen(t *testing.T) {
	m := typeText(t, start(loginModel()), "q")
	if m.screen != screenLogin {
		t.Fatal("typing q on the login screen must not leave it")
	}

	home := newModel()
	home.screen = screenHome
	_, cmd := update(home, tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("q on the home screen must return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("q on the home screen must quit")
	}
}

func TestLoginScreenShowsTheFormAndTheHints(t *testing.T) {
	v := start(loginModel()).View()
	for _, want := range []string{"Shell Shop", "Email", "Password", "ctrl+c"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("the login view must contain %q:\n%s", want, v.Content)
		}
	}
	if !v.AltScreen {
		t.Error("the app takes over the whole terminal")
	}
}

func TestSubmittingAnEmptyFormShowsAValidationError(t *testing.T) {
	m, _ := pressEnter(start(loginModel()))
	if m.loading {
		t.Error("an empty email must not start a login")
	}
	if !strings.Contains(m.View().Content, "email is required") {
		t.Errorf("the validation error must be shown:\n%s", m.View().Content)
	}
}

func TestLoginFlowSendsTheCredentialsAndShowsTheHomeScreen(t *testing.T) {
	api, got := loginServer(t, http.StatusOK, `{"token":"tok","role":"client"}`)
	m := start(atLogin(New(api)))

	m = typeText(t, m, "me@shop.local")
	m, _ = pressEnter(m)
	m = typeText(t, m, "secret-pass")
	m, done := pressEnter(m)

	if !m.loading {
		t.Fatalf("submitting the form must start the login:\n%s", m.View().Content)
	}
	if !strings.Contains(m.View().Content, "Logging in") {
		t.Error("a spinner message must be shown while waiting")
	}
	if done == nil {
		t.Fatal("the login command must produce a loginDoneMsg")
	}
	if (*got)["email"] != "me@shop.local" || (*got)["password"] != "secret-pass" {
		t.Errorf("credentials sent to the API: %v", *got)
	}

	m, _ = update(m, *done)
	if m.screen != screenHome || m.loading || m.err != "" || m.role != "client" {
		t.Errorf("after a good login: screen %d, loading %v, err %q, role %q", m.screen, m.loading, m.err, m.role)
	}
	if api.Token() != "tok" {
		t.Errorf("the API client must hold the token, got %q", api.Token())
	}
	if !strings.Contains(m.View().Content, "logged in as client") {
		t.Errorf("home view: %s", m.View().Content)
	}
}

func TestFailedLoginShowsABannerAndAFreshForm(t *testing.T) {
	api, _ := loginServer(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
	m := start(atLogin(New(api)))
	m = typeText(t, m, "me@shop.local")
	m, _ = pressEnter(m)
	m = typeText(t, m, "wrong")
	m, done := pressEnter(m)
	if done == nil {
		t.Fatal("the login command must produce a loginDoneMsg")
	}

	m, cmd := update(m, *done)
	m, _ = settle(m, cmd)

	if m.screen != screenLogin || m.loading {
		t.Fatalf("a failed login stays on the login screen: screen %d, loading %v", m.screen, m.loading)
	}
	if m.err != "invalid credentials" || !strings.Contains(m.View().Content, "invalid credentials") {
		t.Errorf("the server's message must be shown, err %q", m.err)
	}
	if !strings.Contains(m.View().Content, "Email") {
		t.Error("a fresh form must be shown so the user can try again")
	}
	if api.Token() != "" {
		t.Error("no token after a failed login")
	}
}

func TestErrorText(t *testing.T) {
	api, _ := loginServer(t, http.StatusConflict, `{"error":"email already taken"}`)
	_, err := api.Register(t.Context(), apiclient.RegisterRequest{})
	if got := ui.ErrorText(err); got != "email already taken" {
		t.Errorf("an API error shows the server's message, got %q", got)
	}

	_, err = apiclient.New("http://127.0.0.1:1").Login(t.Context(), "a", "b")
	if got := ui.ErrorText(err); got != "cannot reach the server" {
		t.Errorf("a network failure shows a generic message, got %q", got)
	}
}

func TestModelIsABubbleTeaModel(t *testing.T) {
	var _ tea.Model = newModel()
}

func homeModel() Model {
	m := newModel()
	m.screen, m.role = screenHome, "client"
	return m
}

func key(s string) tea.KeyPressMsg {
	switch s {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "enter":
		return enter
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

func TestMenuCursorMovesAndStaysInBounds(t *testing.T) {
	m := homeModel()
	m, _ = update(m, key("up"))
	if m.cursor != 0 {
		t.Errorf("up on the first item must stay: %d", m.cursor)
	}
	for _, k := range []string{"down", "j", "down"} {
		m, _ = update(m, key(k))
	}
	if m.cursor != 3 {
		t.Errorf("three downs: cursor %d, want 3", m.cursor)
	}
	m, _ = update(m, key("down"))
	if m.cursor != len(menuItems)-1 {
		t.Errorf("down on the last item must stay: %d", m.cursor)
	}
	m, _ = update(m, key("k"))
	if m.cursor != 2 {
		t.Errorf("k moves up: %d", m.cursor)
	}
}

func TestMenuViewHighlightsTheCursor(t *testing.T) {
	m, _ := update(homeModel(), key("down"))
	view := m.View().Content
	for _, item := range menuItems {
		if !strings.Contains(view, item) {
			t.Errorf("the menu must list %q:\n%s", item, view)
		}
	}
	if !strings.Contains(view, "> Cart") || strings.Contains(view, "> Products") {
		t.Errorf("only the second item is selected:\n%s", view)
	}
	if !strings.Contains(view, "logged in as client") {
		t.Error("the role must be shown")
	}
}

func TestLogoutCallsTheAPIAndReturnsToTheWelcomeMenu(t *testing.T) {
	var gotAuth, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	api := apiclient.New(server.URL)
	api.SetToken("tok")

	m := New(api)
	m.screen, m.role, m.cursor, m.welcomeCursor = screenHome, "client", 3, 2
	m, cmd := update(m, enter)
	if cmd == nil {
		t.Fatal("selecting Log out must start a command")
	}
	msg := cmd()
	if gotPath != "/auth/logout" || gotAuth != "Bearer tok" {
		t.Errorf("request: %s %q", gotPath, gotAuth)
	}
	if _, ok := msg.(logoutDoneMsg); !ok {
		t.Fatalf("got %T", msg)
	}

	m, cmd = update(m, msg)
	m, _ = settle(m, cmd)
	if m.welcomeCursor != 0 {
		t.Errorf("the welcome menu starts on its first entry again: %d", m.welcomeCursor)
	}
	if m.screen != screenWelcome || m.role != "" || m.cursor != 0 {
		t.Errorf("after logout: screen %d, role %q, cursor %d", m.screen, m.role, m.cursor)
	}
	if api.Token() != "" {
		t.Error("the API client must have forgotten the token")
	}
	if !strings.Contains(m.View().Content, "Log in") || !strings.Contains(m.View().Content, "Create an account") {
		t.Errorf("the welcome menu must be shown:\n%s", m.View().Content)
	}
}

func TestLogoutStillLeavesWhenTheServerIsUnreachable(t *testing.T) {
	api := apiclient.New("http://127.0.0.1:1")
	api.SetToken("tok")
	m := New(api)
	m.screen, m.cursor = screenHome, 3

	_, cmd := update(m, enter)
	msg := cmd()
	done, ok := msg.(logoutDoneMsg)
	if !ok || done.err == nil {
		t.Fatalf("got %+v", msg)
	}
	m, _ = update(m, msg)
	if m.screen != screenWelcome || api.Token() != "" {
		t.Errorf("the user must be logged out locally anyway: screen %d, token %q", m.screen, api.Token())
	}
}
