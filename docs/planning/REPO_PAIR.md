# Repo-Local Rincon Pair

## Implementation Status

Partial. `internal/config/config.go` loads `.rincon.toml` with `[forge]` and
`[harness]` blocks. The `[forge]` block (`ForgeConfig`) has `Forge`, `Repo`,
`Label`, `Hostname`, `CLI`. The `[harness]` block (`HarnessConfig`) has
`Command`, `Args`, `TimeoutSeconds`. The `rincon init_forge` action writes
`[forge]` from git remote detection. The `rincon update_forge` action updates
`[forge]` fields from CLI args.

Not yet implemented: `[agent]`, `[queue]`, `[guardrails]`, `[reporting]`
sections; `rincon init` (full pair creation); `rincon doctor` (pair
validation); discovery rules (walking upward for `.rincon.toml`); merge and
precedence beyond basic config loading.

## Problem

Rincon needs repo-specific context to safely run agents against a target
repository, but that context has two different shapes:

1. deterministic configuration that Rincon itself must parse, validate, merge,
   and enforce
2. human-readable operating instructions that an agent should read and follow

Keeping both kinds of data in one file makes either the machine side brittle or
the human side awkward. A single prose file cannot reliably express policy such
as allowed paths, queue selectors, labels, model defaults, or outcome locations.
A single structured config file is a poor place for nuanced agent instructions,
project conventions, escalation rules, and workflow expectations.

Rincon also needs a clean separation between:

- user-level configuration: credentials, auth, token cache, machine defaults
- repo-level configuration: target repo identity, queue rules, guardrails, agent
  defaults, and project workflow instructions

Without a repo-local convention, users must repeatedly pass `repo=...`,
`repo_path=...`, `label=...`, `mode=...`, `task=...`, and other parameters by
hand or through ad hoc scripts. That makes Rincon feel like a developer utility
rather than an installed tool that can manage many repositories.

## General Solution

Use a repo-local pair:

```text
unicorn/
  .rincon.toml
  RINCON.md
```

The files have distinct responsibilities:

- `.rincon.toml` is machine-readable Rincon policy and defaults.
- `RINCON.md` is human/agent-readable workflow guidance.

This pair should be created by `rincon init`, checked by `rincon doctor`, and
loaded automatically by normal commands when run from inside the target repo.

The pair is sufficient for the first product shape because Rincon's repo-local
needs naturally split into two buckets:

- values Rincon must enforce or use as command defaults
- instructions the agent must understand in natural language

Runtime state should live under `.rincon/` rather than in either source file:

```text
unicorn/
  .rincon/
    outcomes/
    runs/        # optional future directory
    cache/       # optional future directory
```

## Format

`.rincon.toml` uses TOML.

Rincon should treat TOML as the repo-local config contract, not as an open
format choice. The schema should stay small and typed so config can be loaded
into Go structs, validated clearly, and documented precisely.

Design rules:

- prefer explicit section names over deeply nested structures
- keep values simple: strings, booleans, integers, and string arrays
- avoid inventing expression syntax or policy mini-languages
- make every field optional unless Rincon cannot infer a safe value
- report malformed or unknown fields with actionable errors

## Proposed Files

### `.rincon.toml`

Purpose: repo-local, machine-readable configuration.

The file should answer:

- What forge repository is this?
- What queue should Rincon inspect?
- What defaults should Rincon use when running an agent?
- What safety rules must Rincon enforce?
- Where should Rincon write local output?

Example:

```toml
[repo]
forge = "github"
name = "OWNER/unicorn"
artifact = "issue"
label = "rincon"
marker = "<!-- rincon -->"

[agent]
harness = "codex"
model = "gpt-5.4"
mode = "dev"
instructions = "RINCON.md"
outcome_dir = ".rincon/outcomes"

[queue]
selector = "oldest-labeled"
state = "open"
limit = 20

[guardrails]
require_clean_worktree = true
allow_push = false
allowed_paths = ["src/", "test/", "docs/"]
blocked_paths = [".github/workflows/release.yml"]

[reporting]
comment_on_success = true
comment_on_failure = true
close_on_success = false
add_labels_on_success = ["rincon-done"]
remove_labels_on_success = ["rincon"]
```

### `RINCON.md`

Purpose: repo-local instructions for the agent and for humans reviewing Rincon
behavior.

The file should answer:

- What is this project?
- How should an agent select and execute work?
- What commands verify correctness?
- What files or subsystems require care?
- What should the agent do when blocked?
- What should a successful outcome look like?

Example outline:

```md
# Rincon Instructions

## Project Context
Briefly describe the project and architecture.

## Workflow Queue
Explain what Rincon-labeled issues mean and how to interpret them.

## Execution Rules
Describe branch naming, commit expectations, and review behavior.

## Validation
List test, lint, build, or manual verification commands.

## Guardrails
Describe areas the agent should avoid or escalate before changing.

## Reporting
Describe expected comments, summaries, labels, or closure behavior.
```

