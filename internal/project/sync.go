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

// SyncOptions holds the configuration for syncing projects.
type SyncOptions struct {
	DryRun        bool
	Force         bool
	Yes           bool
	IsVerbose     bool
	ProjectFilter string
	DevPath       string
	Projects      []config.Project
	RepoClient    RepoClient
}

type syncState struct {
	mu               sync.Mutex
	fetchSuccess     int
	fetchFailed      int
	pullSuccess      int
	pullFailed       int
	skippedCount     int
	dirtyCount       int
	fetchFailedRepos []string
	pullFailedRepos  []string
	skippedRepos     []string
	dirtyRepos       []string
	clobberedFetch   []clobberedRepo
	clobberedPull    []clobberedRepo
}

func (s *syncState) recordFetchSuccess() {
	s.mu.Lock()
	s.fetchSuccess++
	s.mu.Unlock()
}

func (s *syncState) recordFetchFailure(repoPath string) {
	s.mu.Lock()
	s.fetchFailed++
	s.fetchFailedRepos = append(s.fetchFailedRepos, repoPath)
	s.mu.Unlock()
}

func (s *syncState) recordPullSuccess() {
	s.mu.Lock()
	s.pullSuccess++
	s.mu.Unlock()
}

func (s *syncState) recordPullFailure(repoPath string) {
	s.mu.Lock()
	s.pullFailed++
	s.pullFailedRepos = append(s.pullFailedRepos, repoPath)
	s.mu.Unlock()
}

func (s *syncState) recordSkipped(repoPath string) {
	s.mu.Lock()
	s.skippedCount++
	s.skippedRepos = append(s.skippedRepos, repoPath)
	s.mu.Unlock()
}

func (s *syncState) recordDirty(repoPath string) {
	s.mu.Lock()
	s.dirtyCount++
	s.dirtyRepos = append(s.dirtyRepos, repoPath)
	s.mu.Unlock()
}

func (s *syncState) recordClobberedFetch(item clobberedRepo) {
	s.mu.Lock()
	s.clobberedFetch = append(s.clobberedFetch, item)
	s.mu.Unlock()
}

func (s *syncState) recordClobberedPull(item clobberedRepo) {
	s.mu.Lock()
	s.clobberedPull = append(s.clobberedPull, item)
	s.mu.Unlock()
}

// Sync fetches and pulls all repositories in configured projects.
func Sync(ctx context.Context, opts SyncOptions) {
	if opts.RepoClient == nil {
		opts.RepoClient = &defaultRepoClient{}
	}
	log.Start("Syncing project repositories")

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
	eg.SetLimit(10) // Concurrent sync limit

	state := &syncState{}
	for _, project := range projects {
		proj := project
		projectPath := filepath.Join(opts.DevPath, proj.Name)

		for _, r := range proj.Repos {
			repoObj := r
			eg.Go(func() error {
				syncOneRepo(egCtx, opts, proj.Name, projectPath, repoObj, multi, state)
				return nil
			})
		}
	}

	_ = eg.Wait()
	multi.Stop() // explicitly flush before prompts and summary logs

	resolveSyncClobbers(ctx, opts, state)
	printSyncSummary(state)
}

func syncOneRepo(
	ctx context.Context,
	opts SyncOptions,
	projectName, projectPath string,
	repoObj config.ProjectRepo,
	multi *ui.MultiSpinner,
	state *syncState,
) {
	repoPath, err := repoObj.GetEffectivePath()
	if err != nil {
		state.recordFetchFailure(filepath.Join(projectName, repoPath))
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
		spinner := multi.AddSpinner(fmt.Sprintf("[DRY RUN] Would sync: %s", repoPath))
		spinner.Success()
		state.recordFetchSuccess()
		state.recordPullSuccess()
		return
	}

	spinner := multi.AddSpinner(fmt.Sprintf("Syncing %s...", repoPath))

	spinner.UpdateText(fmt.Sprintf("Fetching %s...", repoPath))
	if !syncFetchStep(ctx, opts, projectName, repoPath, fullRepoPath, spinner, state) {
		return
	}

	spinner.UpdateText(fmt.Sprintf("Checking %s...", repoPath))
	isDirty, err := opts.RepoClient.IsDirty(ctx, fullRepoPath)
	if err != nil {
		spinner.Fail(fmt.Sprintf("Failed to check status for %s: %s", repoPath, err))
		state.recordPullFailure(filepath.Join(projectName, repoPath))
		return
	}
	if isDirty {
		spinner.Warning(fmt.Sprintf("Skipped pull for %s (has uncommitted changes)", repoPath))
		state.recordDirty(filepath.Join(projectName, repoPath))
		return
	}

	spinner.UpdateText(fmt.Sprintf("Pulling %s...", repoPath))
	syncPullStep(ctx, opts, projectName, repoPath, fullRepoPath, spinner, state)
}

