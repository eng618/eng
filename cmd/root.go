/*
Copyright © 2023 Eric N. Garcia <eng618@garciaericn.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/eng618/eng/cmd/asdf"
	"github.com/eng618/eng/cmd/clean"
	"github.com/eng618/eng/cmd/codemod"
	"github.com/eng618/eng/cmd/compose"
	"github.com/eng618/eng/cmd/config"
	"github.com/eng618/eng/cmd/doctor"
	"github.com/eng618/eng/cmd/dotfiles"
	"github.com/eng618/eng/cmd/files"
	fmtcmd "github.com/eng618/eng/cmd/fmt"
	"github.com/eng618/eng/cmd/git"
	"github.com/eng618/eng/cmd/gitlab"
	"github.com/eng618/eng/cmd/gpg"
	"github.com/eng618/eng/cmd/immich"
	"github.com/eng618/eng/cmd/kill"
	"github.com/eng618/eng/cmd/logs"
	"github.com/eng618/eng/cmd/project"
	"github.com/eng618/eng/cmd/proxy"
	"github.com/eng618/eng/cmd/setup"
	"github.com/eng618/eng/cmd/ssh"
	"github.com/eng618/eng/cmd/sysinfo"
	"github.com/eng618/eng/cmd/ts"
	"github.com/eng618/eng/cmd/update"
	"github.com/eng618/eng/cmd/version"
	"github.com/eng618/eng/internal/cmdutil"
	configUtils "github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/paths"
	"github.com/eng618/eng/internal/telemetry"
	"github.com/eng618/eng/internal/ui"
	"github.com/eng618/eng/internal/ui/theme"
	tui "github.com/eng618/eng/internal/ui/tui"
	"github.com/eng618/eng/internal/updatecheck"
	appversion "github.com/eng618/eng/internal/version"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "eng",
	Short: "A personal CLI to facilitate workflow and system maintenance.",
	Long: `
                                          __ __
                                         |  \  \
  ______  _______   ______        _______| ▓▓\▓▓
 /      \|       \ /      \      /       \ ▓▓  \
|  ▓▓▓▓▓▓\ ▓▓▓▓▓▓▓\  ▓▓▓▓▓▓\    |  ▓▓▓▓▓▓▓ ▓▓ ▓▓
| ▓▓    ▓▓ ▓▓  | ▓▓ ▓▓  | ▓▓    | ▓▓     | ▓▓ ▓▓
| ▓▓▓▓▓▓▓▓ ▓▓  | ▓▓ ▓▓__| ▓▓    | ▓▓_____| ▓▓ ▓▓
 \▓▓     \ ▓▓  | ▓▓\▓▓    ▓▓     \▓▓     \ ▓▓ ▓▓
  \▓▓▓▓▓▓▓\▓▓   \▓▓_\▓▓▓▓▓▓▓      \▓▓▓▓▓▓▓\▓▓\▓▓
                  |  \__| ▓▓
                   \▓▓    ▓▓
                    \▓▓▓▓▓▓

This is a personal CLI to facilitate developer workflows and maintain development machines.`,
}

// GetRootCommand returns the root cobra.Command instance (used by tools/gendocs).
func GetRootCommand() *cobra.Command {
	return rootCmd
}

// ExecuteContext adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func ExecuteContext(ctx context.Context) {
	// Silence default error printing so we can use our custom error handler
	rootCmd.SilenceErrors = true
	// Silence usage printing on errors to avoid noisy output
	rootCmd.SilenceUsage = true

	// Kick off the background update check before the command runs so the
	// network fetch overlaps command execution. Served from cache + silent
	// on failure, it never delays or breaks the invocation.
	updatecheck.RefreshAsync()

	startTime := time.Now()
	err := rootCmd.ExecuteContext(ctx)
	duration := time.Since(startTime)

	// Determine targeted command for accurate telemetry tracking
	targetCmd, targetArgs, findErr := rootCmd.Find(os.Args[1:])
	if findErr != nil || targetCmd == nil {
		targetCmd = rootCmd
		targetArgs = os.Args[1:]
	}

	telemetry.TrackCommand(targetCmd, targetArgs, duration, err)
	// A fast send stays quiet. The spinner appears only when the exit wait
	// runs long enough to look stuck (retry or timeout).
	ui.RunWithDelayedSpinner("Sending telemetry...", 400*time.Millisecond, func() {
		telemetry.Drain(telemetry.ShutdownTimeout)
	})

	// npm-style update notice (stderr, cached, almost silent).
	updatecheck.NotifyIfAvailable(invokedCommandName(targetCmd))

	if err != nil {
		theme.HandleError(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Custom Lip Gloss Help & Usage styling
	rootCmd.SetHelpFunc(ui.HelpFunc)
	rootCmd.SetUsageFunc(ui.UsageFunc)

	// Define command groups
	rootCmd.AddGroup(
		&cobra.Group{ID: "devtools", Title: "Developer Tools"},
		&cobra.Group{ID: "envops", Title: "Environment & Ops"},
		&cobra.Group{ID: "mgmt", Title: "Management & Workflows"},
		&cobra.Group{ID: "meta", Title: "Meta"},
	)

	// Set the version string for the root command's --version flag
	rootCmd.Version = appversion.Version

	// When invoked with no subcommand on a TTY, open the interactive command
	// browser instead of printing help. Non-TTY or flag-only invocations fall
	// back to help so scripting and completion keep working.
	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			// Flags were consumed but no subcommand matched: show help.
			return cmd.Help()
		}
		if !ui.IsTerminal(os.Stdin) || !ui.IsTerminal(os.Stdout) {
			return cmd.Help()
		}
		commands := buildCommandTree(GetRootCommand())
		return tui.Run(commands)
	}

	// Persistent flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.eng.yaml)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().Bool("no-color", false, "disable colored output (also respects NO_COLOR)")

	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		noColor, _ := cmd.Flags().GetBool("no-color")
		theme.Configure(noColor)
	}

	// Bind the verbose flag to viper config
	err := viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	cobra.CheckErr(err)

	// Subcommands & Group Assignment
	asdf.AsdfCmd.GroupID = "devtools"
	codemod.CodemodCmd.GroupID = "devtools"
	fmtcmd.FmtCmd.GroupID = "devtools"
	git.GitCmd.GroupID = "devtools"
	gitlab.GitLabCmd.GroupID = "devtools"
	gpg.GPGCmd.GroupID = "devtools"
	ssh.SshCmd.GroupID = "devtools"
	ts.TailscaleCmd.GroupID = "devtools"

	compose.ComposeCmd.GroupID = "envops"
	clean.CleanCmd.GroupID = "envops"
	kill.KillCmd.GroupID = "envops"
	dotfiles.DotfilesCmd.GroupID = "envops"
	files.FilesCmd.GroupID = "envops"
	immich.ImmichCmd.GroupID = "envops"
	proxy.ProxyCmd.GroupID = "envops"
	setup.SetupCmd.GroupID = "envops"
	update.UpdateCmd.GroupID = "envops"

	config.ConfigCmd.GroupID = "mgmt"
	project.ProjectCmd.GroupID = "mgmt"
	dashboardCmd.GroupID = "mgmt"

	doctor.DoctorCmd.GroupID = "meta"
	logs.LogsCmd.GroupID = "meta"
	sysinfo.SysinfoCmd.GroupID = "meta"
	version.VersionCmd.GroupID = "meta"

	// Wire cross-domain setup steps (only root aggregates sibling commands).
	setup.GPGSetup = gpg.SetupGPG
	setup.IDEUpdate = update.RunIdeUpdate

	// Add subcommands
	rootCmd.AddCommand(asdf.AsdfCmd)
	rootCmd.AddCommand(codemod.CodemodCmd)
	rootCmd.AddCommand(clean.CleanCmd)
	rootCmd.AddCommand(kill.KillCmd)
	rootCmd.AddCommand(compose.ComposeCmd)
	rootCmd.AddCommand(config.ConfigCmd)
	rootCmd.AddCommand(dashboardCmd)
	rootCmd.AddCommand(doctor.DoctorCmd)
	rootCmd.AddCommand(dotfiles.DotfilesCmd)
	rootCmd.AddCommand(files.FilesCmd)
	rootCmd.AddCommand(fmtcmd.FmtCmd)
	rootCmd.AddCommand(gitlab.GitLabCmd)
	rootCmd.AddCommand(git.GitCmd)
	rootCmd.AddCommand(gpg.GPGCmd)
	rootCmd.AddCommand(immich.ImmichCmd)
	rootCmd.AddCommand(logs.LogsCmd)
	rootCmd.AddCommand(project.ProjectCmd)
	rootCmd.AddCommand(proxy.ProxyCmd)
	rootCmd.AddCommand(setup.SetupCmd)
	rootCmd.AddCommand(ssh.SshCmd)
	rootCmd.AddCommand(sysinfo.SysinfoCmd)
	rootCmd.AddCommand(ts.TailscaleCmd)
	rootCmd.AddCommand(update.UpdateCmd)
	rootCmd.AddCommand(version.VersionCmd)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	// Completion output (generated scripts and __complete candidates) is
	// consumed from stdout, so route all log output to stderr to keep it clean.
	if completionOutputRequested(os.Args) {
		log.SetWriters(os.Stderr, os.Stderr)
	}

	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := paths.Home()
		cobra.CheckErr(err)

		// Search config in home directory with name ".eng" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".eng")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		log.Verbose(cmdutil.IsVerbose(rootCmd), "Using config file: %s", viper.ConfigFileUsed())
	} else if errors.As(err, &viper.ConfigFileNotFoundError{}) {
		// First run: no config file yet. Create it, then print a one-time
		// welcome pointing at the fastest path to a working setup.
		configFilePath := viper.ConfigFileUsed()
		if configFilePath == "" {
			// Construct the default config file path if not already set by viper
			home, err := paths.Home()
			cobra.CheckErr(err)
			configFilePath = home + string(os.PathSeparator) + ".eng.yaml"
		}

		if err := viper.SafeWriteConfigAs(configFilePath); err != nil {
			log.Warn("Error creating config file %s: %v", configFilePath, err)
		} else {
			log.Verbose(cmdutil.IsVerbose(rootCmd), "Created new config file: %s", configFilePath)
			theme.InfoMessage("Welcome to eng! Created " + configFilePath)
			log.Info("Next steps: eng doctor, eng config edit --interactive, eng project add")
			firstRunConfigCreated = true
		}
	} else {
		// Config file was found but another error was produced
		log.Warn("Error reading config file %s: %v", viper.ConfigFileUsed(), err)
	}

	// Run migration to ensure keys are standardized
	configUtils.MigrateConfig()

	// Initialize telemetry with effective config
	telemetry.Init(configUtils.GetEffectiveTelemetryConfig(), cmdutil.IsVerbose(rootCmd))

	maybeRunOnboarding()
}

// invokedCommandName resolves the subcommand name for update-check skip
// decisions. Shell completion keeps machine-clean output, so it always maps
// to the skipped "__complete" sentinel.
func invokedCommandName(targetCmd *cobra.Command) string {
	for _, a := range os.Args[1:] {
		if a == "__complete" {
			return "__complete"
		}
	}
	if targetCmd == nil {
		return ""
	}
	return targetCmd.Name()
}

// completionOutputRequested reports whether the invocation produces
// machine-consumed completion output on stdout: either a full completion
// script (`eng completion bash|zsh|fish|powershell`) or dynamic candidates
// (`eng __complete ...`). Callers use it to keep stdout machine-clean.
func completionOutputRequested(args []string) bool {
	for _, a := range args {
		if a == "__complete" || a == "completion" {
			return true
		}
	}
	return false
}

// firstRunConfigCreated tracks whether initConfig created a fresh config file
// this invocation (true first run). Consumed by maybeRunOnboarding.
var firstRunConfigCreated bool

// maybeRunOnboarding offers the interactive setup wizard on true first run.
// It is a one-time, strictly-guarded prompt: interactive terminals only,
// never for config/meta/help/completion commands, and always skippable —
// declining (or aborting) simply continues to the requested command, whose
// actionable errors guide manual setup afterwards.
func maybeRunOnboarding() {
	if !configUtils.ShouldAutoOnboard(
		os.Args,
		ui.IsTerminal(os.Stdin),
		ui.IsTerminal(os.Stdout),
		firstRunConfigCreated,
	) {
		return
	}
	runOnboardingPrompt(ui.Confirm, configUtils.RunInteractiveEditor)
}

// runOnboardingPrompt runs the confirm-then-wizard flow with injectable
// confirm/edit steps so the branching is unit-testable without a TTY.
func runOnboardingPrompt(confirm func(string, bool) (bool, error), edit func() error) {
	confirmed, err := confirm("First run detected. Run quick setup now (email, dev folder, defaults)?", true)
	if err != nil || !confirmed {
		log.Info("Skipped — run 'eng config edit --interactive' anytime to configure.")
		return
	}
	if err := edit(); err != nil {
		log.Info("Setup exited — run 'eng config edit --interactive' anytime to retry.")
		return
	}
}
