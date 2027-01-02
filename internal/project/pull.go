package project

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"

	"github.com/go-git/go-git/v5"
	"golang.org/x/sync/errgroup"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/ui"
)

// PullOptions holds the configuration for pulling projects.
type PullOptions struct {
	DryRun        bool
	Force         bool
	Yes           bool
	IsVerbose     bool
	ProjectFilter string
	DevPath       string
	Projects      []config.Project
	RepoClient    RepoClient
}

type pullState struct {
	mu           sync.Mutex
	successCount int
	failedCount  int
	skippedCount int
	dirtyCount   int
	failedRepos  []string
	skippedRepos []string
	dirtyRepos   []string
	clobbered    []clobberedRepo
}

func (s *pullState) recordSuccess() {
	s.mu.Lock()
	s.successCount++
	s.mu.Unlock()
}

func (s *pullState) recordFailure(repoPath string) {
	s.mu.Lock()
	s.failedCount++
	s.failedRepos = append(s.failedRepos, repoPath)
	s.mu.Unlock()
}

func (s *pullState) recordSkipped(repoPath string) {
	s.mu.Lock()
	s.skippedCount++
	s.skippedRepos = append(s.skippedRepos, repoPath)
	s.mu.Unlock()
}

func (s *pullState) recordDirty(repoPath string) {
	s.mu.Lock()
	s.dirtyCount++
	s.dirtyRepos = append(s.dirtyRepos, repoPath)
	s.mu.Unlock()
}

func (s *pullState) recordClobbered(item clobberedRepo) {
	s.mu.Lock()
	s.clobbered = append(s.clobbered, item)
	s.mu.Unlock()
}

// Pull updates from remote for all repositories in configured projects.
func Pull(ctx context.Context, opts PullOptions) {
	if opts.RepoClient == nil {
		opts.RepoClient = &defaultRepoClient{}
	}
	log.Start("Pulling project repositories")

	if opts.DryRun {
		log.Info("Dry run mode - no actual git operations will be performed")
	}

	projects := opts.Projects
	if len(projects) == 0 {
		log.Warn("No projects configured. Use 'eng project add' to add a project.")
		return
	}

	projects = filterProjects(projects, opts.ProjectFilter)
	if len(projects) == 0 {
		return
	}

	multi, err := ui.NewMultiSpinner()
	if err != nil {
		log.Error("Failed to initialize UI: %s", err)
		return
	}
	defer multi.Stop()

	if ctx == nil {
		ctx = context.Background()
	}
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(10) // Concurrent pull limit

	state := &pullState{}
	for _, project := range projects {
		proj := project
		projectPath := filepath.Join(opts.DevPath, proj.Name)

		for _, r := range proj.Repos {
			repoObj := r
			eg.Go(func() error {
				pullOneRepo(egCtx, opts, proj.Name, projectPath, repoObj, multi, state)
				return nil
			})
		}
	}

	_ = eg.Wait()
	multi.Stop() // explicitly stop to flush output before prompts and summary logs

	resolveClobberedRepos(
		state.clobbered,
		pullClobberPrompt,
		func(item clobberedRepo) {
			err := opts.RepoClient.PullWithOptions(ctx, item.fullRepoPath, true)
			if errors.Is(err, git.NoErrAlreadyUpToDate) {
				log.Info("%s is already up to date", item.repoPath)
				state.recordSuccess()
				return
			}
			if err != nil {
				log.Error("Failed to pull %s: %s", item.repoPath, err)
				state.recordFailure(filepath.Join(item.projectName, item.repoPath))
				return
			}
			log.Success("Pulled %s (overwrote local tags)", item.repoPath)
			state.recordSuccess()
		},
		func(item clobberedRepo) {
			state.recordFailure(filepath.Join(item.projectName, item.repoPath))
		},
	)

	printPullSummary(state)
}