func syncFetchStep(
	ctx context.Context,
	opts SyncOptions,
	projectName, repoPath, fullRepoPath string,
	spinner ui.ProgressSpinner,
	state *syncState,
) bool {
	err := opts.RepoClient.FetchWithOptions(ctx, fullRepoPath, opts.Force)
	if err == nil {
		state.recordFetchSuccess()
		return true
	}

	if !opts.Force && isTagClobberError(err) {
		if opts.Yes {
			if retryErr := opts.RepoClient.FetchWithOptions(ctx, fullRepoPath, true); retryErr != nil {
				spinner.Fail(fmt.Sprintf("Fetch failed for %s: %s", repoPath, retryErr))
				state.recordFetchFailure(filepath.Join(projectName, repoPath))
				return false
			}
			state.recordFetchSuccess()
			return true
		}
		spinner.Warning(fmt.Sprintf("Tag clobber detected on fetch for %s (pending confirmation)", repoPath))
		state.recordClobberedFetch(clobberedRepo{
			projectName:  projectName,
			repoPath:     repoPath,
			fullRepoPath: fullRepoPath,
		})
		return false
	}

	spinner.Fail(fmt.Sprintf("Fetch failed for %s: %s", repoPath, err))
	state.recordFetchFailure(filepath.Join(projectName, repoPath))
	return false
}

func syncPullStep(
	ctx context.Context,
	opts SyncOptions,
	projectName, repoPath, fullRepoPath string,
	spinner ui.ProgressSpinner,
	state *syncState,
) {
	err := opts.RepoClient.PullWithOptions(ctx, fullRepoPath, opts.Force)
	if err == nil {
		spinner.Success(fmt.Sprintf("Synced %s", repoPath))
		state.recordPullSuccess()
		return
	}
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		spinner.Info(fmt.Sprintf("Synced %s (already up to date)", repoPath))
		state.recordPullSuccess()
		return
	}

	if !opts.Force && isTagClobberError(err) {
		if opts.Yes {
			retryErr := opts.RepoClient.PullWithOptions(ctx, fullRepoPath, true)
			if errors.Is(retryErr, git.NoErrAlreadyUpToDate) {
				spinner.Info(fmt.Sprintf("Synced %s (already up to date)", repoPath))
				state.recordPullSuccess()
				return
			}
			if retryErr != nil {
				spinner.Fail(fmt.Sprintf("Pull failed for %s: %s", repoPath, retryErr))
				state.recordPullFailure(filepath.Join(projectName, repoPath))
				return
			}
			spinner.Success(fmt.Sprintf("Synced %s (overwrote local tags)", repoPath))
			state.recordPullSuccess()
			return
		}
		spinner.Warning(fmt.Sprintf("Tag clobber detected on pull for %s (pending confirmation)", repoPath))
		state.recordClobberedPull(clobberedRepo{
			projectName:  projectName,
			repoPath:     repoPath,
			fullRepoPath: fullRepoPath,
		})
		return
	}

	spinner.Fail(fmt.Sprintf("Pull failed for %s: %s", repoPath, err))
	state.recordPullFailure(filepath.Join(projectName, repoPath))
}

