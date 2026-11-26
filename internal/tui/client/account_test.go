package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

type account struct {
	password  string
	confirmed bool
}

// authShop is a fake auth API with state: accounts, a confirmation code, and the last body of each endpoint.
type authShop struct {
	accounts map[string]*account
	bodies   map[string]map[string]string
	calls    []string
	fail     map[string][2]string // path -> {status, message}
}

const goodCode = "123456"

func newAuthShop(t *testing.T) (*apiclient.Client, *authShop) {
	t.Helper()
	s := &authShop{accounts: map[string]*account{}, bodies: map[string]map[string]string{}, fail: map[string][2]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		s.calls = append(s.calls, r.URL.Path)
		s.bodies[r.URL.Path] = body

		if f, ok := s.fail[r.URL.Path]; ok {
			var status int
			fmt.Sscan(f[0], &status)
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"error":%q}`, f[1])
			return
		}
		fail := func(status int, msg string) {
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"error":%q}`, msg)
		}
		switch r.URL.Path {
		case "/auth/register":
			s.accounts[body["email"]] = &account{password: body["password"]}
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"user_id":7}`))
		case "/auth/confirm":
			a := s.accounts[body["email"]]
			if a == nil || body["code"] != goodCode {
				fail(400, "invalid or expired code")
				return
			}
			a.confirmed = true
			w.Write([]byte(`{"message":"account confirmed"}`))
		case "/auth/login":
			a := s.accounts[body["email"]]
			switch {
			case a == nil || a.password != body["password"]:
				fail(401, "invalid credentials")
			case !a.confirmed:
				fail(403, "account not confirmed")
			default:
				w.Write([]byte(`{"token":"tok","role":"client"}`))
			}
		case "/auth/password/reset":
			if a := s.accounts[body["email"]]; a != nil && body["code"] == goodCode {
				a.password = body["new_password"]
				w.Write([]byte(`{"message":"password updated"}`))
				return
			}
			fail(400, "invalid or expired code")
		default: // resend, forgot
			w.Write([]byte(`{"message":"ok"}`))
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), s
}

// choose selects an entry of the welcome menu and delivers what it starts.
func choose(t *testing.T, m Model, item string) Model {
	t.Helper()
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyUp})
	for i := 0; i < len(welcomeItems); i++ {
		m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyUp})
	}
	for welcomeItems[m.welcomeCursor] != item {
		m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyDown})
	}
	m, cmd := update(m, enter)
	m, _ = settle(m, cmd)
	return m
}

// answer types the answers of a form, one per field, and submits it. Empty answers keep a pre-filled field.
// It returns the model and the held-back answer of the API.
func answer(t *testing.T, m Model, answers ...string) (Model, []tea.Msg) {
	t.Helper()
	for _, a := range answers[:len(answers)-1] {
		m = typeText(t, m, a)
		m, _ = pressEnter(m)
	}
	m = typeText(t, m, answers[len(answers)-1])
	m, cmd := update(m, enter)
	return settleHolding(m, cmd)
}

// deliver gives the held-back answers to the model and settles what follows.
func deliver(m Model, held []tea.Msg) Model {
	for _, msg := range held {
		var cmd tea.Cmd
		m, cmd = update(m, msg)
		m, _ = settle(m, cmd)
	}
	return m
}

func registerAnswers() []string {
	return []string{"me@shop.local", "me", "Mia", "Martin", "secret-pass-1", "secret-pass-1"}
}

func TestWelcomeMenuMovesAndQuits(t *testing.T) {
	m := start(newModel())
	view := m.View().Content
	for _, item := range welcomeItems {
		if !strings.Contains(view, item) {
			t.Errorf("the menu must list %q:\n%s", item, view)
		}
	}
	if !strings.Contains(view, "> Log in") {
		t.Error("the first entry is selected")
	}
	m, _ = update(m, key("up"))
	if m.welcomeCursor != 0 {
		t.Error("up on the first entry stays")
	}
	for i := 0; i < 10; i++ {
		m, _ = update(m, key("down"))
	}
	if welcomeItems[m.welcomeCursor] != "Quit" {
		t.Errorf("down stops on the last entry, got %q", welcomeItems[m.welcomeCursor])
	}
	for _, k := range []tea.KeyPressMsg{enter, key("q")} {
		_, cmd := update(m, k)
		if cmd == nil {
			t.Fatalf("%q must quit", k.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("%q must quit", k.String())
		}
	}
}

func TestWelcomeEntriesOpenTheRightScreens(t *testing.T) {
	api, _ := newAuthShop(t)
	for item, want := range map[string]string{
		"Create an account":  "Create an account",
		"Confirm my account": "Confirmation code",
		"Forgot my password": "Forgot my password",
	} {
		m := choose(t, New(api), item)
		if m.screen != screenAccount || !strings.Contains(m.View().Content, want) {
			t.Errorf("%s: screen %d:\n%s", item, m.screen, m.View().Content)
		}
	}
	m := choose(t, New(api), "Log in")
	if m.screen != screenLogin || !strings.Contains(m.View().Content, "Password") {
		t.Errorf("Log in opens the login form: screen %d", m.screen)
	}
}

func TestEscGoesBackToTheWelcomeMenu(t *testing.T) {
	api, _ := newAuthShop(t)
	for _, item := range []string{"Log in", "Create an account", "Confirm my account", "Forgot my password"} {
		m := choose(t, New(api), item)
		m, _ = update(m, key("esc"))
		if m.screen != screenWelcome {
			t.Errorf("%s: Esc must go back to the welcome menu, screen %d", item, m.screen)
		}
	}
}

func TestRegisterSendsTheFieldsAndMovesToTheConfirmationScreen(t *testing.T) {
	api, s := newAuthShop(t)
	m := choose(t, New(api), "Create an account")
	m, held := answer(t, m, registerAnswers()...)

	if !m.account.loading || !strings.Contains(m.View().Content, "Please wait") {
		t.Fatalf("a spinner shows while the account is created:\n%s", m.View().Content)
	}
	m = deliver(m, held)

	body := s.bodies["/auth/register"]
	if body["email"] != "me@shop.local" || body["username"] != "me" || body["first_name"] != "Mia" || body["last_name"] != "Martin" || body["password"] != "secret-pass-1" {
		t.Errorf("request body: %v", body)
	}
	if _, sent := body["confirm"]; sent {
		t.Error("the repeated password is only checked locally")
	}
	view := m.View().Content
	if m.screen != screenAccount || m.account.kind != kindConfirm || !strings.Contains(view, "Account created") || !strings.Contains(view, "Mailpit") {
		t.Fatalf("after registering, the confirmation form is shown with a hint:\n%s", view)
	}
	if m.account.answer("email") != "me@shop.local" {
		t.Errorf("the email is already filled in: %q", m.account.answer("email"))
	}
}

func TestRegisterFormChecksTheAnswersBeforeCallingTheAPI(t *testing.T) {
	api, s := newAuthShop(t)
	m := choose(t, New(api), "Create an account")

	m = typeText(t, m, "not-an-email")
	m, _ = pressEnter(m)
	if !strings.Contains(m.View().Content, "email must contain @") {
		t.Errorf("view:\n%s", m.View().Content)
	}
	m = typeText(t, m, "@shop.local") // now "not-an-email@shop.local"
	m, _ = pressEnter(m)
	for _, a := range []string{"me", "Mia", "Martin"} {
		m = typeText(t, m, a)
		m, _ = pressEnter(m)
	}
	m = typeText(t, m, "short")
	m, _ = pressEnter(m)
	if !strings.Contains(m.View().Content, "at least 8 characters") {
		t.Errorf("view:\n%s", m.View().Content)
	}
	m = typeText(t, m, "secret-pass-1")
	m, _ = pressEnter(m)
	m = typeText(t, m, "something-else")
	m, held := pressEnterHolding(m)
	if !strings.Contains(m.View().Content, "the passwords are different") {
		t.Errorf("view:\n%s", m.View().Content)
	}
	if len(held) != 0 || len(s.calls) != 0 || m.account.loading {
		t.Errorf("nothing is sent while the form is invalid: calls %v", s.calls)
	}
}

func pressEnterHolding(m Model) (Model, []tea.Msg) {
	m, cmd := update(m, enter)
	return settleHolding(m, cmd)
}

func TestARefusedRegistrationKeepsWhatIsNotSecret(t *testing.T) {
	api, s := newAuthShop(t)
	s.fail["/auth/register"] = [2]string{"409", "email already taken"}
	m := choose(t, New(api), "Create an account")
	m, held := answer(t, m, registerAnswers()...)
	m = deliver(m, held)

	view := m.View().Content
	if m.screen != screenAccount || m.account.kind != kindRegister || !strings.Contains(view, "email already taken") {
		t.Fatalf("the banner shows and the form stays:\n%s", view)
	}
	for key, want := range map[string]string{"email": "me@shop.local", "username": "me", "first_name": "Mia", "last_name": "Martin"} {
		if got := m.account.answer(key); got != want {
			t.Errorf("%s must be kept so the user does not retype it: got %q", key, got)
		}
	}
	if m.account.answer("password") != "" || m.account.answer("confirm") != "" {
		t.Error("the passwords must be empty again")
	}
}

func TestSecretsDoNotStayInTheModel(t *testing.T) {
	api, _ := newAuthShop(t)
	m := choose(t, New(api), "Create an account")
	m, held := answer(t, m, registerAnswers()...)

	for _, where := range []string{m.View().Content, fmt.Sprintf("%+v", m.account)} {
		if strings.Contains(where, "secret-pass-1") {
			t.Errorf("the password must not stay in the model or on screen: %s", where)
		}
	}
	if _, kept := m.account.prefill["password"]; kept {
		t.Error("the prefill must never hold a password")
	}
	_ = deliver(m, held)
}

func TestConfirmingTheAccountMovesToTheLoginScreen(t *testing.T) {
	api, s := newAuthShop(t)
	m := choose(t, New(api), "Create an account")
	m, held := answer(t, m, registerAnswers()...)
	m = deliver(m, held)

	m, held = answer(t, m, "", goodCode) // the email is already there
	if m = deliver(m, held); s.bodies["/auth/confirm"]["email"] != "me@shop.local" || s.bodies["/auth/confirm"]["code"] != goodCode {
		t.Errorf("request body: %v", s.bodies["/auth/confirm"])
	}
	if m.screen != screenLogin || !strings.Contains(m.View().Content, "Account confirmed. You can log in now.") {
		t.Errorf("the login form follows with a success message:\n%s", m.View().Content)
	}
}

func TestAWrongCodeShowsTheBannerAndKeepsTheEmail(t *testing.T) {
	api, _ := newAuthShop(t)
	m := choose(t, New(api), "Confirm my account")
	m, held := answer(t, m, "me@shop.local", "000000")
	m = deliver(m, held)

	if m.screen != screenAccount || !strings.Contains(m.View().Content, "invalid or expired code") {
		t.Fatalf("view:\n%s", m.View().Content)
	}
	if m.account.answer("email") != "me@shop.local" || m.account.answer("code") != "" {
		t.Errorf("the email is kept and the code cleared: %q / %q", m.account.answer("email"), m.account.answer("code"))
	}
}

func TestResendKeyAsksForANewCode(t *testing.T) {
	api, s := newAuthShop(t)
	m := choose(t, New(api), "Confirm my account")

	m, _ = update(m, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if len(s.calls) != 0 || !strings.Contains(m.View().Content, "enter your email first") {
		t.Errorf("without an email nothing is sent:\n%s", m.View().Content)
	}

	m = typeText(t, m, "me@shop.local")
	m, cmd := update(m, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	m, _ = settleHolding(m, cmd)
	if len(s.calls) != 1 || s.calls[0] != "/auth/confirm/resend" || s.bodies["/auth/confirm/resend"]["email"] != "me@shop.local" {
		t.Fatalf("requests: %v", s.calls)
	}
	if !strings.Contains(m.View().Content, "A new code was sent") || m.screen != screenAccount {
		t.Errorf("a notice shows and the form stays:\n%s", m.View().Content)
	}
	if !strings.Contains(m.View().Content, "ctrl+r: resend the code") {
		t.Error("the footer mentions the key")
	}

	reset := choose(t, New(api), "Forgot my password")
	before := len(s.calls)
	reset, _ = update(reset, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if len(s.calls) != before || strings.Contains(reset.View().Content, "resend") {
		t.Error("the resend key belongs to the confirmation form only")
	}
}

func TestForgotThenResetChangesThePassword(t *testing.T) {
	api, s := newAuthShop(t)
	s.accounts["me@shop.local"] = &account{password: "old-password-1", confirmed: true}

	m := choose(t, New(api), "Forgot my password")
	m, held := answer(t, m, "me@shop.local")
	m = deliver(m, held)
	if s.bodies["/auth/password/forgot"]["email"] != "me@shop.local" {
		t.Errorf("forgot body: %v", s.bodies["/auth/password/forgot"])
	}
	view := m.View().Content
	if m.account.kind != kindReset || !strings.Contains(view, "a reset code was sent") || m.account.answer("email") != "me@shop.local" {
		t.Fatalf("the reset form follows, with the email filled in:\n%s", view)
	}

	m, held = answer(t, m, "", goodCode, "brand-new-pass-2", "brand-new-pass-2")
	m = deliver(m, held)
	body := s.bodies["/auth/password/reset"]
	if body["email"] != "me@shop.local" || body["code"] != goodCode || body["new_password"] != "brand-new-pass-2" {
		t.Errorf("reset body: %v (the server reads new_password)", body)
	}
	if m.screen != screenLogin || !strings.Contains(m.View().Content, "Password updated") {
		t.Errorf("the login form follows:\n%s", m.View().Content)
	}
	if s.accounts["me@shop.local"].password != "brand-new-pass-2" {
		t.Error("the fake server must have the new password")
	}
}

func TestFromNothingToAFirstLogin(t *testing.T) {
	api, s := newAuthShop(t)
	m := start(New(api))

	m = choose(t, m, "Create an account")
	m, held := answer(t, m, registerAnswers()...)
	m = deliver(m, held)

	m, held = answer(t, m, "", goodCode)
	m = deliver(m, held)
	if m.screen != screenLogin {
		t.Fatalf("after confirming, the login form is shown: screen %d", m.screen)
	}

	m = typeText(t, m, "me@shop.local")
	m, _ = pressEnter(m)
	m = typeText(t, m, "secret-pass-1")
	m, cmd := update(m, enter)
	m, done := settleHolding(m, cmd)
	m = deliver(m, done)

	if m.screen != screenHome || m.role != "client" || api.Token() != "tok" {
		t.Errorf("a brand-new user is logged in: screen %d, role %q, token %q", m.screen, m.role, api.Token())
	}
	want := []string{"/auth/register", "/auth/confirm", "/auth/login"}
	if strings.Join(s.calls, " ") != strings.Join(want, " ") {
		t.Errorf("API calls: %v, want %v", s.calls, want)
	}
}

func TestACorrectLoginWithoutConfirmationIsRefusedWithAClearMessage(t *testing.T) {
	api, s := newAuthShop(t)
	s.accounts["me@shop.local"] = &account{password: "secret-pass-1"}
	m := start(atLogin(New(api)))
	m = typeText(t, m, "me@shop.local")
	m, _ = pressEnter(m)
	m = typeText(t, m, "secret-pass-1")
	m, cmd := update(m, enter)
	m, done := settleHolding(m, cmd)
	m = deliver(m, done)
	if m.screen != screenLogin || !strings.Contains(m.View().Content, "account not confirmed") {
		t.Errorf("view:\n%s", m.View().Content)
	}
}
