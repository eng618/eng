package project

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/ui"
)

func TestSync(t *testing.T) {
	ui.DisableProgress = true

	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	tmpDir := t.TempDir()

	projects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"}, // clone success
				{URL: "git@github.com:org/repo2.git"}, // clone failure
				{URL: "git@github.com:org/repo3.git"}, // dirty
				{URL: "git@github.com:org/repo4.git"}, // pull success
				{URL: "git@github.com:org/repo5.git"}, // pull failure
			},
		},
	}

	os.MkdirAll(filepath.Join(tmpDir, "TestProject", "repo3", ".git"), 0o755)
	os.MkdirAll(filepath.Join(tmpDir, "TestProject", "repo4", ".git"), 0o755)
	os.MkdirAll(filepath.Join(tmpDir, "TestProject", "repo5", ".git"), 0o755)

	mockRepoClient := &MockRepoClient{
		CloneFunc: func(ctx context.Context, url, path string) error {
			if url == "git@github.com:org/repo2.git" {
				return errors.New("mock clone failure")
			}
			os.MkdirAll(filepath.Join(path, ".git"), 0o755)
			return nil
		},
		IsDirtyFunc: func(ctx context.Context, path string) (bool, error) {
			if filepath.Base(path) == "repo3" {
				return true, nil
			}
			return false, nil
		},
		PullLatestCodeFunc: func(ctx context.Context, path string) error {
			if filepath.Base(path) == "repo5" {
				return errors.New("mock pull failure")
			}
			return nil
		},
	}

	tests := []struct {
		name        string
		opts        SyncOptions
		expectedOut []string
	}{
		{
			name: "Sync DryRun",
			opts: SyncOptions{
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
			name: "Sync Run",
			opts: SyncOptions{
				DevPath:    tmpDir,
				Projects:   projects,
				RepoClient: mockRepoClient,
			},
			expectedOut: []string{
				"Sync complete",
			},
		},
		{
			name:        "No projects",
			opts:        SyncOptions{},
			expectedOut: []string{"No projects configured"},
		},
		{
			name: "Nil context and default client",
			opts: SyncOptions{
				DevPath: tmpDir,
				Projects: []config.Project{
					{Name: "NilContext", Repos: []config.ProjectRepo{}},
				},
				RepoClient: nil,
			},
			expectedOut: []string{"Sync complete"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			Sync(context.Background(), tt.opts)

			out := buf.String()
			for _, exp := range tt.expectedOut {
				assert.Contains(t, out, exp)
			}
		})
	}
}

func TestSync_TagClobber_Yes(t *testing.T) {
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
		PullWithOptionsFunc: func(_ context.Context, path string, force bool) error {
			if filepath.Base(path) == "repo2" && !force {
				return &repo.TagClobberError{Message: "would clobber existing tag"}
			}
			return nil
		},
	}

	Sync(context.Background(), SyncOptions{
		Yes:        true,
		DevPath:    tmpDir,
		Projects:   projects,
		RepoClient: mockClient,
	})

	out := buf.String()
	assert.Contains(t, out, "Fetch: 2 successful, 0 failed")
	assert.Contains(t, out, "Pull:  2 successful, 0 failed, 0 dirty, 0 skipped")
}

func TestSync_TagClobber_DeferredSequentialPrompts(t *testing.T) {
	ui.DisableProgress = true

	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()

	tmpDir := t.TempDir()
	projects := []config.Project{
		{
			Name: "TestProject",
			Repos: []config.ProjectRepo{
				{URL: "git@github.com:org/repo1.git"}, // fetch and pull conflicts both approved
				{URL: "git@github.com:org/repo2.git"}, // fetch clobber -> declined -> fetch+pull fail
				{URL: "git@github.com:org/repo3.git"}, // fetch ok -> pull clobber -> approved -> pull succeeds
			},
		},
	}
	for _, name := range []string{"repo1", "repo2", "repo3"} {
		require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "TestProject", name, ".git"), 0o755))
	}

	mockClient := &MockRepoClient{
		FetchWithOptionsFunc: func(_ context.Context, path string, force bool) error {
			base := filepath.Base(path)
			if (base == "repo1" || base == "repo2") && !force {
				return &repo.TagClobberError{Message: "would clobber existing tag"}
			}
			return nil
		},
		PullWithOptionsFunc: func(_ context.Context, path string, force bool) error {
			if !force {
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
		assert.Equal(t, int32(1), activePrompts.Add(1))
		defer activePrompts.Add(-1)
		prompted = append(prompted, msg)
		return !strings.Contains(msg, "repo2"), nil
	}

	Sync(context.Background(), SyncOptions{
		DevPath:    tmpDir,
		Projects:   projects,
		RepoClient: mockClient,
	})

	out := buf.String()
	assert.Contains(t, out, "Fetch: 2 successful, 1 failed")
	assert.Contains(t, out, "Pull:  2 successful, 0 failed, 0 dirty, 0 skipped")
	assert.Contains(t, out, "Pull blocked by failed fetch: 1")
	assert.Contains(t, out, "  - TestProject/repo2")
	require.Len(t, prompted, 4)
	assert.Contains(t, prompted[0], "fetch for TestProject/repo1")
	assert.Contains(t, prompted[1], "fetch for TestProject/repo2")
	assert.Contains(t, prompted[2], "pull for TestProject/repo1")
	assert.Contains(t, prompted[3], "pull for TestProject/repo3")
}
