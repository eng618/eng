package clean

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
)

func TestProfileCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.yaml")
	require.NoError(t, os.WriteFile(path, []byte("email: tester@example.org\n"), 0o600))
	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()
	run := func(args ...string) error {
		root := &cobra.Command{Use: "clean", SilenceUsage: true, SilenceErrors: true}
		root.PersistentFlags().String("config", "", "")
		root.AddCommand(newProfileCommand())
		root.SetArgs(append([]string{"--config", path, "profile"}, args...))
		return root.Execute()
	}
	require.NoError(t, run("save", "Daily", "--only", "npx,go-build"))
	require.NoError(t, run("list"))
	require.Contains(t, buf.String(), "Daily  npx,go-build")
	cmd := &cobra.Command{}
	cmd.Flags().String("config", path, "")
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(before), "approve")
	ids, err := profileSelection(cmd, "daily")
	require.NoError(t, err)
	require.Equal(t, []string{"npx", "go-build"}, ids)
	require.Error(t, run("save", "daily", "--only", "unknown"))
	require.Error(t, run("save", "daily"))
	require.Error(t, run("save", "bad.name", "--only", "npx"))
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.NoError(t, run("save", "daily", "--only", "go-build"))
	profiles, err := config.CleanupProfiles(path)
	require.NoError(t, err)
	require.Len(t, profiles, 1)
	require.Equal(t, []string{"go-build"}, profiles[0].Only)
	resolved, err := config.LoadResolved(config.NewLoader(path))
	require.NoError(t, err)
	require.Equal(t, "tester@example.org", resolved.Email)
	require.NoError(t, run("remove", "DAILY"))
	_, err = profileSelection(cmd, "daily")
	require.ErrorContains(t, err, "unknown cleanup profile")
}

func TestProfileMissingOrEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.yaml")
	cmd := &cobra.Command{}
	cmd.Flags().String("config", path, "")
	_, err := profileSelection(cmd, "daily")
	require.Error(t, err)
	require.NoFileExists(t, path)
	require.NoError(t, os.WriteFile(path, []byte("cleanup_profiles:\n  - name: daily\n    only: []\n"), 0o600))
	_, err = profileSelection(cmd, "daily")
	require.ErrorContains(t, err, "no cache IDs")
}
