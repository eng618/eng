## eng proxy remove

Remove a proxy configuration

### Synopsis

Deletes a stored proxy configuration profile.

```
eng proxy remove [name|index] [flags]
```

### Options

```
  -h, --help[=true|false]   help for remove
      --index int           Proxy index to remove (default -1)
      --title string        Proxy title to remove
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

