## eng config

Manage the cli's config file.

### Synopsis

This command is used to facilitate the management of the config file specific to this cli.

It should be located at $HOME/.eng.yaml

```
eng config [flags]
```

### Options

```
  -h, --help[=true|false]   help for config
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng](eng.md)	 - A personal CLI to facilitate workflow and system maintenance.
* [eng config dotfiles-bare-repo-path](eng_config_dotfiles-bare-repo-path.md)	 - Update config dotfiles bare repo path
* [eng config dotfiles-branch](eng_config_dotfiles-branch.md)	 - Update config dotfiles branch
* [eng config dotfiles-repo](eng_config_dotfiles-repo.md)	 - Update config dotfiles repo path
* [eng config dotfiles-repo-url](eng_config_dotfiles-repo-url.md)	 - Update config dotfiles repo URL
* [eng config dotfiles-target-repo-path](eng_config_dotfiles-target-repo-path.md)	 - Show or set the dotfiles target repo path for copy-changes
* [eng config edit](eng_config_edit.md)	 - Interactively edit the eng CLI configuration
* [eng config email](eng_config_email.md)	 - Update config email
* [eng config get](eng_config_get.md)	 - Print a single configuration value and where it comes from
* [eng config git-dev-path](eng_config_git-dev-path.md)	 - Update config git dev path
* [eng config git-editor](eng_config_git-editor.md)	 - Update config default editor
* [eng config ide-url](eng_config_ide-url.md)	 - Update Antigravity IDE download URL
* [eng config init](eng_config_init.md)	 - Guided walkthrough to configure eng step by step
* [eng config list](eng_config_list.md)	 - Display a summary of all active configuration settings
* [eng config migrate](eng_config_migrate.md)	 - Migrate the config file to the current schema version
* [eng config secrets](eng_config_secrets.md)	 - Manage secret storage (bitwarden, keychain, env)
* [eng config set](eng_config_set.md)	 - Set a single configuration value
* [eng config telemetry](eng_config_telemetry.md)	 - Manage OpenPanel telemetry and analytics settings
* [eng config unset](eng_config_unset.md)	 - Remove a configuration key from the config file
* [eng config validate](eng_config_validate.md)	 - Validate the resolved configuration
* [eng config verbose](eng_config_verbose.md)	 - Update config verbose setting

