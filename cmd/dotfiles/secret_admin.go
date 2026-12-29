package dotfiles

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/secrets"
	"github.com/eng618/eng/internal/ui"
)

type secretRepo struct{ dir, tree string }

func (r secretRepo) git(args ...string) *exec.Cmd {
	c := exec.Command("git", append([]string{"--git-dir=" + r.dir, "--work-tree=" + r.tree}, args...)...)
	c.Dir = r.tree
	return c
}

func (r secretRepo) check(path string) error {
	if !filepath.IsLocal(path) {
		return errors.New("invalid managed path")
	}
	paths, err := r.git("--literal-pathspecs", "ls-files", "--", path).Output()
	if err != nil {
		return fmt.Errorf("check Git index: %w", err)
	}
	if len(paths) != 0 {
		return fmt.Errorf("managed path is tracked: %s", path)
	}
	if r.git("check-ignore", "--no-index", "-q", "--", path).Run() != nil {
		return fmt.Errorf("managed path must be ignored: %s", path)
	}
	return nil
}

func (r secretRepo) doctor(paths []string) error {
	var issues []error
	for _, path := range paths {
		m, err := secrets.LoadDotfilesSecretsManifest(path)
		if err != nil {
			return err
		}
		for _, e := range m.Entries {
			dest := strings.TrimPrefix(strings.TrimPrefix(e.RelativeFile, "@raw:"), "@template:")
			if err = r.check(dest); err != nil {
				issues = append(issues, err)
			}
		}
	}
	return errors.Join(issues...)
}

func (r secretRepo) audit() error {
	path := filepath.Join(r.tree, "bin", "secrets", "audit.py")
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("install the ENG-CFG audit script: %w", err)
	}
	c := exec.Command("/usr/bin/python3", path)
	c.Dir = r.tree
	for _, k := range []string{"PATH", "HOME", "TMPDIR", "LANG"} {
		if v, ok := os.LookupEnv(k); ok {
			c.Env = append(c.Env, k+"="+v)
		}
	}
	c.Env = append(c.Env, "GIT_DIR="+r.dir, "GIT_WORK_TREE="+r.tree)
	c.Stdout = log.Writer()
	c.Stderr = log.ErrorWriter()
	if err := c.Run(); err != nil {
		return fmt.Errorf("dotfiles audit failed: %w", err)
	}
	return nil
}

func runSecretAdmin(cmd *cobra.Command, args []string) error {
	if manifest != "" || project != "" {
		return errors.New("use --root to select an editing checkout")
	}
	dir, tree, err := getDotfilesConfig()
	if err != nil {
		return err
	}
	if root != "" {
		tree, err = filepath.Abs(root)
		if err != nil {
			return err
		}
		dir = filepath.Join(tree, ".git")
	}
	repo := secretRepo{dir, tree}
	if cmd.Name() == "audit" {
		return repo.audit()
	}
	head, err := repo.git("symbolic-ref", "--short", "HEAD").Output()
	if err != nil {
		return errors.New("cannot determine active branch")
	}
	var name string
	if len(args) > 0 {
		name = args[0]
	} else {
		name, err = ui.Input("Bitwarden name (scope/app/field)", "")
		if err != nil {
			return err
		}
	}
	return secrets.EditRawMapping(tree, strings.TrimSpace(string(head)), cmd.Name(), name, dry, repo.check, ui.Confirm)
}

func init() {
	SecretsCmd.AddCommand(
		&cobra.Command{
			Use:     "audit",
			Short:   "Scan indexed files with Gitleaks and validate tracked manifests and ignore rules",
			Args:    cobra.NoArgs,
			RunE:    runSecretAdmin,
			Example: "  eng cfg secrets audit --root .",
		},
	)
	for _, action := range []string{"add", "remove"} {
		SecretsCmd.AddCommand(
			&cobra.Command{
				Use:   action + " [scope/app/field]",
				Short: action + " a single-value file mapping without changing Bitwarden",
				Long: `Edit the manifest for the active profile. Omit the name for a prompt.
Add maps an existing Bitwarden entry to .config/eng/dotfiles/scope/app/field.
Remove leaves local files and vault values intact. Use --root . in the editing clone.
Stage the manifest and audit before committing.`,
				Example: "  eng cfg secrets " + action + " shared/example/api_key --root . --dry-run",
				Args:    cobra.MaximumNArgs(1),
				RunE:    runSecretAdmin,
			},
		)
	}
}
