package ui

import (
	"errors"
	"time"

	"github.com/charmbracelet/huh"

	"github.com/eng618/eng/internal/ui/theme"
)

// ErrNoTerminal indicates a prompt cannot read and display choices interactively.
var ErrNoTerminal = errors.New("interactive selection requires a terminal on both stdin and stdout")

// Wrapper functions for testing.
var (
	Confirm          = ConfirmImpl
	ConfirmDanger    = ConfirmDangerImpl
	Input            = InputImpl
	Select           = SelectImpl
	SelectWithFilter = SelectWithFilterImpl
	MultiSelect      = MultiSelectImpl
	Password         = PasswordImpl
)

// ConfirmImpl prompts the user with a yes/no question using the default theme.
func ConfirmImpl(message string, defaultVal bool) (bool, error) {
	if !CanPrompt() {
		return false, ErrNoTerminal
	}
	val := defaultVal
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(message).
				Value(&val).
				Affirmative("Yes").
				Negative("No"),
		),
	).WithTheme(theme.EngTheme()).Run()
	if err != nil {
		return false, err
	}
	return val, nil
}

// ConfirmDangerImpl prompts for a destructive action, defaulting to No.
// It uses the shared Eng huh theme so destructive confirms look identical
// everywhere; callers should prefer this over ad-hoc fmt.Scan confirms.
func ConfirmDangerImpl(message string) (bool, error) {
	if !CanPrompt() {
		return false, ErrNoTerminal
	}
	val := false
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(message).
				Description("Destructive action — defaults to No.").
				Value(&val).
				Affirmative("Yes, proceed").
				Negative("No, cancel"),
		),
	).WithTheme(theme.EngTheme()).Run()
	if err != nil {
		return false, err
	}
	return val, nil
}

// SelectWithFilterImpl prompts with filtering enabled for long option lists.
// It falls back to the first option when defaultVal does not match, so Enter always works.
func SelectWithFilterImpl(message string, options []string, defaultVal string) (string, error) {
	val := defaultVal
	matched := false
	for _, opt := range options {
		if opt == defaultVal {
			matched = true
			break
		}
	}
	if !matched && len(options) > 0 {
		val = options[0]
	}
	huhOptions := make([]huh.Option[string], len(options))
	for i, opt := range options {
		huhOptions[i] = huh.NewOption(opt, opt)
	}
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(message).
				Description("Type to filter, Enter to accept.").
				Options(huhOptions...).
				Height(10).
				Value(&val),
		),
	).WithTheme(theme.EngTheme()).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", err
		}
		return defaultVal, err
	}
	return val, nil
}

// InputImpl prompts the user for text input using the default theme.
// defaultVal is pre-filled as the current value; empty input keeps it.
func InputImpl(message, defaultVal string) (string, error) {
	val := defaultVal
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(message).
				Description("Press Enter to accept the default").
				Value(&val).
				Placeholder(defaultVal),
		),
	).WithTheme(theme.EngTheme()).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", err
		}
		return defaultVal, err
	}
	if val == "" {
		return defaultVal, nil
	}
	return val, nil
}

// SelectImpl prompts the user to select an option from a list using the default theme.
func SelectImpl(message string, options []string, defaultVal string) (string, error) {
	val := defaultVal
	// Fall back to first option when no default matches, so Enter always works.
	matched := false
	for _, opt := range options {
		if opt == defaultVal {
			matched = true
			break
		}
	}
	if !matched && len(options) > 0 {
		val = options[0]
	}

	huhOptions := make([]huh.Option[string], len(options))
	for i, opt := range options {
		huhOptions[i] = huh.NewOption(opt, opt)
	}

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(message).
				Options(huhOptions...).
				Value(&val),
		),
	).WithTheme(theme.EngTheme()).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", err
		}
		return defaultVal, err
	}
	return val, nil
}

// MultiSelectImpl prompts the user to select multiple options from a list using the default theme.
func MultiSelectImpl(message string, options, defaultSelected []string) ([]string, error) {
	return MultiSelectWithTimeout(message, options, defaultSelected, 0)
}

// MultiSelectWithTimeout closes the form without accepting choices when time expires.
func MultiSelectWithTimeout(
	message string,
	options, defaultSelected []string,
	timeout time.Duration,
) ([]string, error) {
	if !CanPrompt() {
		return nil, ErrNoTerminal
	}
	var val []string

	huhOptions := make([]huh.Option[string], len(options))
	for i, opt := range options {
		selected := false
		for _, def := range defaultSelected {
			if opt == def {
				selected = true
				break
			}
		}
		huhOptions[i] = huh.NewOption(opt, opt).Selected(selected)
	}

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title(message).
				Options(huhOptions...).
				Value(&val),
		),
	).WithTheme(theme.EngTheme()).WithTimeout(timeout).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, err
		}
		return nil, err
	}
	return val, nil
}

// PasswordImpl prompts the user for a secret text input using the default theme.
func PasswordImpl(message string) (string, error) {
	var val string
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(message).
				Value(&val).
				EchoMode(huh.EchoModePassword),
		),
	).WithTheme(theme.EngTheme()).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", err
		}
		return "", err
	}
	return val, nil
}
