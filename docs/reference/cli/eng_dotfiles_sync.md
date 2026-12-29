## eng dotfiles sync

sync your local bare repository

### Synopsis

This command fetches and pulls in remote changes, then pulls managed Bitwarden secrets. Use --no-secrets for Git only.

```
eng dotfiles sync [flags]
```

### Options

```
  -h, --help[=true|false]         help for sync
      --no-secrets[=true|false]   Skip Bitwarden refresh
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng dotfiles](eng_dotfiles.md)	 - Manage dotfiles

