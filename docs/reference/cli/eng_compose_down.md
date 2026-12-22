## eng compose down

Spin down one or more Compose stacks

```
eng compose down [stack...] [flags]
```

### Options

```
  -a, --all[=true|false]       Spin down all discovered stacks
  -h, --help[=true|false]      help for down
  -V, --volumes[=true|false]   Remove named volumes declared in compose file
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng compose](eng_compose.md)	 - Manage Docker Compose swarms and services

