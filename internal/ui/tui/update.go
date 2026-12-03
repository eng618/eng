package tui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eng618/eng/internal/execx"
)

// Execution messages

// execStartMsg signals that a command execution has begun.
type execStartMsg struct {
	cmd *Command
}

// execOutputMsg carries one line of streamed command output.
type execOutputMsg struct {
	line string
}

// execDoneMsg signals that a command execution finished.
type execDoneMsg struct {
	err error
}

// updateModel applies a single Bubble Tea message and returns the new model
// plus any commands to run. It is factored out so it can be unit-tested
// without a real terminal.
func updateModel(m Model, msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return updateKey(m, msg)
	case execStartMsg:
		m.executing = true
		m.execRunning = true
		m.execDone = false
		m.execErr = nil
		m.execOutput = nil
		m.execScroll = 0
		m.execCmd = msg.cmd
		return m, nil
	case execOutputMsg:
		m.execOutput = append(m.execOutput, msg.line)
		// Auto-scroll to the bottom on new output.
		m.execScroll = len(m.execOutput)
		return m, nil
	case execDoneMsg:
		m.executing = false
		m.execRunning = false
		m.execDone = true
		m.execErr = msg.err
		// Keep execScroll pinned to the bottom so the final lines show.
		if m.execScroll > len(m.execOutput) {
			m.execScroll = len(m.execOutput)
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		m.ready = true
		m.clampLeftScroll()
	}
	return m, nil
}

// updateKey handles key presses depending on the current mode.
func updateKey(m Model, msg tea.Msg) (Model, tea.Cmd) {
	key := msg.(tea.KeyMsg)

	// While executing, any key (except ctrl+c) returns to the browser.
	if m.executing || m.execDone {
		switch key.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter", " ", "esc", "q":
			m.executing = false
			m.execDone = false
			m.execCmd = nil
			return m, nil
		case "j", "down":
			if m.execScroll < len(m.execOutput) {
				m.execScroll++
			}
			return m, nil
		case "k", "up":
			if m.execScroll > 0 {
				m.execScroll--
			}
			return m, nil
		}
		return m, nil
	}

	// Confirmation dialog is open.
	if m.confirming {
		return updateConfirm(m, key)
	}

	// Help overlay is open.
	if m.showHelp {
		switch key.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc", "?", "q", "enter", " ":
			m.showHelp = false
			return m, nil
		}
		return m, nil
	}

	switch key.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "?", "f1":
		m.showHelp = true
		return m, nil

	case "enter", "l", "right":
		if m.selected == nil || m.selected.isGroup() {
			return m, nil
		}
		// Open the confirmation dialog to run the selected command.
		m.confirming = true
		m.confirmCmd = m.selected
		m.confirmIdx = 0
		return m, nil

	case "esc", "h", "left":
		// Collapse the selected branch if expanded, otherwise no-op.
		if m.selected != nil && len(m.selected.Subcommands) > 0 {
			m.setExpanded(m.selected.Path, false)
			m.rebuildVisible()
			m.clampCursor()
			m.scrollToCursor()
		}
		return m, nil

	case " ", "tab":
		// Toggle expansion of the selected group/branch.
		if m.selected != nil && len(m.selected.Subcommands) > 0 {
			m.setExpanded(m.selected.Path, !m.expanded(m.selected.Path))
			m.rebuildVisible()
			m.clampCursor()
			m.scrollToCursor()
		}
		return m, nil

	case "j", "down":
		if m.cursor < len(m.visible)-1 {
			m.cursor++
		}
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	case "g", "home":
		m.cursor = 0
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	case "G", "end":
		if len(m.visible) > 0 {
			m.cursor = len(m.visible) - 1
		}
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	case "pgup", "ctrl+u":
		// Scroll the command list up by a page.
		m.leftScroll -= m.leftPaneHeight()
		if m.leftScroll < 0 {
			m.leftScroll = 0
		}
		m.cursor = m.leftScroll
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	case "pgdown", "ctrl+d":
		// Scroll the command list down by a page.
		m.leftScroll += m.leftPaneHeight()
		m.clampLeftScroll()
		m.cursor = m.leftScroll
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	case "/":
		// Filter mode begins on the next printable rune (handled in default).
		return m, nil

	case "backspace":
		if len(m.filter) > 0 {
			m.filter = m.filter[:len(m.filter)-1]
			m.rebuildVisible()
			m.clampCursor()
			m.scrollToCursor()
		}
		return m, nil

	case "1", "2", "3", "4":
		// Jump to group by index.
		idx := int(key.String()[0] - '1')
		if idx < len(m.commands) {
			m.cursor = groupStartIndex(m, idx)
			m.clampCursor()
			m.scrollToCursor()
		}
		return m, nil

	case "r":
		// Refresh: rebuild visible list (picks up config changes).
		m.rebuildVisible()
		m.clampCursor()
		m.scrollToCursor()
		return m, nil

	default:
		// Accumulate filter characters.
		r := key.Runes
		if len(r) == 1 {
			ch := r[0]
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
				(ch >= '0' && ch <= '9') || ch == ' ' || ch == '-' ||
				ch == '_' || ch == '.' {
				m.filter += string(ch)
				m.rebuildVisible()
				m.clampCursor()
				m.scrollToCursor()
			}
		}
		return m, nil
	}
}

