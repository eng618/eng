## eng immich logs

View live Immich service or container logs

```
eng immich logs [flags]
```

### Options

```
  -f, --follow[=true|false]   Follow log stream (default true)
  -h, --help[=true|false]     help for logs
  -s, --service string        Filter to specific container (e.g. server, database, ml, redis)
  -n, --tail int              Number of lines to show from end of logs (default 50)
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng immich](eng_immich.md)	 - Manage Immich photo stack, database, backups, and lifecycle

