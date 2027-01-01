package update

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/sysinfo"
	"github.com/eng618/eng/internal/ui"
)

func TestUpdateCmd_Fedora(t *testing.T) {
	origExec := execCommand
	ui.DisableProgress = true
	defer func() {
		execCommand = origExec
		ui.DisableProgress = false
	}()

	called := []string{}
	execCommand = func(name string, args ...string) *exec.Cmd {
		cmdStr := name + " " + strings.Join(args, " ")
		called = append(called, cmdStr)
		return exec.Command("echo", "success")
	}

	require.NoError(t, updateFedora(false, true, 60))

	expected := "sudo dnf upgrade --refresh -y"
	found := false
	for _, c := range called {
		if c == expected {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected command %q to be called, but it wasn't. Called: %v", expected, called)
	}
}

func TestUpdateCmd_Ubuntu(t *testing.T) {
	origExec := execCommand
	ui.DisableProgress = true
	defer func() {
		execCommand = origExec
		ui.DisableProgress = false
	}()

	called := []string{}
	execCommand = func(name string, args ...string) *exec.Cmd {
		cmdStr := name + " " + strings.Join(args, " ")
		called = append(called, cmdStr)
		return exec.Command("echo", "success")
	}

	require.NoError(t, updateDebianUbuntu(false, true, 60))

	expected := "sudo apt-get update"
	found := false
	for _, c := range called {
		if c == expected {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected command %q to be called, but it wasn't. Called: %v", expected, called)
	}
}

func TestUpdateCmd_Dispatch_Fedora(t *testing.T) {
	origDetect := detectDistro
	origExec := execCommand
	ui.DisableProgress = true
	_ = UpdateCmd.Flags().Set("yes", "true")
	defer func() {
		detectDistro = origDetect
		execCommand = origExec
		ui.DisableProgress = false
		_ = UpdateCmd.Flags().Set("yes", "false")
	}()

	detectDistro = func() sysinfo.DistroInfo {
		return sysinfo.DistroInfo{
			ID:         "fedora",
			PrettyName: "Fedora Linux 41",
			RawOS:      "linux",
		}
	}

	calledDNF := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "sudo" && len(args) > 1 && args[0] == "dnf" && args[1] == "upgrade" {
			calledDNF = true
		}
		return exec.Command("echo", "success")
	}

	require.NoError(t, UpdateCmd.RunE(UpdateCmd, nil))

	if !calledDNF {
		t.Error("UpdateCmd dispatch for Fedora did not execute dnf upgrade")
	}
}

func TestUpdateCmd_Dispatch_Ubuntu(t *testing.T) {
	origDetect := detectDistro
	origExec := execCommand
	ui.DisableProgress = true
	_ = UpdateCmd.Flags().Set("yes", "true")
	defer func() {
		detectDistro = origDetect
		execCommand = origExec
		ui.DisableProgress = false
		_ = UpdateCmd.Flags().Set("yes", "false")
	}()

	detectDistro = func() sysinfo.DistroInfo {
		return sysinfo.DistroInfo{
			ID:         "ubuntu",
			PrettyName: "Ubuntu 24.04",
			RawOS:      "linux",
		}
	}

	calledAPT := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "sudo" && len(args) > 1 && args[0] == "apt-get" && args[1] == "update" {
			calledAPT = true
		}
		return exec.Command("echo", "success")
	}

	require.NoError(t, UpdateCmd.RunE(UpdateCmd, nil))

	if !calledAPT {
		t.Error("UpdateCmd dispatch for Ubuntu did not execute apt-get update")
	}
}

func TestUpdateFlatpak(t *testing.T) {
	origLookPath := lookPath
	origExec := execCommand
	ui.DisableProgress = true
	defer func() {
		lookPath = origLookPath
		execCommand = origExec
		ui.DisableProgress = false
	}()

	lookPath = func(path string) (string, error) {
		if path == "flatpak" {
			return "/usr/bin/flatpak", nil
		}
		return "", exec.ErrNotFound
	}

	called := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "flatpak" && len(args) > 0 && args[0] == "update" {
			called = true
		}
		return exec.Command("echo", "success")
	}

	updateFlatpak(false)

	if !called {
		t.Error("updateFlatpak did not call flatpak update")
	}
}

func TestUpdateBrew(t *testing.T) {
	origLookPath := lookPath
	origExec := execCommand
	defer func() {
		lookPath = origLookPath
		execCommand = origExec
	}()

	lookPath = func(path string) (string, error) {
		return "/usr/local/bin/brew", nil
	}

	called := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "brew" && len(args) > 0 && args[0] == "update" {
			called = true
		}
		return exec.Command("echo", "success")
	}

	updateBrew(false)

	if !called {
		t.Error("updateBrew did not call brew update command")
	}
}

