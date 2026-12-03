package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/eng618/eng/internal/ui/theme"
)

var (
	appStyle = lipgloss.NewStyle().Padding(1, 2)

	border = lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "╰",
		BottomRight: "╯",
	}

	inactivePaneStyle = lipgloss.NewStyle().
				Border(border).
				BorderForeground(theme.Muted).
				Padding(1)

	activePaneStyle = lipgloss.NewStyle().
			Border(border).
			BorderForeground(theme.Primary).
			Padding(1)

	modalStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Primary).
			Padding(1, 2).
			Align(lipgloss.Left)

	overlayStyle = lipgloss.NewStyle().
			Align(lipgloss.Center)

	groupTitleStyle = lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true).
			MarginBottom(0)

	cmdNameStyle = lipgloss.NewStyle().
			Foreground(theme.Secondary).
			Bold(true)

	cmdDescStyle = lipgloss.NewStyle().
			Foreground(theme.Foreground)

	cmdMutedStyle = lipgloss.NewStyle().
			Foreground(theme.MutedForeground)

	selectedStyle = lipgloss.NewStyle().
			Background(theme.Muted).
			Foreground(theme.Foreground).
			Bold(true).
			Padding(0, 1)

	hintStyle = lipgloss.NewStyle().
			Foreground(theme.MutedForeground)

	detailTitleStyle = lipgloss.NewStyle().
				Foreground(theme.Primary).
				Bold(true).
				MarginBottom(1)

	detailSectionStyle = lipgloss.NewStyle().
				Foreground(theme.Secondary).
				Bold(true).
				MarginTop(1)

	logLineStyle = lipgloss.NewStyle().
			Foreground(theme.Foreground)

	logErrorStyle = lipgloss.NewStyle().
			Foreground(theme.Destructive).
			Bold(true)

	logSuccessStyle = lipgloss.NewStyle().
			Foreground(theme.Secondary)

	confirmPromptStyle = lipgloss.NewStyle().
				Foreground(theme.Primary).
				Bold(true)

	confirmChoiceStyle = lipgloss.NewStyle().
				Foreground(theme.Foreground)

	confirmChoiceActiveStyle = lipgloss.NewStyle().
					Background(theme.Primary).
					Foreground(theme.Background).
					Bold(true).
					Padding(0, 1)

	spinnerStyle = lipgloss.NewStyle().Foreground(theme.Primary)
)
