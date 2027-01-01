## eng kill process

Find and kill a process by PID or interactively

### Synopsis

This command finds and kills a process by its PID, or lists processes for interactive selection.

A comma-separated list of PIDs may be provided to kill multiple processes, e.g.
"eng kill process 1234,5678".

If no PID is provided or --interactive is used, it lists running processes for selection.
Use --dry-run to preview PIDs, process names and the signal without sending it.
Requires 'ps' and 'kill' commands to be available on the system.
Primarily intended for Unix-like systems (Linux, macOS).

```
eng kill process [pid] [flags]
```

### Options

```
  -n, --dry-run[=true|false]       Preview targets without sending a signal
  -f, --filter string              Filter processes by command name
  -h, --help[=true|false]          help for process
  -i, --interactive[=true|false]   List processes interactively for selection
  -s, --signal string              Signal to send to the process (default 9 for SIGKILL) (default "9")
```

### Options inherited from parent commands

```
      --config string           config file (default is $HOME/.eng.yaml)
      --no-color[=true|false]   disable colored output (also respects NO_COLOR)
  -v, --verbose[=true|false]    verbose output
```

### SEE ALSO

* [eng kill](eng_kill.md)	 - Find and kill processes by port or PID

