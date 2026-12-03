package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Flag describes a single CLI flag for display in the command details pane.
type Flag struct {
	Name      string // long name, e.g. "project"
	Shorthand string // short name, e.g. "p" (empty if none)
	Usage     string // description text
	DefValue  string // default value (empty if none/false)
	Hidden    bool   // whether the flag is hidden from help
}

// Command is a displayable node in the command tree. A node is either a
// group/category header (Executable == false) or a runnable command.
type Command struct {
	Path        []string // full cobra path, e.g. ["project"] or ["project", "add"]
	Name        string   // leaf name, e.g. "project" or "add"
	Short       string   // one-line summary
	Long        string   // full description
	Example     string   // usage examples
	GroupID     string   // cobra group id ("devtools", "envops", "mgmt", "meta")
	GroupTitle  string   // human group title ("Developer Tools", …)
	Flags       []Flag   // local flags for display
	Subcommands []Command
	// Executable reports whether invoking this node does something
	// (has a Run/RunE) versus being a pure group/header.
	Executable bool
	// Hidden marks nodes that should not be shown (built-ins, hidden).
	Hidden bool
}

// Entry is one row in the flattened, filterable command list shown in the
// left pane. Depth controls indentation (0 = top-level command under a group).
type Entry struct {
	Command *Command
	Depth   int
}

// Result is returned by Run() to tell the caller how the TUI exited.
type Result int

const (
	// ResultQuit means the user quit without running a command.
	ResultQuit Result = iota
	// ResultRun means the user chose to run a command attached to the
	// terminal; the caller should re-dispatch to eng with Path.
	ResultRun
)

// RunResult pairs a Result with the command path to run (when ResultRun).
type RunResult struct {
	Result Result
	Path   []string
}

// Model is the Bubble Tea model for the command browser TUI.
type Model struct {
	commands []Command // top-level commands (grouped)

	// expansion tracks whether a group/branch command is expanded, keyed by
	// the command's path.
	expansion map[string]bool

	cursor int
	filter string

	visible []Entry // flattened visible list after filter + expansion

	selected *Command // currently highlighted command

	// Viewport scroll offsets for the two panes.
	leftScroll  int // scroll offset into m.visible (left pane)
	rightScroll int // scroll offset into rendered detail lines (right pane)

	showHelp bool

	// Execution state
	executing   bool
	execOutput  []string // streamed output lines
	execScroll  int
	execCmd     *Command
	execDone    bool
	execErr     error
	execRunning bool

	// Confirmation state
	confirming bool
	confirmCmd *Command
	confirmIdx int // 0 = stream, 1 = terminal, 2 = cancel

	windowWidth  int
	windowHeight int
	ready        bool

	startTime time.Time
}

// NewModel initializes the TUI model from the given top-level commands.
func NewModel(commands []Command) Model {
	expansion := make(map[string]bool)
	// Default: expand all groups so commands are visible immediately.
	for _, c := range commands {
		if !c.Executable {
			expansion[c.Path[0]] = true
		}
	}

	m := Model{
		commands:  commands,
		expansion: expansion,
		cursor:    0,
		startTime: time.Now(),
	}
	m.rebuildVisible()
	return m
}

// PathString renders the command path as a display string, e.g. "project add".
func (c *Command) PathString() string {
	return pathString(c.Path)
}

func pathString(path []string) string {
	s := ""
	for i, p := range path {
		if i > 0 {
			s += " "
		}
		s += p
	}
	return s
}

// FullEngPath returns the arguments to pass to `eng` for this command,
// excluding the binary name itself.
func (c *Command) FullEngPath() []string {
	return append([]string{}, c.Path...)
}

// isGroup reports whether the command is a non-executable category header.
func (c *Command) isGroup() bool {
	return !c.Executable
}

// rebuildVisible recomputes the flattened visible list from commands,
// expansion state, and filter.
func (m *Model) rebuildVisible() {
	var vis []Entry
	for _, c := range m.commands {
		m.addVisible(&vis, &c, 0)
	}
	m.visible = vis
	m.clampCursor()
}

func (m *Model) addVisible(vis *[]Entry, c *Command, depth int) {
	if c.Hidden {
		return
	}
	matches := m.filter == "" || containsFold(c.Name, m.filter) ||
		containsFold(pathString(c.Path), m.filter) ||
		containsFold(c.Short, m.filter) ||
		containsFold(c.Long, m.filter)
	if matches {
		*vis = append(*vis, Entry{Command: c, Depth: depth})
	}
	if (c.isGroup() || len(c.Subcommands) > 0) && m.expanded(c.Path) {
		for i := range c.Subcommands {
			m.addVisible(vis, &c.Subcommands[i], depth+1)
		}
	}
}

func (m *Model) expanded(path []string) bool {
	return m.expansion[pathString(path)]
}

func (m *Model) setExpanded(path []string, v bool) {
	m.expansion[pathString(path)] = v
}

func (m *Model) clampCursor() {
	if m.cursor < 0 {
		m.cursor = 0
	}
	if len(m.visible) == 0 {
		m.cursor = 0
		m.selected = nil
		return
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	m.selected = m.visible[m.cursor].Command
}

// leftPaneHeight returns the number of command rows that fit in the left
// pane content area (accounting for the title, filter line, and padding).
func (m Model) leftPaneHeight() int {
	h := m.windowHeight - 4 // pane inner height
	// Subtract title (1) + blank (1) + filter line (2 if filtering) + blank
	reserved := 2
	if m.filter != "" {
		reserved = 4
	}
	h -= reserved
	if h < 1 {
		h = 1
	}
	return h
}

// rightPaneHeight returns the number of detail lines that fit in the right
// pane content area.
func (m Model) rightPaneHeight() int {
	h := m.windowHeight - 4
	if h < 1 {
		h = 1
	}
	return h
}

// scrollToCursor adjusts leftScroll so the current cursor row is visible
// within the left pane viewport.
func (m *Model) scrollToCursor() {
	if len(m.visible) == 0 {
		m.leftScroll = 0
		return
	}
	h := m.leftPaneHeight()
	if m.cursor < m.leftScroll {
		m.leftScroll = m.cursor
	} else if m.cursor >= m.leftScroll+h {
		m.leftScroll = m.cursor - h + 1
	}
	m.clampLeftScroll()
}

func (m *Model) clampLeftScroll() {
	if len(m.visible) == 0 {
		m.leftScroll = 0
		return
	}
	h := m.leftPaneHeight()
	maxScroll := len(m.visible) - h
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.leftScroll < 0 {
		m.leftScroll = 0
	}
	if m.leftScroll > maxScroll {
		m.leftScroll = maxScroll
	}
}

func (m *Model) clampRightScroll(totalLines int) {
	h := m.rightPaneHeight()
	maxScroll := totalLines - h
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.rightScroll < 0 {
		m.rightScroll = 0
	}
	if m.rightScroll > maxScroll {
		m.rightScroll = maxScroll
	}
}

func containsFold(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	if len(s) < len(sub) {
		return false
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if equalFold(s[i:i+len(sub)], sub) {
			return true
		}
	}
	return false
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca := a[i]
		cb := b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 32
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// Init returns the initial command (none).
func (m Model) Init() tea.Cmd {
	return nil
}

// Update is the tea.Model Update entry point, delegating to the shared
// updateModel so it stays unit-testable.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	newM, cmd := updateModel(m, msg)
	return newM, cmd
}
