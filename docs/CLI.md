# CLI Reference

Action enumeration sourced from `internal/cli/kinds.go` and `cmd/rincon/main.go`.

## Categories

### Query / Info

Actions that read local state and require no arguments.

| Action | Handler | Description |
|---|---|---|
| `tools` | `runTools` | Print available CLI tools from `$PATH` |
| `diagnostics` | `runDiagnostics` | Print environment: paths, config, tools, forges |
| `capabilities` | `runCapabilities` | List capabilities and resolved harness availability |
| `forge` | `runForge` | List known forges, or detail for a single forge with `forge=KEY` |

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

Run checks against a forge. These resolve forge defaults and require a route
selector. All output is JSON.

| Action | Handler | Description |
|---|---|---|
| `verify_auth` | `runVerifyAuth` | Check CLI authentication status |
| `verify_git` | `runVerifyGit` | Check local git state |
| `verify_repo` | `runVerifyRepo` | Check repository access and metadata |
| `verify_label` | `runVerifyLabel` | Check that a label exists on the repository |
| `verify_all` | `runVerifyAll` | Run all verification checks |

### Repository

| Action | Handler | Description |
|---|---|---|
| `list_repos` | `runListRepos` | List accessible repositories for the authenticated user |

### Harness

Run bounded agent tasks. These do not resolve forge defaults.

| Action | Handler | Description |
|---|---|---|
| `run` | `runHarnessTask` | Run a bounded agent task with a free-form embedded prompt (see `task=`, `model=`, `mode=`, `harness=`, `timeout=`) |
| `run check` | `runHarnessCheck` | Probe the agent backend (exit 0 = ready) |
| `do` | `runDo` | Run a capability from the catalog (see `name=`, `file=`, `files=`, `diff_base=`, `diff_head=`, `harness=`); see `docs/CAPABILITIES.md` |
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
| `harness=NAME` | Harness to use (`claude`, `codex`, `gemini`, `llm`, `opencode`, `pi`) | (auto, by capability priority) |
| `model=NAME` | Model name | `claude-sonnet` |
| `mode=NAME` | `dev`, `run`, or `research` | `dev` |
| `timeout=SECONDS` | Hard timeout | `900` |
| `work_item_id=ID` | Optional work item identifier | — |
| `repo_path=PATH` | Local repo path | current directory |
| `outcome_dir=PATH` | Outcome JSON output directory | `.rincon/outcomes` |
| `name=CAPABILITY` | Capability for `do` | — |
| `file=PATH` | Input file for `input=file` capabilities | — |
| `files=PATH,PATH` | Input files for `input=files` capabilities | — |
| `diff_base=REF` | Base ref for `input=diff` capabilities | `main` |
| `diff_head=REF` | Head ref for `input=diff` capabilities | `HEAD` |

Environment variables (`RINCON_*`) set defaults for most of these; see
`applyEnvDefaults` in `internal/cli/cli.go`.

## Implementation Notes

- `token` is defined as an `ActionName` in `kinds.go` but dispatched outside the
  `actionHandlers` map (see `main.go:71-73`).
- `run check` is a two-word action normalized to `run_check` in `main.go:63-66`.
- Forge defaults are resolved only for actions listed in `shouldResolveForgeDefaults`
  (`main.go:99-108`): artifact operations, verification, and `list_repos`.
- `do` does not resolve forge defaults — output is `report` only in the MVP-2
  slate. Forge-channel output (issue / PR / comment) lands in MVP-3.