## Proposed Schema

### `[repo]`

Required or strongly recommended:

- `forge`: embedded forge key, e.g. `github`
- `name`: forge repo identifier, e.g. `OWNER/unicorn`

Optional:

- `host`: explicit forge hostname override
- `cli`: explicit CLI override
- `artifact`: default artifact type, initially `issue` or `pull_request`
- `label`: public queue label, default `rincon`
- `marker`: hidden body marker override

### `[agent]`

Recommended:

- `harness`: configured in `.rincon.toml` (pi, codex, etc.)
- `model`: backend model name
- `mode`: `dev`, `run`, or `research`
- `instructions`: path to Markdown instruction file, default `RINCON.md`
- `outcome_dir`: path for outcome JSON, default `.rincon/outcomes`

Possible future fields:

- `timeout`: seconds
- `task`: default task prompt
- `commit_policy`: `never`, `allowed`, `required`

### `[queue]`

Recommended:

- `selector`: initial value `oldest-labeled`
- `state`: default `open`
- `limit`: number of artifacts to inspect

Possible future fields:

- `priority_labels`: ordered labels that influence selection
- `skip_labels`: labels to exclude
- `assignee`: optional filter
- `milestone`: optional filter

### `[guardrails]`

Recommended:

- `require_clean_worktree`: block `run` if local tree is dirty
- `allow_push`: whether Rincon may push branches
- `allowed_paths`: path prefixes agents may edit
- `blocked_paths`: path prefixes agents may not edit

Possible future fields:

- `require_tests`: commands or named checks required before success
- `max_files_changed`: simple blast-radius limit
- `max_lines_changed`: simple blast-radius limit
- `allow_network`: mode-specific network policy hint

### `[reporting]`

Recommended later, not necessarily v1:

- `comment_on_success`
- `comment_on_failure`
- `close_on_success`
- `add_labels_on_success`
- `remove_labels_on_success`

This section should wait until outcome semantics are stable.

## Merge And Precedence

Suggested precedence, lowest to highest:

1. built-in defaults
2. user-level Rincon config
3. `.rincon.toml`
4. environment variables
5. explicit `key=value` args

Rationale:

- built-ins make the tool usable
- user-level config captures machine preferences and secrets
- repo-local config captures target-repo policy
- env vars support systemd and automation
- explicit args should always win for one-off invocations

## Discovery Rules

When a command is run, Rincon should discover the target project as follows:

1. start at cwd
2. walk upward looking for `.rincon.toml`
3. if found, that directory is the project root
4. if not found, ask git for the worktree root
5. if a git root exists, use it as `repo_path` but mark config as missing
6. if neither exists, operate only for commands that do not need a target repo

Commands that should use discovery:

- `doctor`
- `verify all`
- `select`
- `run`
- artifact operations when `repo=` is omitted

Commands that do not need discovery:

- `tools`
- `diagnostics`
- `auth setup`
- `auth ensure`
- `forge ...`

## Generated Runtime State

Do not store runtime state in `.rincon.toml` or `RINCON.md`.

Use `.rincon/` for generated files:

```text
.rincon/
  outcomes/        # outcome JSON from runs
  runs/            # optional future per-run logs/artifacts
  cache/           # optional future repo-local cache
```

`.rincon/outcomes/` may be committed or ignored depending on the user's desired
audit model. `rincon init` should probably add comments explaining the choice
rather than silently editing `.gitignore`.

## Validation Strategy

`rincon doctor` should validate the pair:

- `.rincon.toml` exists and parses
- required fields are present or inferable
- `repo.name` is valid enough for the selected forge
- `agent.instructions` exists
- `agent.outcome_dir` is writable or creatable
- `guardrails.allowed_paths` and `blocked_paths` are relative paths
- selected forge resolves to host/CLI metadata
- configured harness is available or clearly missing

Errors should be actionable. Warnings should be used for optional readiness
issues, such as missing auth for commands that do not immediately need auth.

## Open Questions

- Should the config file be `.rincon.toml` or `.rincon/config.toml`?
- Should instructions be `RINCON.md` or `.rincon/instructions.md`?
- Should `RINCON.md` be required for `run`, or only recommended?
- Should generated outcomes be committed by default or ignored by default?
- Should repo-local config ever include secrets? Initial answer: no.
- Should TOML schema versioning be explicit, e.g. `version = 1`?

## Initial Implementation Proposal

1. Add config discovery and typed TOML loading.
2. Add `rincon init` to generate the pair.
3. Add `rincon doctor` to validate the pair.
4. Apply `.rincon.toml` defaults to `verify`, `select`, and `run`.
5. Include `RINCON.md` in `run` prompt composition.
6. Enforce minimal guardrails: clean worktree and blocked paths.

This keeps the first implementation focused on onboarding and safety rather than
full scheduling/reporting semantics.
