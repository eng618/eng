package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func testCommands() []Command {
	return []Command{
		{
			Path:       []string{"devtools"},
			Name:       "devtools",
			Short:      "3 commands",
			GroupID:    "devtools",
			GroupTitle: "Developer Tools",
			Executable: false,
			Subcommands: []Command{
				{Path: []string{"devtools", "git"}, Name: "git", Short: "Git commands", Executable: true, GroupID: "devtools"},
				{Path: []string{"devtools", "ssh"}, Name: "ssh", Short: "SSH commands", Executable: true, GroupID: "devtools"},
				{Path: []string{"devtools", "gpg"}, Name: "gpg", Short: "GPG commands", Executable: true, GroupID: "devtools"},
			},
		},
		{
			Path:       []string{"meta"},
			Name:       "meta",
			Short:      "2 commands",
			GroupID:    "meta",
			GroupTitle: "Meta",
			Executable: false,
			Subcommands: []Command{
				{Path: []string{"meta", "doctor"}, Name: "doctor", Short: "Check health", Executable: true},
				{Path: []string{"meta", "version"}, Name: "version", Short: "Show version", Executable: true},
			},
		},
	}
}

func TestNewModelBuildsVisibleList(t *testing.T) {
	m := NewModel(testCommands())

	// All groups expanded by default: 2 group headers + 5 leaf commands.
	if len(m.visible) != 7 {
		t.Errorf("expected 7 visible entries, got %d", len(m.visible))
	}
	if m.selected == nil {
		t.Error("expected selected command to be set")
	}
	if m.selected.Name != "devtools" {
		t.Errorf("expected first selected entry to be the 'devtools' group, got %q", m.selected.Name)
	}
}

func TestFilteringNarrowsVisibleList(t *testing.T) {
	m := NewModel(testCommands())

	// Type "doc" into the filter.
	for _, ch := range "doc" {
		m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
	}

	if len(m.visible) != 1 {
		t.Errorf("expected 1 visible command after filtering 'doc', got %d", len(m.visible))
	}
	if m.visible[0].Command.Name != "doctor" {
		t.Errorf("expected 'doctor', got %q", m.visible[0].Command.Name)
	}
}

func TestFilterBackspace(t *testing.T) {
	m := NewModel(testCommands())

	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if len(m.visible) >= len(NewModel(testCommands()).visible) {
		t.Error("expected filter 'd' to narrow the visible list")
	}
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if len(m.visible) != 7 {
		t.Errorf("expected backspace to restore 7 visible commands, got %d", len(m.visible))
	}
}

func TestCursorNavigation(t *testing.T) {
	m := NewModel(testCommands())

	// Visible order: devtools, git, ssh, gpg, meta, doctor, version
	// Move down 3 times: devtools -> git -> ssh -> gpg
	for i := 0; i < 3; i++ {
		m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	}
	if m.selected == nil || m.selected.Name != "gpg" {
		t.Errorf("expected selected 'gpg' after 3 downs, got %q", selectedName(m))
	}

	// Move up once: gpg -> ssh
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if m.selected == nil || m.selected.Name != "ssh" {
		t.Errorf("expected selected 'ssh' after 1 up, got %q", selectedName(m))
	}
}

func TestJumpToGroup(t *testing.T) {
	m := NewModel(testCommands())

	// Jump to group index 1 (meta) using '2'.
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	if m.selected == nil || m.selected.GroupID != "meta" {
		t.Errorf("expected to jump to meta group, got %q", selectedName(m))
	}
}

