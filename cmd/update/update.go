package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/eng618/eng/internal/asdf"
	"github.com/eng618/eng/internal/cmdutil"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/runlog"
	"github.com/eng618/eng/internal/ui"
	"github.com/eng618/eng/internal/ui/theme"
)

// UpdateCmd represents the system update command.
var UpdateCmd = &cobra.Command{
	Use:     "update",
	Aliases: []string{"upgrade", "u"},
	Short:   "Update the system and perform maintenance",
	Long: `This command updates the system, Homebrew packages, asdf plugins, flatpak packages, and performs cleanup operations.

APT and DNF cleanup waits for your selection by default. A timeout, cancellation,
or missing interactive terminal skips that cleanup and continues later update steps.
Use --yes to approve all listed cleanup operations, including Docker pruning when available.
Failed APT/DNF upgrades stop the update. Selected cleanup failures are reported
after the remaining maintenance steps. Both return a nonzero exit status.`,
	RunE: func(cmd *cobra.Command, _args []string) error {
		headerStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary).
			MarginBottom(1)
		if !ui.DisableProgress {
			log.Message("%s", headerStyle.Render("🚀 System Maintenance & Update"))
		}

		isVerbose := cmdutil.IsVerbose(cmd)
		autoApprove, _ := cmd.Flags().GetBool("yes")
		cleanupTimeout, _ := cmd.Flags().GetInt("cleanup-timeout")

		logPath, stopLog := runlog.Start("system-update")
		defer stopLog()
		defer runlog.Finish(logPath)

		log.Verbose(isVerbose, "Checking system type...")

		distro := detectDistro()
		log.Verbose(isVerbose, "System detected: %s (OS: %s, ID: %s)", distro.PrettyName, distro.RawOS, distro.ID)

		if distro.IsFedora() {
			log.Verbose(isVerbose, "Detected Fedora/RHEL system, running DNF system update...")
			return updateFedora(isVerbose, autoApprove, cleanupTimeout)
		} else if distro.IsDebianUbuntu() {
			log.Verbose(isVerbose, "Detected Debian/Ubuntu system, running APT system update...")
			return updateDebianUbuntu(isVerbose, autoApprove, cleanupTimeout)
		} else if distro.IsMacOS() {
			log.Verbose(isVerbose, "Detected macOS system, running macOS update...")
			updateMacOS(isVerbose)
		} else if distro.IsRaspberryPi() {
			log.Verbose(isVerbose, "Detected Raspberry Pi system, running Raspberry Pi update...")
			return updateRaspberryPi(isVerbose, autoApprove, cleanupTimeout)
		} else if distro.IsLinux() {
			log.Verbose(isVerbose, "Detected generic Linux system, running general maintenance...")
			return updateGenericLinux(isVerbose, autoApprove, cleanupTimeout)
		} else {
			log.Warn("This system is not yet configured for automated OS updates.")
			log.Verbose(isVerbose, "System type: %s", distro.PrettyName)
			updateBrew(isVerbose)
			updateAsdf(isVerbose)
		}
		return nil
	},
}

// BrewCmd represents the Homebrew update subcommand.
var BrewCmd = &cobra.Command{
	Use:   "brew",
	Short: "Update Homebrew packages only",
	Long:  `This command updates only Homebrew packages, skipping system updates.`,
	Run: func(cmd *cobra.Command, _args []string) {
		isVerbose := cmdutil.IsVerbose(cmd)
		updateBrew(isVerbose)
	},
}

func init() {
	UpdateCmd.Flags().BoolP("yes", "y", false, "Auto-approve cleanup operations without prompting")
	UpdateCmd.Flags().Int("cleanup-timeout", 0,
		"APT/DNF cleanup selection timeout in seconds (0 disables the timeout)")
	UpdateCmd.AddCommand(BrewCmd)
	UpdateCmd.AddCommand(UpdateIdeCmd)
}

