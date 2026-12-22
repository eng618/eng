# Command Reference

Complete documentation for all `eng` CLI commands and their options.

## Table of Contents

- [Git Repository Management](#git-repository-management)
- [Docker Compose Swarms](#docker-compose-swarms)
- [Project Management](#project-management)
- [Dotfiles Management](#dotfiles-management)
- [ASDF Tool Version Management](#asdf-tool-version-management)
- [Workstation Setup](#workstation-setup)
- [File Utilities](#file-utilities)
- [Codemod Tools](#codemod-tools)
- [Tailscale](#tailscale)
- [GitLab Integration](#gitlab-integration)
- [Version](#version)
- [Config](#config)
- [Session Logs](#session-logs)

---

## Git Repository Management

Manage multiple git repositories in your development folder with a comprehensive set of commands. All commands support the `--current` flag to operate on the current directory instead of the configured development path.

### Setup

```sh
# Configure your development folder path
eng config git-dev-path /path/to/your/dev/folder
```

### Repository Operations

| Command                                     | Description                                           |
| ------------------------------------------- | ----------------------------------------------------- |
| `eng git sync-all [--current] [--dry-run]`  | Fetch and pull with rebase across all repositories    |
| `eng git fetch-all [--current] [--dry-run]` | Fetch latest changes from remote for all repositories |
| `eng git pull-all [--current] [--dry-run]`  | Pull latest changes with rebase for all repositories  |
| `eng git push-all [--current] [--dry-run]`  | Push local changes to remote for all repositories     |
| `eng git status-all [--current]`            | Show git status for all repositories                  |
| `eng git list [--current]`                  | List all git repositories found                       |
| `eng git branch-all [--current]`            | Show current branch for all repositories              |
| `eng git stash-all [--current] [--dry-run]` | Stash changes in all repositories                     |
| `eng git clean-all [--current] [--dry-run]` | Clean untracked files in all repositories             |

### Flags

- `--current` — Use current working directory instead of configured development path
- `--dry-run` — Show what would be done without making changes (where applicable)

---

## Docker Compose Swarms

Manage multi-service Docker Compose stacks with lifecycle commands, inter-stack networking (`eng-shared-net`), environment overrides, and status reporting.

**Aliases:** `eng swarm`, `eng stack`

### Commands

| Command                                                  | Description                                                                                                 |
| -------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `eng compose list` / `ls`                                | List all discovered compose stacks under `$HOME/bin/containers`                                             |
| `eng compose add [name] [path]`                          | Register a named stack at a local path (wizard prompts when args omitted)                                   |
| `eng compose remove [name]` / `rm`                       | Remove a registered stack (picker prompts when name omitted)                                                |
| `eng compose up [stack...] [-e env] [-a] [-d] [--build]` | Spin up target stack(s) (e.g. `media`, `arrsenal`, `immich`)                                                |
| `eng compose down [stack...] [-a] [-v]`                  | Spin down target stack(s) and optionally remove volumes                                                     |
| `eng compose pull [stack...] [-a]`                       | Pull latest images for target stack(s)                                                                      |
| `eng compose status [stack...] [--json] [-a] [-d] [-p]`  | Show live stack status formatted with Lip Gloss tables; use `-d` for details, `-p` for interactive viewport |
| `eng compose logs <stack> [-f] [--tail lines]`           | Tail log output for a specific compose stack                                                                |

### Config

```sh
# Override container stacks root directory (default: $HOME/bin/containers)
eng config containers-path /path/to/containers
```

---

## Project Management

Manage project-based repository collections. A project is a logical grouping of related repositories (e.g., microservices, shared infrastructure).

### Setup

```sh
# Configure your development folder path (required)
eng config git-dev-path /path/to/your/dev/folder
```

### Project Structure

Projects are stored in your development folder with each project having its own subdirectory:

```text
~/Development/
  MyProject/
    api/
    web/
    shared/
  Infrastructure/
    core/
    auth/
```

### Commands

| Command              | Description                                              |
| -------------------- | -------------------------------------------------------- |
| `eng project --info` | Show current project configuration                       |
| `eng project list`   | List configured projects and their repositories          |
| `eng project add`    | Add a new project or repository to configuration         |
| `eng project remove` | Remove a project or repository from configuration        |
| `eng project setup`  | Setup project directories and clone missing repositories |
| `eng project fetch`  | Fetch updates for all project repositories               |
| `eng project pull`   | Pull updates for all project repositories                |
| `eng project sync`   | Sync all project repositories (fetch + pull)             |

### Flags

- `--project <name>` / `-p` — Filter operations to a specific project
- `--dry-run` — Show what would be done without making changes

---

## Dashboard

The `eng dashboard` provides an interactive, terminal-based Command Center for monitoring and managing your projects and their repositories.

> [!NOTE]
> **Minimum Terminal Dimensions**: The dashboard requires a terminal size of at least 50 columns wide and 10 lines high. If your window is resized below these dimensions, the interface displays an explicit instruction screen ("Expand your window to view the dashboard.") until the window is expanded.

### Usage

```sh
eng dashboard
```

### Keybindings

- **Navigation**:
  - `Tab`, `Enter`, or `l`: Focus the right pane to select individual repositories within a project (or switch tabs in Compact mode).
  - `1` / `2`: Jump directly to Projects / Repos tabs.
  - `/`: Filter projects (type to filter, `Esc` clears). Filter input captures all keys; `Ctrl+C` still quits.
  - `Esc` or `h`: Focus the left pane to navigate projects, or close the help overlay.
  - `j` / `k` (or `Up`/`Down`): Navigate through the lists.
  - `q`: Quit (disabled mid-action to avoid orphaning background work; `Ctrl+C` force-quits). `q`/`Esc`/`?` close the help overlay instead of quitting.
- **Actions** (context-aware: right pane = single repo, left pane = whole project):
  - `f` - Fetch: Runs `git fetch --all --prune`
  - `p` - Pull: Runs `git pull`
  - `s` - Sync: Runs stash, pull rebase, and stash pop.
  - `c` - Clone: Clones a missing repository.
  - `o` - Open: Opens the selected project or repository in Finder/File Explorer.
  - `e` - Edit: Opens the selected project or repository in your configured text editor.
  - `E` - Edit Picker: Prompts to select an editor from available graphical/CLI options to open the target directory.
  - `t` - Terminal: Opens a new terminal window/tab (supporting Ghostty, iTerm, and Terminal app) in the target directory.
  - `r` - Refresh: Manually refreshes repository statuses for the selected project (retries errors).
  - `a` - Add: Launches interactive prompt to add new projects or repositories.
  - `?` - Help: Opens the keyboard shortcut overlay (`Esc`/`?`/`q` to close).

_Context-aware Execution:_ Actions triggered from the left pane affect all repositories within that project sequentially (or opens the full project folder for the `e`, `E`, `t`, and `o` actions). Pressing `a` on the left pane prompts to select/create a project; pressing `a` on the right pane pre-selects the current project and adds a repository directly to it.

_Batch progress:_ multi-repo actions show a fixed-size Docker-like modal with one row per repository (`○` queued, spinner running, `✓` done / `Up to date`, `−` skipped, `✗` error) plus an overall `n/m` bar and a single-line output tail. The box never resizes with repo-name length.

### Status & Branch Tracking

#### Responsive Layouts

The dashboard adaptively updates its layout based on the terminal window's dimensions:

- **Full Table Dashboard (Wide & Tall Screens, `Width >= 60`, `Height >= 14`, Right Pane `>= 75`)**: Renders a split-pane interface with a structured multi-column table displaying repository name, branch, status, ahead/behind counts, and relative updated time (`just now`, `2m ago`).
- **Full Stacked Dashboard (Standard Split-Pane, `Width >= 60`, `Height >= 14`)**: Renders a split-pane layout with multi-line stacked repository cards.
- **Compact Dashboard (Compact Screens, `50 <= Width < 60` or `10 <= Height < 14`)**: Renders a single active pane with tab switcher (`1: Projects` | `2: Repos`) to maximize visible content without truncating items or hiding them behind footers.
- **Instruction Fallback Screen (`Width < 50` or `Height < 10`)**: Displays a clear warning modal asking the user to expand their terminal window to view the dashboard.

The dashboard provides rich repository status detection, using fast Git CLI commands to track local and remote repository states:

- **Branch Information**:
  - Displays the active branch name.
  - Shows ahead (`↑`) and behind (`↓`) commit counts relative to the remote tracking branch.
  - Highlights unpublished branches (with an `(unpublished)` suffix).
  - Highlights detached HEAD states (e.g., `(detached HEAD at abc1234)`).
- **Working Tree Status**:
  - Shows staged/unstaged modifications and untracked file counts (e.g., `3 modified, 1 staged, 5 untracked`).
  - A working tree is only flagged as dirty when there are modified tracked files or conflicts, avoiding false positives from untracked files.
- **Ongoing Operations**:
  - Alerts you when a `rebase`, `merge`, `cherry-pick`, or `bisect` operation is in progress.
- **Merge Conflicts**:
  - Flags active merge conflicts with a high-visibility warning.

---

## Dotfiles Management

Manage your dotfiles with a bare git repository approach. This allows you to version control your home directory configuration files without the overhead of a traditional git repository.

### Install

```sh
# First-time setup: Install dotfiles from your repository
eng dotfiles install
```

This command will:

- Check and install prerequisites (Homebrew, Git, Bash)
- Verify you have a valid SSH key at `~/.ssh/github`
- Prompt for and save your dotfiles repository URL and branch
- Clone your repository as a bare repository using go-git (default: `~/.eng-cfg`)
- Backup any conflicting files to a timestamped directory
- Checkout dotfiles to your home directory
- Initialize git submodules
- Configure git to hide untracked files

### System Setup Integration

```sh
# Set up dotfiles as part of new system setup
eng setup dotfiles
```

This checks prerequisites, runs dotfiles installation, and then attempts `eng dotfiles secrets restore`
automatically when a manifest is present and `BWS_ACCESS_TOKEN` is set.

### Configuration

```sh
# Configure dotfiles settings
eng config dotfiles-repo-url          # Set repository URL
eng config dotfiles-branch            # Set branch (main/work/server)
eng config dotfiles-bare-repo-path    # Set bare repo location
eng config dotfiles-repo              # Set dotfiles repo path
eng config dotfiles-target-repo-path [path]  # Show or pin the copy-changes destination repo
```

### Commands

- `eng dotfiles --info` — Show current dotfiles config
- `eng dotfiles install` — First-time dotfiles installation
- `eng dotfiles sync` — Fetch and pull latest dotfiles
- `eng dotfiles fetch` — Fetch latest dotfiles without merging
- `eng dotfiles checkout` — Checkout files from the bare repository
- `eng dotfiles copy-changes [--repo <path>]` — Copy modified dotfiles to local git repo
- `eng dotfiles status` — Check the status of your dotfiles repository
- `eng dotfiles secrets backup` — Backup manifest-managed env values into `bws`
- `eng dotfiles secrets restore` — Restore env files from templates and `bws`
- `eng dotfiles secrets doctor` — Validate templates and secrets for all manifest entries

### Copying changes back

`eng dotfiles copy-changes` copies modified files from the worktree into the
destination git repository (preserving relative paths) and optionally resets
the worktree copies. The destination resolves as: `--repo` flag, explicit
config (`eng config dotfiles-target-repo-path`), then dev-folder heuristics —
so repositories living outside the dev folder just need the explicit path set
once. When nothing resolves to a git repository, the command offers to locate
one interactively and persists the choice.

### Dotfiles Secrets

The `eng dotfiles secrets` commands use a tracked manifest, by default at `$HOME/bin/secrets/server.manifest`,
to back up and restore managed env files from Bitwarden Secrets Manager.

The project UUID is resolved in this order:

- `--project-id`
- `BWS_PROJECT_ID`
- `# Project UUID:` in the manifest

Common usage:

```sh
eng dotfiles secrets backup
eng dotfiles secrets restore
eng dotfiles secrets doctor
```

Flags:

- `--manifest <path>` — Override the manifest path
- `--root <path>` — Override the root used for manifest-relative file paths
- `--project-id <uuid>` — Override the Bitwarden Secrets Manager project ID

### Using the `cfg` Alias

After installation, you can also use the `cfg` alias (if configured in your dotfiles):

```sh
cfg status              # Check dotfiles status
cfg add ~/.vimrc        # Stage a file
cfg commit -m "Update"  # Commit changes
cfg push                # Push changes
cfg pull                # Pull changes
```

---

## ASDF Tool Version Management

Manage `asdf` version manager plugins, check project version requirements, update tool versions, and prune outdated tool installs.

### Commands

| Command                  | Description                                                                                                                |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------- |
| `eng asdf update-latest` | Update `.tool-versions` to latest available tool releases (defaults to user-level global config at `$HOME/.tool-versions`) |
| `eng asdf prune`         | Prune outdated, unused `asdf` tool versions                                                                                |
| `eng asdf check`         | Check if current project requirements in `.tool-versions` are installed                                                    |
| `eng asdf status`        | Display status of all installed `asdf` plugins and versions                                                                |

### `update-latest` Flags

- `-c, --config <path>` — Path to specific `.tool-versions` file (defaults to the user level global config at `$HOME/.tool-versions`)
- `-i, --install` — Automatically run `asdf install` after updating `.tool-versions`
- `-y, --yes` — Skip interactive prompts and apply all tool upgrades

---

## Workstation Setup

Workstation setup for macOS and Linux, including developer setup automation.

### Setup Commands

- `eng setup` — Run all setup steps (Oh My Zsh, ASDF, dotfiles, software installation, GPG keys, and secrets restore when configured)
- `eng setup asdf` — Setup asdf plugins from `$HOME/.tool-versions`
- `eng setup dotfiles` — Setup dotfiles (checks prerequisites, runs install, and restores secrets when configured)
- `eng setup oh-my-zsh` — Install Oh My Zsh
- `eng setup compauditFix` — Fix insecure directories reported by compaudit
- `eng ssh setup` — Setup SSH keys for GitHub access
- `eng gpg setup` — Setup GPG keys for signing commits and encryption
- `eng gpg renew` — Interactively extend GPG primary key & subkey expiration, re-export, publish to keyserver, and update GitHub (aliases: `update`, `extend`)
- `eng gpg sync` — Sync updated public key and expiration dates from keyservers/GitHub on secondary devices (aliases: `pull`, `fetch`, `refresh`)

#### Setup Flags

| Flag                  | Description                                                         |
| --------------------- | ------------------------------------------------------------------- |
| `-i`, `--interactive` | Prompt before each step — choose to continue, skip, or exit cleanly |

### System Utilities

| Command                  | Description                                                                         |
| ------------------------ | ----------------------------------------------------------------------------------- |
| `eng gpg renew`          | Extend GPG key & subkey expiry (aliases: `update`, `extend`)                        |
| `eng gpg sync`           | Sync updated public key from keyserver/GitHub (aliases: `pull`, `fetch`, `refresh`) |
| `eng kill port <port>`   | Kill process on a port                                                              |
| `eng kill process [pid]` | Kill a process by PID or interactively                                              |
| `eng update`             | Update system packages, cleanup, brew, asdf, and IDE                                |
| `eng update brew`        | Update Homebrew packages only                                                       |
| `eng update ide`         | Update or install Antigravity IDE (aliases: `agy-ide`, `antigravity-ide`)           |
| `eng proxy`              | Manage proxy settings                                                               |
| `eng clean`              | Clean host storage (docker, journals, caches)                                       |
| `eng sysinfo`            | Show system diagnostics: CPU, memory, disk, network (table, json, yaml)             |

### Workstation maintenance

Use `eng clean --scan` to compare cache sizes with report-only storage such as
Swift toolchains, simulator devices, Xcode archives and application caches.
`eng clean --dry-run` lists available operations. Both skip prompts and cleanup.
Stored sizes count file lengths and can overlap. Docker reports engine-wide
estimates, which can exceed what the selected age filter frees. Pruning has
an unknown yield until it runs. The summary uses measured size changes where
available and Docker's own reclaimed totals.

Run `eng clean` to review selections. A timeout cancels the prompt. Plain
`eng clean -y` keeps the existing system, Homebrew, asdf and Docker defaults.
Use either cache selection mode to exclude those defaults.

- `eng clean --dev-caches` selects routine maintenance. It clears npx, Go build
  and test data, and golangci-lint caches, then prunes unused or stale packages
  with Dart, Bun, pnpm and uv. Add `-y` to skip the prompt.
- `eng clean --only npx,go-build` limits the list to named caches. Routine IDs
  are `npx`, `go-build`, `golangci-lint`, `dart`, `bun`, `pnpm` and `uv`.
  Additional IDs are `npm`, `go-modules`, `pip` and `xcode-derived-data` (macOS).
  These can require fresh downloads or rebuilds. For example,
  `eng clean --only go-modules -y` removes the downloaded Go module cache.

Unsupported tools are reported during discovery. Review the summary after a
failure. Independent operations continue and the command exits unsuccessfully.

### sysinfo Flags

- `--output <format>` / `-o` — Output format: table, json, or yaml (default: table)
- `--timeout <duration>` — Overall timeout for diagnostics collection (default: 8s)

### killProcess Flags

- `--interactive` / `-i` — List processes for selection
- `--filter <name>` / `-f` — Filter processes by command name
- `--signal <signal>` / `-s` — Signal to send (default: 9/SIGKILL)

---

## File Utilities

File management utilities for finding and cleaning up files.

### Commands

| Command                                     | Description                               |
| ------------------------------------------- | ----------------------------------------- |
| `eng files findAndDelete [directory]`       | Find and delete files by type             |
| `eng files findNonMovieFolders [--dry-run]` | Find/delete non-movie folders             |
| `eng files shred [paths...]`                | Securely delete files/dirs by overwriting |

### findAndDelete Flags

- `--list-extensions` / `-l` — List all file extensions in directory
- `--filename <name>` / `-f` — Match specific filename (e.g., `package.json`)
- `--ext <extension>` / `-e` — Match file extension (e.g., `.json`)
- `--glob <pattern>` / `-g` — Match glob pattern (e.g., `*.bak`)

### shred Flags

- `--passes <n>` / `-p` — Number of overwrite passes (default: 3, 0 = method default)
- `--recursive` / `-r` — **Required** for directories (like `rm -r`)
- `--force` / `-f` — Skip confirmation prompt
- `--dry-run` / `-n` — Preview what would be shredded
- `--method <method>` / `-m` — Overwrite method: `auto`, `random`, `zero`, `dod`, `gutmann` (default: `auto`)
- `--use-system` — Use system `shred` on Linux (default: true)
- `--verify` — Verify overwrites by reading back
- `--follow-symlinks` — Follow symlinks and shred targets

### shred Methods

| Method    | Passes | Description                                |
| --------- | ------ | ------------------------------------------ |
| `auto`    | 3      | Platform-optimized default (random)        |
| `random`  | 3      | Cryptographically random bytes             |
| `zero`    | 1      | All zeros (fast)                           |
| `dod`     | 3      | DoD 5220.22-M (random, complement, random) |
| `gutmann` | 35     | Full 35-pass Gutmann method                |

### shred Examples

```sh
# Shred a single file (default 3-pass random)
eng files shred sensitive.txt

# Shred directory recursively
eng files shred -r secrets/

# DoD 5220.22-M 3-pass method
eng files shred -m dod credentials.json

# Gutmann 35-pass for maximum security
eng files shred -m gutmann -p 35 classified.dat

# Preview without deleting
eng files shred --dry-run -r /path/to/data

# Force (no confirmation) for scripts
eng files shred -f -r /tmp/sensitive-data
```

---

## Codemod Tools

Project automation and setup helpers for various development environments.

### Commands

| Command                         | Description                                                                |
| ------------------------------- | -------------------------------------------------------------------------- |
| `eng codemod lint-setup`        | Setup lint/format (eslint, prettier, husky, lint-staged) in JS/TS projects |
| `eng codemod oxc-setup`         | Setup Oxlint + Oxfmt via @gv-tech/oxc-config (migrate off eslint/prettier) |
| `eng codemod prettier [path]`   | Format code with prettier using @eng618/prettier-config                    |
| `eng codemod copilot [--force]` | Create base custom Copilot instructions file                               |

### copilot Command Details

Creates a `.github/copilot-instructions.md` file with:

- Validates you're in a Git repository (use `--force` to bypass)
- Creates `.github/` directory if it doesn't exist
- Won't overwrite existing files
- Includes comprehensive template with code quality guidelines

---

## Tailscale

Helpers for managing the Tailscale VPN service.

| Command              | Description                                                  |
| -------------------- | ------------------------------------------------------------ |
| `eng tailscale up`   | Bring up the Tailscale service (runs `sudo tailscale up`)    |
| `eng tailscale down` | Take down the Tailscale service (runs `sudo tailscale down`) |

**Alias:** `eng ts up`, `eng ts down`

---

## GitLab Integration

Commands that integrate with GitLab using the `glab` CLI.

### MR Rules

Apply Merge Request rules to a project using a JSON rules file:

```sh
# Example rules.json (see also gitlab-rules.example.json)
cat > rules.json <<'JSON'
{
  "schemaVersion": "1",
  "mergeMethod": "ff",
  "deleteSourceBranch": true,
  "requireSquash": true,
  "pipelinesMustSucceed": true,
  "allowSkippedAsSuccess": true,
  "allThreadsMustResolve": true
}
JSON

# Apply to current repo's GitLab project (auto-detect host/project)
eng gitlab mr-rules apply --rules rules.json

# Explicit host/project
eng gitlab mr-rules apply --rules rules.json --host gitlab.com --project group/sub/repo

# Dry run
eng gitlab mr-rules apply --rules rules.json --dry-run
```

Generate rules interactively:

```sh
# Prompt for each option and write to a file
eng gitlab mr-rules init --output gitlab-rules.json

# Use defaults without prompting
eng gitlab mr-rules init --yes --output gitlab-rules.json
```

### Authentication

Authentication options:

- Set `GITLAB_TOKEN` in your environment; or
- Store a token in Bitwarden and reference it via config `gitlab.tokenItem` or `--token-item <itemName>`.
  The CLI will unlock Bitwarden (prompting if needed), read the token from the item's password or a field named `token`, and export it for the `glab` call.

Config keys (optional):

- `gitlab.host` — default host (e.g., `gitlab.com`)
- `gitlab.project` — default project path (e.g., `group/sub/repo`)
- `gitlab.tokenItem` — Bitwarden item name holding token

### Auth Commands

```sh
# Save a token into Bitwarden and set defaults
printf "%s" "$GITLAB_TOKEN" | eng gitlab auth set \
  --stdin \
  --token-item "eng/gitlab-token" \
  --host gitlab.com \
  --project group/sub/repo

# Or later, just set the defaults without re-saving a token
eng gitlab auth set --host gitlab.com --project group/sub/repo --token-item "eng/gitlab-token"

# Show effective defaults and token source (no secrets)
eng gitlab auth show

# Validate token and project access (no writes)
eng gitlab auth doctor

# Force-check a specific host/project and run quietly
eng gitlab auth doctor --host gitlab.example.com --project group/sub/repo --quiet
```

---

## Version

| Command                | Description                                 |
| ---------------------- | ------------------------------------------- |
| `eng version`          | Show version, build info, check for updates |
| `eng version --update` | Auto-update via Homebrew or install script  |

---

## Config

Manage CLI configuration stored at `$HOME/.eng.yaml`.

On true first run (fresh config, interactive terminal), `eng` offers a quick
setup wizard (email, dev folder, defaults) before running your command. It never
fires for `config`/`doctor`/`version`/`logs`/`setup`/`gpg`/`ssh`/`proxy`/`update`/`clean`/`kill`/help/completion, in pipes
or CI, or when `ENG_NO_ONBOARDING` is set. Declining just continues — later
errors point at `eng config edit --interactive`.

| Command                                       | Description                                   |
| --------------------------------------------- | --------------------------------------------- |
| `eng config`                                  | Show current config                           |
| `eng config edit`                             | Edit config file                              |
| `eng config git-dev-path`                     | Set development folder path for git commands  |
| `eng config dotfiles-repo-url`                | Set dotfiles repository URL                   |
| `eng config dotfiles-branch`                  | Set dotfiles branch                           |
| `eng config dotfiles-bare-repo-path`          | Set bare repo location                        |
| `eng config dotfiles-target-repo-path [path]` | Show or pin the copy-changes destination repo |
| `eng config dotfiles-repo`                    | Set dotfiles repo path                        |
| `eng config email`                            | Set email address                             |
| `eng config ide-url`                          | Set Antigravity IDE download URL              |
| `eng config verbose`                          | Set verbose output default                    |

---

## Session Logs

Verbose commands (`eng git sync-all/fetch-all/pull-all/push-all`, `eng project fetch/pull/sync`,
`eng update`) show a clean summary in the terminal and capture full detail to a
timestamped log file (kept under the OS cache dir, latest 20 runs; override with `ENG_LOG_DIR`).
Each run ends with a `Full log: <path>` pointer.

| Command                      | Description                                             |
| ---------------------------- | ------------------------------------------------------- |
| `eng logs` / `eng logs list` | List recent session logs, newest first                  |
| `eng logs show [name]`       | Show a session log (latest by default; prefix matching) |
| `eng logs show --tail N`     | Show only the last N lines                              |
| `eng logs show -f`           | Stream new lines until interrupted                      |
| `eng logs clean`             | Delete all session logs                                 |

```sh
eng git sync-all        # summary in terminal, details in log file
eng logs show           # inspect the latest run
eng logs show git-sync-all --tail 50
```

---

## Global Flags

These flags are available for all commands:

- `--config string` — Config file (default is `$HOME/.eng.yaml`)
- `-v, --verbose` — Verbose output
- `-h, --help` — Help for any command
