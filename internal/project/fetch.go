package project

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/ui"
)

// FetchOptions holds the configuration for fetching projects.
type FetchOptions struct {
	DryRun        bool
	Force         bool
	Yes           bool
	IsVerbose     bool
	ProjectFilter string
	DevPath       string
	Projects      []config.Project
	RepoClient    RepoClient
}

type fetchState struct {
	mu           sync.Mutex
	successCount int
	failedCount  int
	skippedCount int
	failedRepos  []string
	skippedRepos []string
	clobbered    []clobberedRepo
}

func (s *fetchState) recordSuccess() {
	s.mu.Lock()
	s.successCount++
	s.mu.Unlock()
}

func (s *fetchState) recordFailure(repoPath string) {
	s.mu.Lock()
	s.failedCount++
	s.failedRepos = append(s.failedRepos, repoPath)
	s.mu.Unlock()
}

func (s *fetchState) recordSkipped(repoPath string) {
	s.mu.Lock()
	s.skippedCount++
	s.skippedRepos = append(s.skippedRepos, repoPath)
	s.mu.Unlock()
}

func (s *fetchState) recordClobbered(item clobberedRepo) {
	s.mu.Lock()
	s.clobbered = append(s.clobbered, item)
	s.mu.Unlock()
}

// Fetch ensures project repositories are fetched.
func Fetch(ctx context.Context, opts FetchOptions) {
	if opts.RepoClient == nil {
		opts.RepoClient = &defaultRepoClient{}
	}
	log.Start("Fetching project repositories")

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
	eg.SetLimit(10) // Concurrent fetch limit

	state := &fetchState{}
	for _, project := range projects {
		proj := project
		projectPath := filepath.Join(opts.DevPath, proj.Name)

		for _, repoItem := range proj.Repos {
			r := repoItem
			eg.Go(func() error {
				fetchOneRepo(egCtx, opts, proj.Name, projectPath, r, multi, state)
				return nil
			})
		}
	}

	_ = eg.Wait()
	multi.Stop() // explicitly stop to flush output before prompts and summary logs

	resolveClobberedRepos(
		state.clobbered,
		func(name string) string {
			return fmt.Sprintf("Tag clobber detected for %s. Overwrite local tags with remote tags?", name)
		},
		func(item clobberedRepo) {
			if err := opts.RepoClient.FetchWithOptions(ctx, item.fullRepoPath, true); err != nil {
				log.Error("Failed to fetch %s: %s", item.repoPath, err)
				state.recordFailure(filepath.Join(item.projectName, item.repoPath))
				return
			}
			log.Success("Fetched %s (overwrote local tags)", item.repoPath)
			state.recordSuccess()
		},
		func(item clobberedRepo) {
			state.recordFailure(filepath.Join(item.projectName, item.repoPath))
		},
	)

	printFetchSummary(state)
}

func fetchOneRepo(
	ctx context.Context,
	opts FetchOptions,
	projectName, projectPath string,
	r config.ProjectRepo,
	multi *ui.MultiSpinner,
	state *fetchState,
) {
	repoPath, err := r.GetEffectivePath()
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
		spinner := multi.AddSpinner(fmt.Sprintf("[DRY RUN] Would fetch: %s", repoPath))
		spinner.Success()
		state.recordSuccess()
		return
	}

	spinner := multi.AddSpinner(fmt.Sprintf("Fetching %s...", repoPath))
	err = opts.RepoClient.FetchWithOptions(ctx, fullRepoPath, opts.Force)
	if err == nil {
		spinner.Success(fmt.Sprintf("Fetched %s", repoPath))
		state.recordSuccess()
		return
	}

	if !opts.Force && isTagClobberError(err) {
		if opts.Yes {
			if retryErr := opts.RepoClient.FetchWithOptions(ctx, fullRepoPath, true); retryErr != nil {
				spinner.Fail(fmt.Sprintf("Failed to fetch %s: %s", repoPath, retryErr))
				state.recordFailure(filepath.Join(projectName, repoPath))
				return
			}
			spinner.Success(fmt.Sprintf("Fetched %s (overwrote local tags)", repoPath))
			state.recordSuccess()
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

	spinner.Fail(fmt.Sprintf("Failed to fetch %s: %s", repoPath, err))
	state.recordFailure(filepath.Join(projectName, repoPath))
}

func printFetchSummary(state *fetchState) {
	log.Info("")
	log.Info(
		"Fetch complete: %d successful, %d skipped, %d failed",
		state.successCount,
		state.skippedCount,
		state.failedCount,
	)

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