func pullOneRepo(
	ctx context.Context,
	opts PullOptions,
	projectName, projectPath string,
	repoObj config.ProjectRepo,
	multi *ui.MultiSpinner,
	state *pullState,
) {
	repoPath, err := repoObj.GetEffectivePath()
	if err != nil {
		state.recordFailure(filepath.Join(projectName, repoPath))
		return
	}

	fullRepoPath := filepath.Join(projectPath, repoPath)
	if !repo.IsCloned(fullRepoPath) {
		if opts.IsVerbose {
			spinner := multi.AddSpinner(fmt.Sprintf("Skipping %s (not cloned)", repoPath))
			spinner.Warning()
		}
		state.recordSkipped(filepath.Join(projectName, repoPath))
		return
	}

	if opts.DryRun {
		spinner := multi.AddSpinner(fmt.Sprintf("[DRY RUN] Would pull: %s", repoPath))
		spinner.Success()
		state.recordSuccess()
		return
	}

	isDirty, err := opts.RepoClient.IsDirty(ctx, fullRepoPath)
	if err != nil {
		spinner := multi.AddSpinner(fmt.Sprintf("Checking %s...", repoPath))
		spinner.Fail(fmt.Sprintf("Failed to check status of %s: %s", repoPath, err))
		state.recordFailure(filepath.Join(projectName, repoPath))
		return
	}

	if isDirty {
		spinner := multi.AddSpinner(fmt.Sprintf("Skipping %s (has uncommitted changes)", repoPath))
		spinner.Warning()
		state.recordDirty(filepath.Join(projectName, repoPath))
		return
	}

	spinner := multi.AddSpinner(fmt.Sprintf("Pulling %s...", repoPath))
	err = opts.RepoClient.PullWithOptions(ctx, fullRepoPath, opts.Force)
	if err == nil {
		spinner.Success(fmt.Sprintf("Pulled %s", repoPath))
		state.recordSuccess()
		return
	}
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		spinner.Info(fmt.Sprintf("%s is already up to date", repoPath))
		state.recordSuccess()
		return
	}

	if !opts.Force && isTagClobberError(err) {
		if opts.Yes {
			target := filepath.Join(projectName, repoPath)
			handlePullClobberAutoRetry(ctx, opts.RepoClient, fullRepoPath, target, spinner, state)
			return
		}
		spinner.Warning(fmt.Sprintf("Tag clobber detected for %s (pending confirmation)", repoPath))
		state.recordClobbered(clobberedRepo{
			projectName:  projectName,
			repoPath:     repoPath,
			fullRepoPath: fullRepoPath,
		})
		return
	}

	spinner.Fail(fmt.Sprintf("Failed to pull %s: %s", repoPath, err))
	state.recordFailure(filepath.Join(projectName, repoPath))
}

func handlePullClobberAutoRetry(
	ctx context.Context,
	client RepoClient,
	fullRepoPath, repoPath string,
	spinner ui.ProgressSpinner,
	state *pullState,
) {
	retryErr := client.PullWithOptions(ctx, fullRepoPath, true)
	if errors.Is(retryErr, git.NoErrAlreadyUpToDate) {
		spinner.Info(fmt.Sprintf("%s is already up to date (overwrote local tags)", repoPath))
		state.recordSuccess()
		return
	}
	if retryErr != nil {
		spinner.Fail(fmt.Sprintf("Failed to pull %s: %s", repoPath, retryErr))
		state.recordFailure(repoPath)
		return
	}
	spinner.Success(fmt.Sprintf("Pulled %s (overwrote local tags)", repoPath))
	state.recordSuccess()
}

func printPullSummary(state *pullState) {
	log.Info("")
	log.Info(
		"Pull complete: %d successful, %d skipped, %d dirty, %d failed",
		state.successCount,
		state.skippedCount,
		state.dirtyCount,
		state.failedCount,
	)

	if len(state.dirtyRepos) > 0 {
		log.Warn("Dirty repositories (skipped, require manual commit/stash):")
		slices.Sort(state.dirtyRepos)
		for _, r := range state.dirtyRepos {
			log.Warn("  - %s", r)
		}
	}
	if len(state.skippedRepos) > 0 {
		log.Warn("Skipped repositories (not cloned):")
		slices.Sort(state.skippedRepos)
		for _, r := range state.skippedRepos {
			log.Warn("  - %s", r)
		}
	}
	if len(state.failedRepos) > 0 {
		log.Error("Failed repositories (require manual resolution):")
		slices.Sort(state.failedRepos)
		for _, r := range state.failedRepos {
			log.Error("  - %s", r)
		}
	}
}