func TestUpdateMacOS(t *testing.T) {
	origLookPath := lookPath
	origExec := execCommand
	defer func() {
		lookPath = origLookPath
		execCommand = origExec
	}()

	lookPath = func(path string) (string, error) {
		return "/usr/bin/" + path, nil
	}
	calledBrew := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "brew" && len(args) > 0 && args[0] == "update" {
			calledBrew = true
		}
		return exec.Command("echo", "success")
	}

	updateMacOS(false)
	if !calledBrew {
		t.Error("updateMacOS should have called updateBrew")
	}
}

func TestUpdateRaspberryPi(t *testing.T) {
	origLookPath := lookPath
	origExec := execCommand
	defer func() {
		lookPath = origLookPath
		execCommand = origExec
	}()

	lookPath = func(path string) (string, error) {
		return "/usr/bin/" + path, nil
	}
	calledAPT := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "sudo" && len(args) > 1 && args[0] == "apt-get" && args[1] == "update" {
			calledAPT = true
		}
		return exec.Command("echo", "success")
	}

	require.NoError(t, updateRaspberryPi(false, true, 60))
	if !calledAPT {
		t.Error("updateRaspberryPi should have called apt-get update")
	}
}

func TestRunDnfCleanup_AutoApprove(t *testing.T) {
	origExec := execCommand
	ui.DisableProgress = true
	defer func() {
		execCommand = origExec
		ui.DisableProgress = false
	}()

	called := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "sudo" && len(args) > 1 && args[0] == "dnf" && args[1] == "autoremove" {
			called = true
		}
		return exec.Command("echo", "success")
	}

	require.NoError(t, runDnfCleanup(false, true, 60))

	if !called {
		t.Error("runDnfCleanup with autoApprove should have called dnf autoremove")
	}
}

func TestRunAptCleanup_AutoApprove(t *testing.T) {
	origExec := execCommand
	ui.DisableProgress = true
	defer func() {
		execCommand = origExec
		ui.DisableProgress = false
	}()

	called := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "sudo" && len(args) > 1 && args[0] == "apt-get" && args[1] == "autoremove" {
			called = true
		}
		return exec.Command("echo", "success")
	}

	require.NoError(t, runAptCleanup(false, true, 60))

	if !called {
		t.Error("runAptCleanup with autoApprove should have called apt-get autoremove")
	}
}

func TestCleanupSelection(t *testing.T) {
	require.Equal(t, "0", UpdateCmd.Flags().Lookup("cleanup-timeout").DefValue)
	oldPrompt, oldInteractive, oldExec, oldProgress := cleanupPrompt, cleanupInteractive, execCommand, ui.DisableProgress
	t.Cleanup(func() {
		cleanupPrompt, cleanupInteractive, execCommand, ui.DisableProgress = oldPrompt, oldInteractive, oldExec, oldProgress
	})
	ui.DisableProgress = true
	ops := []cleanupOperation{
		{Label: "Packages", Command: "apt-get autoremove"},
		{Label: "Docker", Command: "docker system prune"},
	}
	for _, tc := range []struct {
		name           string
		seconds        int
		noTTY          bool
		err            error
		selected, want []string
	}{
		{name: "cancel", err: context.Canceled},
		{name: "timeout", seconds: 5, err: context.DeadlineExceeded},
		{name: "no terminal", noTTY: true},
		{name: "empty"},
		{name: "only packages", selected: []string{"Packages"}, want: []string{"sudo apt-get autoremove -y"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			prompted := false
			cleanupInteractive = func() bool { return !tc.noTTY }
			cleanupPrompt = func(_ string, options, defaults []string, timeout time.Duration) ([]string, error) {
				prompted = true
				require.Equal(t, time.Duration(tc.seconds)*time.Second, timeout)
				require.Equal(t, []string{"Packages", "Docker"}, options)
				require.Equal(t, options, defaults)
				if tc.err != nil {
					return defaults, tc.err
				}
				return tc.selected, nil
			}
			execCommand = func(name string, args ...string) *exec.Cmd {
				calls = append(calls, name+" "+strings.Join(args, " "))
				return exec.Command("echo", "success")
			}
			require.NoError(t, executeCleanupOperations(ops, false, false, tc.seconds))
			require.Equal(t, !tc.noTTY, prompted)
			require.Equal(t, tc.want, calls)
		})
	}
}

func TestLinuxMaintenanceFailures(t *testing.T) {
	oldExec, oldProgress := execCommand, ui.DisableProgress
	t.Cleanup(func() { execCommand, ui.DisableProgress = oldExec, oldProgress })
	ui.DisableProgress = true
	var calls []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return exec.Command("false")
	}
	require.ErrorContains(t, updateFedora(false, true, 0), "DNF")
	require.ErrorContains(t, updateDebianUbuntu(false, true, 0), "APT (update)")
	require.Len(t, calls, 2)
	ops := []cleanupOperation{{Command: "apt-get autoremove"}, {Command: "docker system prune"}}
	err := executeCleanupOperations(ops, false, true, 0)
	require.ErrorContains(t, err, "2 of 2")
	require.ErrorContains(t, err, "apt-get autoremove")
	require.ErrorContains(t, err, "docker system prune")
}
