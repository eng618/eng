## eng project list

List configured projects and their repositories

### Synopsis

This command displays all configured projects and their repositories.

Use the --verbose flag to see detailed information including:
  - Repository URLs
  - Clone status (✓ cloned / ✗ missing)
  - Local paths

Example:
  eng project list               # Show projects summary
  eng project list -v            # Show detailed repository information
  eng project list -p MyProject  # Show only the specified project

```
eng project list [flags]
```

### Options

```
  -h, --help[=true|false]   help for list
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

