## eng dotfiles checkout

checkout files in your local bare repository

### Synopsis

This command checks out files from the dotfiles repository, optionally discarding local changes with the force flag.

```
eng dotfiles checkout [flags]
```

### Options

```
  -a, --all[=true|false]     checkout all files from the index/HEAD
  -f, --force[=true|false]   force checkout, discarding any local changes
  -h, --help[=true|false]    help for checkout
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng dotfiles](eng_dotfiles.md)	 - Manage dotfiles

