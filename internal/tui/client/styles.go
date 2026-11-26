package client

import "charm.land/lipgloss/v2"

var (
	colorPrimary = lipgloss.Color("#7D56F4")
	colorMuted   = lipgloss.Color("#767676")
	colorError   = lipgloss.Color("#E5484D")
)

var successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#30A46C"))

var selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	helpStyle  = lipgloss.NewStyle().Foreground(colorMuted)
	errorStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorError).Padding(0, 1)
)
