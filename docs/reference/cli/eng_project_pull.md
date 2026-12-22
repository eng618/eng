## eng project pull

Pull updates for all project repositories

### Synopsis

This command pulls the latest changes from remote for all repositories in configured projects.

Note: Repositories with uncommitted changes will be skipped.

Example:
  eng project pull                  # Pull all projects
  eng project pull -p MyProject     # Pull only the specified project
  eng project pull --dry-run        # Preview what would be pulled
  eng project pull --force          # Force tag updates from the start
  eng project pull --yes            # Automatically overwrite local tags on conflict

```
eng project pull [flags]
```

### Options

```
  -h, --help[=true|false]   help for pull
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

