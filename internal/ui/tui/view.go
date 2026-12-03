package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eng618/eng/internal/ui"
	"github.com/eng618/eng/internal/ui/theme"
)

// View renders the full TUI screen.
func (m Model) View() string {
	if !m.ready {
		return spinnerStyle.Render(spinnerView()) + " Initializing command browser…"
	}

	if m.isTooSmall() {
		return m.renderFallbackScreen()
	}

	if m.showHelp {
		return m.renderHelpOverlay()
	}

	if m.confirming {
		return m.renderConfirmOverlay()
	}

	if m.executing || m.execDone {
		return m.renderExecView()
	}

	return m.renderMain()
}

// renderMain renders the two-pane command browser, using the full terminal
// width and height. The left pane shows the scrollable command tree; the
// right pane shows the scrollable details for the selected command.
func (m Model) renderMain() string {
	leftStyle := inactivePaneStyle
	rightStyle := inactivePaneStyle

	if m.selected != nil {
		leftStyle = activePaneStyle
	}

	// Pane widths: left pane gets roughly 1/3 (clamped 20-50), right pane
	// takes the rest so wide terminals are fully utilized.
	totalPanesWidth := m.windowWidth - 4
	leftOuter := totalPanesWidth / 3
	if leftOuter < 20 {
		leftOuter = 20
	}
	if leftOuter > 50 {
		leftOuter = 50
	}
	rightOuter := totalPanesWidth - leftOuter

	leftWidth := leftOuter - 2   // pane padding (1 each side)
	rightWidth := rightOuter - 2 // pane padding (1 each side)
	if leftWidth < 1 {
		leftWidth = 1
	}
	if rightWidth < 1 {
		rightWidth = 1
	}

	paneHeight := m.windowHeight - 4

	leftContent := leftStyle.Width(leftWidth).Height(paneHeight).Render(m.renderLeftPane(leftWidth))
	rightContent := rightStyle.Width(rightWidth).Height(paneHeight).Render(m.renderRightPane(rightWidth))

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftContent, rightContent)

	var b strings.Builder
	b.WriteString(appStyle.Render(body))
	b.WriteString("\n")
	b.WriteString(m.renderHintBar())
	return b.String()
}

// renderLeftPane renders the scrollable command tree.
func (m Model) renderLeftPane(width int) string {
	var b strings.Builder

	b.WriteString(groupTitleStyle.Render("eng — Command Browser"))
	b.WriteString("\n\n")

	if m.filter != "" {
		b.WriteString(cmdMutedStyle.Render(fmt.Sprintf("Filter: %s", m.filter)))
		b.WriteString("\n")
	}

	// Compute visible window into m.visible.
	start := m.leftScroll
	end := start + m.leftPaneHeight()
	if end > len(m.visible) {
		end = len(m.visible)
	}
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}

	if len(m.visible) == 0 {
		b.WriteString(cmdMutedStyle.Render("No commands match."))
	} else {
		for i := start; i < end; i++ {
			e := m.visible[i]
			indent := strings.Repeat("  ", e.Depth)

			toggle := ""
			if e.Command.isGroup() || len(e.Command.Subcommands) > 0 {
				if m.expanded(e.Command.Path) {
					toggle = "▾ "
				} else {
					toggle = "▸ "
				}
			}

			name := cmdNameStyle.Render(e.Command.Name)
			if e.Command.Short != "" {
				name = name + "  " + cmdMutedStyle.Render("— "+e.Command.Short)
			}
			line := fmt.Sprintf("%s%s%s", indent, toggle, name)

			// Truncate line to fit the pane width.
			line = ui.Truncate(line, width)

			if i == m.cursor {
				line = selectedStyle.Render(line)
			}
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	// Scroll indicator.
	if len(m.visible) > 0 {
		h := m.leftPaneHeight()
		total := len(m.visible)
		if total > h {
			pct := float64(m.leftScroll) / float64(total-h)
			if pct > 1.0 {
				pct = 1.0
			}
			if pct < 0.0 {
				pct = 0.0
			}
			pos := int(pct * float64(h-1))
			indicator := strings.Repeat(" ", pos) + "▓"
			b.WriteString(cmdMutedStyle.Render(ui.Truncate(indicator, width)))
		}
	}

	return b.String()
}

// renderRightPane renders the scrollable details for the selected command.
func (m Model) renderRightPane(width int) string {
	var b strings.Builder

	lines := m.rightPaneLines(width)

	// Clamp scroll to the actual line count.
	m.clampRightScroll(len(lines))

	start := m.rightScroll
	end := start + m.rightPaneHeight()
	if end > len(lines) {
		end = len(lines)
	}
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}

	for i := start; i < end; i++ {
		b.WriteString(lines[i])
		b.WriteString("\n")
	}

	// Scroll indicator.
	if len(lines) > 0 {
		h := m.rightPaneHeight()
		total := len(lines)
		if total > h {
			pct := float64(m.rightScroll) / float64(total-h)
			if pct > 1.0 {
				pct = 1.0
			}
			if pct < 0.0 {
				pct = 0.0
			}
			pos := int(pct * float64(h-1))
			indicator := strings.Repeat(" ", pos) + "▓"
			b.WriteString(cmdMutedStyle.Render(ui.Truncate(indicator, width)))
		}
	}

	return b.String()
}

