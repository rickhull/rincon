# Rincon CLI Walkthrough

A guided tour through `bin/rincon`, hitting actions from every major category.
The main walkthrough assumes GitHub via `gh` — the dominant forge and CLI.

---

## 1. Getting Your Bearings

No args needed. These read local state and tell you what you're working with.

### tools

```sh
rincon tools
```

```
gh: /home/user/.local/bin/gh
glab: not found
git: /usr/bin/git
...
```

### diagnostics

```sh
rincon diagnostics
```

Prints paths, config locations, tool availability, systemd state, and — most
usefully here — a `[git]` section that resolves the `origin` remote against
known forges:

```
[git]
origin: git@github.com:owner/repo.git
origin.hostname: github.com
origin.repo: owner/repo
origin.forge: github
origin.cli: gh
```

### forge

```sh
rincon forge
```

```
codeberg: codeberg.org (fj)
github: github.com (gh)
gitlab: gitlab.com (glab)
...
```

```sh
rincon forge forge=github
```

```
github.hostname=github.com
github.name=GitHub
github.cli=gh
```

---

## 2. Repo Configuration

These actions detect the forge from your git remotes and write `.rincon.toml`
in the current repository.

### detect_forge

```sh
rincon detect_forge
```

```
detected (unambiguous):
  remote:   origin
  url:      git@github.com:owner/repo.git
  forge:    github
  repo:     owner/repo

proposed [forge] for .rincon.toml:
  forge = "github"
  repo  = "owner/repo"
```

Shows what was found and what would be written. No files touched.

### init_forge

```sh
rincon init_forge
```

```
wrote [forge] to .rincon.toml
  forge = "github"
  repo  = "owner/repo"
```

Writes the detected config to `.rincon.toml`. Safe to re-run — existing
sections are preserved.

### update_forge

```sh
rincon update_forge label=rincon
```

```
updated [forge] in .rincon.toml
```

Patches individual fields in the `[forge]` section. Only the keys you provide
are changed. Use `hostname=` and `cli=` to override defaults for self-hosted
forges:

```sh
rincon update_forge hostname=gitlab.example.com cli=glab
```

---

## 3. Connecting to GitHub

Rincon authenticates to GitHub as a **GitHub App** — not as a personal user
via `gh auth login`. The setup wizard walks you through registering the app,
installing it on your account, and saving the credentials.

### setup_wizard

```sh
rincon setup_wizard
```

Interactive 10-step wizard that:

1. Prompts for an app name and homepage URL, then opens a pre-filled GitHub
   registration URL in your browser.
2. Guides you through downloading the private key (`.pem`) and recording the
   Client ID and Installation ID.
3. Writes credentials to `~/.config/rincon/rincon.config` and places the `.pem`
   at `~/.config/rincon/rincon.pem`.

Run this once. To verify or repair an existing install without starting over,
use `ensure_setup`. To wipe and redo from scratch, use `start_over`.

### ensure_setup

```sh
rincon ensure_setup
```

Checks that the config file and `.pem` are present and complete. Launches
`setup_wizard` automatically if anything is missing.

### verify_auth

```sh
rincon verify_auth forge=github
```

```json
{"host":"github.com","ok":true,"status":0,"token_valid":true}
```

### token

An alternative to the GitHub App flow: store a raw personal access token.

```sh
rincon token forge=github value=ghp_your_token_here
```

Re-run `verify_auth` to confirm.

---

## 4. Forge Management

**Enabled** forges are those you have opted into — the working set rincon will
use. **Allowed** is the per-operation gate: rincon checks that the target forge
is enabled before running any artifact operation.

The full table of known forges is visible in `rincon diagnostics`. Here we work
with the enabled subset.

### enable_forge

```sh
rincon enable_forge forge=github
```

Adds `github` to the enabled set.

### forge (enabled view)

```sh
rincon forge filter=enabled
```

```
github: github.com (gh)
```

### disable_forge

```sh
rincon disable_forge forge=github
```

Removes `github` from the enabled set.

> Once `.rincon.toml` contains a `[forge]` section (written by `init_forge`),
> the `forge=` argument is no longer required — rincon reads it from config.
> The remaining sections show explicit `forge=` for clarity.

---

## 5. Exploring Repositories

### list_repos

```sh
rincon list_repos forge=github
```

```json
["owner/repo-a","owner/repo-b","owner/repo-c"]
```

---

## 6. Working with Artifacts

Route selector (`forge=`, `host=`, or `cli=`) and `artifact=` are required
unless the forge is already set in `.rincon.toml`.

### verify_label

```sh
rincon verify_label forge=github repo=OWNER/REPO
```

```json
{"repo_present":true,"configured":true,"ok":false,"label":"rincon","labels":[...]}
```

Rincon tags every artifact it creates with a `rincon` label so that `select`
can find it later. `verify_label` checks whether that label already exists on
the target repo. `"ok":false` means the label is missing — create it next.

### create_label

