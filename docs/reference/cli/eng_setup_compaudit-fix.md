## eng setup compaudit-fix

Fix insecure directories reported by compaudit

### Synopsis

Runs 'compaudit' and applies 'chmod g-w,o-w' to any directories reported as insecure. This uses an interactive zsh so zsh functions like compaudit (from oh-my-zsh) are available.

```
eng setup compaudit-fix [flags]
```

### Options

```
  -h, --help[=true|false]   help for compaudit-fix
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng setup](eng_setup.md)	 - Setup development tools

