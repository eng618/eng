## eng dotfiles

Manage dotfiles

### Synopsis

This command is used to facilitate the management of private hidden dot files.

```
eng dotfiles [flags]
```

### Options

```
  -h, --help[=true|false]   help for dotfiles
  -i, --info[=true|false]   Show current dotfiles configuration
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.
* [eng dotfiles checkout](eng_dotfiles_checkout.md)	 - checkout files in your local bare repository
* [eng dotfiles copy-changes](eng_dotfiles_copy-changes.md)	 - copy modified dotfiles to local git repo
* [eng dotfiles diff](eng_dotfiles_diff.md)	 - show local dotfiles changes
* [eng dotfiles fetch](eng_dotfiles_fetch.md)	 - fetch your local bare repository
* [eng dotfiles install](eng_dotfiles_install.md)	 - Install dotfiles from a bare git repository
* [eng dotfiles secrets](eng_dotfiles_secrets.md)	 - Backup and restore dotfiles env secrets via Bitwarden Secrets Manager
* [eng dotfiles status](eng_dotfiles_status.md)	 - check the status of your dotfiles repository
* [eng dotfiles sync](eng_dotfiles_sync.md)	 - sync your local bare repository

