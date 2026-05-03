# User Story And Deployment Plan

## Implementation Status

Partial. Basic `.rincon.toml` loading exists (`internal/config/config.go`)
with `[forge]` and `[harness]` blocks. Forge detection from git remotes is
implemented (`internal/diagnostics/diagnostics.go`). The `init_forge` and
`update_forge` actions write `[forge]` to `.rincon.toml.

Not yet implemented: `rincon init`, `rincon doctor`, project discovery
(walking upward for `.rincon.toml`), `[agent]`/`[queue]`/`[guardrails]`/
`[reporting]` config sections, guardrails enforcement, RINCON.md injection,
packaging cleanup.

## Goal

Rincon should be easy to install once and then use from inside any target
repository. A user should not need to understand Rincon's source tree after
installation. The mental model should be:

- `rincon` is the installed tool
- `unicorn` is the target repository being managed
- user-level Rincon config stores auth and machine defaults
- target-repo Rincon config stores workflow policy, guardrails, and queue rules

The current Go CLI is a solid developer tool, but the intended product shape is
an installed command that discovers target-repo configuration from the current
working directory.

## Primary User Story

A new user clones Rincon, builds it, and installs it:

```sh
git clone https://example.invalid/rincon.git
cd rincon
just build
just install
```

They have a separate repository, `unicorn`, that they want Rincon to manage:

```sh
cd ~/src/unicorn
rincon init
```

`rincon init` creates:

```text
unicorn/
  .rincon.toml
  RINCON.md
  .rincon/
    outcomes/
```

Then the user can run:

```sh
rincon doctor
rincon verify all
rincon select
rincon run
```

without repeatedly supplying `repo=OWNER/unicorn`, `repo_path=$PWD`, prompt file
paths, labels, models, or harness settings.

Explicit `key=value` arguments remain useful as one-shot overrides:

```sh
rincon run mode=research model=gpt-5.4
rincon verify all repo=OWNER/other-repo
```

## Configuration Boundaries

### User-Level Config

Stored under `${XDG_CONFIG_HOME:-$HOME/.config}/rincon`.

Use it for machine/user secrets and defaults:

- GitHub App client ID
- GitHub App installation ID, when account-scoped
- PEM path
- token cache
- default forge or host
- default harness/model/mode, if the user wants global defaults

This config should not contain target-repo workflow policy.

### Target-Repo Config

Stored in the managed repository, initially as `.rincon.toml`.

Use it for repo-specific behavior:

- forge repo identity, e.g. `OWNER/unicorn`
- default artifact type
- public label and hidden marker
- agent harness/model/mode defaults
- instruction file path, usually `RINCON.md`
- outcome directory
- queue selection policy
- guardrails around paths, pushes, dirty worktrees, and command execution

### Target-Repo Instructions

Stored in `RINCON.md`.

Use it for human-readable agent workflow instructions:

- project-specific testing commands
- queue semantics
- review and commit expectations
- coding conventions
- files or subsystems requiring special care
- escalation rules for risky changes

`RINCON.md` should be included in `rincon run` prompts by default when present.

## Proposed `.rincon.toml`

```toml
[repo]
forge = "github"
name = "OWNER/unicorn"
artifact = "issue"
label = "rincon"

[agent]
harness = "codex"
model = "gpt-5.4"
mode = "dev"
instructions = "RINCON.md"
outcome_dir = ".rincon/outcomes"

[guardrails]
require_clean_worktree = true
allow_push = false
allowed_paths = ["src/", "test/", "docs/"]
blocked_paths = [".github/workflows/release.yml"]

