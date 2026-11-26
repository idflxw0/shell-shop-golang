// Package client contains the bubbletea models for the client app.
package client

import (
	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

// Model is the root model of the client app.
type Model struct {
	api *apiclient.Client
}

// New builds the root model around an API client.
func New(api *apiclient.Client) Model {
	return Model{api: api}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	content := titleStyle.Render("Shell Shop") + "\n\n" +
		helpStyle.Render("Press q to quit.") + "\n"
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
