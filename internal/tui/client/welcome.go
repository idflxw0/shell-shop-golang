package client

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

var welcomeItems = []string{"Log in", "Create an account", "Confirm my account", "Forgot my password", "Quit"}

// openWelcome shows the first screen: log in, or manage an account.
func (m Model) openWelcome() (tea.Model, tea.Cmd) {
	m.screen, m.err, m.notice = screenWelcome, "", ""
	return m, nil
}

// openLogin shows the login form.
func (m Model) openLogin() (tea.Model, tea.Cmd) {
	m.screen, m.err = screenLogin, ""
	m.form = newLoginForm()
	return m, m.form.Init()
}

// updateWelcome handles the keys of the welcome menu.
func (m Model) updateWelcome(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.welcomeCursor > 0 {
			m.welcomeCursor--
		}
	case "down", "j":
		if m.welcomeCursor < len(welcomeItems)-1 {
			m.welcomeCursor++
		}
	case "enter":
		return m.selectWelcome()
	}
	return m, nil
}

func (m Model) selectWelcome() (tea.Model, tea.Cmd) {
	switch welcomeItems[m.welcomeCursor] {
	case "Log in":
		m.notice = ""
		return m.openLogin()
	case "Create an account":
		return m.openAccount(kindRegister, nil, "")
	case "Confirm my account":
		return m.openAccount(kindConfirm, nil, "")
	case "Forgot my password":
		return m.openAccount(kindForgot, nil, "")
	}
	return m, tea.Quit
}

func (m Model) welcomeView() string {
	var b strings.Builder
	b.WriteString("Welcome. What would you like to do?\n\n")
	for i, item := range welcomeItems {
		if i == m.welcomeCursor {
			b.WriteString(ui.SelectedStyle.Render("> "+item) + "\n")
		} else {
			b.WriteString("  " + item + "\n")
		}
	}
	if m.notice != "" {
		b.WriteString("\n" + ui.SuccessStyle.Render(m.notice) + "\n")
	}
	return b.String() + "\n" + ui.HelpStyle.Render("up/down: move  enter: select  q: quit")
}
