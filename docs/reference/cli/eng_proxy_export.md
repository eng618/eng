## eng proxy export

Export proxy settings as environment variables for current shell

### Synopsis

Generates shell export/unset statements for eval: eval $(eng proxy export)

```
eng proxy export [flags]
```

### Options

```
  -h, --help[=true|false]   help for export
```

### Options inherited from parent commands

```
      --compact[=true|false]         Show compact status output (default true)
      --config string                config file (default is $HOME/.eng.yaml)
      --env[=true|false]             Include environment variables in status output
      --lowercase-env[=true|false]   Include lowercase environment vars in compact mode
      --no-color[=true|false]        disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]         verbose output
```

### SEE ALSO

* [eng proxy](eng_proxy.md)	 - Show or configure system proxies

