## eng git sync-all

Sync all git repositories in development folder

### Synopsis

This command fetches and pulls with rebase for all git repositories found in your development folder.

Use --force to overwrite local tags when remotes move them
(fetch --force then pull).

```
eng git sync-all [flags]
```

### Options

```
      --dry-run[=true|false]   Perform a dry run without making actual changes
      --force[=true|false]     Force overwrite local tags (fetch --force then pull)
  -h, --help[=true|false]      help for sync-all
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
  -c, --current[=true|false]    Use current working directory instead of configured development path
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng git](eng_git.md)	 - Manage multiple git repositories

