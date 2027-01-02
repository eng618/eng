package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"

	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
	"github.com/eng618/eng/internal/runlog"
	"github.com/eng618/eng/internal/ui"
)

// FetchAllCmd defines the cobra command for fetching all git repositories.
// It fetches updates from remote for all repositories in the development folder.
var FetchAllCmd = &cobra.Command{
	Use:   "fetch-all",
	Short: "Fetch all git repositories in development folder",
	Long: `This command fetches updates from remote for all git repositories found in your development folder.

Use --force to overwrite local tags when remotes move them
(git fetch --all --prune --force).`,
	Run: func(cmd *cobra.Command, args []string) {
		printHeader("🔍 Fetching Git Repositories")

		setup, err := setupGitCommand(cmd)
		if err != nil {
			log.Error("%s", err)
			return
		}

		repos, err := findGitRepositories(setup.DevPath)
		if err != nil {
			log.Error("Failed to find git repositories: %s", err)
			return
		}

		if len(repos) == 0 {
			log.Warn("No git repositories found in %s", setup.DevPath)
			return
		}

		log.Info("Found %d git repositories", len(repos))

		logPath, stopLog := runlog.Start("git-fetch-all")
		defer stopLog()
		defer runlog.Finish(logPath)

		results := make([]batchResult, len(repos))

		multi, err := ui.NewMultiSpinner()
		if err != nil {
			log.Error("Failed to initialize UI: %s", err)
			return
		}
		defer multi.Stop()

		var eg errgroup.Group
		eg.SetLimit(10) // Concurrent fetch limit

		for i, repoPath := range repos {
			rPath := repoPath
			eg.Go(func() error {
				repoName := filepath.Base(rPath)

				if setup.DryRun {
					spinner := multi.AddSpinner(fmt.Sprintf("[DRY RUN] Would fetch repository at: %s", rPath))
					spinner.Success()
					return nil
				}

				spinner := multi.AddSpinner(fmt.Sprintf("Fetching %s...", repoName))

				// Perform git fetch (force overwrites moved tags when --force is set).
				if err := fetchRepository(cmd.Context(), rPath, setup.Force); err != nil {
					spinner.Fail(fmt.Sprintf("Failed to fetch %s: %s", repoName, err))
					results[i] = batchResult{failedStage: "fetch"}
					return nil
				}

				spinner.Success(fmt.Sprintf("Fetched %s", repoName))
				return nil
			})
		}

		_ = eg.Wait()
		multi.Stop()

		printBatchSummary("Fetch", repos, results, setup.DryRun)
	},
}

func init() {
	FetchAllCmd.Flags().Bool("dry-run", false, "Perform a dry run without making actual changes")
	FetchAllCmd.Flags().Bool("force", false, "Force overwrite local tags on fetch conflicts (git fetch --force)")
}

func fetchRepository(ctx context.Context, repoPath string, force bool) error {
	if force {
		return repo.FetchAllPruneWithForce(ctx, repoPath)
	}
	if err := repo.FetchAllPrune(ctx, repoPath); err != nil {
		var clobberErr *repo.TagClobberError
		if errors.As(err, &clobberErr) {
			return fmt.Errorf("%w (retry with --force to overwrite local tags)", err)
		}
		return err
	}
	return nil
}
