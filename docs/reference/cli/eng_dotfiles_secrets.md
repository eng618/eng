## eng dotfiles secrets

Backup and restore dotfiles env secrets via Bitwarden Secrets Manager

### Synopsis

Backup and restore managed dotfiles env files using a tracked manifest and Bitwarden Secrets Manager.

```
eng dotfiles secrets [flags]
```

### Options

```
  -h, --help[=true|false]   help for secrets
      --manifest string     Path to the dotfiles secrets manifest
      --project-id string   Bitwarden Secrets Manager project ID override
      --root string         Root path for manifest-relative env files
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng dotfiles](eng_dotfiles.md)	 - Manage dotfiles
* [eng dotfiles secrets backup](eng_dotfiles_secrets_backup.md)	 - Backup managed dotfiles env values into Bitwarden Secrets Manager
* [eng dotfiles secrets doctor](eng_dotfiles_secrets_doctor.md)	 - Validate manifest templates and Bitwarden Secrets Manager values
* [eng dotfiles secrets restore](eng_dotfiles_secrets_restore.md)	 - Restore managed dotfiles env files from Bitwarden Secrets Manager

