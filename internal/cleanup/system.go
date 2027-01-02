package cleanup

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dustin/go-humanize"

	"github.com/eng618/eng/internal/asdf"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/paths"
	"github.com/eng618/eng/internal/sysinfo"
	"github.com/eng618/eng/internal/ui"
)

var (
	detectDistro = sysinfo.Detect
	userHomeDir  = paths.UserHomeDir
)

// MultiSelectPrompt is wired by cmd/clean.
var MultiSelectPrompt func(string, []string, []string, time.Duration) ([]string, error)

// CleanupTask represents a discrete maintenance task.
type CleanupTask struct {
	path           string
	size, estimate int64
	optional, full bool
	ID             string
	Label          string
	Category       string
	Execute        func(opts SystemCleanOptions) (int64, string, error)
	IsAvailable    func() bool
}

// RunSystemCleanup orchestrates full host maintenance across OS types.
func RunSystemCleanup(ctx context.Context, opts SystemCleanOptions) (*Report, error) {
	report := &Report{}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	distro := detectDistro()

	log.Verbose(opts.Verbose, "System detected: %s (OS: %s, ID: %s)", distro.PrettyName, distro.RawOS, distro.ID)

	if opts.DevCaches && opts.Only != nil {
		return report, fmt.Errorf("--dev-caches and --only are mutually exclusive")
	}
	if opts.Only != nil && len(opts.Only) == 0 {
		return report, fmt.Errorf("--only requires a cache ID")
	}
	tasks, err := discoverTasks(ctx, distro, opts)
	if err != nil {
		return report, err
	}
	if !opts.AutoApprove || opts.Scan || opts.DryRun {
		scanStage("Measuring cleanup candidates...", func() {
			var wg sync.WaitGroup
			for i := range tasks {
				wg.Go(func() { tasks[i].measure(ctx) })
			}
			wg.Wait()
		})
		if err := ctx.Err(); err != nil {
			return report, err
		}
	}
	if opts.Scan || opts.DryRun {
		showInventory("Cleanup candidates", tasks)
		if opts.Scan {
			var info []CleanupTask
			scanStage("Measuring additional storage...", func() { info = storageInformation(ctx, distro.RawOS, tasks) })
			if err := ctx.Err(); err != nil {
				return report, err
			}
			if info != nil {
				showInventory("Information only (sizes may overlap)", info)
			}
		}
		return report, nil
	}
	if len(tasks) == 0 {
		log.Message("No cleanup operations available.")
		return report, nil
	}
	selectedTasks, err := selectTasksToRun(tasks, opts)
	if err != nil {
		return report, err
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	if len(selectedTasks) == 0 {
		log.Message("No cleanup operations selected.")
		return report, nil
	}
	return executeTasks(ctx, selectedTasks, opts)
}

func discoverTasks(ctx context.Context, distro sysinfo.DistroInfo, opts SystemCleanOptions) ([]CleanupTask, error) {
	scoped := opts.DevCaches || len(opts.Only) > 0
	var tasks []CleanupTask
	var skipped []string
	var discoveryErr error
	scanStage("Checking cleanup tools...", func() {
		if !scoped {
			tasks = buildAvailableTasks(ctx, distro, opts)
		}
		if scoped || !opts.AutoApprove || opts.DryRun || opts.Scan {
			dev, err := developerTasks(ctx, opts, distro.RawOS, func(id string, err error) {
				skipped = append(skipped, fmt.Sprintf("Skipping %s: %v", id, err))
			})
			if err != nil {
				discoveryErr = err
				return
			}
			if scoped {
				for i := range dev {
					dev[i].optional = false
				}
			}
			tasks = append(tasks, dev...)
		}
		if !scoped && opts.Docker && ctx.Err() == nil {
			if _, err := probe(ctx, "docker info --format {{.ServerVersion}}"); err == nil {
				tasks = append(tasks, CleanupTask{
					ID: "docker", Label: "Docker images and build cache", Category: "Containers",
				})
			}
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if discoveryErr != nil {
		return nil, discoveryErr
	}
	for _, message := range skipped {
		log.Message("%s", message)
	}
	if len(opts.Only) > 0 {
		for _, id := range opts.Only {
			if !slices.ContainsFunc(tasks, func(t CleanupTask) bool { return t.ID == id }) {
				return nil, fmt.Errorf("requested cache %q unavailable", id)
			}
		}
	}
	return tasks, nil
}

func scanStage(message string, run func()) {
	if ui.DisableProgress || !ui.IsTerminal(ui.Out) {
		run()
		return
	}
	ui.RunWithDelayedSpinner(message, 400*time.Millisecond, run)
}

func executeTasks(ctx context.Context, selectedTasks []CleanupTask, opts SystemCleanOptions) (*Report, error) {
	report := &Report{}
	var multiSpinner *ui.MultiSpinner
	if !ui.DisableProgress &&
		!slices.ContainsFunc(selectedTasks, func(t CleanupTask) bool { return t.ID == "docker" }) {
		multiSpinner, _ = ui.NewMultiSpinner()
		defer func() {
			if multiSpinner != nil {
				multiSpinner.Stop()
			}
		}()
	}

	for _, task := range selectedTasks {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if task.ID == "docker" {
			result, err := RunDockerCleanup(opts.DockerOpts)
			if err != nil {
				report.Add(ItemResult{Name: task.Label, Status: StatusFailed, Message: err.Error()})
			}
			if result != nil {
				for _, item := range result.Items {
					report.Add(item)
				}
			}
			continue
		}
		before := directorySize(ctx, task.path)
		if err := ctx.Err(); err != nil {
			return report, err
		}
		var sp ui.ProgressSpinner
		if multiSpinner != nil {
			sp = multiSpinner.AddSpinner(fmt.Sprintf("Running %s...", task.Label))
		}

		freedBytes, outputMsg, err := task.Execute(opts)
		measured := ""
		if before >= 0 {
			if after := directorySize(ctx, task.path); after >= 0 {
				freedBytes = max(0, before-after)
				measured = sizeText(freedBytes)
			}
		}
		if err != nil {
			if sp != nil {
				sp.Fail(fmt.Sprintf("%s failed: %v", task.Label, err))
			}
			report.Add(ItemResult{
				Name:     task.Label,
				Category: task.Category,
				Status:   StatusFailed,
				Message:  err.Error(),
			})
		} else {
			freedStr := "completed"
			if freedBytes > 0 {
				freedStr = fmt.Sprintf("freed %s", humanize.Bytes(uint64(freedBytes)))
			}
			if outputMsg != "" {
				freedStr = outputMsg
			}

			if sp != nil {
				sp.Success(fmt.Sprintf("%s (%s)", task.Label, freedStr))
			}
			report.Add(ItemResult{
				Name:        task.Label,
				Category:    task.Category,
				Status:      StatusSuccess,
				FreedBytes:  freedBytes,
				ReclaimText: measured,
			})
		}
	}

	for _, item := range report.Items {
		if item.Status == StatusFailed {
			return report, fmt.Errorf("one or more cleanup operations failed")
		}
	}
	return report, nil
}

func buildAvailableTasks(ctx context.Context, distro sysinfo.DistroInfo, opts SystemCleanOptions) []CleanupTask {
	var tasks []CleanupTask

	// 1. Package Manager Cleanup
	if opts.Packages {
		if distro.IsDebianUbuntu() || distro.IsRaspberryPi() {
			tasks = append(tasks, CleanupTask{
				path: "/var/cache/apt/archives", ID: "apt-cleanup",
				Label:    "APT Package Cache & Autoremove",
				Category: "System",
				IsAvailable: func() bool {
					_, err := lookPath("apt-get")
					return err == nil
				},
				Execute: func(_ SystemCleanOptions) (int64, string, error) {
					cmd := execCommand("sudo", "apt-get", "autoremove", "--purge", "-y")
					err := cmd.Run()
					cmdClean := execCommand("sudo", "apt-get", "autoclean", "-y")
					return 0, "", errors.Join(err, cmdClean.Run())
				},
			})
		} else if distro.IsFedora() {
			tasks = append(tasks, CleanupTask{
				path: "/var/cache/dnf", ID: "dnf-cleanup",
				Label:    "DNF Package Cache & Autoremove",
				Category: "System",
				IsAvailable: func() bool {
					_, err := lookPath("dnf")
					return err == nil
				},
				Execute: func(_ SystemCleanOptions) (int64, string, error) {
					cmd := execCommand("sudo", "dnf", "autoremove", "-y")
					err := cmd.Run()
					cmdClean := execCommand("sudo", "dnf", "clean", "all")
					return 0, "", errors.Join(err, cmdClean.Run())
				},
			})
		}
	}

	// 2. Systemd Journal Vacuuming
	if opts.Journal {
		tasks = append(tasks, CleanupTask{
			path: "/var/log/journal", ID: "journal-vacuum",
			Label:    "Systemd Journal Log Vacuum",
			Category: "System",
			IsAvailable: func() bool {
				_, err := lookPath("journalctl")
				return err == nil
			},
			Execute: func(o SystemCleanOptions) (int64, string, error) {
				size := o.JournalSize
				if size == "" {
					size = "500M"
				}
				cmd := execCommand("sudo", "journalctl", fmt.Sprintf("--vacuum-size=%s", size))
				return 0, "", cmd.Run()
			},
		})
	}

	// 3. Homebrew Cache Cleanup
	if opts.Brew {
		tasks = append(tasks, CleanupTask{
			ID:       "brew-cleanup",
			Label:    "Homebrew Cache & Outdated Downloads",
			Category: "System",
			IsAvailable: func() bool {
				_, err := lookPath("brew")
				return err == nil
			},
			Execute: func(_ SystemCleanOptions) (int64, string, error) {
				return 0, "", execCommand("brew", "cleanup", "-s").Run()
			},
		})
	}

	// 4. Asdf Plugin / Version Cleanup
	if opts.Asdf {
		tasks = append(tasks, CleanupTask{
			ID:       "asdf-cleanup",
			Label:    "Asdf Version Manager Old Versions",
			Category: "System",
			IsAvailable: func() bool {
				_, err := lookPath("asdf")
				return err == nil
			},
			Execute: func(_ SystemCleanOptions) (int64, string, error) {
				home, err := userHomeDir()
				if err != nil {
					return 0, "", err
				}
				listCmd := execCommand("asdf", "list")
				out, err := listCmd.Output()
				if err != nil {
					return 0, "", err
				}
				installed, err := asdf.ParseASDFListOutput(inactiveVersions(string(out)))
				if err != nil || len(installed) == 0 {
					return 0, "", err
				}
				asdfDir := asdf.GetASDFDataDir(home)
				searchRoots := []string{filepath.Join(home, ".tool-versions"), filepath.Join(home, "Development")}
				discoveredFiles, _ := asdf.FindToolVersionFiles(searchRoots)
				protected, _, _ := asdf.ParseAndMergeToolVersions(discoveredFiles)
				removable := asdf.FilterRemovableVersions(installed, protected, "", asdfDir)

				var failures error
				var freedBytes int64
				for _, target := range removable {
					cmd := execCommand("asdf", "uninstall", target.Plugin, target.Version)
					if err := cmd.Run(); err == nil {
						freedBytes += target.SizeBytes
					} else {
						failures = errors.Join(failures, err)
					}
				}
				return freedBytes, "", failures
			},
		})
	}

	var available []CleanupTask
	for _, t := range tasks {
		if t.IsAvailable() {
			switch t.ID {
			case "brew-cleanup":
				t.path, _ = probe(ctx, "brew --cache")
			case "asdf-cleanup":
				if home, err := userHomeDir(); err == nil {
					t.path = filepath.Join(asdf.GetASDFDataDir(home), "installs")
				}
			}
			available = append(available, t)
		}
	}
	return available
}

func inactiveVersions(list string) string {
	var lines []string
	for line := range strings.SplitSeq(list, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "*") {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func selectTasksToRun(tasks []CleanupTask, opts SystemCleanOptions) ([]CleanupTask, error) {
	var options, defaults []string
	var selected []CleanupTask
	byLabel := make(map[string]CleanupTask)
	for _, group := range []string{"System", "Developer tools", "Containers", "macOS"} {
		for _, t := range tasks {
			if t.Category != group {
				continue
			}
			label := fmt.Sprintf("[%s] %s (%s)", group, t.Label, sizeText(t.size))
			options = append(options, label)
			byLabel[label] = t
			if !t.optional {
				defaults = append(defaults, label)
				selected = append(selected, t)
			}
		}
	}
	if opts.AutoApprove {
		return selected, nil
	}
	if MultiSelectPrompt == nil {
		return nil, fmt.Errorf("cleanup prompt unavailable")
	}
	choices, err := MultiSelectPrompt(
		"Select cleanup operations",
		options,
		defaults,
		time.Duration(opts.CleanupTimeout)*time.Second,
	)
	if err != nil {
		return nil, fmt.Errorf("cleanup canceled: %w", err)
	}
	selected = nil
	for _, label := range choices {
		if t, ok := byLabel[label]; ok {
			selected = append(selected, t)
		}
	}
	return selected, nil
}
