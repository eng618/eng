package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	internalProject "github.com/eng618/eng/internal/project"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/ui"
)

func init() {
	ui.DisableProgress = true
}

// setupTestEnvironment creates a temporary workspace and config for testing.
func setupTestEnvironment(t *testing.T) (workspacePath, configPath string, cleanup func()) {
	t.Helper()

	// Create temporary workspace directory
	workspace, err := os.MkdirTemp("", "project-test-workspace-*")
	require.NoError(t, err)

	// Create temporary config directory
	configDir, err := os.MkdirTemp("", "project-test-config-*")
	require.NoError(t, err)

	configPath = filepath.Join(configDir, ".eng.yaml")

	// Reset viper and configure for test
	viper.Reset()
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// Set git.dev_path to our test workspace
	viper.Set("git.dev_path", workspace)

	// Create empty config file
	err = os.WriteFile(configPath, []byte(""), 0o644)
	require.NoError(t, err)

	cleanup = func() {
		viper.Reset()
		os.RemoveAll(workspace)
		os.RemoveAll(configDir)
	}

	return workspace, configPath, cleanup
}

func TestProjectCmd_Help(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	ProjectCmd.SetOut(&buf)
	ProjectCmd.SetErr(&buf)

	// Run without subcommand should show help
	ProjectCmd.Run(ProjectCmd, []string{})

	// The command should complete without error
	// (help is shown via cmd.Help() call)
}

func TestProjectCmd_Info(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	ProjectCmd.SetOut(&buf)
	ProjectCmd.SetErr(&buf)

	// Set info flag
	err := ProjectCmd.Flags().Set("info", "true")
	require.NoError(t, err)
	defer func() {
		_ = ProjectCmd.Flags().Set("info", "false")
	}()

	ProjectCmd.Run(ProjectCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "Development Path:")
	assert.Contains(t, out, workspace)
	assert.Contains(t, out, "Configured Projects:")
}

func TestListCmd_EmptyProjects(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	_, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	ListCmd.SetOut(&buf)
	ListCmd.SetErr(&buf)

	ListCmd.Run(ListCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "No projects configured")
}

func TestProjectCmd_YesFlag(t *testing.T) {
	for _, cmd := range ProjectCmd.Commands() {
		if cmd != FetchCmd && cmd != PullCmd && cmd != SyncCmd {
			assert.Nil(t, cmd.Flags().Lookup("yes"), cmd.Name())
		}
	}
	assert.Nil(t, ProjectCmd.PersistentFlags().Lookup("yes"))

	oldConfirm := internalProject.ConfirmPrompt
	defer func() { internalProject.ConfirmPrompt = oldConfirm }()
	internalProject.ConfirmPrompt = func(string, bool) (bool, error) {
		t.Error("unexpected tag overwrite prompt")
		return false, nil
	}

	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("LC_ALL", "C")
	remote := t.TempDir()
	runGit := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		return strings.TrimSpace(string(out))
	}
	runGit(remote, "init", "-b", "main")
	runGit(remote, "config", "user.name", "Test")
	runGit(remote, "config", "user.email", "test@example.org")
	for _, msg := range []string{"original", "updated"} {
		runGit(remote, "commit", "--allow-empty", "-m", msg)
	}
	runGit(remote, "tag", "v1")
	want := runGit(remote, "rev-parse", "v1")

	for _, tc := range []struct {
		name, flag string
	}{
		{"fetch", "-y"},
		{"pull", "--yes"},
		{"sync", "-y"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf ThreadSafeBuffer
			log.SetWriters(&buf, &buf)
			defer log.ResetWriters()
			workspace, _, cleanup := setupTestEnvironment(t)
			defer cleanup()
			require.NoError(t, config.SaveProjects([]config.Project{{
				Name:  "YesProject",
				Repos: []config.ProjectRepo{{URL: "git@github.com:org/repo1.git"}},
			}}))
			local := filepath.Join(workspace, "YesProject", "repo1")
			runGit(workspace, "clone", remote, local)
			runGit(local, "config", "remote.origin.tagOpt", "--tags")
			runGit(local, "tag", "-f", "v1", "HEAD~1")
			require.NotEqual(t, want, runGit(local, "rev-parse", "v1"))

			cmd, _, err := ProjectCmd.Find([]string{tc.name})
			require.NoError(t, err)
			flag := cmd.Flags().Lookup("yes")
			require.NotNil(t, flag)
			require.Equal(t, "y", flag.Shorthand)
			defer func() { _ = cmd.Flags().Set("yes", "false") }()
			ProjectCmd.SetArgs([]string{tc.name, tc.flag, "--dry-run=false"})
			require.NoError(t, ProjectCmd.Execute())
			assert.Equal(t, want, runGit(local, "rev-parse", "v1"), buf.String())
		})
	}
}