[queue]
selector = "oldest-labeled"
state = "open"
limit = 20
```

The exact schema can evolve, but the first version should support enough fields
to remove repetitive `key=value` arguments for normal usage.

## Naming Model

Use names that distinguish forge identity from local filesystem identity:

- `repo` or `repo.name`: forge repository, e.g. `OWNER/unicorn`
- `repo_path`: local checkout path
- `instructions`: target-repo instruction file, usually `RINCON.md`
- `outcome_dir`: local output directory, usually `.rincon/outcomes`
- `RINCON_ROOT`: Rincon install root, not target repo root

Avoid `REPO_ROOT`. It is ambiguous and currently unused.

## Desired Command Surface

### `rincon init`

Initializes the current directory as a Rincon-managed target repo.

Responsibilities:

- detect the git remote and infer `repo.name` when possible
- create `.rincon.toml` if missing
- create `RINCON.md` if missing
- create `.rincon/outcomes/`
- avoid overwriting existing files without an explicit force option

### `rincon doctor`

A human-readable readiness check for the current target repo.

Responsibilities:

- show discovered project root
- show config file path and loaded values
- show inferred forge repo and local `repo_path`
- show user-level auth/config paths
- run local tool checks
- run forge route resolution
- report missing setup actions clearly

`diagnostics` can remain a lower-level local environment report. `doctor` should
be the new user-facing command.

### `rincon verify all`

Should work from inside the target repo using `.rincon.toml` defaults.

### `rincon select`

Should use queue defaults from `.rincon.toml`.

### `rincon run`

Should use:

- `repo.name` as forge repo
- current project root as `repo_path`
- `agent.instructions` as the repo-local instruction file
- `agent.outcome_dir` as outcome location
- `agent.*` defaults for harness/model/mode
- `queue.*` defaults when it selects a work item

## Implementation Plan

### Phase 1: Target Project Discovery

Add a package, likely `internal/project`, that discovers the target repository.

Scope:

- walk upward from cwd looking for `.rincon.toml`
- if no config exists, still identify the git worktree root when possible
- expose a typed `Project` value with:
  - `Root`
  - `ConfigPath`
  - `ConfigFound`
  - `GitRoot`
  - `GitRemote`
- do not change command behavior yet except through tests

Tests:

- discovers `.rincon.toml` from nested directories
- finds git root when no config exists
- handles non-git directories cleanly
- does not read user-level secrets

### Phase 2: TOML Config Loading And Merge

Add target-repo config loading.

Scope:

- choose a TOML parser or implement a deliberately small parser if avoiding a
  dependency is preferred
- define typed config structs for `[repo]`, `[agent]`, `[guardrails]`, `[queue]`
- merge order:
  1. built-in defaults
  2. user-level env/config defaults
  3. `.rincon.toml`
  4. environment variables
  5. explicit `key=value` args
- keep existing `key=value` CLI behavior as the top-priority override

Tests:

- loads example `.rincon.toml`
- applies config defaults to `cli.Config`
- explicit args override file values
- env vars override file values where current behavior expects that
- malformed TOML reports a clear error

### Phase 3: `rincon init`

Add an initialization command.

Scope:

- create `.rincon.toml` with inferred values when possible
- create `RINCON.md` with a useful starter template
- create `.rincon/outcomes/`
- infer `repo.name` from `git remote get-url origin` for common GitHub URL forms
- fail safely if files exist, unless a future `force=1` option is added

Tests:

- initializes an empty git repo with expected files
- infers `OWNER/REPO` from HTTPS and SSH remotes
- does not overwrite existing `.rincon.toml` or `RINCON.md`
- generated config can be loaded by Phase 2 loader

### Phase 4: `rincon doctor`

Add a user-facing readiness check.

Scope:

- summarize project discovery
- summarize loaded config and effective values
- run local diagnostics
- run forge route resolution
- check instruction file existence
- check outcome directory writability
- optionally call existing verify checks when `repo.name` is available

Tests:

- reports missing `.rincon.toml` with actionable text
- reports valid initialized repo as ready enough for local actions
- reports missing auth separately from malformed project config
- output is stable enough for snapshots or substring assertions

### Phase 5: Make Existing Commands Project-Aware

Apply target-repo config to normal commands.

Scope:

- `verify all` should work from inside target repo without `repo=...`
- `select` should use `[queue]` defaults
- `run` should use `[agent]` and `[repo]` defaults
- keep all existing explicit `key=value` invocations working

Tests:

- `rincon verify all` uses `.rincon.toml` repo defaults
- `rincon select` uses configured label/state/limit
- `rincon run` uses configured harness/model/mode/outcome dir
- explicit `repo=...`, `label=...`, `mode=...` override file values

### Phase 6: First-Class `RINCON.md` Prompt Input

Make target-repo instructions part of `run`.

Scope:

- load `agent.instructions`, defaulting to `RINCON.md`
- include instructions in the full prompt after Rincon's built-in preamble and
  before the task/work item body
- define behavior when the file is missing:
  - warn for non-run commands
  - fail for `run` unless explicitly disabled
- decide whether `task=` remains a file under Rincon's install root or becomes
  repo-relative by default

Tests:

- `run` includes `RINCON.md` content in the prompt passed to backend
- missing instructions fail clearly
- explicit `task=` keeps working
- repo-relative and install-root prompt files are unambiguous

### Phase 7: Guardrails Enforcement

Start enforcing the repo-local guardrail config.

Scope:

- check clean worktree before `run` when required
- prevent runs when blocked paths are already modified, if applicable
- pass allowed/blocked path rules into backend prompts
- optionally add preflight checks after an agent run before marking success

Tests:

- dirty worktree blocks `run` when `require_clean_worktree=true`
- allowed/blocked paths are surfaced to prompts
- guardrails can be disabled explicitly for development

### Phase 8: Packaging Cleanup

Reduce install-root dependence where possible.

Scope:

- keep forge metadata embedded
- consider embedding default prompt templates
- keep `RINCON_ROOT` only for assets that truly remain external
- document binary-release installation separately from source checkout install

Tests:

- built binary can run `rincon forge list` outside the source tree
- built binary can run `doctor` in a target repo without `RINCON_ROOT`, if all
  required assets are embedded or discoverable
- `just install` remains functional

## Acceptance Criteria

A user can clone/build/install Rincon, then manage `unicorn` with:

```sh
cd ~/src/unicorn
rincon init
$EDITOR .rincon.toml RINCON.md
rincon doctor
rincon verify all
rincon run
```

No command in that path should require the user to know Rincon's source-tree
layout, pass `repo_path=$PWD`, or manually repeat `repo=OWNER/unicorn` after
initialization.

## Open Questions

- Should `.rincon.toml` be the final config name, or should it live under
  `.rincon/config.toml`?
- Should `RINCON.md` be the default instruction filename, or should it be
  `.rincon/instructions.md` to avoid root clutter?
- Should `rincon init` infer GitHub only at first, or support all embedded forge
  hostnames immediately?
- Should task files be repo-relative by default, install-root-relative by
  default, or explicitly namespaced?
- Should user-level config be TOML too, or should the current shell-style
  `rincon.config` remain for secrets compatibility?
