## eng dotfiles secrets pull

Refresh local files from Bitwarden, preserving local edits

```
eng dotfiles secrets pull [flags]
```

### Options

```
      --force[=true|false]   Replace locally changed managed fields
  -h, --help[=true|false]    help for pull
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --dry-run[=true|false]    Preview without writing
      --manifest string         Use a single manifest instead of branch defaults
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
      --project-id string       Override the Bitwarden project
      --root string             Override the destination worktree
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng dotfiles secrets](eng_dotfiles_secrets.md)	 - Manage branch-specific Bitwarden secrets

