# Daily eng workflows

Start with the [platform comparison](#platform-comparison) when switching machines or the
[ranked improvements](#ranked-improvements) when choosing what to fix next.
These maps trace representative paths through all 24 command groups.
They describe source behavior. SSH disconnects, terminal layouts and host-specific tools still need live verification.
See the [command reference](../reference/cli/eng.md) for exact flags.

> **Linux cleanup** — Both commands wait indefinitely by default. An explicit timeout skips
> the selection. For APT and DNF, `eng update --yes` approves all cleanup tasks, including
> Docker pruning when available.

## System maintenance

### Choose what to clean

```mermaid
flowchart TD
    A[eng clean] --> B{Scope}
    B -->|Default| C[Detect host tasks and Docker]
    B -->|Profile, only or dev-caches| D[Resolve developer caches]
    C --> E{Mode}
    D --> E
    E -->|Scan or dry-run| F[Measure and list candidates]
    F --> G[Stop without cleanup]
    E -->|No terminal without batch flags| G
    E -->|Interactive| H[Measure and show multi-select]
    B -->|Interrupt during scan| G
    H -->|Cancel or explicit timeout| G
    H -->|Empty selection| G
    H -->|Submit choices| I[Run selected tasks]
    E -->|Yes| J[Use defaults for scope]
    J --> I
    I --> K[Report results and return error on any failure]
```

Interactive default scope also offers optional developer caches. Unscoped `-y` skips those caches.
Use `--scan` for additional report-only storage. A preview lists candidates, so its total can exceed
what the defaults reclaim. For a repeatable narrow scope, preview `eng clean --only npx,go-build --dry-run`.
Both preview and execution reject unavailable IDs. Entries marked `[optional]` start unchecked.

### Reuse a cache selection

Save a profile when you repeatedly pass the same IDs to `--only`. The save command checks the names
without probing installed tools or clearing caches. Saving the same name again replaces the selection.

```sh
eng clean profile save daily --only npx,go-build
eng clean profile list
eng clean --profile daily --dry-run
eng clean --profile daily
```

The last command opens the selection menu. Only an explicit `--yes` on that invocation bypasses it.
Choose one of `--profile`, `--only` and `--dev-caches`. A profile cannot add Docker or system cleanup.

To reuse a selection on another host, repeat the save command or copy just the `cleanup_profiles` section
of `~/.eng.yaml`. Preview it there first. If a cache is unavailable, the command stops before deleting
anything. Save a smaller selection under another name for that host. `eng clean profile remove daily`
removes the saved selection and leaves caches intact.

### Update the host

```mermaid
flowchart TD
    A[eng update] --> B{Host path}
    B -->|macOS| C[Homebrew update, upgrade and cleanup then asdf]
    B -->|APT or DNF| D[Run privileged package update]
    D -->|Failure| E[Return a nonzero status]
    D -->|Success| F{Cleanup approval}
    F -->|Yes| G[Select all]
    F -->|Interactive| H[Wait for selection]
    F -->|No terminal| J[Skip cleanup]
    H -->|Submit| I[Use submitted selection]
    H -->|Timeout, abort or prompt error| J
    G --> K[Run package tasks and Docker prune if selected]
    I --> K
    K --> L[Continue to Flatpak, Homebrew, asdf and IDE steps]
    J --> L
    L --> M[Return any selected cleanup failures]
```

Skipping cleanup does not undo the upgrade or stop later stages.
The Linux cleanup flag does not control Homebrew cleanup.
See [update execution](../../cmd/update/update.go) and [clean selection](../../internal/cleanup/system.go).

### Remove versions or stop processes

```mermaid
flowchart LR
    A[asdf prune] --> B[Compare installed versions with tool files]
    B --> C[Preview, choose versions or confirm removal]
    D[kill port] --> E[Resolve listeners]
    E --> F[Preview or confirm unless approved]
    G[kill process] --> H[Supply PIDs or pick processes]
    H -->|Dry run| I[Show PID, name and signal]
    H -->|Execute| J[Send signal directly]
```

Use `asdf prune --dry-run` before pruning on a machine with projects outside the configured scan roots.
Use `kill process --dry-run 1234` to inspect a target. The port command's confirmation step does not apply to explicit PIDs.

## Development

```mermaid
flowchart TD
    A{Repository scope} -->|Directory| B[git list or status-all]
    B --> C[Preview sync-all then sync]
    A -->|Configured projects| D[project list or add]
    D --> E[project setup for missing clones]
    E --> F[project sync fetches remotes]
    F -->|Dirty| G[Skip pull and review local changes]
    F -->|Clean| H[Pull current branch]
    A -->|Interactive| I[dashboard filter and inspect]
    I --> J[Queue action then refresh status]
    A -->|GitLab policy| K[gitlab auth]
    K --> L[Initialize then apply MR rules]
```

These are suggested sequences. Each command can be invoked separately.
After a partial sync, inspect the affected repository and [session logs](../how-to/session-logs.md)
before repeating a batch. Dashboard deadlines apply to queued work, including a ten-minute clone budget.
They do not limit time spent browsing projects.

## Environment and credentials

```mermaid
flowchart TD
    A[config init or edit] --> B[config validate]
    B -->|Invalid| A
    B -->|Valid| C[setup prerequisites and software choices]
    C --> D[dotfiles status and diff]
    D --> E[Review before checkout or sync]
    C --> F[ssh setup checks existing keys and vault]
    F --> G[Generate if needed and verify GitHub registration]
    C --> H[gpg setup or renew]
    H --> I[Review publication and key removal prompts]
```

If Zsh is missing, setup requires a successful confirmation before installing it.
For unattended setup, install Zsh in advance.
On a remote host, check which home directory and credential tools are active before setup.
A first-run wizard requires terminal input and output. Skipping it continues the original command.
Dotfiles status also checks both streams before offering a diff. Keep secrets and key material out of diagnostics.

## Infrastructure

```mermaid
flowchart TD
    A[compose list and status] --> B[Choose stack and pull or start]
    B --> C[Inspect logs and status]
    D[immich status] --> E[Check host and backup before restore]
    E --> F[Delegate restore to host script]
    F --> G[Recheck status and logs]
    H[proxy status or test] --> I[Choose profile and export to current shell]
    J[tailscale up or down] --> K[Run privileged network command]
```

`compose clean` prunes Docker resources beyond an individual stack. Its confirmation lists the affected resources and defaults to No.
Immich forwards stdin and optional `--yes` to the restore script. Inspect the deployed script for its behavior.
If SSH depends on Tailscale, establish another route before taking the interface down.

## Files and code

```mermaid
flowchart TD
    A[files findAndDelete or findNonMovieFolders] --> B[Scan and show matches selected by default]
    B -->|Abort| C[Stop before deletion]
    B -->|Submit| L{Confirm count, size and root}
    L -->|No or abort| C
    L -->|Yes| D[Delete selected matches]
    E[files shred] -->|Dry run| F[Inspect targets]
    E -->|Execute| G[Confirm unless forced, then overwrite and remove]
    H[codemod] --> I[Choose migration and inspect repository diff]
    I --> J[fmt check or diff]
    J -->|Changes needed| K[fmt --write then recheck]
```

Review the selected set before submitting. The file finders start with all matches selected,
while interactive asdf pruning starts empty. For code changes, begin with a clean working tree
so the migration diff is easy to isolate.

## Diagnostics and recovery

```mermaid
flowchart LR
    A{Symptom} -->|Missing tool or path| B[doctor]
    B --> C[Repair dependency or config and rerun doctor]
    A -->|Host differences| D[sysinfo with bounded probes]
    A -->|Unexpected behavior| E[version and release check]
    A -->|Failed batch| F[logs list then logs show]
    F --> G[Inspect failed stage before retry]
```

`doctor` exits nonzero for missing required tools. `sysinfo --output yaml` is useful for comparing hosts.
Session logs cover selected workflows. Preserve needed diagnostics before `logs clean`, which deletes captured logs.

## Platform comparison

SSH runs the remote host's implementation. Shared confirmations and multi-selects require both stdin and stdout to be terminals.
For interactive SSH, allocate a terminal with `ssh -t` and leave both streams attached.
Redirecting stdout through a pipe also disables these prompts. For read-only pipelines, use
`eng clean --scan` or `eng compose clean --dry-run`. Explicit `--yes` still authorizes supported
operations. It does not provide a password for sudo.

| Workflow                          | macOS                                                | Linux                                      | SSH or automation                                                                  |
| --------------------------------- | ---------------------------------------------------- | ------------------------------------------ | ---------------------------------------------------------------------------------- |
| clean                             | Homebrew and macOS candidates depend on availability | Package and journal tasks depend on host   | Prefer scan for inspection. A prompt has no default deadline                       |
| update                            | Homebrew and asdf                                    | APT/DNF upgrade precedes cleanup           | No TTY skips APT/DNF cleanup unless approved. Sudo can independently require input |
| git, project, dashboard           | Local development paths                              | Remote paths when run on server            | Use list or status for one-shot checks. Dashboard expects a terminal               |
| config, setup, dotfiles, ssh, gpg | Check local home and tools                           | Check host packages and keys               | Verify TTY and vault access. Avoid forwarding secrets in output                    |
| compose, immich, proxy, tailscale | Verify Docker context and host support               | Check service manager and deployed scripts | Shell exports affect the evaluating shell. Network changes can sever access        |
| files, asdf, kill                 | Verify paths, versions and PIDs                      | Verify paths, versions and PIDs            | Preview on the target host where supported. PID selection sends a signal           |
| fmt, codemod, gitlab              | Check workspace and account                          | Check workspace and account                | Inspect diffs before writing or applying rules                                     |
| doctor, sysinfo, logs, version    | Inspect local installation                           | Inspect host-specific dependencies         | Check remote exit status and available session logs                                |

## Ranked improvements

Order reflects potential harm first, then recurring friction and implementation effort. Frequency is estimated
from shared code paths without personal usage data. Small changes affect one command, medium changes span
related paths, and large changes require shared state or recovery design.

| Rank        | Evidence and impact                                                                                       | Proposed change and acceptance check                                                                                                      | Effort |
| ----------- | --------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 1 · Fixed   | [Linux update](../../cmd/update/update.go) previously approved all operations on timeout                  | Shared prompt waits indefinitely by default. Timeout, abort and missing terminal skip cleanup. Explicit approval bypasses review          | Medium |
| 2 · Fixed   | APT/DNF failures could go unnoticed in scripts                                                            | Upgrades stop on failure. Selected cleanup failures return a count and failed commands after later steps                                  | Medium |
| 3 · Fixed   | [Compose prune](../../cmd/compose/clean.go) and bulk deletion previously allowed Enter to approve removal | Docker pruning and both file finders now default to No at final confirmation. Explicit Docker batch flags still work                      | Medium |
| 4 · Fixed   | [Clean preview](../../internal/cleanup/system.go) omitted unavailable IDs                                 | Explicit IDs are checked before preview and optional items are marked                                                                     | Small  |
| 5 · Fixed   | [Process signals](../../cmd/kill/kill_process.go) lacked a preview                                        | Dry runs query process names and display the signal without invoking kill                                                                 | Small  |
| 6 · Partial | Shared confirmations and multi-selects require terminal input and output                                  | Missing either stream returns no choices. Review custom pickers and text prompts separately                                               | Medium |
| 7 · Fixed   | [Cleanup measurement](../../internal/cleanup/system.go) could leave a quiet terminal during slow scans    | Each scan stage shows progress after 400 ms on a terminal. Ctrl+C cancels discovery and measurement before selection                      | Medium |
| 8 · Fixed   | Batch summaries could obscure failed targets and point to a newer log                                     | Git lists failed stages and dirty skips. Project summaries include project names. The log command targets that run. Recovery stays manual | Medium |
| 9 · Fixed   | Repeating cache IDs across hosts made routine cleanup cumbersome                                          | Named cache selections support previews and never store approval                                                                          | Medium |

Check custom pickers and text prompts separately before extending the terminal policy.
Keep retries manual. Reuse existing dashboard filters and shortcuts before adding more controls.

## Verification checklist

- Use fake hosts, injected prompt outcomes and recorded subprocess calls for approval and failure tests.
- Compare read-only `eng clean --scan`, `eng clean --dry-run` and `eng doctor` on macOS and Linux.
- Compare the same read-only commands over SSH with and without a terminal. Check output width, exit status
  and whether input is requested. Check dashboard navigation in a narrow terminal without queuing actions.
- Simulate lost input with a closed test stream. Never test timeout behavior against live package or Docker cleanup.
