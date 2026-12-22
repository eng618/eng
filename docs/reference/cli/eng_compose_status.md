## eng compose status

Show status of Compose stacks and services

```
eng compose status [stack...] [flags]
```

### Options

```
  -a, --all[=true|false]       Include all stacks
  -d, --details[=true|false]   Show detailed container inspection
  -h, --help[=true|false]      help for status
      --json[=true|false]      Output status in JSON format
  -p, --pager[=true|false]     Open status table inside an interactive scrollable viewport
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng compose](eng_compose.md)	 - Manage Docker Compose swarms and services