func updateFedora(isVerbose, autoApprove bool, cleanupTimeout int) error {
	log.Message("Running system update for Fedora/RHEL...")
	log.Message("About to run a command with sudo. You may be prompted for your system password.")

	updateCmd := execCommand("sudo", "dnf", "upgrade", "--refresh", "-y")
	updateCmd.Stdout = log.Writer()
	updateCmd.Stderr = log.ErrorWriter()
	if err := updateCmd.Run(); err != nil {
		return fmt.Errorf("system update failed with DNF: %w", err)
	}
	log.Success("System updated successfully.")

	cleanupErr := runDnfCleanup(isVerbose, autoApprove, cleanupTimeout)
	updateFlatpak(isVerbose)
	updateBrew(isVerbose)
	updateAsdf(isVerbose)
	updateIde(isVerbose, autoApprove)
	return cleanupErr
}

func updateDebianUbuntu(isVerbose, autoApprove bool, cleanupTimeout int) error {
	log.Message("Running system update for Ubuntu/Debian...")
	log.Message("About to run a command with sudo. You may be prompted for your system password.")

	updateCmd1 := execCommand("sudo", "apt-get", "update")
	updateCmd1.Stdout = log.Writer()
	updateCmd1.Stderr = log.ErrorWriter()
	if err := updateCmd1.Run(); err != nil {
		return fmt.Errorf("system update failed with APT (update): %w", err)
	}

	updateCmd2 := execCommand("sudo", "apt-get", "upgrade", "-y")
	updateCmd2.Stdout = log.Writer()
	updateCmd2.Stderr = log.ErrorWriter()
	if err := updateCmd2.Run(); err != nil {
		return fmt.Errorf("system update failed with APT (upgrade): %w", err)
	}
	log.Success("System updated successfully.")

	cleanupErr := runAptCleanup(isVerbose, autoApprove, cleanupTimeout)
	updateFlatpak(isVerbose)
	updateBrew(isVerbose)
	updateAsdf(isVerbose)
	updateIde(isVerbose, autoApprove)
	return cleanupErr
}

func updateGenericLinux(isVerbose, autoApprove bool, cleanupTimeout int) error {
	if _, err := lookPath("dnf"); err == nil {
		return updateFedora(isVerbose, autoApprove, cleanupTimeout)
	}
	if _, err := lookPath("apt-get"); err == nil {
		return updateDebianUbuntu(isVerbose, autoApprove, cleanupTimeout)
	}

	updateFlatpak(isVerbose)
	updateBrew(isVerbose)
	updateAsdf(isVerbose)
	updateIde(isVerbose, autoApprove)
	return nil
}

func updateMacOS(isVerbose bool) {
	updateBrew(isVerbose)
	updateAsdf(isVerbose)
}

func updateRaspberryPi(isVerbose, autoApprove bool, cleanupTimeout int) error {
	return updateDebianUbuntu(isVerbose, autoApprove, cleanupTimeout)
}

func updateFlatpak(isVerbose bool) {
	_, err := lookPath("flatpak")
	if err != nil {
		return
	}

	log.Verbose(isVerbose, "Checking for Flatpak updates...")
	var spinner *ui.Spinner
	if !ui.DisableProgress {
		spinner = ui.NewSpinner("Updating Flatpak packages...")
		spinner.Start()
	}

	updateCmd := execCommand("flatpak", "update", "-y")
	if isVerbose {
		updateCmd.Stdout = log.Writer()
		updateCmd.Stderr = log.ErrorWriter()
	} else {
		var stderrBuf bytes.Buffer
		updateCmd.Stderr = &stderrBuf
	}

	runErr := updateCmd.Run()
	if spinner != nil {
		spinner.Stop()
	}

	if runErr != nil {
		log.Verbose(isVerbose, "Flatpak update notice: %v", runErr)
	} else {
		theme.SuccessMessage("Flatpak packages updated successfully.")
	}
}

