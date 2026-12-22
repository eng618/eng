## eng codemod copilot

Setup custom Copilot instructions file

### Synopsis

Create a base custom Copilot instructions file at .github/copilot-instructions.md. By default, this command assumes you are in the root of a Git repository. Use --force to bypass this check.

```
eng codemod copilot [flags]
```

### Options

```
      --force[=true|false]   Create the file even if not in a Git repository
  -h, --help[=true|false]    help for copilot
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng codemod](eng_codemod.md)	 - Helpers for codemods and project automation

