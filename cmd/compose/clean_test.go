package compose

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/ui"
)

func TestCleanCommandHelp(t *testing.T) {
	buf := new(bytes.Buffer)
	ComposeCmd.SetOut(buf)
	ComposeCmd.SetArgs([]string{"clean", "--help"})

	err := ComposeCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error executing compose clean --help: %v", err)
	}

	output := buf.String()
	expectedFlags := []string{"--all", "--older-than", "--build-cache", "--volumes", "--dry-run", "--yes"}
	for _, flag := range expectedFlags {
		if !bytes.Contains([]byte(output), []byte(flag)) {
			t.Errorf("expected flag %q in clean help output", flag)
		}
	}
}

func TestPruneConfirmation(t *testing.T) {
	oldConfirm, oldProgress := ui.Confirm, ui.DisableProgress
	oldAll, oldVolumes, oldCache := allFlagClean, volumesFlagClean, buildCacheFlagClean
	t.Cleanup(func() {
		ui.Confirm, ui.DisableProgress = oldConfirm, oldProgress
		allFlagClean, volumesFlagClean, buildCacheFlagClean = oldAll, oldVolumes, oldCache
	})
	ui.DisableProgress = true
	var question string
	ui.Confirm = func(message string, initial bool) (bool, error) {
		require.False(t, initial)
		question = message
		return false, nil
	}
	require.NoError(t, cleanCmd.RunE(cleanCmd, nil))
	require.Contains(t, question, "Docker host")
	require.Contains(t, question, "older than 168h")
	require.Contains(t, question, "build cache")
	require.NotContains(t, question, "volumes")
	allFlagClean, volumesFlagClean, buildCacheFlagClean = true, true, false
	require.NoError(t, cleanCmd.RunE(cleanCmd, nil))
	require.Contains(t, question, "all unused images")
	require.Contains(t, question, "anonymous volumes")
	require.NotContains(t, question, "build cache")
}

func TestPruneWithoutTerminal(t *testing.T) {
	oldConfirm, oldProgress := ui.Confirm, ui.DisableProgress
	t.Cleanup(func() { ui.Confirm, ui.DisableProgress = oldConfirm, oldProgress })
	ui.DisableProgress = true
	ui.Confirm = func(string, bool) (bool, error) { return false, ui.ErrNoTerminal }
	require.ErrorIs(t, cleanCmd.RunE(cleanCmd, nil), ui.ErrNoTerminal)
}
