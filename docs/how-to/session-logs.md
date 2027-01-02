# Inspect Session Logs

Goal: see full detail behind a clean terminal summary without re-running a
verbose command.

## Background

Verbose commands (`git sync-all/fetch-all/pull-all/push-all`,
`project fetch/pull/sync`, `system update`) print a summary and capture
diagnostics in a timestamped file (latest 20 runs kept; `ENG_LOG_DIR`
overrides the location). Each run ends with:

```text
→ Full log: <path> (view with `eng logs show <filename>`)
```

Dotfiles patches, proxy shell exports and interactive credential prompts stay out of the session log.

Copy the command from the summary to inspect that exact run, even if another command
has since finished. For Git batch operations, check the failed stage beside each repository.
A dirty working tree skips the pull. In project sync, a failed fetch blocks the pull.
Inspect local changes with `git status` in the affected repository before retrying.

## View logs

```sh
eng logs                  # list recent sessions, newest first
eng logs show             # show the latest run
eng logs show eng-git-sync-all        # match by unique prefix
eng logs show --tail 50           # last 50 lines only
eng logs show eng-system-update -f    # stream new lines until Ctrl+C
eng logs clean            # delete all session logs
```

## Tips

- Prefer `eng logs show` over `-v` re-runs when diagnosing a failure.
- In scripts/CI, logs are still captured; the terminal stays quiet.
- File logging is skipped in tests and never blocks a command on I/O errors.

## See also

- [Manage repositories](manage-repositories.md)
- [Command reference: logs](../reference/cli/eng_logs.md)
