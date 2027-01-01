## eng update

Update the system and perform maintenance

### Synopsis

This command updates the system, Homebrew packages, asdf plugins, flatpak packages, and performs cleanup operations.

APT and DNF cleanup waits for your selection by default. A timeout, cancellation,
or missing interactive terminal skips that cleanup and continues later update steps.
Use --yes to approve all listed cleanup operations, including Docker pruning when available.
Failed APT/DNF upgrades stop the update. Selected cleanup failures are reported
after the remaining maintenance steps. Both return a nonzero exit status.

```
eng update [flags]
```

### Options

```
      --cleanup-timeout int   APT/DNF cleanup selection timeout in seconds (0 disables the timeout)
  -h, --help[=true|false]     help for update
  -y, --yes[=true|false]      Auto-approve cleanup operations without prompting
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.
* [eng update brew](eng_update_brew.md)	 - Update Homebrew packages only
* [eng update ide](eng_update_ide.md)	 - Update or install Antigravity IDE

