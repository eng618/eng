package dotfiles

import (
	"context"
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/eng618/eng/internal/cmdutil"
	"github.com/eng618/eng/internal/dotfiles"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/ui"
	"github.com/eng618/eng/internal/ui/theme"
)

// SyncCmd defines the cobra command for syncing the dotfiles repository.
var SyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "sync your local bare repository",
	Long:  `This command fetches and pulls in remote changes, then pulls managed Bitwarden secrets. Use --no-secrets for Git only.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		headerStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary).
			MarginBottom(1)
		if !ui.DisableProgress {
			fmt.Fprintln(log.Out, headerStyle.Render("🔄 Syncing Dotfiles Repository"))
		}

		isVerbose := cmdutil.IsVerbose(cmd)

		repoPath, worktreePath, err := getDotfilesConfig()
		if err != nil || repoPath == "" {
			return fmt.Errorf("dotfiles repository path is not set in configuration")
		}
		log.Verbose(isVerbose, "Repository path: %s", repoPath)
		log.Verbose(isVerbose, "Worktree path:   %s", worktreePath)

		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		if err = dotfiles.SyncRepo(ctx, repoPath, worktreePath, isVerbose); err != nil {
			return fmt.Errorf("sync failed: %w", err)
		}

		skip, _ := cmd.Flags().GetBool("no-secrets")
		if !skip {
			if err := manage(repoPath, worktreePath, "pull", "", true, isVerbose); err != nil {
				return fmt.Errorf("git updated; secrets incomplete: %w", err)
			}
		}
		theme.SuccessMessage("Dotfiles synced successfully.")
		return nil
	},
}

func init() { SyncCmd.Flags().Bool("no-secrets", false, "Skip Bitwarden refresh") }
