// Package project provides cobra commands for managing project-based repository collections.
// A project is a logical grouping of related repositories (e.g., a product with multiple microservices).
package project

import (
	"github.com/spf13/cobra"

	"github.com/eng618/eng/internal/cmdutil"
	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	internalProject "github.com/eng618/eng/internal/project"
	"github.com/eng618/eng/internal/ui"
)

// ProjectCmd serves as the base command for all project management operations.
// It groups subcommands like setup, list, add, remove, fetch, pull, and sync.
var ProjectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage project-based repository collections",
	Long: `This command facilitates the management of project-based repository collections.

A project is a logical grouping of related repositories. For example, you might have 
a project containing multiple microservices, or a shared infrastructure project.

Projects are stored in your development folder (configured via 'eng config git-dev-path'),
with each project having its own subdirectory containing all related repositories.

Example structure:
  ~/Development/
    MyProject/
      api/
      web/
      shared/
    Infrastructure/
      core/
      auth/`,
	Run: func(cmd *cobra.Command, args []string) {
		showInfo, _ := cmd.Flags().GetBool("info")
		isVerbose := cmdutil.IsVerbose(cmd)

		if showInfo {
			log.Info("Current project management configuration:")
			gitCfg := config.GetGitConfig()
			devPath := gitCfg.DevPath

			if devPath == "" {
				log.Warn("  Development Path: Not Set")
				log.Info("  Use 'eng config git-dev-path' to set your development folder path")
			} else {
				log.Info("  Development Path: %s", devPath)
			}

			// Show configured projects
			projects := config.GetProjects()
			if len(projects) > 0 {
				log.Info("  Configured Projects: %d", len(projects))
			} else {
				log.Info("  Configured Projects: 0")
				log.Info("  Use 'eng project add' to configure a project")
			}
			return
		}

		// If no subcommand is given, print the help information.
		if len(args) == 0 {
			log.Verbose(isVerbose, "No subcommand provided, showing help.")
			err := cmd.Help()
			cobra.CheckErr(err)
		} else {
			log.Verbose(isVerbose, "Subcommand '%s' provided.", args[0])
		}
	},
}

func init() {
	ProjectCmd.Flags().BoolP("info", "i", false, "Show current project management configuration")
	ProjectCmd.PersistentFlags().StringP("project", "p", "", "Filter operations to a specific project")
	ProjectCmd.PersistentFlags().Bool("dry-run", false, "Perform a dry run without making actual changes")
	ProjectCmd.PersistentFlags().Bool("force", false, "Force tag updates from the start without prompting")
	for _, cmd := range []*cobra.Command{FetchCmd, PullCmd, SyncCmd} {
		cmd.Flags().BoolP("yes", "y", false, "Retry tag conflicts with forced tag updates without prompting")
	}

	// Register subcommands
	ProjectCmd.AddCommand(SetupCmd)
	ProjectCmd.AddCommand(ListCmd)
	ProjectCmd.AddCommand(AddCmd)
	ProjectCmd.AddCommand(RemoveCmd)
	ProjectCmd.AddCommand(FetchCmd)
	ProjectCmd.AddCommand(PullCmd)
	ProjectCmd.AddCommand(SyncCmd)

	// Dynamic completion for --project from configured projects.
	_ = ProjectCmd.RegisterFlagCompletionFunc(
		"project",
		func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			projects := config.GetProjects()
			names := make([]string, len(projects))
			for i, p := range projects {
				names[i] = p.Name
			}
			return cmdutil.CompletePrefix(names, toComplete)
		},
	)

	// Wire the tag-clobber confirm prompt consumed by internal/project.
	// The hook lives in internal/project so the repo layer stays UI-free;
	// this init assigns the real huh-backed implementation.
	internalProject.ConfirmPrompt = ui.Confirm
}
