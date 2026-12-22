## eng proxy toggle

Toggle proxies on or off

### Synopsis

Toggles proxies on or off. When toggling on, select an existing proxy or create a new one.

```
eng proxy toggle [flags]
```

### Options

```
  -h, --help[=true|false]    help for toggle
      --index int            Enable proxy by index (default -1)
      --off[=true|false]     Toggle off (disable all proxies)
      --on[=true|false]      Toggle on (enable a proxy)
      --quiet[=true|false]   Suppress status output after toggling
      --title string         Enable proxy by title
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

