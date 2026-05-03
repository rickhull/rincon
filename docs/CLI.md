# CLI Reference

Action enumeration sourced from `internal/cli/kinds.go` and `cmd/rincon/main.go`.

## Categories

### Query / Info

Actions that read local state and require no arguments.

| Action | Handler | Description |
|---|---|---|
| `tools` | `runTools` | Print available CLI tools from `$PATH` |
| `status` | `runStatus` | Summarize discovered project, harness, key, forge, and capability readiness; `verbose=1` appends reachability |
| `diagnostics` | `runDiagnostics` | Print environment: paths, config, tools, forges |
| `capabilities` | `runCapabilities` | List capabilities and resolved harness availability |
| `forge` | `runForge` | List known forges, or detail for a single forge with `forge=KEY` |
| `init` | `runInit` | Create missing repo-local `.rincon.toml`, `.rincon/outcomes/`, and `RINCON.md` |

### Forge Management

Enable or disable forge entries in config.

| Action | Handler | Description |
|---|---|---|
| `enable_forge` | `runEnableForge` | Mark a forge as enabled (requires `forge=KEY`) |
| `disable_forge` | `runDisableForge` | Mark a forge as disabled (requires `forge=KEY`) |

### Setup / Auth

Registration, credential storage, and token management. These do not resolve
forge defaults.

| Action | Handler | Description |
|---|---|---|
| `setup_wizard` | `runSetupWizard` | Interactive GitHub App registration |
| `ensure_setup` | `runEnsureSetup` | Verify or repair GitHub App setup |
| `start_over` | `runStartOver` | Wipe config and credentials |
| `token` | `runToken` | Store a forge token (`forge=KEY value=TOKEN` or `cli=NAME value=TOKEN`) |
| `mint_token` | `runMintToken` | Mint a GitHub App installation token (requires `cli=gh`) |
| `shell` | `runShell` | Spawn `$SHELL` with `GH_TOKEN` set (requires `cli=gh`) |

### Artifact Operations

Create, read, update, close artifacts on a forge. These resolve forge defaults
and require a route selector (`forge=KEY` or `host=HOST` or `cli=NAME`).

| Action | Handler | Description |
|---|---|---|
| `list` | `runList` | List artifacts matching `artifact=KIND` and `state=STATE` |
| `create` | `runCreate` | Create an artifact (`dry_run=1` prints params without executing) |
| `read` | `runRead` | Read a single artifact by `id=N` |
| `select` | `runSelect` | Find an artifact by `label=NAME` |
| `comment` | `runComment` | Add a comment (`dry_run=1` prints params) |
| `update` | `runUpdate` | Update artifact fields (title, body, etc.) |
| `label` | `runLabel` | Manage labels (`add=TAGS`, `remove=TAGS`) |
| `close` | `runClose` | Close an artifact by `id=N` |
| `reopen` | `runReopen` | Reopen an artifact by `id=N` |

### Verification

Run checks against forge and harness/provider surfaces.

| Action | Handler | Description |
|---|---|---|
| `verify_auth` | `runVerifyAuth` | Check CLI authentication status |
| `verify_git` | `runVerifyGit` | Check local git state |
| `verify_repo` | `runVerifyRepo` | Check repository access and metadata |
| `verify_label` | `runVerifyLabel` | Check that a label exists on the repository |
| `reachability` | `runReachability` | Print a line-oriented reachability table for forge and harness/provider HTTP surfaces |
| `verify_all` | `runVerifyAll` | Run all verification checks |

`verify_*`, `verify_all`, and `reachability` now emit human-oriented,
line-oriented output by default. A future `format=` switch may add JSON
or other machine-oriented formats explicitly.

### Repository

| Action | Handler | Description |
|---|---|---|
| `list_repos` | `runListRepos` | List accessible repositories for the authenticated user |

### Harness

Run bounded agent tasks. These do not resolve forge defaults.

| Action | Handler | Description |
|---|---|---|
| `run` | `runHarnessTask` | Run a bounded agent task with a free-form embedded prompt (see `task=`, `model=`, `mode=`, `harness=`, `timeout=`) |
| `run check` | `runHarnessCheck` | Verify that the resolved harness command is on PATH |
| `do` | `runDo` | Run a capability from the catalog (see `name=`, `file=`, `files=`, `diff_base=`, `diff_head=`, `harness=`); see `docs/CAPABILITIES.md` |
| `tick` | `runTick` | Select the next configured work item; `dry_run=1` previews, default runs the selected item |
| `providers` | `runProviders` | List generated provider catalog entries |
| `models` | `runModels` | List embedded generated model catalog; `filter=KEY` accepts provider keys or aliases |
| `models refresh` | `runModelsRefresh` | Fetch live provider `/models` endpoints into the optional runtime cache |
| `enable_gemini` | `runEnableGemini` | Configure `.gemini/settings.json` for headless use |

## Argument Keys