```sh
rincon create_label forge=github repo=OWNER/REPO
```

Creates the `rincon` label on the target repo. Idempotent — safe to run if the
label already exists.

### list

```sh
rincon list forge=github artifact=issue repo=OWNER/REPO
```

```json
[{"number":1,"title":"First issue","state":"OPEN","url":"..."}]
```

Add `state=all` to include closed, or `limit=N` to control page size.

### create (dry run)

```sh
rincon create forge=github artifact=issue \
  repo=OWNER/REPO \
  title="Exploration issue" \
  body="Created during the rincon walkthrough" \
  dry_run=1
```

```json
{"action":"create","artifact":"issue","dry_run":true,"forge":"github",...}
```

### create

```sh
rincon create forge=github artifact=issue \
  repo=OWNER/REPO \
  title="Exploration issue" \
  body="Created during the rincon walkthrough"
```

```
https://github.com/OWNER/REPO/issues/1
```

The body is tagged with a `<!-- rincon:... -->` marker so `select` can find it.

### read

```sh
rincon read forge=github artifact=issue repo=OWNER/REPO id=1
```

```json
{"number":1,"title":"Exploration issue","state":"OPEN","body":"...","url":"..."}
```

### comment

```sh
rincon comment forge=github artifact=issue \
  repo=OWNER/REPO id=1 \
  comment_body="Reviewed during walkthrough"
```

```
https://github.com/OWNER/REPO/issues/1#issuecomment-...
```

### label

```sh
rincon label forge=github artifact=issue \
  repo=OWNER/REPO id=1 \
  add=bug
```

Use `remove=bug` to remove. Both `add=` and `remove=` accept comma-separated lists.

---

## 7. Full Verification

### verify_all

```sh
rincon verify_all forge=github repo=OWNER/REPO
```

```json
{"auth":{"ok":true},"git":{"ok":true},"repo":{"ok":true},"label":{"ok":true}}
```

---

## 8. Agent Tasks (Async Delegation)

The harness is Rincon's async delegation layer. Each task is a self-contained,
non-interactive agent run: the agent starts, does bounded work, exits. The
human reviews the outcome later — on their own time, not the agent's.

### run check

```sh
rincon run check harness=claude
```

Resolves the named harness from the merged invocation catalog
(embedded defaults overlaid with `.rincon.toml` `[harness.<name>]`
overrides) and verifies its `command` is on PATH. Exit 0 means the
binary is ready.

### run

```sh
rincon run repo=OWNER/REPO task=task_cwd_list.txt harness=claude mode=dev
```

Runs a bounded agent task using the named harness. Outcomes are
written to `.rincon/outcomes/`.

### do

```sh
rincon do name=review_file file=internal/adapter/gh.go
```

Dispatches a single capability from the catalog: looks up the entry,
picks the highest-priority installed harness, prepares the declared
input, composes the prompt, execs, prints stdout, and writes
`outcome.json`. See `docs/CAPABILITIES.md` for the full set.

---

## 9. Cross-Forge Auth

Rincon resolves `forge=KEY` to the correct hostname and CLI automatically.

### GitLab (`glab`)

```sh
rincon verify_auth forge=gitlab
rincon token forge=gitlab value=glpat_your_token_here
```

Self-hosted instances work the same way:

```sh
rincon verify_auth forge=kde
rincon verify_auth forge=freedesktop
```

### Codeberg (`fj`)

```sh
rincon verify_auth forge=codeberg
rincon token forge=codeberg value=your_fj_token
```

### Gitea (`tea`)

```sh
rincon verify_auth forge=gitea
rincon token forge=gitea value=your_tea_token
rincon verify_auth forge=fedoraproject
```

---

## Summary

| Step | Action | Category |
|---|---|---|
| 1 | `tools` | Query / Info |
| 2 | `diagnostics` | Query / Info |
| 3 | `forge` | Query / Info |
| 4 | `detect_forge` | Repo Config |
| 5 | `init_forge` | Repo Config |
| 6 | `update_forge` | Repo Config |
| 7 | `setup_wizard` | Setup / Auth |
| 8 | `ensure_setup` | Setup / Auth |
| 9 | `verify_auth` | Verification |
| 10 | `token` | Setup / Auth |
| 11 | `enable_forge` | Forge Management |
| 12 | `forge filter=enabled` | Forge Management |
| 13 | `disable_forge` | Forge Management |
| 14 | `list_repos` | Repository |
| 15 | `verify_label` | Verification |
| 16 | `create_label` | Artifact Operations |
| 17 | `list` | Artifact Operations |
| 18 | `create` (dry run) | Artifact Operations |
| 19 | `create` | Artifact Operations |
| 20 | `read` | Artifact Operations |
| 21 | `comment` | Artifact Operations |
| 22 | `label` | Artifact Operations |
| 23 | `verify_all` | Verification |
| 24 | `run check` | Harness |
| 25 | `run` | Harness |

25 actions, 8 categories.
