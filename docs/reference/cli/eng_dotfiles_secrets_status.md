## eng dotfiles secrets status

Compare managed files with Bitwarden without writing

### Synopsis

Compare managed secrets without writes. Reports all conflicts and missing credentials. Use -v to include matches.

```
eng dotfiles secrets status [flags]
```

### Examples

```
  eng cfg secrets status -v
```

### Options

```
  -h, --help[=true|false]   help for status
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

