## eng config migrate

Migrate the config file to the current schema version

### Synopsis

Migrates legacy keys to the current schema, deletes renamed keys,
stamps the version, and writes a timestamped backup before changing anything.

Use --check to preview without writing.

Example: eng config migrate --check

```
eng config migrate [flags]
```

### Options

```
      --check[=true|false]   preview migration without writing
  -h, --help[=true|false]    help for migrate
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng config](eng_config.md)	 - Manage the cli's config file.

