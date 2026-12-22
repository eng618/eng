## eng compose logs

View logs from a Compose stack

```
eng compose logs <stack> [flags]
```

### Options

```
  -f, --follow[=true|false]   Follow log output
  -h, --help[=true|false]     help for logs
      --tail string           Number of lines to show from the end of the logs (default "100")
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng compose](eng_compose.md)	 - Manage Docker Compose swarms and services

