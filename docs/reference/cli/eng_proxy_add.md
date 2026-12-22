## eng proxy add

Add a new proxy configuration

### Synopsis

Add a new proxy configuration with a title, proxy address, and optional bypass domains.

```
eng proxy add [title] [url] [flags]
```

### Options

```
      --enable[=true|false]   Enable proxy after adding
  -h, --help[=true|false]     help for add
      --no-proxy string       Additional no_proxy values (comma-separated)
      --title string          Proxy configuration title
      --url string            Proxy address (e.g., http://host:port)
      --value string          Alias for --url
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

