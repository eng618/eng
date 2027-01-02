## eng compose clean

Prune unused and dangling Docker images, build cache, and volumes

### Synopsis

Prune dangling layers, unused images older than a specified duration (default: 7 days / 168h), BuildKit build cache, and optionally unused volumes to reclaim host storage.

Pruning affects the entire Docker host. Confirmation defaults to No. Use --yes to skip it.
Use the --dry-run (-n) flag to preview reclaimable space without removing data.
Use the --all (-a) flag to remove all unused images regardless of age.
Use the --volumes (-v) flag to also prune unused anonymous volumes.

```
eng compose clean [flags]
```

### Options

```
  -a, --all[=true|false]           Prune all unused images regardless of age
  -b, --build-cache[=true|false]   Prune BuildKit / Docker build cache (default true)
  -n, --dry-run[=true|false]       Preview reclaimable space without deleting
  -h, --help[=true|false]          help for clean
  -o, --older-than string          Prune unused images older than duration (e.g. 168h, 72h) (default "168h")
      --volumes[=true|false]       Prune unused Docker anonymous volumes
  -y, --yes[=true|false]           Skip confirmation prompt
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng compose](eng_compose.md)	 - Manage Docker Compose swarms and services

