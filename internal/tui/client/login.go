package client

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

const requestTimeout = 15 * time.Second

func required(name string) func(string) error {
	return func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New(name + " is required")
		}
		return nil
	}
}

func newLoginForm() *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email").Validate(required("email")),
			huh.NewInput().Key("password").Title("Password").Password(true).Validate(required("password")),
		),
	).WithShowHelp(false)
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

// errorText turns an error into a sentence for the banner.
func errorText(err error) string {
	var apiErr *apiclient.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Message
	}
	return "cannot reach the server"
}
