# Sync dotfiles with Bitwarden Secrets Manager

Git supplies the manifests and templates. Bitwarden stores values. ENG writes local files with mode 0600.
Applications read those files directly, so they keep working offline after a successful pull.

## Configure a machine

1. Install ENG and the [Bitwarden Secrets Manager CLI](https://bitwarden.com/help/secrets-manager-cli/).
2. In Secrets Manager, grant a [machine account](https://bitwarden.com/help/machine-accounts/) read access
   to the required projects. Grant write access only to machines that upload changes. Create a separate
   access token for the device. Project permissions determine access, even when ENG skips a branch.
3. Run `eng dotfiles secrets init` and paste the token at the hidden prompt. This checks authentication
   and stores it in macOS Keychain or Linux Secret Service. On a headless host use
   `eng dotfiles secrets init --file` for a plaintext 0600 file at `~/.config/eng/bws-token`.
4. Run `eng setup dotfiles` for a new installation or `eng dotfiles sync` on an existing machine.
   Run `eng dotfiles secrets doctor` to check the mappings.

An exported `BWS_ACCESS_TOKEN` takes precedence over the file, then the keychain. Remove stale exports
when switching credentials. Never commit a token. A project ID cannot authenticate a machine.

## Daily use

```sh
eng dotfiles sync
eng dotfiles secrets list
eng dotfiles secrets status
eng dotfiles secrets pull --dry-run
eng dotfiles secrets pull
eng dotfiles secrets push shared/example/API_KEY --dry-run
eng dotfiles secrets push shared/example/API_KEY
```

Setup and sync pull automatically when the shared manifest exists. Fetch alone never writes secrets.
Use `eng dotfiles sync --no-secrets` for Git only. The aliases restore and backup mean pull and push.
Push asks for confirmation. Review the source file, project and names first. The bws CLI passes
write values as process arguments. Use the Bitwarden web app on systems where process arguments
may be visible to others. Bulk pushes skip static templates and report the skipped files.
A named push of a template key fails. Edit template values in Bitwarden and pull.
With ENG 1.68.0, bulk push stops if the manifest includes templates. Use a named raw or env
key outside the template prefix or edit values in Bitwarden instead.

## Register a secret

Use `bin/secrets/shared.manifest` on every branch. ENG also loads work.manifest on work or
server.manifest on server. Each manifest has its own project header. A global override applies
to all selected manifests, with `--project-id` ahead of `BWS_PROJECT_ID`. Use `--manifest`
to select one file and `--root` to choose an isolated worktree.

```text
# Project UUID: <project-uuid>
.config/example/.env|shared/example|API_KEY
@raw:.config/example/token|shared/example|TOKEN
@template:.config/example/config.json|shared/example|PASSWORD
```

Ignore each destination in Git before using it. Create the corresponding prefix/key in Bitwarden.
Track an adjacent .example for a new env file. Existing env files retain unmanaged lines.
Use simple single-line assignments. Raw files hold one value and a newline. For static JSON or YAML
put `{{ secret "shared/example/PASSWORD" }}` in place of the whole scalar without surrounding quotes
in the adjacent .tmpl file. In XML place it in element text. Only register trusted destinations.

## Recover from a failure

Git may already have updated. Check `bws --version`, network access, the live branch and project grants.
Run doctor and retry pull. Missing values stop rendering before writes. Writes are atomic per file.
A changed file or token can trigger a conflict because ENG compares keyed file fingerprints under
`~/.local/state/eng/dotfiles`. Review the local file privately. Push the desired local value or
preview `eng dotfiles secrets pull --force --dry-run` before repeating without --dry-run to accept
Bitwarden values. Force applies to all selected files. Reopen the shell or reload affected services.
