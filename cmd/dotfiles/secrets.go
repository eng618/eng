package dotfiles

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/eng618/eng/internal/cmdutil"
	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/secrets"
	"github.com/eng618/eng/internal/ui"
)

var (
	manifest, root, project            string
	dry, force, fileStore, interactive bool
)

var SecretsCmd = &cobra.Command{
	Use:   "secrets",
	Short: "Manage branch-specific Bitwarden secrets",
	Long: `Run init once, then sync pulls secrets automatically. Use list to inspect mappings,
status to preview updates and push to publish reviewed local changes.
Use doctor -v for per-key checks. Sync applies safe changes and reports unresolved conflicts.
Only project permissions restrict access. Branch names select files locally.`,
	Example: "  eng dotfiles secrets init\n  eng dotfiles secrets pull --dry-run\n  eng dotfiles secrets push shared/wakatime/api_key",
}

func init() {
	f := SecretsCmd.PersistentFlags()
	f.StringVar(&manifest, "manifest", "", "Use a single manifest instead of branch defaults")
	f.StringVar(&root, "root", "", "Override the destination worktree")
	f.StringVar(&project, "project-id", "", "Override the Bitwarden project")
	f.BoolVar(&dry, "dry-run", false, "Preview without writing")
	for _, a := range []struct{ name, help, alias string }{
		{"init", "Validate a hidden token and save in the OS keychain or use --file on headless hosts", ""},
		{"list", "Show mapped names and files offline", ""},
		{"status", "Compare managed files with Bitwarden without writing", ""},
		{"doctor", "Check branch mappings, authentication, remote values and local conflicts", ""},
		{"pull", "Refresh local files from Bitwarden, preserving local edits", "restore"},
		{"push", "Review and confirm an upload of local values to Bitwarden", "backup"},
	} {
		c := &cobra.Command{
			Use:   a.name,
			Short: a.help,
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				if cmd.Name() == "init" {
					return initialize()
				}
				name := ""
				if len(args) > 0 {
					name = args[0]
				}
				repo, work, err := getDotfilesConfig()
				if err != nil {
					return err
				}
				return manage(repo, work, cmd.Name(), name, false, cmdutil.IsVerbose(cmd))
			},
		}
		if a.alias != "" {
			c.Aliases = []string{a.alias}
		}
		switch a.name {
		case "init":
			c.Flags().BoolVar(&fileStore, "file", false, "Use ~/.config/eng/bws-token (0600)")
		case "doctor", "status":
			c.Long = "Compare managed secrets without writes. Reports all conflicts and missing credentials. Use -v to include matches."
			c.Example = "  eng cfg secrets " + a.name + " -v"
		case "pull":
			c.Long = `Apply independent updates, preserving local conflicts. Use --interactive to choose
whether to replace each conflict from Bitwarden. Keeping a local value never uploads it.
Unresolved conflicts return a nonzero exit code even if other values were applied.`
			c.Example = "  eng cfg secrets pull --dry-run\n  eng cfg secrets pull --interactive"
			c.Flags().BoolVarP(&interactive, "interactive", "i", false, "Ask before replacing each local conflict")

			c.Flags().BoolVar(&force, "force", false, "Replace all conflicting managed values and whole template files")
			c.MarkFlagsMutuallyExclusive("interactive", "force")
		case "push":
			c.Use += " [secret-name]"
			c.Args = cobra.MaximumNArgs(1)
		}
		SecretsCmd.AddCommand(c)
	}
}

func manage(repo, work, action, name string, automatic, verbose bool) error {
	if root != "" {
		work = root
	}
	paths := []string{manifest}
	if manifest == "" {
		dir := filepath.Join(work, "bin", "secrets")
		shared := filepath.Join(dir, "shared.manifest")
		if _, err := os.Stat(shared); automatic && os.IsNotExist(err) {
			return nil
		}
		out, err := exec.Command("git", "--git-dir="+repo, "symbolic-ref", "--short", "HEAD").Output()
		if err != nil {
			return errors.New("cannot determine live dotfiles branch")
		}
		paths = []string{shared}
		switch branch := strings.TrimSpace(string(out)); branch {
		case "main":
		case "work", "server":
			paths = append(paths, filepath.Join(dir, branch+".manifest"))
		default:
			return errors.New("unknown branch; use --manifest explicitly")
		}
	} else if root == "" {
		work = filepath.Dir(filepath.Dir(filepath.Dir(manifest)))
	}
	if action == "doctor" && manifest == "" && root == "" {
		if err := (secretRepo{repo, work}).doctor(paths); err != nil {
			return err
		}
	}
	if action != "list" && os.Getenv("BWS_ACCESS_TOKEN") == "" {
		token, err := config.DotfilesToken()
		if err != nil {
			return errors.New("run eng dotfiles secrets init")
		}
		if err = os.Setenv("BWS_ACCESS_TOKEN", token); err != nil {
			return err
		}
		defer os.Unsetenv("BWS_ACCESS_TOKEN")
	}
	var resolve func(string, string) (bool, error)
	if interactive && !automatic && !dry && action == "pull" {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return errors.New("interactive pull requires a terminal")
		}
		resolve = func(rel, name string) (bool, error) {
			return ui.Confirm(
				fmt.Sprintf(
					"%s — %s differs. Replace local with Bitwarden? No keeps local without uploading.",
					rel,
					name,
				),
				false,
			)
		}
	}
	return (secrets.Managed{Verbose: verbose, Resolve: resolve, Root: work, Project: project, Paths: paths, Action: action, Name: name, Dry: dry, Force: force, Confirm: func(q string) bool {
		ok, err := ui.Confirm(q, false)
		return err == nil && ok
	}}).Run()
}

func initialize() error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("expected hidden token input from a terminal")
	}
	token, err := ui.Password("Bitwarden machine access token")
	if err != nil || len(token) == 0 {
		return errors.New("expected hidden token input from a terminal")
	}
	cmd := exec.Command("bws", "project", "list")
	cmd.Env = append(os.Environ(), "BWS_ACCESS_TOKEN="+token)
	if cmd.Run() != nil {
		return errors.New("bitwarden authentication failed")
	}
	if dry {
		return nil
	}
	return config.SaveDotfilesToken(token, fileStore)
}
