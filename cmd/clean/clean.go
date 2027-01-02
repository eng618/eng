package clean

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/eng618/eng/internal/cleanup"
	"github.com/eng618/eng/internal/cmdutil"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/ui"
	"github.com/eng618/eng/internal/ui/theme"
)

var (
	scan, devCaches       bool
	only                  []string
	dockerFlagCleanSys    bool
	allImagesFlagCleanSys bool
	olderThanFlagCleanSys string
	journalFlagCleanSys   bool
	journalSizeCleanSys   string
	packagesFlagCleanSys  bool
	asdfFlagCleanSys      bool
	brewFlagCleanSys      bool
	dryRunFlagCleanSys    bool
	yesFlagCleanSys       bool
	timeoutFlagCleanSys   int
)

// CleanCmd represents the system clean command.
var CleanCmd = &cobra.Command{
	Use:     "clean",
	Aliases: []string{"cleanup", "prune", "c"},
	Short:   "Clean and reclaim host system storage across OS and developer tools",
	Args:    cobra.NoArgs,
	Long: `Select system maintenance, developer caches, Docker pruning and macOS cleanup.
New caches start unchecked. Plain --yes keeps the existing system, Homebrew,
asdf and Docker defaults. A prompt timeout cancels cleanup.

--dev-caches limits selection to routine caches (npx, go-build, golangci-lint,
dart, bun, pnpm, uv). --only accepts these IDs plus npm, go-modules, pip and
xcode-derived-data. Full clears can require downloads or rebuilds.

--profile loads a named --only selection from your config. Use eng clean profile
to manage profiles. Profiles never store approval. Missing caches stop the run.

--scan includes report-only storage. --dry-run previews available operations.
Items marked [optional] start unchecked. Unavailable --only IDs fail even in preview.
Both skip prompts and cleanup. Press Ctrl+C during scanning to stop before cleanup.
Sizes may overlap and pruning may free less.`,
	Example: `  eng clean
  eng clean --scan
  eng clean --dry-run
  eng clean --dev-caches
  eng clean --dev-caches -y
  eng clean --only npx,go-build
  eng clean --only go-modules -y
  eng clean profile save daily --only npx,go-build
  eng clean --profile daily --dry-run
  eng clean --profile daily`,
	RunE: func(cmd *cobra.Command, _args []string) error {
		if cmd.Flags().Changed("only") && len(only) == 0 {
			return fmt.Errorf("--only requires a cache ID")
		}
		ids := only
		if cmd.Flags().Changed("profile") {
			name, _ := cmd.Flags().GetString("profile")
			var err error
			ids, err = profileSelection(cmd, name)
			if err != nil {
				return err
			}
		}
		headerStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary).
			MarginBottom(1)
		if !ui.DisableProgress {
			log.Message("%s", headerStyle.Render("🧹 Host & System Storage Maintenance"))
		}

		isVerbose := cmdutil.IsVerbose(cmd)

		opts := cleanup.SystemCleanOptions{
			Scan: scan, DevCaches: devCaches, Only: ids,
			Docker: dockerFlagCleanSys,
			DockerOpts: cleanup.DockerCleanOptions{
				All:        allImagesFlagCleanSys,
				OlderThan:  olderThanFlagCleanSys,
				BuildCache: true,
				Volumes:    false,
				DryRun:     dryRunFlagCleanSys,
				Verbose:    isVerbose,
			},
			Journal:        journalFlagCleanSys,
			JournalSize:    journalSizeCleanSys,
			Packages:       packagesFlagCleanSys,
			Asdf:           asdfFlagCleanSys,
			Brew:           brewFlagCleanSys,
			DryRun:         dryRunFlagCleanSys,
			Verbose:        isVerbose,
			AutoApprove:    yesFlagCleanSys,
			CleanupTimeout: timeoutFlagCleanSys,
		}

		report, err := cleanup.RunSystemCleanup(cmd.Context(), opts)

		if report != nil {
			summary := report.RenderSummaryTable()
			if summary != "" {
				log.Console("%s\n", summary)
			}
		}

		return err
	},
}

func init() {
	f := CleanCmd.Flags()
	f.BoolVar(&scan, "scan", false, "Show a read-only storage inventory")
	f.BoolVar(&devCaches, "dev-caches", false, "Limit cleanup to routine developer caches")
	f.StringSliceVar(&only, "only", nil, "Limit cleanup to comma-separated cache IDs")
	f.String("profile", "", "Limit cleanup to a named cache selection")
	CleanCmd.MarkFlagsMutuallyExclusive("dev-caches", "only", "profile")
	CleanCmd.AddCommand(newProfileCommand())
	CleanCmd.Flags().BoolVar(&dockerFlagCleanSys, "docker", true, "Include Docker container & image cleanup")
	CleanCmd.Flags().
		BoolVar(&allImagesFlagCleanSys, "all-images", false, "Prune all unused Docker images regardless of age")
	CleanCmd.Flags().
		StringVar(&olderThanFlagCleanSys, "older-than", "168h", "Filter age for unused Docker images (e.g. 168h)")
	CleanCmd.Flags().BoolVar(&journalFlagCleanSys, "journal", true, "Vacuum systemd journal logs")
	CleanCmd.Flags().
		StringVar(&journalSizeCleanSys, "journal-size", "500M", "Target size for systemd journal vacuuming")
	CleanCmd.Flags().BoolVar(&packagesFlagCleanSys, "packages", true, "Clean OS package manager caches (APT/DNF)")
	CleanCmd.Flags().BoolVar(&asdfFlagCleanSys, "asdf", true, "Clean outdated asdf tool versions")
	CleanCmd.Flags().BoolVar(&brewFlagCleanSys, "brew", true, "Clean Homebrew caches")
	CleanCmd.Flags().
		BoolVarP(&dryRunFlagCleanSys, "dry-run", "n", false, "Preview operations without modifying the system")
	CleanCmd.Flags().
		BoolVarP(&yesFlagCleanSys, "yes", "y", false, "Approve defaults or the specified cache selection without prompting")
	CleanCmd.Flags().IntVar(&timeoutFlagCleanSys, "cleanup-timeout", 0,
		"Interactive selection timeout in seconds (0 disables the timeout)")
}

// ReadOnly reports whether the parsed cleanup flags request a nonmutating preview.
func ReadOnly() bool {
	return scan || dryRunFlagCleanSys
}
