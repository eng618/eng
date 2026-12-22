## eng doctor

Check system health and verify dependencies

### Synopsis

Inspects your workstation environment and verifies the availability and health of:
  - Core CLI tools (git, brew, docker, asdf, tailscale, bw, gpg, gh, glab)
  - Configured workspace paths and dotfiles
  - Installation and update status

Exits non-zero when a required tool is missing, so CI can gate on it.

```
eng doctor [flags]
```

### Examples

```
  eng doctor
```

### Options

```
  -h, --help[=true|false]   help for doctor
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.

