# Daily eng workflows

Start with the [platform comparison](#platform-comparison) when switching machines or the
[ranked improvements](#ranked-improvements) when choosing what to fix next.
These maps trace representative paths through all 24 command groups at revision `681ff3a`.
They describe source behavior. SSH disconnects, terminal layouts and host-specific tools still need live verification.
See the [command reference](../reference/cli/eng.md) for exact flags.

> **Linux warning** — During APT or DNF cleanup, `eng update` selects every operation after 60 seconds.
> This can include package removal and forced Docker pruning. Setting `--cleanup-timeout 0` triggers
> that fallback immediately. Only `eng clean` treats zero as an unlimited wait.

## System maintenance

### Choose what to clean

```mermaid
flowchart TD
    A[eng clean] --> B{Scope}
    B -->|Default| C[Detect host tasks and Docker]
    B -->|Only or dev-caches| D[Resolve developer caches]
    C --> E{Mode}
    D --> E
    E -->|Scan or dry-run| F[Measure and list candidates]
    F --> G[Stop without cleanup]
    E -->|Interactive| H[Measure and show multi-select]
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
An unavailable requested ID can still fail at execution because the preview returns before the availability check.

### Update the host

```mermaid
flowchart TD
    A[eng update] --> B{Host path}
    B -->|macOS| C[Homebrew update, upgrade and cleanup then asdf]
    B -->|APT or DNF| D[Run privileged package update]
    D -->|Failure| E[Log error and return]
    D -->|Success| F{Cleanup approval}
    F -->|Yes| G[Select all]
    F -->|Interactive| H[Start form and separate timer]
    H -->|Timer wins| G
    H -->|Submit| I[Use submitted selection]
    H -->|Abort or prompt error| J[Skip cleanup]
    G --> K[Run package tasks and Docker prune if selected]
    I --> K
    K --> L[Continue to Flatpak, Homebrew, asdf and IDE steps]
    J --> L
```

Skipping cleanup does not undo the upgrade or stop later stages. The timer can win while the form is still
reading input. The Linux cleanup flag does not control Homebrew cleanup.
See [update execution](../../cmd/update/update.go) and [clean selection](../../internal/cleanup/system.go).

### Remove versions or stop processes

```mermaid
flowchart LR
    A[asdf prune] --> B[Compare installed versions with tool files]
    B --> C[Preview, choose versions or confirm removal]
    D[kill port] --> E[Resolve listeners]
    E --> F[Preview or confirm unless approved]
    G[kill process] --> H[Supply PIDs or pick processes]
    H --> I[Send signal directly]
```

Use `asdf prune --dry-run` before pruning on a machine with projects outside the configured scan roots.
The port command's confirmation step does not apply to explicit PIDs.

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

`compose clean` prunes Docker resources beyond an individual stack. Its confirmation defaults to yes.
Immich forwards stdin and optional `--yes` to the restore script. Inspect the deployed script for its behavior.
If SSH depends on Tailscale, establish another route before taking the interface down.

## Files and code

```mermaid
flowchart TD
    A[files findAndDelete or findNonMovieFolders] --> B[Scan and show matches selected by default]
    B -->|Abort| C[Stop before deletion]
    B -->|Submit| D[Delete selected matches]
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

SSH runs the remote host's implementation. An allocated terminal and a piped command can take different paths.

| Workflow                          | macOS                                                | Linux                                      | SSH or automation                                                           |
| --------------------------------- | ---------------------------------------------------- | ------------------------------------------ | --------------------------------------------------------------------------- |
| clean                             | Homebrew and macOS candidates depend on availability | Package and journal tasks depend on host   | Prefer scan for inspection. A prompt has no default deadline                |
| update                            | Homebrew and asdf                                    | APT/DNF upgrade precedes timed cleanup     | Silence can approve cleanup. Sudo can independently require input           |
| git, project, dashboard           | Local development paths                              | Remote paths when run on server            | Use list or status for one-shot checks. Dashboard expects a terminal        |
| config, setup, dotfiles, ssh, gpg | Check local home and tools                           | Check host packages and keys               | Verify TTY and vault access. Avoid forwarding secrets in output             |
| compose, immich, proxy, tailscale | Verify Docker context and host support               | Check service manager and deployed scripts | Shell exports affect the evaluating shell. Network changes can sever access |
| files, asdf, kill                 | Verify paths, versions and PIDs                      | Verify paths, versions and PIDs            | Preview on the target host where supported. PID selection sends a signal    |
| fmt, codemod, gitlab              | Check workspace and account                          | Check workspace and account                | Inspect diffs before writing or applying rules                              |
| doctor, sysinfo, logs, version    | Inspect local installation                           | Inspect host-specific dependencies         | Check remote exit status and available session logs                         |

## Ranked improvements

Order reflects potential harm first, then recurring friction and implementation effort. Frequency is estimated
from shared code paths without personal usage data. Small changes affect one command, medium changes span
related paths, and large changes require shared state or recovery design.

| Rank            | Evidence and impact                                                                                                             | Proposed change and acceptance check                                                                                                                                           | Effort |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ |
| 1 · Critical    | [Linux update](../../cmd/update/update.go) races the form against automatic approval                                            | Use the shared timed form. Zero waits indefinitely. Abort, timeout and missing input run zero cleanup tasks and leave no active reader. Only explicit approval bypasses review | Medium |
| 2 · High        | Update logs package and cleanup failures but callers can see success                                                            | Return errors with a per-stage summary. Inject a failed upgrade and failed prune separately. Both exit nonzero and identify completed work                                     | Medium |
| 3 · High        | [Compose prune](../../cmd/compose/clean.go) defaults to yes and file finders preselect all matches                              | Show scope and count with a default-no final confirmation for broad deletion. Enter alone deletes nothing. Preserve explicit batch flags                                       | Medium |
| 4 · High        | [Clean preview](../../internal/cleanup/system.go) can omit unavailable explicit IDs and lists optional tasks alongside defaults | Validate requested IDs before preview returns and mark defaults. Preview and execution agree on missing IDs and selected tasks under identical host conditions                 | Small  |
| 5 · High        | [Process signals](../../cmd/kill/kill_process.go) lack the preview offered by kill port                                         | Add dry-run with PID, name and signal. A fake executor records no signals in preview. Preserve existing explicit PID scripts                                                   | Small  |
| 6 · Medium      | Prompt guards vary between onboarding, dotfiles and maintenance                                                                 | Share terminal checks for interactive actions. Test terminal, redirected stdin and piped stdout separately. Missing input never grants consent or hangs                        | Medium |
| 7 · Medium      | [Cleanup measurement](../../internal/cleanup/system.go) waits for every candidate before selection                              | Benchmark a slow directory and show progress before the wait. Test early cancellation and keep unknown sizes distinct from zero                                                | Medium |
| 8 · Medium      | Batch failures require correlating summaries with session logs                                                                  | Include a log pointer and failed targets in supported batch summaries. Test mixed outcomes and exclude credentials. Offer retry only for verified safe operations              | Medium |
| 9 · Exploratory | Repeated cache selections across hosts may justify saved profiles                                                               | First compare repeated use of scoped flags with a named preset. Require preview, report unavailable IDs and never persist approval                                             | Large  |

Address ranks 1–2 together before extracting broader prompt behavior. Ranks 3–5 can ship independently.
Measure rank 7 before changing concurrency. Defer automatic retries and saved profiles until repeated use justifies
the added state. Reuse existing dashboard filters and shortcuts before adding more controls.

## Verification checklist

- Use fake hosts, injected prompt outcomes and recorded subprocess calls for approval and failure tests.
- Compare read-only `eng clean --scan`, `eng clean --dry-run` and `eng doctor` on macOS and Linux.
- Compare the same read-only commands over SSH with and without a terminal. Check output width, exit status
  and whether input is requested. Check dashboard navigation in a narrow terminal without queuing actions.
- Simulate lost input with a closed test stream. Never test timeout behavior against live package or Docker cleanup.
