package files

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/ui"
)

func TestDeletionConfirmation(t *testing.T) {
	oldSelect, oldConfirm, oldProgress, oldExt := ui.MultiSelect, ui.Confirm, ui.DisableProgress, extension
	t.Cleanup(func() {
		ui.MultiSelect, ui.Confirm, ui.DisableProgress, extension = oldSelect, oldConfirm, oldProgress, oldExt
	})
	ui.DisableProgress = true
	extension = "txt"
	for _, tc := range []struct {
		name    string
		approve bool
		err     error
	}{{"decline", false, nil}, {"abort", true, context.Canceled}, {"approve", true, nil}} {
		for _, cmd := range []*cobra.Command{FindAndDeleteCmd, FindNonMovieFoldersCmd} {
			t.Run(cmd.Name()+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				for _, name := range []string{"target", "keep"} {
					dir := filepath.Join(root, name)
					require.NoError(t, os.Mkdir(dir, 0o700))
					require.NoError(t, os.WriteFile(filepath.Join(dir, "item.txt"), []byte("data"), 0o600))
				}
				ui.MultiSelect = func(_ string, options, _ []string) ([]string, error) {
					require.Len(t, options, 2)
					for _, label := range options {
						if strings.Contains(label, filepath.Join(root, "target")) {
							return []string{label}, nil
						}
					}
					t.Fatal("missing target")
					return nil, nil
				}
				var question string
				ui.Confirm = func(message string, initial bool) (bool, error) {
					require.False(t, initial)
					question = message
					return tc.approve, tc.err
				}
				cmd.Run(cmd, []string{root})
				require.Contains(t, question, "1 selected")
				require.Contains(t, question, root)
				require.Contains(t, question, "4 B")
				target := filepath.Join(root, "target", "item.txt")
				if tc.approve && tc.err == nil {
					require.NoFileExists(t, target)
				} else {
					require.FileExists(t, target)
				}
				require.FileExists(t, filepath.Join(root, "keep", "item.txt"))
			})
		}
	}
}