func resolveSyncClobbers(ctx context.Context, opts SyncOptions, state *syncState) {
	aborted := resolveClobberedRepos(
		state.clobberedFetch,
		func(name string) string {
			return fmt.Sprintf("Tag clobber detected on fetch for %s. Overwrite local tags with remote tags?", name)
		},
		func(item clobberedRepo) {
			if err := opts.RepoClient.FetchWithOptions(ctx, item.fullRepoPath, true); err != nil {
				log.Error("Fetch failed for %s: %s", item.repoPath, err)
				state.recordFetchFailure(filepath.Join(item.projectName, item.repoPath))
				return
			}
			state.recordFetchSuccess()
			log.Success("Fetched %s (overwrote local tags)", item.repoPath)
			syncPullAfterClobberedFetch(ctx, opts.RepoClient, item, state)
		},
		func(item clobberedRepo) {
			state.recordFetchFailure(filepath.Join(item.projectName, item.repoPath))
		},
	)

	if aborted {
		for _, item := range state.clobberedPull {
			state.recordPullFailure(filepath.Join(item.projectName, item.repoPath))
		}
		return
	}

	resolveClobberedRepos(
		state.clobberedPull,
		pullClobberPrompt,
		func(item clobberedRepo) {
			err := opts.RepoClient.PullWithOptions(ctx, item.fullRepoPath, true)
			if errors.Is(err, git.NoErrAlreadyUpToDate) {
				log.Info("Synced %s (already up to date)", item.repoPath)
				state.recordPullSuccess()
				return
			}
			if err != nil {
				log.Error("Pull failed for %s: %s", item.repoPath, err)
				state.recordPullFailure(filepath.Join(item.projectName, item.repoPath))
				return
			}
			log.Success("Synced %s (overwrote local tags)", item.repoPath)
			state.recordPullSuccess()
		},
		func(item clobberedRepo) {
			state.recordPullFailure(filepath.Join(item.projectName, item.repoPath))
		},
	)
}

func syncPullAfterClobberedFetch(ctx context.Context, client RepoClient, item clobberedRepo, state *syncState) {
	isDirty, err := client.IsDirty(ctx, item.fullRepoPath)
	if err != nil {
		log.Error("Failed to check status for %s: %s", item.repoPath, err)
		state.recordPullFailure(filepath.Join(item.projectName, item.repoPath))
		return
	}
	if isDirty {
		log.Warn("Skipped pull for %s (has uncommitted changes)", item.repoPath)
		state.recordDirty(filepath.Join(item.projectName, item.repoPath))
		return
	}

	err = client.PullWithOptions(ctx, item.fullRepoPath, false)
	if isTagClobberError(err) {
		state.recordClobberedPull(item)
		return
	}
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		log.Info("Synced %s (already up to date)", item.repoPath)
		state.recordPullSuccess()
		return
	}
	if err != nil {
		log.Error("Pull failed for %s: %s", item.repoPath, err)
		state.recordPullFailure(filepath.Join(item.projectName, item.repoPath))
		return
	}
	log.Success("Synced %s", item.repoPath)
	state.recordPullSuccess()
}

func printSyncSummary(state *syncState) {
	log.Info("")
	log.Info("Sync complete:")
	log.Info("  Fetch: %d successful, %d failed", state.fetchSuccess, state.fetchFailed)
	log.Info(
		"  Pull:  %d successful, %d failed, %d dirty, %d skipped",
		state.pullSuccess,
		state.pullFailed,
		state.dirtyCount,
		state.skippedCount,
	)

	if state.fetchFailed > 0 {
		log.Warn("  Pull blocked by failed fetch: %d", state.fetchFailed)
	}
	if len(state.dirtyRepos) > 0 {
		log.Warn("Dirty repositories (skipped pull, require manual commit/stash):")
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
	for _, group := range []struct {
		stage string
		paths []string
	}{{"Fetch", state.fetchFailedRepos}, {"Pull or status check", state.pullFailedRepos}} {
		if len(group.paths) == 0 {
			continue
		}
		slices.Sort(group.paths)
		log.Error("%s failed:", group.stage)
		for _, r := range group.paths {
			log.Error("  - %s", r)
		}
	}
}
