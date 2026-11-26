package client

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

type accountKind int

const (
	kindRegister accountKind = iota
	kindConfirm
	kindForgot
	kindReset
)

const minPasswordLength = 8

func (k accountKind) title() string {
	return [...]string{"Create an account", "Confirm my account", "Forgot my password", "Choose a new password"}[k]
}

// accountState is the state of the four account forms (they share one screen).
type accountState struct {
	kind    accountKind
	form    *huh.Form
	values  map[string]*string // what is typed, by field key
	prefill map[string]string  // what is kept when the server refuses: never a password or a code
	loading bool
}

// secretKeys are the answers that are never kept after a submit.
var secretKeys = map[string]bool{"password": true, "confirm": true, "code": true}

var accountKeys = map[accountKind][]string{
	kindRegister: {"email", "username", "first_name", "last_name", "password", "confirm"},
	kindConfirm:  {"email", "code"},
	kindForgot:   {"email"},
	kindReset:    {"email", "code", "password", "confirm"},
}

func validEmail(s string) error {
	if !strings.Contains(s, "@") {
		return errors.New("email must contain @")
	}
	return nil
}

func longEnough(s string) error {
	if len(s) < minPasswordLength {
		return errors.New("password must have at least 8 characters")
	}
	return nil
}

// newAccountForm builds the form of a kind, pre-filled with the non-secret answers given.
// Each field is bound to a string, returned by key, so the answers can be read while the form is open.
func newAccountForm(kind accountKind, prefill map[string]string) (*huh.Form, map[string]*string) {
	values := map[string]*string{}
	bind := func(key string) *string {
		v := prefill[key]
		values[key] = &v
		return &v
	}
	text := func(key, title string) *huh.Input {
		return huh.NewInput().Key(key).Title(title).Value(bind(key)).Validate(ui.Required(strings.ToLower(title)))
	}
	email := func() *huh.Input {
		return huh.NewInput().Key("email").Title("Email").Value(bind("email")).Validate(func(s string) error {
			if err := ui.Required("email")(s); err != nil {
				return err
			}
			return validEmail(s)
		})
	}
	code := func(title string) *huh.Input {
		return huh.NewInput().Key("code").Title(title).Value(bind("code")).Validate(ui.Required("code"))
	}
	passwords := func(title string) []huh.Field {
		password := bind("password")
		return []huh.Field{
			huh.NewInput().Key("password").Title(title).Password(true).Value(password).Validate(longEnough),
			huh.NewInput().Key("confirm").Title("Repeat the password").Password(true).Value(bind("confirm")).Validate(func(s string) error {
				if s != *password {
					return errors.New("the passwords are different")
				}
				return nil
			}),
		}
	}

	var fields []huh.Field
	switch kind {
	case kindRegister:
		fields = append(fields, email(), text("username", "Username"), text("first_name", "First name"), text("last_name", "Last name"))
		fields = append(fields, passwords("Password")...)
	case kindConfirm:
		fields = append(fields, email(), code("Confirmation code"))
	case kindForgot:
		fields = append(fields, email())
	case kindReset:
		fields = append(fields, email(), code("Reset code"))
		fields = append(fields, passwords("New password")...)
	}
	return huh.NewForm(huh.NewGroup(fields...)).WithShowHelp(false).WithKeyMap(ui.FormKeyMap()), values
}

// answer returns what is typed in a field of the open form.
func (a accountState) answer(key string) string {
	if v, ok := a.values[key]; ok {
		return *v
	}
	return ""
}

// accountDoneMsg is the answer of the command behind an account form.
type accountDoneMsg struct {
	kind  accountKind
	email string
	err   error
}

// resendDoneMsg is the answer of the "resend the code" command.
type resendDoneMsg struct{ err error }

func accountCmd(api *apiclient.Client, kind accountKind, v map[string]string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		var err error
		switch kind {
		case kindRegister:
			_, err = api.Register(ctx, apiclient.RegisterRequest{
				Email: v["email"], Password: v["password"], Username: v["username"], FirstName: v["first_name"], LastName: v["last_name"],
			})
		case kindConfirm:
			err = api.Confirm(ctx, v["email"], strings.TrimSpace(v["code"]))
		case kindForgot:
			err = api.ForgotPassword(ctx, v["email"])
		case kindReset:
			err = api.ResetPassword(ctx, v["email"], strings.TrimSpace(v["code"]), v["password"])
		}
		return accountDoneMsg{kind: kind, email: v["email"], err: err}
	}
}

