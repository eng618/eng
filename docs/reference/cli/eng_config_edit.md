## eng config edit

Interactively edit the eng CLI configuration

### Synopsis

Launch a beautiful TUI wizard to easily update your .eng.yaml configuration settings.

By default, this command launches the interactive editor. Use --interactive=false if you want to bypass the wizard in the future (though currently, the interactive editor is the primary function of this command).

```
eng config edit [flags]
```

### Examples

```
  eng config edit
  eng config edit --interactive
```

### Options

```
  -h, --help[=true|false]          help for edit
  -i, --interactive[=true|false]   Launch the interactive TUI editor (default true)
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng config](eng_config.md)	 - Manage the cli's config file.

