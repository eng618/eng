## eng dotfiles secrets remove

remove a single-value file mapping without changing Bitwarden

### Synopsis

Edit the manifest for the active profile. Omit the name for a prompt.
Add maps an existing Bitwarden entry to .config/eng/dotfiles/scope/app/field.
Remove leaves local files and vault values intact. Use --root . in the editing clone.
Stage the manifest and audit before committing.

```
eng dotfiles secrets remove [scope/app/field] [flags]
```

### Examples

```
  eng cfg secrets remove shared/example/api_key --root . --dry-run
```

### Options

```
  -h, --help[=true|false]   help for remove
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

