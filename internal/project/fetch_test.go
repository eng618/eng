package project

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/ui"
)

func TestFetch(t *testing.T) {
	ui.DisableProgress = true

	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	tmpDir := t.TempDir()

	projects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"}, // fetch success
				{URL: "git@github.com:org/repo2.git"}, // fetch failure
				{URL: "git@github.com:org/repo3.git"}, // not cloned
			},
		},
	}

	// Create dummy repos
	os.MkdirAll(filepath.Join(tmpDir, "TestProject", "repo1", ".git"), 0o755)
	os.MkdirAll(filepath.Join(tmpDir, "TestProject", "repo2", ".git"), 0o755)

	mockRepoClient := &MockRepoClient{
		FetchWithOptionsFunc: func(ctx context.Context, path string, force bool) error {
			if filepath.Base(path) == "repo1" {
				return nil
			}
			return errors.New("mock fetch failure")
		},
	}

	tests := []struct {
		name        string
		opts        FetchOptions
		expectedOut []string
	}{
		{
			name: "Fetch DryRun",
			opts: FetchOptions{
				DryRun:     true,
				DevPath:    tmpDir,
				Projects:   projects,
				RepoClient: mockRepoClient,
			},
			expectedOut: []string{
				"Dry run mode",
			},
		},
		{
			name: "Fetch Run",
			opts: FetchOptions{
				DevPath:    tmpDir,
				Projects:   projects,
				RepoClient: mockRepoClient,
			},
			expectedOut: []string{
				"Fetch complete: 1 successful, 1 skipped, 1 failed",
			},
		},
		{
			name:        "No projects",
			opts:        FetchOptions{},
			expectedOut: []string{"No projects configured"},
		},
		{
			name: "Project filter not found",
			opts: FetchOptions{
				Projects:      projects,
				ProjectFilter: "NonExistent",
			},
			expectedOut: []string{}, // should just return
		},
		{
			name: "Verbose mode skipping",
			opts: FetchOptions{
				IsVerbose:  true,
				DevPath:    tmpDir,
				Projects:   projects,
				RepoClient: mockRepoClient,
			},
			expectedOut: []string{},
		},
		{
			name: "Nil context and default client",
			opts: FetchOptions{
				DevPath: tmpDir,
				Projects: []config.Project{
					{Name: "NilContext", Repos: []config.ProjectRepo{}},
				},
				RepoClient: nil,
			},
			expectedOut: []string{"Fetch complete"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			Fetch(context.Background(), tt.opts)

			out := buf.String()
			for _, exp := range tt.expectedOut {
				assert.Contains(t, out, exp)
			}
		})
	}
}

func TestIsRepoCloned(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "test-is-cloned-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Test non-existent path
	assert.False(t, repo.IsCloned(filepath.Join(tmpDir, "nonexistent")))

	// Test directory without .git
	noGitDir := filepath.Join(tmpDir, "no-git")
	err = os.MkdirAll(noGitDir, 0o755)
	require.NoError(t, err)
	assert.False(t, repo.IsCloned(noGitDir))

	// Test directory with .git file (not directory)
	gitFileDir := filepath.Join(tmpDir, "git-file")
	err = os.MkdirAll(gitFileDir, 0o755)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(gitFileDir, ".git"), []byte("gitdir: ../other"), 0o644)
	require.NoError(t, err)
	assert.False(t, repo.IsCloned(gitFileDir)) // .git must be a directory

	// Test directory with .git directory
	gitDirPath := filepath.Join(tmpDir, "has-git")
	err = os.MkdirAll(filepath.Join(gitDirPath, ".git"), 0o755)
	require.NoError(t, err)
	assert.True(t, repo.IsCloned(gitDirPath))
}

