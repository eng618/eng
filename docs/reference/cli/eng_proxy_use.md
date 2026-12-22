## eng proxy use

Activate a proxy configuration

### Synopsis

Select and enable a proxy configuration interactively or by name/index.

```
eng proxy use [name|index] [flags]
```

### Options

```
  -h, --help[=true|false]    help for use
      --index int            Proxy index to enable (default -1)
      --quiet[=true|false]   Suppress status output after enabling
      --title string         Proxy title to enable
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

