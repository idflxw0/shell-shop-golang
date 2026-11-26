// Package client contains the bubbletea models for the client app.
package client

import (
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

type screen int

const (
	screenLogin screen = iota
	screenHome
)

// Model is the root model of the client app.
type Model struct {
	api     *apiclient.Client
	screen  screen
	form    *huh.Form
	spinner spinner.Model
	loading bool
	err     string
	role    string
}

// New builds the root model around an API client.
func New(api *apiclient.Client) Model {
	return Model{api: api, form: newLoginForm(), spinner: spinner.New()}
}

func (m Model) Init() tea.Cmd {
	return m.form.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.screen == screenHome && msg.String() == "q" {
			return m, tea.Quit
		}
	case spinner.TickMsg:
		if !m.loading {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case loginDoneMsg:
		return m.handleLogin(msg)
	}

	if m.screen == screenLogin && !m.loading {
		return m.updateLogin(msg)
	}
	return m, nil
}

// updateLogin passes the message to the form and reacts when it is submitted.
func (m Model) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	if m.form.State == huh.StateCompleted {
		m.loading, m.err = true, ""
		email, password := m.form.GetString("email"), m.form.GetString("password")
		return m, tea.Batch(cmd, m.spinner.Tick, loginCmd(m.api, email, password))
	}
	return m, cmd
}

// handleLogin shows the home screen, or the error and a fresh form.
func (m Model) handleLogin(msg loginDoneMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	if msg.err != nil {
		m.err = errorText(msg.err)
		m.form = newLoginForm()
		return m, m.form.Init()
	}
	m.screen, m.role, m.err = screenHome, msg.res.Role, ""
	return m, nil
}

func (m Model) View() tea.View {
	var body string
	switch m.screen {
	case screenLogin:
		body = m.loginView()
	case screenHome:
		body = "You are logged in as " + m.role + ".\n\n" + helpStyle.Render("q: quit")
	}
	v := tea.NewView(titleStyle.Render("Shell Shop") + "\n\n" + body + "\n")
	v.AltScreen = true
	return v
}

func (m Model) loginView() string {
	if m.loading {
		return m.spinner.View() + " Logging in..."
	}
	out := m.form.View()
	if m.err != "" {
		out += "\n" + errorStyle.Render(m.err)
	}
	return out + "\n\n" + helpStyle.Render("enter: next  ctrl+c: quit")
}
