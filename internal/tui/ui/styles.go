// Package ui holds what the client and admin TUIs share: styles, formatting and form helpers.
package ui

import "charm.land/lipgloss/v2"

var (
	colorPrimary = lipgloss.Color("#7D56F4")
	colorMuted   = lipgloss.Color("#767676")
	colorError   = lipgloss.Color("#E5484D")
)

// Styles used by every screen.
var (
	TitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	HelpStyle     = lipgloss.NewStyle().Foreground(colorMuted)
	ErrorStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorError).Padding(0, 1)
	SuccessStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#30A46C"))
	SelectedStyle = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	HeaderStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorMuted)
)

// Header renders the title row of a table, indented like the rows (which start with the "> " cursor).
func Header(columns string) string {
	return "  " + HeaderStyle.Render(columns) + "\n"
}
