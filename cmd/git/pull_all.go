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

// PullAllCmd defines the cobra command for pulling all git repositories.
// It pulls with rebase for all repositories in the development folder (assumes fetch was already done).
var PullAllCmd = &cobra.Command{
	Use:   "pull-all",
	Short: "Pull all git repositories in development folder",
	Long: `This command pulls with rebase for all git repositories found in your development folder. Use this after fetch-all for faster operations.

With --force, a forced fetch runs first so moved remote tags don't abort
the pull (fetch --force then pull).`,
	Run: func(cmd *cobra.Command, args []string) {
		printHeader("📥 Pulling Git Repositories")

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

		logPath, stopLog := runlog.Start("git-pull-all")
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
		eg.SetLimit(10) // Concurrent pull limit

		for i, repoPath := range repos {
			rPath := repoPath
			eg.Go(func() error {
				repoName := filepath.Base(rPath)

				if setup.DryRun {
					spinner := multi.AddSpinner(fmt.Sprintf("[DRY RUN] Would pull repository at: %s", rPath))
					spinner.Success()
					return nil
				}

				spinner := multi.AddSpinner(fmt.Sprintf("Pulling %s...", repoName))

				// Check if repository is dirty
				isDirty, err := repo.IsDirty(cmd.Context(), rPath)
				if err != nil {
					spinner.Fail(fmt.Sprintf("Failed to check status for %s: %s", repoName, err))
					results[i] = batchResult{failedStage: "status"}
					return nil
				}

				if isDirty {
					spinner.Warning(fmt.Sprintf("Repository %s has uncommitted changes, skipping...", repoName))
					results[i] = batchResult{dirty: true}
					return nil
				}

				// Pull with rebase (fetch --force first when --force is set).
				if err := pullRepository(cmd.Context(), rPath, setup.Force); err != nil {
					spinner.Fail(fmt.Sprintf("Failed to pull %s: %s", repoName, err))
					results[i] = batchResult{failedStage: "pull"}
					return nil
				}

				spinner.Success(fmt.Sprintf("Successfully pulled %s", repoName))
				return nil
			})
		}

		_ = eg.Wait()
		multi.Stop()

		printBatchSummary("Pull", repos, results, setup.DryRun)
	},
}

func init() {
	PullAllCmd.Flags().Bool("dry-run", false, "Perform a dry run without making actual changes")
	PullAllCmd.Flags().Bool("force", false, "Force overwrite local tags (fetch --force then pull)")
}

// pullRepository performs a git pull with rebase operation on the given repository path.
// When force is true a forced fetch runs first so moved tags don't abort the pull.
func pullRepository(ctx context.Context, repoPath string, force bool) error {
	if err := repo.PullLatestCodeWithOptions(ctx, repoPath, force); err != nil {
		var clobberErr *repo.TagClobberError
		if !force && errors.As(err, &clobberErr) {
			return fmt.Errorf("%w (retry with --force to overwrite local tags)", err)
		}
		return err
	}
	return nil
}
