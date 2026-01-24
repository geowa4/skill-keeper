package tui

import "github.com/charmbracelet/lipgloss"

var (
	// cursorStyle highlights the currently focused line.
	cursorStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))

	// selectedStyle marks selected items.
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("40"))

	// partialStyle marks partially selected parent nodes.
	partialStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))

	// titleStyle styles the header text.
	titleStyle = lipgloss.NewStyle().Bold(true).MarginBottom(1)

	// statusStyle styles the status bar at the bottom.
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).MarginTop(1)

	// helpStyle styles the help text.
	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)