func updateBrew(isVerbose bool) {
	_, err := lookPath("brew")
	if err != nil {
		log.Message("Homebrew (brew) is not installed on this system.")
		return
	}

	var spinner *ui.Spinner
	if !ui.DisableProgress {
		spinner = ui.NewSpinner("Running Homebrew update, upgrade, and cleanup...")
		spinner.Start()
	}

	// Measure brew cache size before cleanup
	homeDir, _ := userHomeDir()
	brewCacheDir := filepath.Join(homeDir, "Library", "Caches", "Homebrew")
	if _, err := os.Stat(brewCacheDir); os.IsNotExist(err) {
		brewCacheDir = filepath.Join(homeDir, ".cache", "Homebrew")
	}

	sizeBefore := asdf.CalculateDirSize(brewCacheDir)

	brewCommands := [][]string{
		{"brew", "update"},
		{"brew", "outdated"},
		{"brew", "upgrade"},
		{"brew", "cleanup"},
	}

	var runErr error
	for _, args := range brewCommands {
		cmd := execCommand(args[0], args[1:]...)
		if isVerbose {
			cmd.Stdout = log.Writer()
			cmd.Stderr = log.ErrorWriter()
		} else {
			var stderrBuf bytes.Buffer
			cmd.Stderr = &stderrBuf
		}
		if err := cmd.Run(); err != nil {
			runErr = err
			break
		}
	}

	if spinner != nil {
		spinner.Stop()
	}

	if runErr != nil {
		log.Error("Error updating Homebrew packages: %s", runErr)
	} else {
		sizeAfter := asdf.CalculateDirSize(brewCacheDir)
		freedBytes := sizeBefore - sizeAfter
		freedStr := ""
		if freedBytes > 0 {
			freedStr = fmt.Sprintf(" (freed %s cache)", humanize.Bytes(uint64(freedBytes)))
		}
		theme.SuccessMessage(fmt.Sprintf("Homebrew packages updated and cleaned successfully!%s", freedStr))
	}
}

func updateAsdf(isVerbose bool) {
	_, err := lookPath("asdf")
	if err != nil {
		log.Message("asdf version manager is not installed on this system.")
		return
	}

	var spinner *ui.Spinner
	if !ui.DisableProgress {
		spinner = ui.NewSpinner("Updating asdf plugins...")
	}

	updateCmd := execCommand("asdf", "plugin", "update", "--all")
	updateCmd.Stdout = log.Writer()
	updateCmd.Stderr = log.ErrorWriter()
	if err := updateCmd.Run(); err != nil {
		if spinner != nil {
			spinner.Stop()
		}
		log.Error("Error updating asdf plugins: %s", err)
	} else {
		if spinner != nil {
			spinner.Stop()
		}
		theme.SuccessMessage("asdf plugins updated successfully.")
	}
}

type cleanupOperation struct {
	Label   string
	Command string
	IsRaw   bool
}

func runDnfCleanup(isVerbose, autoApprove bool, cleanupTimeout int) error {
	ops := []cleanupOperation{
		{Label: "Remove unneeded packages (dnf autoremove)", Command: "dnf autoremove"},
		{Label: "Clean package cache (dnf clean all)", Command: "dnf clean all"},
	}
	if _, dockerErr := lookPath("docker"); dockerErr == nil {
		ops = append(
			ops,
			cleanupOperation{
				Label:   "Prune Docker system (docker system prune)",
				Command: "docker system prune",
				IsRaw:   true,
			},
		)
	}
	return executeCleanupOperations(ops, isVerbose, autoApprove, cleanupTimeout)
}

func runAptCleanup(isVerbose, autoApprove bool, cleanupTimeout int) error {
	ops := []cleanupOperation{
		{Label: "Remove unneeded packages (apt-get autoremove --purge)", Command: "apt-get autoremove --purge"},
		{Label: "Clean package cache (apt-get autoclean)", Command: "apt-get autoclean"},
	}
	if _, dockerErr := lookPath("docker"); dockerErr == nil {
		ops = append(
			ops,
			cleanupOperation{
				Label:   "Prune Docker system (docker system prune)",
				Command: "docker system prune",
				IsRaw:   true,
			},
		)
	}
	return executeCleanupOperations(ops, isVerbose, autoApprove, cleanupTimeout)
}

var (
	cleanupPrompt      = ui.MultiSelectWithTimeout
	cleanupInteractive = func() bool { return ui.IsTerminal(os.Stdin) && ui.IsTerminal(os.Stdout) }
)

