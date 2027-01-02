## eng files findNonMovieFolders

Find and optionally delete non-movie folders

### Synopsis

This command searches recursively through the supplied directory for directories
that do not contain video files (mp4, mkv, avi, mov, wmv, flv, webm, mpeg, mpg, m4v).
It identifies top-level subdirectories within the supplied directory that lack
any such files anywhere within their structure.

It calculates folder disk space, lists folder contents, and prompts for confirmation before deletion.
The final confirmation defaults to No. Deleting a folder removes all its contents.

```
eng files findNonMovieFolders [directory] [flags]
```

### Options

```
      --dry-run[=true|false]   Perform a dry run without deleting folders. Set to false to enable deletion. (default true)
  -h, --help[=true|false]      help for findNonMovieFolders
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng files](eng_files.md)	 - A command for managing files

