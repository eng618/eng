## eng dotfiles secrets init

Validate a hidden token and save in the OS keychain or use --file on headless hosts

```
eng dotfiles secrets init [flags]
```

### Options

```
      --file[=true|false]   Use ~/.config/eng/bws-token (0600)
  -h, --help[=true|false]   help for init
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

