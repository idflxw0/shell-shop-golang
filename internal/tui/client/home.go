package client

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

var menuItems = []string{"Products", "Cart", "Orders", "Log out"}

// logoutDoneMsg is the answer of the logout command.
type logoutDoneMsg struct{ err error }

// logoutCmd closes the session on the server in the background.
func logoutCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		return logoutDoneMsg{err: api.Logout(ctx)}
	}
}

// updateHome handles the keys of the home menu.
func (m Model) updateHome(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(menuItems)-1 {
			m.cursor++
		}
	case "enter":
		return m.selectMenu()
	}
	return m, nil
}

func (m Model) selectMenu() (tea.Model, tea.Cmd) {
	switch menuItems[m.cursor] {
	case "Products":
		return m.openProducts()
	case "Cart":
		return m.openCart()
	case "Orders":
		return m.openOrders()
	case "Log out":
		return m, logoutCmd(m.api)
	}
	return m, nil
}

// handleLogout goes back to the login screen. The API client has already forgotten
// the token, even if the server could not be reached.
func (m Model) handleLogout() (tea.Model, tea.Cmd) {
	m.role, m.cursor, m.welcomeCursor = "", 0, 0
	return m.openWelcome()
}

func (m Model) homeView() string {
	var b strings.Builder
	b.WriteString("You are logged in as " + m.role + ".\n\n")
	for i, item := range menuItems {
		if i == m.cursor {
			b.WriteString(ui.SelectedStyle.Render("> "+item) + "\n")
		} else {
			b.WriteString("  " + item + "\n")
		}
	}
	b.WriteString("\n" + ui.HelpStyle.Render("up/down: move  enter: select  q: quit"))
	return b.String()
}
