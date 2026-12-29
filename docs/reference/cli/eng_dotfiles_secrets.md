## eng dotfiles secrets

Manage branch-specific Bitwarden secrets

### Synopsis

Run init once, then sync pulls secrets automatically. Use list to inspect mappings,
status to preview updates and push to publish reviewed local changes.
Use doctor -v for per-key checks. Sync applies safe changes and reports unresolved conflicts.
Only project permissions restrict access. Branch names select files locally.

### Examples

```
  eng dotfiles secrets init
  eng dotfiles secrets pull --dry-run
  eng dotfiles secrets push shared/wakatime/api_key
```

### Options

```
      --dry-run[=true|false]   Preview without writing
  -h, --help[=true|false]      help for secrets
      --manifest string        Use a single manifest instead of branch defaults
      --project-id string      Override the Bitwarden project
      --root string            Override the destination worktree
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng dotfiles](eng_dotfiles.md)	 - Manage dotfiles
* [eng dotfiles secrets add](eng_dotfiles_secrets_add.md)	 - add a single-value file mapping without changing Bitwarden
* [eng dotfiles secrets audit](eng_dotfiles_secrets_audit.md)	 - Scan indexed files with Gitleaks and validate tracked manifests and ignore rules
* [eng dotfiles secrets doctor](eng_dotfiles_secrets_doctor.md)	 - Check branch mappings, authentication, remote values and local conflicts
* [eng dotfiles secrets init](eng_dotfiles_secrets_init.md)	 - Validate a hidden token and save in the OS keychain or use --file on headless hosts
* [eng dotfiles secrets list](eng_dotfiles_secrets_list.md)	 - Show mapped names and files offline
* [eng dotfiles secrets pull](eng_dotfiles_secrets_pull.md)	 - Refresh local files from Bitwarden, preserving local edits
* [eng dotfiles secrets push](eng_dotfiles_secrets_push.md)	 - Review and confirm an upload of local values to Bitwarden
* [eng dotfiles secrets remove](eng_dotfiles_secrets_remove.md)	 - remove a single-value file mapping without changing Bitwarden
* [eng dotfiles secrets status](eng_dotfiles_secrets_status.md)	 - Compare managed files with Bitwarden without writing

