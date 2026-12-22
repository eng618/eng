## eng project sync

Sync all project repositories (fetch + pull)

### Synopsis

This command synchronizes all repositories in configured projects by:
  1. Fetching updates from remote (git fetch --all --prune)
  2. Pulling changes for the current branch (git pull)

Repositories with uncommitted changes will have fetch performed but pull will be skipped.

Example:
  eng project sync                  # Sync all projects
  eng project sync -p MyProject     # Sync only the specified project
  eng project sync --dry-run        # Preview what would be synced
  eng project sync --force          # Force tag updates from the start
  eng project sync --yes            # Automatically overwrite local tags on conflict

```
eng project sync [flags]
```

### Options

```
  -h, --help[=true|false]   help for sync
  -y, --yes[=true|false]    Retry tag conflicts with forced tag updates without prompting
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --dry-run[=true|false]    Perform a dry run without making actual changes
      --force[=true|false]      Force tag updates from the start without prompting
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -p, --project string          Filter operations to a specific project
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng project](eng_project.md)	 - Manage project-based repository collections