A subset; see `cli.Usage()` (`internal/cli/cli.go`) for the full list.

| Key | Use | Default |
|---|---|---|
| `forge=KEY` | Forge identifier (e.g. `github`) | — |
| `host=HOSTNAME` | Forge hostname | — |
| `cli=NAME` | CLI name: `gh`, `glab`, `fj`, `tea` | — |
| `repo=OWNER/REPO` | Repository pair | — |
| `artifact=KIND` | `issue` or `pull_request` | `pull_request` |
| `state=STATE` | `open`, `closed`, or `all` | `open` |
| `id=N` | Artifact number | — |
| `title=TEXT` | Artifact title | — |
| `body=TEXT` | Artifact body | — |
| `comment_body=TEXT` | Comment body | — |
| `label=NAME` | Label name | `rincon` |
| `add=TEXT`, `remove=TEXT` | Label add/remove | — |
| `marker=TEXT` | Backlog marker format | — |
| `head_branch=NAME` | PR head branch | — |
| `base_branch=NAME` | PR base branch | `main` |
| `dry_run=1` | Print would-be call without executing | `0` |
| `filter=NAME` | Query filter (e.g. `enabled`) | — |
| `limit=N` | Max results for `list` | `20` |
| `value=TEXT` | Token or secret value | — |
| `task=FILE` | Task prompt file (legacy `run`) | `task_cwd_list.txt` |
| `harness=NAME` | Harness to use (`claude`, `codex`, `dirac`, `gemini`, `llm`, `opencode`, `pi`) | (auto, by capability priority) |
| `model=NAME` | Override `{model}` for `dirac`/`pi`/`opencode`/`llm` (commercial harnesses ignore) | provider catalog default |
| `mode=NAME` | `dev`, `run`, or `research` | `dev` |
| `timeout=SECONDS` | Hard timeout | `900` |
| `level=NAME` | Reachability level: `network`, `auth`, `key`, or `model` | `network` |
| `work_item_id=ID` | Optional work item identifier | — |
| `repo_path=PATH` | Local repo path | current directory |
| `outcome_dir=PATH` | Outcome JSON output directory | `.rincon/outcomes` |
| `selector=NAME` | Queue selector for `tick`; currently `oldest-labeled` | `oldest-labeled` |
| `name=CAPABILITY` | Capability for `do` | — |
| `file=PATH` | Input file for `input=file` capabilities | — |
| `files=PATH,PATH` | Input files for `input=files` capabilities | — |
| `diff_base=REF` | Base ref for `input=diff` capabilities | repo default branch |
| `diff_head=REF` | Head ref for `input=diff` capabilities | `HEAD` |
| `verbose=1` | Append detail for summary actions such as `status` | `0` |

Environment variables (`RINCON_*`) set defaults for most of these; see
`applyEnvDefaults` in `internal/cli/cli.go`.

## Repo-Local Defaults

Most actions now discover the target project before dispatch:

1. walk upward from the current directory for `.rincon.toml`
2. fall back to the git worktree root when no config is found
3. fill missing/default CLI config from `.rincon.toml`
4. keep explicit `key=value` arguments and env-derived non-default values
   as higher-priority overrides

Supported repo-local sections are:

- `[forge]`: `forge`, `repo`, `hostname`, `cli`, `label`
- `[agent]`: `harness`, `provider`, `model`, `mode`, `outcome_dir`,
  `timeout_seconds`, `instructions`
- `[queue]`: `selector`, `state`, `limit`, `label`
- `[state]`: `dir`, `outcome_dir`
- `[guardrails]`: `require_clean_worktree`, `allow_push`,
  `allowed_paths`, `blocked_paths`

Only fields already connected to CLI config affect behavior today. The
remaining fields are parsed so the repo control-plane schema can grow without
breaking existing config files.

`rincon init` bootstraps the repo-local control plane. It creates missing
files/directories and reports existing ones without overwriting:

- `.rincon.toml`
- `.rincon/outcomes/`
- `RINCON.md`

`rincon tick dry_run=1` uses repo-local queue defaults to select one work
item without running an agent. The first implemented selector is
`oldest-labeled`, which selects the oldest open forge issue with the
configured label and maps it to `triage_issue`.

`rincon tick` takes a per-repo lock under `.rincon/`, runs the selected
`triage_issue`, posts the configured comment output, writes normal
`outcome.json`, and records the last tick in `.rincon/state.json`.

## Implementation Notes

- `token` is defined as an `ActionName` in `kinds.go` but dispatched outside the
  `actionHandlers` map (see `main.go:71-73`).
- `run check` is a two-word action normalized to `run_check` in `main.go:63-66`.
- Forge defaults are resolved only for actions listed in `shouldResolveForgeDefaults`
  (`main.go:99-108`): artifact operations, verification, and `list_repos`.
- `do` uses repo-local config for `repo_path`, harness/provider/model defaults,
  outcome directory, and forge fields needed by forge output channels.