// rightPaneLines builds the right pane content as a slice of lines (without
// styles) so it can be scrolled and measured.
func (m Model) rightPaneLines(width int) []string {
	var lines []string

	if m.selected == nil {
		lines = append(lines,
			"Select a command to read about it and execute it.",
			"",
			"Use [j/k] to navigate, [Enter] to execute, [?] for help.",
		)
		return lines
	}

	c := m.selected

	if c.isGroup() {
		lines = append(lines, c.Name, "  ["+c.GroupTitle+"]", "", "")
		lines = append(lines, fmt.Sprintf("Group containing %d command(s). Press [space] to expand or [Enter] on a command below it to execute.", len(c.Subcommands)))
		lines = append(lines, "", "")
		lines = append(lines, "Use [j/k] to navigate, [Enter] to execute, [?] for help.")
		return lines
	}

	lines = append(lines, c.Name)
	if c.GroupTitle != "" {
		lines = append(lines, "  ["+c.GroupTitle+"]")
	}
	lines = append(lines, "", "")

	if c.Short != "" {
		lines = append(lines, ui.Truncate(c.Short, width))
		lines = append(lines, "")
	}

	if c.Long != "" {
		lines = append(lines, "ABOUT")
		// Wrap long description lines to the pane width.
		lines = append(lines, wrapLines(ui.Truncate(c.Long, width*3), width)...)
		lines = append(lines, "")
	}

	if len(c.Flags) > 0 {
		lines = append(lines, "FLAGS")
		maxLen := 0
		for _, f := range c.Flags {
			if l := flagDisplayWidth(f); l > maxLen {
				maxLen = l
			}
		}
		flagWidth := width - maxLen - 4
		if flagWidth < 10 {
			flagWidth = 10
		}
		for _, f := range c.Flags {
			flagStr := flagDisplay(f)
			padding := strings.Repeat(" ", maxLen-lipgloss.Width(flagStr)+4)
			desc := ui.Truncate(f.Usage, flagWidth)
			line := cmdNameStyleForLine(flagStr) + padding + cmdDescStyleForLine(desc)
			if f.DefValue != "" && f.DefValue != "false" {
				line += " " + cmdMutedStyleForLine(fmt.Sprintf("(default %q)", f.DefValue))
			}
			lines = append(lines, line)
		}
		lines = append(lines, "")
	}

	if c.Example != "" {
		lines = append(lines, "EXAMPLES")
		for _, line := range strings.Split(c.Example, "\n") {
			if strings.TrimSpace(line) != "" {
				lines = append(lines, "  "+ui.Truncate(line, width))
			}
		}
		lines = append(lines, "")
	}

	lines = append(lines, "Press [Enter] to execute, [Esc] to collapse, [/] to filter.")
	return lines
}

