# Agent Harness

Rincon runs bounded agent tasks via a generic runner that resolves the
harness invocation from a name. Two entry points share the runner:

- **`rincon do <name>`** — capability dispatch. Looks up the named
  capability, picks a harness via `Probe` + `ResolveEntry`, prepares
  the declared input, composes a prompt, execs, writes outcome.
- **`rincon run`** — legacy task path. Reads a free-form prompt from
  `internal/harness/prompts/<task>.txt`, picks a harness by name from
  `cfg.Harness`, execs.

No per-harness Go code ships in Rincon. Each harness is a TOML
invocation template — see `docs/HARNESS_TOML.md` for the catalog
format.

The harness is Rincon's execution layer for async delegation. Each run
is a self-contained task: the agent starts, does bounded work, and
exits. The human reviews the outcome later. Tasks are not interactive —
they are scheduled and forgotten until the result is ready.

Companion docs: `docs/CAPABILITIES.md` for the capability catalog;
`docs/HARNESS_TOML.md` for the harness invocation catalog;
`docs/HARNESS_APPENDIX.md` for detailed flows, outcome states, and
scenarios.

## Harness contract

Any harness is compatible when it:

1. **Exits on its own.** One-shot, no TTY, no interactive confirmation.
   Rincon enforces wall-clock timeout and SIGKILL.
2. **Honors a working directory.** Either launched with cwd set, or
   accepts a path flag filled via `{repo_path}`.
3. **Leaves the outcome in the worktree.** `git status --porcelain` is
   authoritative. Stdout is advisory.
4. **Does not touch the forge.** No `gh`, no `glab`. Default: the
   agent inherits no forge token from Rincon's process.
5. **Fits the timeout.** Kill-safe. Nothing half-committed that
   `git reset --hard` + `git clean -fd` can't clean.

## Configuration

Harness invocations live in two layers:

- **Embedded defaults** at `internal/harness/harness.toml`, shipped in
  the binary. Six entries today: `claude`, `codex`, `gemini`,
  `opencode`, `pi`, `llm`.
- **Per-repo overrides** in `.rincon.toml` as `[harness.<name>]`
  blocks. An override replaces the embedded entry wholesale.

A minimal `.rincon.toml` does not need any `[harness.*]` block at all
— Rincon falls back to the embedded defaults.

```toml
# Override claude's default invocation in this repo only
[harness.claude]
command         = "claude"
args            = ["--print", "--model", "claude-haiku-4-5", "{prompt_file}"]
timeout_seconds = 600
```

`{prompt_file}` and `{repo_path}` are substituted at exec time. See
`docs/HARNESS_TOML.md` for the full schema and token table.

### Network access

The default `workspace-write` sandbox blocks outbound network. For
tasks that need web access (doc search, API queries), grant network
per-invocation in the override:

```toml
[harness.codex]
command = "codex"
args = [
  "exec", "--ephemeral",
  "--config", 'ask_for_approval="never"',
  "--config", 'sandbox_permissions=["network"]',
  "--sandbox", "workspace-write",
  "{prompt_file}",
]
timeout_seconds = 1800
```

Network is opt-in per `[harness.<name>]` config, not a global toggle.

## Invocation

```sh
rincon run check                              # verify a [harness.<name>].command is on PATH
rincon run repo=OWNER/REPO task=task_cwd_list.txt harness=claude
rincon do name=review_file file=internal/adapter/gh.go
```

`run check` resolves the harness by name from the merged catalog and
confirms the binary is on PATH.

`run` reads the prompt from `internal/harness/prompts/<task>.txt`,
resolves the harness, substitutes args, execs with timeout, captures
stdout/stderr and `git status`, then writes outcome JSON.

`do` follows the capability dispatch flow described in
`docs/CAPABILITIES.md`: catalog lookup, harness selection via
`Probe`+`ResolveEntry`, input preparation, prompt composition, exec,
outcome.

## Outcome shape

Every run emits JSON to the outcome directory (default
`.rincon/outcomes/`):

```json
{
  "status": "success|timeout|retryable_failure",
  "work_item_id": "",
  "command": "pi",
  "model": "claude-sonnet",
  "repo": "OWNER/REPO",
  "task": "review_file",
  "capability": "review_file",
  "summary": "agent stdout and stderr",
  "exit_code": 0,
  "timed_out": false,
  "git_status": ["M file.go", "A new_file.go"]
}
```

`capability` is set when the run came through `rincon do`; the
legacy `rincon run` path leaves it empty. `git_status` is
`git status --porcelain` output — the authoritative signal for
whether work happened. `timed_out` indicates whether Rincon killed
the process. `command` names the binary from the resolved
`[harness.<name>].command`.

## Prompt composition

Two embedded prompt FSes:

```
internal/harness/prompts/        — legacy `rincon run` task prompts
  preamble.txt                    — system context, prepended to task prompts
  <task>.txt                      — task body, selected by task= param

internal/capabilities/prompts/   — Tier A capability prompts
  <capability>.txt                — self-contained, used by `rincon do`
```

For `rincon run`: `composed = preamble + task_file_content`.

For `rincon do`: `composed = capability_prompt + prepared_input`. The
preamble is not prepended — capability prompts are self-contained.

Composition writes to a temp file referenced via `{prompt_file}` in
the harness args. For harnesses with `stdin_from = "prompt"` (the
`llm` shape), the composed prompt is piped to the child's stdin and
no `{prompt_file}` token is used.

## Module seam

```
cli → config → harness.{RunTask,RunDo} → execHarness → outcome → forge → backlog
```

`execHarness` is the clean test seam: it takes a `HarnessConfig`, a
prompt string, a vars map, and returns an `ExecResult`. Below it, the
entire observe → outcome → forge path is testable against fixture
inputs with no LLM calls.

## Supported harnesses

No harness ships per-harness Go code. Each harness is a TOML
invocation template in `internal/harness/harness.toml`. Six are
shipped by default:

| Harness | Notes |
|---------|-------|
| `pi` | Tightest reproducibility; explicit tool allowlist via `{pi_tools}` |
| `codex` | Real sandbox via `{codex_sandbox}`; best structured output |
| `claude` | Requires curated `.claude/settings.json` |
| `gemini` | `--yolo --prompt-file` headless mode; CLI in flux |
| `opencode` | Open-source; generic contract sufficient |
| `llm` | Pipe-shaped only (Tier A); `stdin_from = "prompt"` |

Adding a new harness is a TOML block plus docs — no backend churn.
Override or extend via `[harness.<name>]` in `.rincon.toml`.
