## eng dotfiles status

check the status of your dotfiles repository

### Synopsis

This command checks the status of your local bare dotfiles repository to see if there are any local changes.

When changes exist it prints a diff --stat summary with a hint to run
'eng cfg diff' for the full patch. Use --diff to pretty-print the full
diff inline.

When run interactively without --diff and changes are detected, it
offers to show the full diff inline (same rendering as 'eng cfg diff').

```
eng dotfiles status [flags]
```

### Examples

```
  eng dotfiles status
  eng cfg status --diff
  eng cfg status --diff --staged
  eng cfg status --yes
```

### Options

```
  -d, --diff[=true|false]     pretty-print the diff of local changes after status
  -h, --help[=true|false]     help for status
      --staged[=true|false]   with --diff, show staged changes (git diff --cached)
  -y, --yes[=true|false]      automatically show the full diff when changes exist (skips the prompt)
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng dotfiles](eng_dotfiles.md)	 - Manage dotfiles

