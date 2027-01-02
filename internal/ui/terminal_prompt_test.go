package ui

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPromptStreams(t *testing.T) {
	for _, tc := range []struct {
		name                string
		input, output, want bool
	}{
		{"attached", true, true, true},
		{"redirected input", false, true, false},
		{"piped output", true, false, false},
		{"no terminal", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := canPrompt(func(w io.Writer) bool {
				return w == os.Stdin && tc.input || w == os.Stdout && tc.output
			})
			require.Equal(t, tc.want, got)
		})
	}
}

func TestNoTerminalRejectsDefaults(t *testing.T) {
	old := forceTTY
	t.Cleanup(func() { forceTTY = old })
	forceTTY = new(bool)
	ok, err := ConfirmImpl("Continue?", true)
	require.ErrorIs(t, err, ErrNoTerminal)
	require.False(t, ok)
	ok, err = ConfirmDangerImpl("Remove?")
	require.ErrorIs(t, err, ErrNoTerminal)
	require.False(t, ok)
	choices, err := MultiSelectImpl("Select", []string{"all"}, []string{"all"})
	require.ErrorIs(t, err, ErrNoTerminal)
	require.Empty(t, choices)
}
