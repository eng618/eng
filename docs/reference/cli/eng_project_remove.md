## eng project remove

Remove a project or repository from configuration

### Synopsis

This command removes a project or a repository from a project's configuration.

Note: This only removes the entry from your configuration. 
It does NOT delete any files from disk.

Example:
  eng project remove                  # Interactive removal
  eng project remove -p MyProject     # Remove from the specified project

```
eng project remove [flags]
```

### Options

```
  -h, --help[=true|false]   help for remove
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

