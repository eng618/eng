## eng clean

Clean and reclaim host system storage across OS and developer tools

### Synopsis

Select system maintenance, developer caches, Docker pruning and macOS cleanup.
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
Sizes may overlap and pruning may free less.

```
eng clean [flags]
```

### Examples

```
  eng clean
  eng clean --scan
  eng clean --dry-run
  eng clean --dev-caches
  eng clean --dev-caches -y
  eng clean --only npx,go-build
  eng clean --only go-modules -y
  eng clean profile save daily --only npx,go-build
  eng clean --profile daily --dry-run
  eng clean --profile daily
```

### Options

```
      --all-images[=true|false]   Prune all unused Docker images regardless of age
      --asdf[=true|false]         Clean outdated asdf tool versions (default true)
      --brew[=true|false]         Clean Homebrew caches (default true)
      --cleanup-timeout int       Interactive selection timeout in seconds (0 disables the timeout)
      --dev-caches[=true|false]   Limit cleanup to routine developer caches
      --docker[=true|false]       Include Docker container & image cleanup (default true)
  -n, --dry-run[=true|false]      Preview operations without modifying the system
  -h, --help[=true|false]         help for clean
      --journal[=true|false]      Vacuum systemd journal logs (default true)
      --journal-size string       Target size for systemd journal vacuuming (default "500M")
      --older-than string         Filter age for unused Docker images (e.g. 168h) (default "168h")
      --only strings              Limit cleanup to comma-separated cache IDs
      --packages[=true|false]     Clean OS package manager caches (APT/DNF) (default true)
      --profile string            Limit cleanup to a named cache selection
      --scan[=true|false]         Show a read-only storage inventory
  -y, --yes[=true|false]          Approve defaults or the specified cache selection without prompting
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.
* [eng clean profile](eng_clean_profile.md)	 - Manage named developer cache selections

