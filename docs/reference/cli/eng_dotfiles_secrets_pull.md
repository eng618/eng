## eng dotfiles secrets pull

Refresh local files from Bitwarden, preserving local edits

### Synopsis

Apply independent updates, preserving local conflicts. Use --interactive to choose
whether to replace each conflict from Bitwarden. Keeping a local value never uploads it.
Unresolved conflicts return a nonzero exit code even if other values were applied.

```
eng dotfiles secrets pull [flags]
```

### Examples

```
  eng cfg secrets pull --dry-run
  eng cfg secrets pull --interactive
```

### Options

```
      --force[=true|false]         Replace all conflicting managed values and whole template files
  -h, --help[=true|false]          help for pull
  -i, --interactive[=true|false]   Ask before replacing each local conflict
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

