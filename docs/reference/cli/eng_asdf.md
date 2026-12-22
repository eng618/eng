## eng asdf

Manage asdf version manager plugins and installs

### Synopsis

Command suite for managing asdf version manager plugins, checking project requirements, updating root .tool-versions, and pruning outdated tool installs.

```
eng asdf [flags]
```

### Options

```
  -c, --config string              Path to specific .tool-versions file (default scans $HOME and dev folders)
  -d, --dry-run[=true|false]       Show what versions would be deleted without removing them
  -f, --force[=true|false]         Skip confirmation prompt in default mode
  -h, --help[=true|false]          help for asdf
  -i, --interactive[=true|false]   Interactively select installed tool versions to delete
      --no-scan[=true|false]       Disable scanning development directories for project .tool-versions files
  -p, --plugin string              Limit cleanup to a specific plugin (e.g. nodejs)
      --scan-dir string            Additional directory to recursively scan for .tool-versions files
```

### Options inherited from parent commands

```
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.
* [eng asdf check](eng_asdf_check.md)	 - Verify that all required tool versions in .tool-versions files are installed
* [eng asdf prune](eng_asdf_prune.md)	 - Prune outdated asdf tool versions not listed in .tool-versions
* [eng asdf status](eng_asdf_status.md)	 - Display an overview dashboard of installed asdf plugins, active versions, and disk usage
* [eng asdf update-latest](eng_asdf_update-latest.md)	 - Update .tool-versions file to the latest available releases for each tool (defaults to $HOME/.tool-versions)

