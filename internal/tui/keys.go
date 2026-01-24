package tui

import tea "github.com/charmbracelet/bubbletea"

// isUp returns true if the key message is an up navigation key.
func isUp(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyUp || msg.String() == "k"
}

// isDown returns true if the key message is a down navigation key.
func isDown(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyDown || msg.String() == "j"
}

// isExpand returns true if the key message is an expand key.
func isExpand(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyRight || msg.String() == "l"
}

// isCollapse returns true if the key message is a collapse key.
func isCollapse(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyLeft || msg.String() == "h"
}

// isToggle returns true if the key message is a selection toggle key.
func isToggle(msg tea.KeyMsg) bool {
	return msg.String() == " "
}

// isSelectAll returns true if the key message is a select-all key.
func isSelectAll(msg tea.KeyMsg) bool {
	return msg.String() == "a"
}

// isConfirm returns true if the key message is the confirm key.
func isConfirm(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyEnter
}

// isQuit returns true if the key message is a quit key.
func isQuit(msg tea.KeyMsg) bool {
	return msg.String() == "q" || msg.Type == tea.KeyCtrlC
}
