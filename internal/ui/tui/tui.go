package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Run launches the interactive command browser TUI. It takes the top-level
// commands (grouped by their cobra GroupID) and runs the Bubble Tea program
// until the user quits.
//
// The caller (cmd/tui.go) is responsible for building the command descriptors
// from the cobra tree so this package stays free of cobra/config imports.
//
// Run always returns ResultQuit when the user exits the browser. Commands
// are executed either streamed in place (default) or attached to the real
// terminal (chosen in the confirmation dialog); in the latter case the TUI
// suspends its alternate screen, runs the command, and resumes, so the user
// is returned to the browser afterwards. Therefore Run() does not need to
// communicate a "run this command" result back to the caller.
func Run(commands []Command) error {
	m := NewModel(commands)

	// Alternate screen + mouse support so clicks can focus panes/select
	// commands.
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}
