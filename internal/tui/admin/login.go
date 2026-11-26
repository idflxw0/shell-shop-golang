package admin

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const notAdminMessage = "this account is not an administrator"

func newLoginForm() *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email").Validate(ui.Required("email")),
			huh.NewInput().Key("password").Title("Password").Password(true).Validate(ui.Required("password")),
		),
	).WithShowHelp(false).WithKeyMap(ui.FormKeyMap())
}

// loginDoneMsg is the answer of the login command.
type loginDoneMsg struct {
	res apiclient.LoginResult
	err error
}

func loginCmd(api *apiclient.Client, email, password string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		res, err := api.Login(ctx, email, password)
		return loginDoneMsg{res: res, err: err}
	}
}

// updateLogin passes the message to the form and, once it is submitted, calls the API.
func (m Model) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}
	email, password := m.form.GetString("email"), m.form.GetString("password")
	m.form = newLoginForm() // the password only travels inside the command
	m.loading, m.err = true, ""
	return m, tea.Batch(cmd, m.spinner.Tick, loginCmd(m.api, email, password))
}

// handleLogin opens the menu for an administrator. Any other account is logged out at once:
// the admin app is only for administrators.
func (m Model) handleLogin(msg loginDoneMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	switch {
	case msg.err != nil:
		m.err = ui.ErrorText(msg.err)
	case msg.res.Role != apiclient.RoleAdmin:
		m.err = notAdminMessage
		return m, tea.Batch(m.form.Init(), closeSessionCmd(m.api))
	default:
		m.screen, m.err = screenMenu, ""
		return m, nil
	}
	return m, m.form.Init()
}

// closeSessionCmd closes a session on the server without telling the model, so the banner stays.
func closeSessionCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		api.Logout(ctx)
		return nil
	}
}

func (m Model) loginView() string {
	if m.loading {
		return m.spinner.View() + " Logging in..."
	}
	out := m.form.View()
	if m.err != "" {
		out += "\n" + ui.ErrorStyle.Render(m.err)
	}
	return out + "\n\n" + ui.HelpStyle.Render("enter: next  up: previous field  ctrl+c: quit")
}