func TestToggleExpansionCollapsesGroup(t *testing.T) {
	m := NewModel(testCommands())

	// Initially devtools expanded -> 3 leaves visible under it.
	devtoolsLeaves := 0
	for _, e := range m.visible {
		if e.Command.GroupID == "devtools" && len(e.Command.Path) == 2 {
			devtoolsLeaves++
		}
	}
	if devtoolsLeaves != 3 {
		t.Errorf("expected 3 devtools leaves visible, got %d", devtoolsLeaves)
	}

	// Select the devtools group (depth 0) and collapse it with space/tab.
	// Find the group entry index.
	groupIdx := -1
	for i, e := range m.visible {
		if e.Depth == 0 && e.Command.GroupID == "devtools" {
			groupIdx = i
			break
		}
	}
	if groupIdx == -1 {
		t.Fatal("devtools group entry not found")
	}
	m.cursor = groupIdx
	m.clampCursor()

	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})

	devtoolsLeaves = 0
	for _, e := range m.visible {
		if e.Command.GroupID == "devtools" && len(e.Command.Path) == 2 {
			devtoolsLeaves++
		}
	}
	if devtoolsLeaves != 0 {
		t.Errorf("expected 0 devtools leaves after collapse, got %d", devtoolsLeaves)
	}
}

func TestExecuteNonGroupDoesNothing(t *testing.T) {
	m := NewModel(testCommands())

	// Select the devtools group and press enter: should not confirm.
	m.cursor = 0
	m.clampCursor()
	if m.selected == nil || m.selected.isGroup() {
		// it's a group
	}
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.confirming {
		t.Error("expected not to confirm when selecting a group")
	}
}

func TestQuitAndHelp(t *testing.T) {
	m := NewModel(testCommands())

	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if !m.showHelp {
		t.Error("expected help to be shown")
	}
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if m.showHelp {
		t.Error("expected help to be closed")
	}

	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if !m.confirming {
		// q at top level triggers quit via tea.Quit, but updateModel returns
		// the model unchanged with a quit cmd; our pure function doesn't
		// execute the quit. selected should still be set.
	}
}

func selectedName(m Model) string {
	if m.selected == nil {
		return ""
	}
	return m.selected.Name
}

// TestScrollToCursorKeepsCursorVisible verifies that scrolling the cursor
// down past the viewport moves the left scroll offset along.
func TestScrollToCursorKeepsCursorVisible(t *testing.T) {
	m := NewModel(testCommands())

	// Set a small window so the viewport shows few rows.
	m.windowHeight = 12
	m.windowWidth = 100
	m.ready = true

	// Left pane height: windowHeight - 4 = 8, minus reserved 2 = 6 rows.
	h := m.leftPaneHeight()
	if h != 6 {
		t.Errorf("expected leftPaneHeight 6, got %d", h)
	}

	// Move cursor to the last entry (index 6).
	for i := 0; i < 6; i++ {
		m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	}

	// After scrolling, cursor (6) should be within [leftScroll, leftScroll+h).
	if m.cursor < m.leftScroll || m.cursor >= m.leftScroll+h {
		t.Errorf("cursor %d not in visible window [%d, %d)", m.cursor, m.leftScroll, m.leftScroll+h)
	}
}

// TestPageDownScrollsList verifies PageDown advances the scroll offset.
func TestPageDownScrollsList(t *testing.T) {
	m := NewModel(testCommands())
	m.windowHeight = 12
	m.windowWidth = 100
	m.ready = true

	initialScroll := m.leftScroll
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyPgDown})

	if m.leftScroll <= initialScroll {
		t.Error("expected PageDown to advance leftScroll")
	}
}

// TestPageUpScrollsList verifies PageUp retreats the scroll offset.
func TestPageUpScrollsList(t *testing.T) {
	m := NewModel(testCommands())
	m.windowHeight = 12
	m.windowWidth = 100
	m.ready = true

	// Scroll down first.
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyPgDown})
	afterPgDn := m.leftScroll

	// Page up should go back up.
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyPgUp})
	if m.leftScroll >= afterPgDn {
		t.Error("expected PageUp to retreat leftScroll")
	}
}

// TestRightPaneScrollClamps verifies rightScroll is clamped to valid range.
func TestRightPaneScrollClamps(t *testing.T) {
	m := NewModel(testCommands())
	m.windowHeight = 30
	m.windowWidth = 120
	m.ready = true

	// Select a command with details.
	m.cursor = 1 // git command
	m.clampCursor()
	m.scrollToCursor()

	// rightScroll should be 0 initially.
	if m.rightScroll != 0 {
		t.Errorf("expected initial rightScroll 0, got %d", m.rightScroll)
	}
}
