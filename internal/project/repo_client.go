package project

import (
	"context"
	"errors"

	"github.com/eng618/eng/internal/repo"
)

// ConfirmPrompt asks a yes/no question. Wired by the command layer
// (cmd/project init) so this package never imports presentation code;
// tests override it per-case. Defaults fail loudly instead of hanging.
var ConfirmPrompt = func(string, bool) (bool, error) {
	return false, errors.New("ConfirmPrompt not wired: command layer must assign it")
}

// RepoClient defines the interface for repository operations to allow testing.
type RepoClient interface {
	Clone(ctx context.Context, url, path string) error
	IsDirty(ctx context.Context, repoPath string) (bool, error)
	PullLatestCode(ctx context.Context, repoPath string) error
	PullWithOptions(ctx context.Context, repoPath string, force bool) error
	FetchAllPrune(ctx context.Context, repoPath string) error
	FetchWithOptions(ctx context.Context, repoPath string, force bool) error
}

// defaultRepoClient provides the standard implementation using internal/repo.
type defaultRepoClient struct{}

func (d *defaultRepoClient) Clone(ctx context.Context, url, path string) error {
	return repo.Clone(ctx, url, path)
}

func (d *defaultRepoClient) IsDirty(ctx context.Context, repoPath string) (bool, error) {
	return repo.IsDirty(ctx, repoPath)
}

func (d *defaultRepoClient) PullLatestCode(ctx context.Context, repoPath string) error {
	return repo.PullLatestCodeWithOptions(ctx, repoPath, false)
}

func (d *defaultRepoClient) PullWithOptions(ctx context.Context, repoPath string, force bool) error {
	return repo.PullLatestCodeWithOptions(ctx, repoPath, force)
}

func (d *defaultRepoClient) FetchAllPrune(ctx context.Context, repoPath string) error {
	return repo.FetchAllPrune(ctx, repoPath)
}

func (d *defaultRepoClient) FetchWithOptions(ctx context.Context, repoPath string, force bool) error {
	if force {
		return repo.FetchAllPruneWithForce(ctx, repoPath)
	}
	return repo.FetchAllPrune(ctx, repoPath)
}
