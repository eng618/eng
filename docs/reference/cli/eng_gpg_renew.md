## eng gpg renew

Renew or extend GPG key and subkey expiration

### Synopsis

Interactively inspect and extend expiration dates for your GPG key and subkeys.
Imports the master key from a local/cloud backup directory, updates expiration dates,
archives old key files to archive/<date-expired>/, re-exports updated secret and public
key files back to your backup folder with standard names (for cloud sync), publishes
public keys, and strips the master key locally (keeping subkeys only for security).

```
eng gpg renew [flags]
```

### Options

```
      --duration string            Expiration duration (e.g., 1y, 2y, 6m) (default "1y")
  -h, --help[=true|false]          help for renew
      --keep-master[=true|false]   Keep master key in local keyring (do not strip to subkeys-only)
  -d, --key-dir string             Directory containing GPG key backups (default: ~/Downloads/gpg)
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng gpg](eng_gpg.md)	 - Manage GPG keys for commit signing and encryption