// wrapLines wraps a long string into lines no longer than maxWidth.
func wrapLines(s string, maxWidth int) []string {
	if maxWidth < 1 {
		maxWidth = 1
	}
	var words []string
	for _, w := range strings.Fields(s) {
		words = append(words, w)
	}
	var lines []string
	var cur strings.Builder
	for _, w := range words {
		add := w
		if cur.Len() > 0 {
			add = " " + w
		}
		if cur.Len()+len(add) > maxWidth && cur.Len() > 0 {
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(w)
		} else {
			cur.WriteString(add)
		}
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

// renderHintBar renders the bottom context-aware hint line.
func (m Model) renderHintBar() string {
	var hint string
	if m.confirming {
		cmd := m.confirmCmd
		hint = fmt.Sprintf("Execute %s?  [1] Stream in place  [2] Run in terminal  [3] Cancel", cmd.PathString())
	} else if m.selected != nil && !m.selected.isGroup() {
		hint = fmt.Sprintf("[j/k] Navigate  [PgUp/PgDn] Scroll list  [Enter] Execute '%s'  [1-4] Groups  [/] Filter  [r] Refresh  [?] Help  [q] Quit",
			m.selected.PathString())
	} else {
		hint = "[j/k] Navigate  [PgUp/PgDn] Scroll list  [1-4] Groups  [/] Filter  [r] Refresh  [?] Help  [q] Quit"
	}
	return hintStyle.Render(ui.Truncate(hint, m.windowWidth-4))
}

// renderExecView renders the streaming execution log view.
func (m Model) renderExecView() string {
	var b strings.Builder

	cmdName := m.execCmd.PathString()
	title := "Running: " + cmdName
	if m.execDone {
		title = "Finished: " + cmdName
	}
	b.WriteString(detailTitleStyle.Render(title))
	b.WriteString("\n\n")

	// Determine visible window of output lines.
	total := len(m.execOutput)
	start := 0
	end := total
	bodyHeight := m.windowHeight - 8
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	if total > bodyHeight {
		scroll := m.execScroll
		if scroll > total {
			scroll = total
		}
		start = scroll - bodyHeight
		if start < 0 {
			start = 0
		}
		end = start + bodyHeight
		if end > total {
			end = total
		}
	}

	if total == 0 {
		b.WriteString(cmdMutedStyle.Render("(no output yet)"))
	} else {
		for i := start; i < end; i++ {
			line := m.execOutput[i]
			styled := logLineStyle.Render(line)
			if strings.HasPrefix(strings.ToLower(line), "error") ||
				strings.HasPrefix(strings.ToLower(line), "failed") ||
				strings.HasPrefix(strings.ToLower(line), "✗") {
				styled = logErrorStyle.Render(line)
			} else if strings.HasPrefix(strings.ToLower(line), "success") ||
				strings.HasPrefix(strings.ToLower(line), "✓") {
				styled = logSuccessStyle.Render(line)
			}
			b.WriteString(ui.Truncate(styled, m.windowWidth-8))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	if m.execDone {
		if m.execErr != nil {
			b.WriteString(logErrorStyle.Render(fmt.Sprintf("Exited with error: %v", m.execErr)))
		} else {
			b.WriteString(logSuccessStyle.Render("Completed successfully."))
		}
		b.WriteString("\n")
	}
	b.WriteString(cmdMutedStyle.Render("[j/k] Scroll  [Enter/Esc/q] Return to browser  [ctrl+c] Quit"))
	return modalStyle.Width(m.windowWidth - 4).Render(b.String())
}

// renderConfirmOverlay renders the execution confirmation dialog.
func (m Model) renderConfirmOverlay() string {
	cmd := m.confirmCmd
	if cmd == nil {
		return ""
	}

	var b strings.Builder
	b.WriteString(confirmPromptStyle.Render(fmt.Sprintf("Execute '%s'?", cmd.PathString())))
	b.WriteString("\n\n")

	choices := []struct {
		key   string
		label string
		desc  string
	}{
		{"1", "Stream in place", "Run and stream output into the TUI log view."},
		{"2", "Run in terminal", "Run attached to your terminal (good for interactive prompts)."},
		{"3", "Cancel", "Return to the browser without running."},
	}

	for i, ch := range choices {
		line := fmt.Sprintf("  %s  %s", ch.key, ch.label)
		if i == m.confirmIdx {
			line = confirmChoiceActiveStyle.Render(line)
		} else {
			line = confirmChoiceStyle.Render(line)
		}
		b.WriteString(line)
		b.WriteString("  " + cmdMutedStyle.Render(ch.desc))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(cmdMutedStyle.Render("[j/k] Choose  [Enter] Confirm  [q/Esc] Cancel"))
	return modalStyle.Width(m.windowWidth - 8).Render(b.String())
}

// renderHelpOverlay renders the keyboard shortcuts help.
func (m Model) renderHelpOverlay() string {
	var b strings.Builder
	b.WriteString(detailTitleStyle.Render("Keyboard Shortcuts"))
	b.WriteString("\n\n")

	rows := [][]string{
		{"[j/k]", "Navigate up/down the command list"},
		{"[g/G]", "Jump to top/bottom of the list"},
		{"[PgUp/PgDn]", "Scroll the command list by page"},
		{"[Enter/l]", "Execute the selected command"},
		{"[Esc/h]", "Collapse the selected branch"},
		{"[space/tab]", "Expand or collapse the selected branch"},
		{"[1-4]", "Jump to a command group"},
		{"[/]", "Filter commands by name or description"},
		{"[backspace]", "Remove the last filter character"},
		{"[r]", "Refresh the command list"},
		{"[?]", "Show / hide this help"},
		{"[q]", "Quit the TUI"},
	}
	keyStyle := lipgloss.NewStyle().Foreground(themePrimary()).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(themeForeground())
	for _, row := range rows {
		b.WriteString("  " + keyStyle.Render(row[0]) + "  " + descStyle.Render(row[1]) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(detailSectionStyle.Render("Execution"))
	b.WriteString("\n")
	b.WriteString("  " + keyStyle.Render("[1]") + "  Stream output in place (non-interactive)\n")
	b.WriteString("  " + keyStyle.Render("[2]") + "  Run attached to your terminal (interactive)\n")
	b.WriteString("  " + keyStyle.Render("[3]") + "  Cancel and return to the browser\n")
	b.WriteString("\n")
	b.WriteString(cmdMutedStyle.Render("Press [Esc], [?], or [q] to close"))

	return modalStyle.Width(m.windowWidth - 8).Render(b.String())
}

// renderFallbackScreen renders when the terminal is too small.
func (m Model) renderFallbackScreen() string {
	msg := fmt.Sprintf(
		"Terminal Too Small\n\nExpand your window to use the command browser.\n\nWidth: %d/80, Height: %d/20\n\nPress [q] or [Ctrl+C] to quit.",
		m.windowWidth, m.windowHeight,
	)
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalStyle.Render(msg),
		lipgloss.WithWhitespaceChars(" "),
	)
}

// isTooSmall reports whether the terminal is too small for the two-pane
// layout. Below this threshold we show the fallback screen asking the user
// to expand.
func (m Model) isTooSmall() bool {
	return m.windowWidth < 70 || m.windowHeight < 15
}

func (m Model) isSelected(c *Command) bool {
	return m.selected != nil && pathString(m.selected.Path) == pathString(c.Path)
}

func flagDisplay(f Flag) string {
	if f.Shorthand != "" {
		return fmt.Sprintf("-%s, --%s", f.Shorthand, f.Name)
	}
	return fmt.Sprintf("    --%s", f.Name)
}

func flagDisplayWidth(f Flag) int {
	return lipgloss.Width(flagDisplay(f))
}

// themeForeground returns the theme foreground color for lipgloss styles
// defined outside the style var block (which run at init).
func themeForeground() lipgloss.AdaptiveColor {
	return theme.Foreground
}

func themePrimary() lipgloss.AdaptiveColor {
	return theme.Primary
}

func spinnerView() string {
	return "⠋"
}

// cmdNameStyleForLine renders a flag name on a detail line (no selection).
func cmdNameStyleForLine(s string) string {
	return cmdNameStyle.Render(s)
}

// cmdDescStyleForLine renders a flag description on a detail line.
func cmdDescStyleForLine(s string) string {
	return cmdDescStyle.Render(s)
}

// cmdMutedStyleForLine renders muted text on a detail line.
func cmdMutedStyleForLine(s string) string {
	return cmdMutedStyle.Render(s)
}
