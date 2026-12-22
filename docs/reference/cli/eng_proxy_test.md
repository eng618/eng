## eng proxy test

Test HTTP connection through a proxy

### Synopsis

Sends a test HTTP request through the specified proxy or active proxy to verify connectivity.

```
eng proxy test [name|index] [flags]
```

### Options

```
  -h, --help[=true|false]   help for test
      --index int           Proxy index to test (default -1)
      --target string       Target URL to test proxy against (default "https://1.1.1.1")
      --title string        Proxy title to test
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