func TestListCmd_WithProjects(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test projects
	testProjects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
				{URL: "git@github.com:org/repo2.git"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	// Create one repo directory to simulate partial clone
	repoDir := filepath.Join(workspace, "TestProject", "repo1", ".git")
	err = os.MkdirAll(repoDir, 0o755)
	require.NoError(t, err)

	ListCmd.SetOut(&buf)
	ListCmd.SetErr(&buf)

	ListCmd.Run(ListCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "TestProject")
	assert.Contains(t, out, "1/2 repos cloned")
}

func TestSetupCmd_NoDevPath(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	viper.Reset()
	// Don't set git.dev_path

	SetupCmd.SetOut(&buf)
	SetupCmd.SetErr(&buf)

	SetupCmd.Run(SetupCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "Development folder path is not set")
}

func TestSetupCmd_NoProjects(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	_, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	SetupCmd.SetOut(&buf)
	SetupCmd.SetErr(&buf)

	SetupCmd.Run(SetupCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "No projects configured")
}

func TestSetupCmd_DryRun(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	_, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test project
	testProjects := []config.Project{
		{
			Name: "DryRunProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)
	ProjectCmd.SetOut(&buf)
	ProjectCmd.SetErr(&buf)
	ProjectCmd.SetArgs([]string{"setup", "--dry-run"})

	err = ProjectCmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "Dry run mode")
	assert.Contains(t, out, "[DRY RUN]")
	assert.Contains(t, out, "DryRunProject")
}

func TestSetupCmd_ProjectFilter_NotFound(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	_, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test project
	testProjects := []config.Project{
		{
			Name:  "ExistingProject",
			Repos: []config.ProjectRepo{{URL: "git@github.com:org/git.git"}},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	SetupCmd.SetOut(&buf)
	SetupCmd.SetErr(&buf)
	_ = SetupCmd.Flags().Set("project", "NonExistent")
	defer SetupCmd.Flags().Set("project", "")

	SetupCmd.Run(SetupCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "not found")
}

func TestSetupCmd_SkipsExistingRepos(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test project
	testProjects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/existing-repo.git"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	// Create the repo directory with .git to simulate already cloned
	repoDir := filepath.Join(workspace, "TestProject", "existing-repo", ".git")
	err = os.MkdirAll(repoDir, 0o755)
	require.NoError(t, err)

	SetupCmd.SetOut(&buf)
	SetupCmd.SetErr(&buf)

	// Reset any lingering flags
	_ = SetupCmd.Flags().Set("dry-run", "false")
	_ = SetupCmd.Flags().Set("project", "")

	SetupCmd.Run(SetupCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "Already present: 1")
}

func TestFetchCmd_NoDevPath(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	viper.Reset()

	FetchCmd.SetOut(&buf)
	FetchCmd.SetErr(&buf)

	FetchCmd.Run(FetchCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "Development folder path is not set")
}

func TestPullCmd_NoDevPath(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	viper.Reset()

	PullCmd.SetOut(&buf)
	PullCmd.SetErr(&buf)

	PullCmd.Run(PullCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "Development folder path is not set")
}

func TestSyncCmd_NoDevPath(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	viper.Reset()

	SyncCmd.SetOut(&buf)
	SyncCmd.SetErr(&buf)

	SyncCmd.Run(SyncCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "Development folder path is not set")
}

func TestCloneRepository_InvalidURL(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "test-clone-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	destPath := filepath.Join(tmpDir, "test-repo")

	// Try to clone with invalid URL - should fail with helpful error
	err = repo.Clone(context.Background(), "not-a-valid-url", destPath)
	assert.Error(t, err)
}

func TestFetchCmd_DryRun(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test project
	testProjects := []config.Project{
		{
			Name: "FetchProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	// Create the repo directory with .git to simulate cloned
	repoDir := filepath.Join(workspace, "FetchProject", "repo1", ".git")
	err = os.MkdirAll(repoDir, 0o755)
	require.NoError(t, err)

	ProjectCmd.SetOut(&buf)
	ProjectCmd.SetErr(&buf)
	ProjectCmd.SetArgs([]string{"fetch", "--dry-run"})

	err = ProjectCmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "Dry run mode")
	assert.Contains(t, out, "Fetch complete: 1 successful")
}

func TestPullCmd_DryRun(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test project
	testProjects := []config.Project{
		{
			Name: "PullProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	// Create the repo directory with .git to simulate cloned
	repoDir := filepath.Join(workspace, "PullProject", "repo1", ".git")
	err = os.MkdirAll(repoDir, 0o755)
	require.NoError(t, err)

	ProjectCmd.SetOut(&buf)
	ProjectCmd.SetErr(&buf)
	ProjectCmd.SetArgs([]string{"pull", "--dry-run"})

	err = ProjectCmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "Dry run mode")
	assert.Contains(t, out, "Pull complete: 1 successful")
}

func TestSyncCmd_DryRun(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test project
	testProjects := []config.Project{
		{
			Name: "SyncProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	// Create the repo directory with .git to simulate cloned
	repoDir := filepath.Join(workspace, "SyncProject", "repo1", ".git")
	err = os.MkdirAll(repoDir, 0o755)
	require.NoError(t, err)

	ProjectCmd.SetOut(&buf)
	ProjectCmd.SetErr(&buf)
	ProjectCmd.SetArgs([]string{"sync", "--dry-run"})

	err = ProjectCmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "Dry run mode")
	assert.Contains(t, out, "Fetch: 1 successful")
}

func TestListCmd_VerboseOutput(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	workspace, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Add test projects
	testProjects := []config.Project{
		{
			Name: "VerboseProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
				{URL: "git@github.com:org/repo2.git", Path: "custom-name"},
			},
		},
	}
	err := config.SaveProjects(testProjects)
	require.NoError(t, err)

	// Create one repo directory
	repoDir := filepath.Join(workspace, "VerboseProject", "repo1", ".git")
	err = os.MkdirAll(repoDir, 0o755)
	require.NoError(t, err)

	// Enable verbose via viper (simulating -v flag)
	viper.Set("verbose", true)
	defer viper.Set("verbose", false)

	ListCmd.SetOut(&buf)
	ListCmd.SetErr(&buf)

	ListCmd.Run(ListCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "VerboseProject")
	assert.Contains(t, out, "Repositories")
	assert.Contains(t, out, "git@github.com:org/repo1.git")
	assert.Contains(t, out, "Custom path: custom-name")
	// Check for status indicators
	assert.True(t, strings.Contains(out, "✓") || strings.Contains(out, "✗"))
}

func TestRemoveCmd_NoProjects(t *testing.T) {
	var buf ThreadSafeBuffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	_, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	RemoveCmd.SetOut(&buf)
	RemoveCmd.SetErr(&buf)

	RemoveCmd.Run(RemoveCmd, []string{})

	out := buf.String()
	assert.Contains(t, out, "No projects configured")
}
