package project

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/ui"
)

func TestYesRetryPolicy(t *testing.T) {
	oldProgress, oldConfirm := ui.DisableProgress, ConfirmPrompt
	defer func() { ui.DisableProgress, ConfirmPrompt = oldProgress, oldConfirm }()
	ui.DisableProgress = true
	ConfirmPrompt = func(string, bool) (bool, error) {
		t.Error("unexpected prompt with --yes")
		return false, nil
	}

	dir := t.TempDir()
	projects := []config.Project{{
		Name:  "project",
		Repos: []config.ProjectRepo{{URL: "git@github.com:org/repo.git"}},
	}}
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "project", "repo", ".git"), 0o755))
	for _, step := range []string{"fetch", "pull", "sync-fetch", "sync-pull"} {
		for _, tc := range []struct {
			name      string
			force     bool
			firstErr  error
			wantCalls []bool
		}{
			{"no conflict", false, nil, []bool{false}},
			{"ordinary failure", false, errors.New("network error"), []bool{false}},
			{"retry fails", false, &repo.TagClobberError{}, []bool{false, true}},
			{"force takes precedence", true, &repo.TagClobberError{}, []bool{true}},
		} {
			t.Run(step+"/"+tc.name, func(t *testing.T) {
				var buf bytes.Buffer
				log.SetWriters(&buf, &buf)
				defer log.ResetWriters()
				var calls []bool
				operation := func(_ context.Context, _ string, force bool) error {
					calls = append(calls, force)
					if len(calls) == 1 {
						return tc.firstErr
					}
					return errors.New("retry failed")
				}
				client := &MockRepoClient{}
				if step == "fetch" || step == "sync-fetch" {
					client.FetchWithOptionsFunc = operation
				} else {
					client.PullWithOptionsFunc = operation
				}

				switch step {
				case "fetch":
					Fetch(t.Context(), FetchOptions{
						DevPath: dir, Projects: projects, RepoClient: client, Yes: true, Force: tc.force,
					})
				case "pull":
					Pull(t.Context(), PullOptions{
						DevPath: dir, Projects: projects, RepoClient: client, Yes: true, Force: tc.force,
					})
				default:
					if step == "sync-fetch" && tc.firstErr != nil {
						client.PullWithOptionsFunc = func(context.Context, string, bool) error {
							t.Error("pull after failed fetch")
							return nil
						}
					}
					Sync(t.Context(), SyncOptions{
						DevPath: dir, Projects: projects, RepoClient: client, Yes: true, Force: tc.force,
					})
				}
				assert.Equal(t, tc.wantCalls, calls)
				if tc.firstErr != nil {
					assert.Contains(t, buf.String(), "1 failed")
				} else {
					assert.NotContains(t, buf.String(), "1 failed")
				}
			})
		}
	}
}