func resendCmd(api *apiclient.Client, email string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		return resendDoneMsg{err: api.ResendConfirmation(ctx, email)}
	}
}

// openAccount shows the form of a kind. email pre-fills the email field, and notice is shown above the form.
func (m Model) openAccount(kind accountKind, prefill map[string]string, notice string) (tea.Model, tea.Cmd) {
	if prefill == nil {
		prefill = map[string]string{}
	}
	m.screen, m.err, m.notice = screenAccount, "", notice
	m.account = accountState{kind: kind, prefill: prefill}
	m.account.form, m.account.values = newAccountForm(kind, prefill)
	return m, m.account.form.Init()
}

// accountKey handles the keys the account screen keeps for itself; the others go to the form.
func (m Model) accountKey(key tea.KeyPressMsg) (handled bool, model tea.Model, cmd tea.Cmd) {
	if m.account.loading {
		return true, m, nil
	}
	switch key.String() {
	case "esc":
		model, cmd = m.openWelcome()
		return true, model, cmd
	case "ctrl+r":
		if m.account.kind != kindConfirm {
			return true, m, nil
		}
		email := strings.TrimSpace(m.account.answer("email"))
		if email == "" {
			m.err = "enter your email first"
			return true, m, nil
		}
		m.err, m.notice = "", ""
		return true, m, resendCmd(m.api, email)
	}
	return false, m, nil
}

// updateAccount passes the message to the form and, once it is submitted, calls the API.
func (m Model) updateAccount(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := m.account.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.account.form = f
	}
	if m.account.form.State != huh.StateCompleted {
		return m, cmd
	}

	values := map[string]string{}
	prefill := map[string]string{}
	for _, k := range accountKeys[m.account.kind] {
		values[k] = m.account.answer(k)
		if !secretKeys[k] {
			prefill[k] = values[k]
		}
	}
	// The secrets leave the model at once: the form is replaced, and they only travel inside the command.
	m.account.prefill = prefill
	m.account.form, m.account.values = newAccountForm(m.account.kind, prefill)
	m.account.loading, m.err, m.notice = true, "", ""
	return m, tea.Batch(cmd, m.spinner.Tick, accountCmd(m.api, m.account.kind, values))
}

// handleAccountDone moves to the next step, or shows the error with a form that keeps what is not secret.
func (m Model) handleAccountDone(msg accountDoneMsg) (tea.Model, tea.Cmd) {
	m.account.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		m.account.form, m.account.values = newAccountForm(m.account.kind, m.account.prefill)
		return m, m.account.form.Init()
	}

	email := map[string]string{"email": msg.email}
	switch msg.kind {
	case kindRegister:
		return m.openAccount(kindConfirm, email, "Account created. Enter the code sent to your email (in development: Mailpit, http://localhost:8026).")
	case kindForgot:
		return m.openAccount(kindReset, email, "If this email has an account, a reset code was sent.")
	case kindConfirm:
		m.notice = "Account confirmed. You can log in now."
	default:
		m.notice = "Password updated. Log in with your new password."
	}
	return m.openLogin()
}

func (m Model) handleResendDone(msg resendDoneMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.notice = "A new code was sent, if this account exists and is not confirmed yet."
	return m, nil
}

func (m Model) accountView() string {
	a := m.account
	out := ui.TitleStyle.Render(a.kind.title()) + "\n\n"
	if m.notice != "" {
		out += ui.SuccessStyle.Render(m.notice) + "\n\n"
	}
	if a.loading {
		return out + m.spinner.View() + " Please wait..."
	}
	out += a.form.View()
	if m.err != "" {
		out += "\n" + ui.ErrorStyle.Render(m.err)
	}
	hint := "enter: next  up: previous field  esc: back"
	if a.kind == kindConfirm {
		hint += "  ctrl+r: resend the code"
	}
	return out + "\n\n" + ui.HelpStyle.Render(hint)
}
