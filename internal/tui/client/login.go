package client

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const requestTimeout = 15 * time.Second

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

// loginCmd calls the API in the background, so Update never blocks.
func loginCmd(api *apiclient.Client, email, password string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		res, err := api.Login(ctx, email, password)
		return loginDoneMsg{res: res, err: err}
	}
}