// groupStartIndex returns the visible index of the first entry under the
// group at groupIdx, or 0 if not found.
func groupStartIndex(m Model, groupIdx int) int {
	for i, e := range m.visible {
		if e.Depth == 0 && pathString(e.Command.Path) == pathString(m.commands[groupIdx].Path) {
			return i
		}
	}
	return 0
}

// updateConfirm handles keys while the confirmation dialog is open.
func updateConfirm(m Model, key tea.Msg) (Model, tea.Cmd) {
	k := key.(tea.KeyMsg)
	switch k.String() {
	case "ctrl+c":
		m.confirming = false
		m.confirmCmd = nil
		return m, tea.Quit
	case "esc", "q":
		m.confirming = false
		m.confirmCmd = nil
		return m, nil
	case "enter", " ":
		choice := m.confirmIdx
		m.confirming = false
		cmd := m.confirmCmd
		m.confirmCmd = nil
		switch choice {
		case 0: // Stream output in place
			return m, runCommandCmd(cmd)
		case 1: // Run in terminal (attached)
			// Suspend the alternate screen, run the command attached to the
			// real terminal, then resume the TUI.
			return m, runInTerminalCmd(cmd)
		case 2: // Cancel
			return m, nil
		}
		return m, nil
	case "j", "down", "h", "left":
		if m.confirmIdx < 2 {
			m.confirmIdx++
		}
		return m, nil
	case "k", "up", "l", "right":
		if m.confirmIdx > 0 {
			m.confirmIdx--
		}
		return m, nil
	}
	return m, nil
}

// runCommandCmd returns a tea.Cmd that starts streaming `eng <path>` output
// into the TUI log view (non-interactive, in-place execution).
func runCommandCmd(cmd *Command) tea.Cmd {
	return tea.Batch(
		func() tea.Msg { return execStartMsg{cmd: cmd} },
		runExecCmd(cmd),
	)
}

// runExecCmd is the tea.Cmd that runs the subprocess and streams output.
func runExecCmd(cmd *Command) tea.Cmd {
	return func() tea.Msg {
		args := cmd.FullEngPath()
		allArgs := append([]string{"eng"}, args...)

		exe, err := os.Executable()
		if err != nil {
			exe = "eng"
		}

		c := execx.Command(exe, allArgs...)
		out, err := c.StdoutPipe()
		if err != nil {
			return execDoneMsg{err: fmt.Errorf("stdout pipe: %w", err)}
		}
		stderr, err := c.StderrPipe()
		if err != nil {
			return execDoneMsg{err: fmt.Errorf("stderr pipe: %w", err)}
		}
		c.Stdin = nil // no interactive input for streamed mode

		if err := c.Start(); err != nil {
			return execDoneMsg{err: fmt.Errorf("start: %w", err)}
		}

		type streamResult struct {
			msgs []execOutputMsg
			err  error
		}
		stdoutCh := make(chan streamResult, 1)
		stderrCh := make(chan streamResult, 1)
		go func() {
			stdoutCh <- streamResult{msgs: streamLines(out)}
		}()
		go func() {
			stderrCh <- streamResult{msgs: streamLines(stderr)}
		}()
		waitErr := c.Wait()
		<-stdoutCh
		<-stderrCh

		var finalErr error
		if waitErr != nil {
			if exErr, ok := waitErr.(*exec.ExitError); ok && exErr.ExitCode() != 0 {
				finalErr = fmt.Errorf("command exited with code %d", exErr.ExitCode())
			} else {
				finalErr = waitErr
			}
		}
		return execDoneMsg{err: finalErr}
	}
}

// runInTerminalCmd suspends the TUI alternate screen, runs `eng <path>`
// attached to the real terminal (so interactive prompts work), then resumes
// the TUI when the command exits.
func runInTerminalCmd(cmd *Command) tea.Cmd {
	return func() tea.Msg {
		// Exit alternate screen and show the cursor so the subprocess owns
		// the terminal.
		fmt.Print("\x1b[?1049l\x1b[?25h")

		args := cmd.FullEngPath()
		allArgs := append([]string{"eng"}, args...)

		exe, err := os.Executable()
		if err != nil || exe == "" {
			exe = "eng"
		}

		c := execx.Command(exe, allArgs...)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr

		runErr := c.Run()

		// Re-enter alternate screen and hide the cursor for the TUI.
		fmt.Print("\x1b[?1049h\x1b[?25l")

		return execDoneMsg{err: runErr}
	}
}

// streamLines reads all lines from rc and returns them as execOutputMsg.
func streamLines(rc io.ReadCloser) []execOutputMsg {
	defer rc.Close()
	var msgs []execOutputMsg
	buf := make([]byte, 4096)
	var leftover []byte
	for {
		n, rerr := rc.Read(buf)
		if n > 0 {
			data := append(leftover, buf[:n]...)
			lines := strings.Split(string(data), "\n")
			leftover = []byte(lines[len(lines)-1])
			for _, l := range lines[:len(lines)-1] {
				msgs = append(msgs, execOutputMsg{line: l})
			}
		}
		if rerr != nil {
			if leftoverLen := len(leftover); leftoverLen > 0 {
				msgs = append(msgs, execOutputMsg{line: string(leftover)})
				leftover = nil
			}
			break
		}
	}
	return msgs
}
