## eng clean

Clean and reclaim host system storage across OS and developer tools

### Synopsis

Orchestrates cross-platform system maintenance across macOS, Ubuntu, Fedora, and Debian/Raspberry Pi.

Cleans package manager caches (APT/DNF/Brew), vacuums systemd journal logs, prunes Docker container and image layers, and cleans outdated asdf tool versions.

Use the --dry-run (-n) flag to preview operations without modifying system data.
Use the --yes (-y) flag to run all available cleanup operations without prompting.

```
eng clean [flags]
```

### Options

```
      --all-images[=true|false]   Prune all unused Docker images regardless of age
      --asdf[=true|false]         Clean outdated asdf tool versions (default true)
      --brew[=true|false]         Clean Homebrew caches (default true)
      --cleanup-timeout int       Timeout in seconds for interactive prompt (default 60)
      --docker[=true|false]       Include Docker container & image cleanup (default true)
  -n, --dry-run[=true|false]      Preview operations without modifying the system
  -h, --help[=true|false]         help for clean
      --journal[=true|false]      Vacuum systemd journal logs (default true)
      --journal-size string       Target size for systemd journal vacuuming (default "500M")
      --older-than string         Filter age for unused Docker images (e.g. 168h) (default "168h")
      --packages[=true|false]     Clean OS package manager caches (APT/DNF) (default true)
  -y, --yes[=true|false]          Auto-approve all cleanup operations without prompting
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.

