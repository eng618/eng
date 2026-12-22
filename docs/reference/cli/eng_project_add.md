## eng project add

Add a new project or repository to configuration

### Synopsis

This command interactively adds a new project or adds a repository to an existing project.

You will be prompted for:
  - Project name (new or existing)
  - Repository URL (SSH or HTTPS)
  - Optional custom directory name

Example:
  eng project add                  # Interactive add
  eng project add -p MyProject     # Add a repo to the specified project

```
eng project add [flags]
```

### Options

```
  -h, --help[=true|false]   help for add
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