func TestFetch_TagClobber_Yes(t *testing.T) {
	ui.DisableProgress = true

	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	oldConfirm := ConfirmPrompt
	defer func() { ConfirmPrompt = oldConfirm }()
	ConfirmPrompt = func(string, bool) (bool, error) {
		t.Fatal("ConfirmPrompt must not be called when Yes is true")
		return false, nil
	}

	tmpDir := t.TempDir()
	projects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
				{URL: "git@github.com:org/repo2.git"},
				{URL: "git@github.com:org/repo3.git"},
			},
		},
	}
	for _, name := range []string{"repo1", "repo2", "repo3"} {
		require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "TestProject", name, ".git"), 0o755))
	}

	var mu sync.Mutex
	forced := make(map[string]bool)
	mockClient := &MockRepoClient{
		FetchWithOptionsFunc: func(_ context.Context, path string, force bool) error {
			if !force {
				return &repo.TagClobberError{Message: "would clobber existing tag"}
			}
			mu.Lock()
			forced[filepath.Base(path)] = true
			mu.Unlock()
			return nil
		},
	}

	Fetch(context.Background(), FetchOptions{
		Yes:        true,
		DevPath:    tmpDir,
		Projects:   projects,
		RepoClient: mockClient,
	})

	out := buf.String()
	assert.Contains(t, out, "Fetch complete: 3 successful, 0 skipped, 0 failed")
	assert.Equal(t, map[string]bool{"repo1": true, "repo2": true, "repo3": true}, forced)
}

func TestFetch_TagClobber_DeferredSequentialPrompts(t *testing.T) {
	ui.DisableProgress = true

	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	tmpDir := t.TempDir()
	projects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo3.git"},
				{URL: "git@github.com:org/repo1.git"},
				{URL: "git@github.com:org/repo2.git"},
			},
		},
	}
	for _, name := range []string{"repo1", "repo2", "repo3"} {
		require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "TestProject", name, ".git"), 0o755))
	}

	var activeFetches atomic.Int32
	mockClient := &MockRepoClient{
		FetchWithOptionsFunc: func(_ context.Context, path string, force bool) error {
			if !force {
				activeFetches.Add(1)
				time.Sleep(10 * time.Millisecond)
				activeFetches.Add(-1)
				return &repo.TagClobberError{Message: "would clobber existing tag"}
			}
			return nil
		},
	}

	oldConfirm := ConfirmPrompt
	defer func() { ConfirmPrompt = oldConfirm }()

	var activePrompts atomic.Int32
	var prompted []string
	ConfirmPrompt = func(msg string, _ bool) (bool, error) {
		assert.Equal(t, int32(1), activePrompts.Add(1), "prompts must never run concurrently")
		assert.Equal(t, int32(0), activeFetches.Load(), "fetches must finish before prompting")
		defer activePrompts.Add(-1)

		prompted = append(prompted, msg)
		return !bytes.Contains([]byte(msg), []byte("repo2")), nil
	}

	Fetch(context.Background(), FetchOptions{
		DevPath:    tmpDir,
		Projects:   projects,
		RepoClient: mockClient,
	})

	out := buf.String()
	assert.Contains(t, out, "Fetch complete: 2 successful, 0 skipped, 1 failed")
	assert.Contains(t, out, "  - TestProject/repo2")
	require.Len(t, prompted, 3)
	assert.Contains(t, prompted[0], "TestProject/repo1")
	assert.Contains(t, prompted[1], "TestProject/repo2")
	assert.Contains(t, prompted[2], "TestProject/repo3")
}

func TestFetch_TagClobber_PromptAborted(t *testing.T) {
	ui.DisableProgress = true

	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	tmpDir := t.TempDir()
	projects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"},
				{URL: "git@github.com:org/repo2.git"},
			},
		},
	}
	for _, name := range []string{"repo1", "repo2"} {
		require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "TestProject", name, ".git"), 0o755))
	}

	mockClient := &MockRepoClient{
		FetchWithOptionsFunc: func(_ context.Context, _ string, force bool) error {
			if !force {
				return &repo.TagClobberError{Message: "would clobber existing tag"}
			}
			return nil
		},
	}

	oldConfirm := ConfirmPrompt
	defer func() { ConfirmPrompt = oldConfirm }()
	promptCalls := 0
	ConfirmPrompt = func(string, bool) (bool, error) {
		promptCalls++
		return false, errors.New("user aborted")
	}

	Fetch(context.Background(), FetchOptions{
		DevPath:    tmpDir,
		Projects:   projects,
		RepoClient: mockClient,
	})

	assert.Equal(t, 1, promptCalls)
	assert.Contains(t, buf.String(), "Fetch complete: 0 successful, 0 skipped, 2 failed")
}