func executeCleanupOperations(availableOps []cleanupOperation, isVerbose, autoApprove bool, cleanupTimeout int) error {
	selectedOps := availableOps
	if !autoApprove {
		if !cleanupInteractive() {
			log.Message("Skipping APT/DNF cleanup without an interactive terminal.")
			return nil
		}
		options := make([]string, 0, len(availableOps))
		for _, op := range availableOps {
			options = append(options, op.Label)
		}
		selected, err := cleanupPrompt("Select cleanup operations to run:", options, options,
			time.Duration(cleanupTimeout)*time.Second)
		if err != nil {
			log.Warn("Skipping APT/DNF cleanup: %v", err)
			return nil
		}
		selectedOps = nil
		for _, op := range availableOps {
			if slices.Contains(selected, op.Label) {
				selectedOps = append(selectedOps, op)
			}
		}
	}

	if len(selectedOps) == 0 {
		log.Message("No cleanup operations selected.")
		return nil
	}

	multiSpinner, _ := ui.NewMultiSpinner()
	defer func() {
		if multiSpinner != nil {
			multiSpinner.Stop()
		}
	}()

	var failures []error
	for _, op := range selectedOps {
		var opSpinner ui.ProgressSpinner
		if multiSpinner != nil {
			opSpinner = multiSpinner.AddSpinner(fmt.Sprintf("Running %s...", op.Command))
		}

		if op.Command == "docker system prune" {
			pruneCmd := execCommand("docker", "system", "prune", "-f")
			out, err := pruneCmd.CombinedOutput()
			if err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", op.Command, err))
				if opSpinner != nil {
					opSpinner.Fail(fmt.Sprintf("Docker prune failed: %v", err))
				} else {
					log.Error("Docker prune failed: %v", err)
				}
			} else {
				reclaimedStr := parseDockerPruneSpace(string(out))
				msg := "Docker system prune completed."
				if reclaimedStr != "" {
					msg = fmt.Sprintf("Docker system prune completed (freed %s).", reclaimedStr)
				}
				if opSpinner != nil {
					opSpinner.Success(msg)
				} else {
					theme.SuccessMessage(msg)
				}
			}
			continue
		}

		args := append([]string{"sudo"}, strings.Fields(op.Command)...)
		args = append(args, "-y")
		cleanupCmd := execCommand(args[0], args[1:]...)
		cleanupCmd.Stdout = log.Writer()
		cleanupCmd.Stderr = log.ErrorWriter()

		if err := cleanupCmd.Run(); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", op.Command, err))
			if opSpinner != nil {
				opSpinner.Fail(fmt.Sprintf("Failed %s: %v", op.Command, err))
			} else {
				log.Error("Failed %s: %v", op.Command, err)
			}
		} else {
			if opSpinner != nil {
				opSpinner.Success(fmt.Sprintf("Completed %s", op.Command))
			} else {
				log.Success("Completed %s", op.Command)
			}
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf(
			"%d of %d cleanup operations failed: %w",
			len(failures), len(selectedOps), errors.Join(failures...),
		)
	}
	return nil
}

var dockerReclaimRe = regexp.MustCompile(`Total reclaimed space:\s*([\d\.]+\s*[KMGT]?B)`)

func parseDockerPruneSpace(output string) string {
	match := dockerReclaimRe.FindStringSubmatch(output)
	if len(match) > 1 {
		return match[1]
	}
	return ""
}

func updateIde(isVerbose, autoApprove bool) {
	homeDir, err := userHomeDir()
	if err != nil {
		return
	}
	installDir := filepath.Join(homeDir, ".local", "opt", "antigravity-ide")
	_, errStat := stat(installDir)
	_, errPath := lookPath("agy-ide")

	if errStat != nil && errPath != nil {
		log.Verbose(isVerbose, "Antigravity IDE is not installed, skipping IDE update.")
		return
	}

	downloadsDir := filepath.Join(homeDir, "Downloads")
	archive := findLatestIdeArchive(downloadsDir)
	configURL := strings.TrimSpace(viper.GetString("antigravity.ide_download_url"))

	if archive == "" && configURL == "" {
		log.Verbose(isVerbose, "No pending Antigravity IDE archive or URL found, skipping IDE update.")
		return
	}

	log.Message("Checking for Antigravity IDE updates...")
	if err := RunIdeUpdate(context.Background(), "", isVerbose, autoApprove); err != nil {
		log.Warn("Antigravity IDE update check: %v", err)
	}
}
