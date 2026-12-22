## eng compose up

Spin up one or more Compose stacks

```
eng compose up [stack...] [flags]
```

### Options

```
  -a, --all[=true|false]      Spin up all discovered stacks
      --build[=true|false]    Build images before starting containers
  -d, --detach[=true|false]   Run containers in background (default true)
  -e, --env string            Target environment (e.g. dev, staging, prod) (default "prod")
  -h, --help[=true|false]     help for up
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng compose](eng_compose.md)	 - Manage Docker Compose swarms and services

