## eng clean profile save

Create or replace a cleanup profile without running cleanup

### Synopsis

Save a comma-separated list of cache IDs in cleanup_profiles in the eng configuration.
Names are case-insensitive. Saving an existing name replaces its selection.
IDs are checked against the cache catalog. Availability is checked on the host at run time.

```
eng clean profile save NAME --only IDs [flags]
```

### Examples

```
  eng clean profile save daily --only npx,go-build
  eng clean --profile daily --dry-run
```

### Options

```
  -h, --help[=true|false]   help for save
      --only strings        Comma-separated developer cache IDs
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng clean profile](eng_clean_profile.md)	 - Manage named developer cache selections

