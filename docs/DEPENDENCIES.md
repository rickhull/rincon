# Dependencies

## Policy

Rincon should minimize what it installs, vendors, or provisions.

The project has two different dependency classes:

1. development dependencies needed to build and test Rincon itself
2. runtime integration dependencies selected by the user for their target repos

Rincon should manage the first class sparingly and should not manage the second
class by default.

## Development Dependencies

Development dependencies are tools required to work on this repository.

Appropriate examples:

- Go toolchain
- `just`, if using the repository `Justfile`
- small local test helpers, when they are part of the repository

Potentially appropriate examples:

- `jq`, if a developer recipe or documented manual flow still requires it

Development dependencies may appear in project-local tool files such as
`.mise.toml`, but only when they are needed for Rincon development rather than a
specific user's forge or agent setup.

## Runtime Integration Dependencies

Runtime integration dependencies are tools Rincon orchestrates on behalf of the
user.

Examples:

- `gh`
- `glab`
- `fj`
- `tea`
- `codex`
- `pi`
- `gemini`
- provider CLIs
- provider API keys
- forge auth sessions
- local token stores

These belong to the user's machine, account, and security model. Rincon should
not install or silently configure them.

Rincon may require these tools for a selected route, but the user chooses that
route. For example:

- GitHub artifact operations require `gh`
- GitLab artifact operations require `glab`
- Codeberg artifact operations require `fj`
- Gitea-compatible operations require `tea`
- `[harness]` in `.rincon.toml` requires the named command on PATH

## Runtime Behavior

When runtime integration dependencies are missing, Rincon should fail early and
clearly.

Expected behavior:

- discover the selected forge CLI
- discover the selected harness
- check required auth for the selected route
- report missing tools without mutating the system
- show the user what is missing and which route required it

Good errors:

```text
missing forge cli: glab
route requires forge=gitlab cli=glab
```

```text
missing harness: codex
[harness.codex].command not found on PATH
```

```text
GitHub auth check failed for gh
run `rincon auth setup forge=github cli=gh` or configure gh/GH_TOKEN yourself
```

Poor behavior:

- automatically installing a forge CLI
- automatically installing an agent harness
- automatically running package managers
- automatically logging into a forge
- writing provider API keys or auth files without an explicit setup command

## Explicit Setup Commands

Rincon may provide explicit setup or diagnostic commands, but they should be
opt-in and narrowly scoped.

Allowed:

- `rincon doctor`
- `rincon diagnostics`
- `rincon verify`
- `rincon run check`
- `rincon auth setup`, when the user explicitly asks for Rincon-managed auth

Avoid:

- install recipes that mutate the user's toolchain as a side effect of normal
  build or verification
- hidden auto-install helpers
- project-local tool declarations for optional forge or harness integrations

An explicit setup command should explain what it will write before it writes
credentials, config, or tokens.

## `.mise.toml`

The project `.mise.toml` should describe the Rincon development environment, not
the user's runtime integration environment.

Current shape:

```toml
[tools]
go = "latest"
just = "latest"
```

Do not include optional runtime tools:

- `gh`
- `glab`
- `fj`
- `tea`
- `codex`
- `pi`
- `gemini`
- `llm`

The same rule applies to `llm` provider plugins such as `llm-openrouter` or
`llm-groq`: they may be useful for development-time probing or for users who
explicitly choose the `llm` harness, but Rincon should not assume they are part
of every runtime environment.

The absence of these tools from `.mise.toml` is intentional. It prevents a
developer checkout of Rincon from changing the user's forge or agent tooling.

## Project Analysis

### `.mise.toml`

Previous file:

```toml
[tools]
just = "latest"
jq = "latest"
gh = "latest"
go = "latest"
python = "latest"
perl = "latest"
```

Assessment:

- `go`: keep. Required to build and test Rincon.
- `just`: keep. Required for documented repository recipes.
- `jq`: review. It appears in docs and historical shell-era flows, but the Go
  code should not need it for normal tests.
- `gh`: remove. This is a runtime integration dependency for the GitHub route.
- `python`: review. No obvious current Go-side development need.
- `perl`: review. No obvious current Go-side development need.

Recommended target:

```toml
[tools]
go = "latest"
just = "latest"
```

Current state: `.mise.toml` matches the recommended target.

### `Justfile`

Previous concern:

- `install-tea` runs `go install code.gitea.io/tea@latest`
- `_ensure_tea` can call `install-tea`

Assessment:

This crosses the dependency boundary. `tea` is a runtime integration dependency,
not a Rincon development dependency. Rincon should verify that `tea` exists when
the selected route requires it, but it should not install `tea` as part of the
project `Justfile`.

Recommended action:

- keep `install-tea` out of the public recipe surface
- keep hidden auto-install helpers out of the `Justfile`
- rely on `rincon verify forge=... cli=tea` or future `rincon doctor` output to
  report missing `tea`

Current state: `install-tea` and `_ensure_tea` have been removed.

### Forge CLIs

Current state:

- GitHub behavior depends on `gh`
- future GitLab behavior will depend on `glab`
- Codeberg behavior depends on `fj` auth state
- Gitea behavior depends on `tea` auth state

Assessment:

These should be checked by route-specific verification, not installed by Rincon.

Recommended action:

- keep forge CLI discovery in adapter verification
- improve missing-tool errors
- do not add `gh`, `glab`, `fj`, or `tea` to `.mise.toml`
- do not add install recipes for `gh`, `glab`, `fj`, or `tea`

### Harnesses

Current state:

- Rincon has a generic runner that reads harness config from `.rincon.toml`
- supported harnesses include pi, codex, and others via TOML config

Assessment:

Harnesses are user-selected runtime tools. They depend on user accounts, model
providers, API keys, local config, and risk preferences. Rincon should not
install them or assume provider auth.

Recommended action:

- keep harness checks explicit
- fail before running when the selected harness is unavailable
- make errors explain the selected harness and missing command
- keep harnesses out of `.mise.toml`

### Auth And Secrets

Current state:

- Rincon supports GitHub App setup and token minting
- forge CLI auth may also be provided by user environment, such as `GH_TOKEN`

Assessment:

Auth is more sensitive than tool installation. Rincon should only write auth
config through explicit user-facing setup flows. Normal verification and run
commands should not mutate auth state.

Recommended action:

- preserve explicit `rincon auth setup`
- avoid implicit login or token creation outside auth-specific commands
- make auth checks read-only unless the command name clearly indicates setup

## Guiding Rule

If the dependency is required to develop Rincon, it may belong in project setup.

If the dependency is required to use Rincon against a user's chosen forge,
harness, account, or model provider, Rincon should detect it, verify it, and
fail gracefully when missing, but should not install or configure it by default.
