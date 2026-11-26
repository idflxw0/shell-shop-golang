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
)

func newModel() Model {
	return New(apiclient.New("http://example.invalid"))
}

// settle behaves like the Bubble Tea runtime for a command: it runs it, delivers the messages it
// produces to Update (and so on, for the commands those return), and returns the final model.
// Timers (spinner, cursor blink) are dropped. The answer of the login command is not delivered
// but returned, so a test can look at the model while the login is still in progress.
func settle(m Model, cmd tea.Cmd) (Model, *loginDoneMsg) {
	var done *loginDoneMsg
	pending := []tea.Cmd{cmd}
	for round := 0; round < 5 && len(pending) > 0; round++ {
		var next []tea.Cmd
		for _, msg := range runAll(pending...) {
			switch msg := msg.(type) {
			case loginDoneMsg:
				done = &msg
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
	return m, done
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
	m := typeText(t, start(newModel()), "q")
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
	v := start(newModel()).View()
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
	m, _ := pressEnter(start(newModel()))
	if m.loading {
		t.Error("an empty email must not start a login")
	}
	if !strings.Contains(m.View().Content, "email is required") {
		t.Errorf("the validation error must be shown:\n%s", m.View().Content)
	}
}

func TestLoginFlowSendsTheCredentialsAndShowsTheHomeScreen(t *testing.T) {
	api, got := loginServer(t, http.StatusOK, `{"token":"tok","role":"client"}`)
	m := start(New(api))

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
	m := start(New(api))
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
	if got := errorText(err); got != "email already taken" {
		t.Errorf("an API error shows the server's message, got %q", got)
	}

	_, err = apiclient.New("http://127.0.0.1:1").Login(t.Context(), "a", "b")
	if got := errorText(err); got != "cannot reach the server" {
		t.Errorf("a network failure shows a generic message, got %q", got)
	}
}

func TestModelIsABubbleTeaModel(t *testing.T) {
	var _ tea.Model = newModel()
}
