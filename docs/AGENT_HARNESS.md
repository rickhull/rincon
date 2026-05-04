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
invocation template — see `docs/HARNESS_TUNING.md` for the catalog
format.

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

- **Built-in defaults** in `internal/harness/harness.go` as Go struct
  literals. Eight primary entries: `claude`, `codex`, `gemini`,
  `opencode`, `pi`, `pi-ask`, `pi-nav`, `llm`. Three aider variants:
  `aider-ask`, `aider-nav`, `aider-edit`.
- **Per-repo overrides** in `.rincon.toml` as `[harness.<name>]`
  blocks. An override replaces the embedded entry wholesale.

A minimal `.rincon.toml` does not need any `[harness.*]` block at all
— Rincon falls back to the built-in defaults.

```toml
# Override claude's default invocation in this repo only
[harness.claude]
command         = "claude"
args            = ["--print", "--model", "claude-haiku-4-5", "{prompt_file}"]
timeout_seconds = 600
```

`{prompt_file}` and `{repo_path}` are substituted at exec time. See
`docs/HARNESS_TUNING.md` for the full schema and token table.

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
confirms the binary is on PATH. It is a binary-availability probe, not
a full "this harness will successfully run here" smoke test.

`run` reads the prompt from `internal/harness/prompts/<task>.txt`,
resolves the harness, substitutes args, execs with timeout, captures
stdout/stderr and `git status`, then writes outcome JSON.

Rincon classifies provider failures from the run transcript, not only
from process exit status. Some harnesses, notably Aider through LiteLLM,
can print provider errors such as rate limits or temporary DNS failures
to stdout and still exit `0`. Those runs are recorded as
`retryable_failure` with `failure_class=capacity` or
`failure_class=quota` rather than `success`. Classification runs on
stdout first; stderr is consulted only when the exit code is nonzero
and stdout gave no signal, so harness banner noise on a healthy run
does not downgrade it.

`do` follows the capability dispatch flow described in
`docs/CAPABILITIES.md`: catalog lookup, harness selection via
`Probe`+`ResolveEntry`, input preparation, prompt composition, exec,
outcome.

## Outcome shape

Every run emits JSON to the outcome directory (default
`${XDG_DATA_HOME:-$HOME/.local/share}/rincon/projects/<hash>/outcomes`):

```json
{
  "status": "success|timeout|retryable_failure",
  "work_item_id": "",
  "harness": "llm",
  "command": "pi",
  "model": "qwen/qwen3-coder:free",
  "repo": "OWNER/REPO",
  "task": "review_file",
  "capability": "review_file",
  "output": "report|issue",
  "summary": "agent stdout (stderr excluded)",
  "input_kind": "file|files|diff|none",
  "input_ref": "docs/README.md",
  "input_hash": "sha256:...",
  "artifact_id": "123",
  "artifact_url": "https://github.com/OWNER/REPO/issues/123",
  "duration_seconds": 18.2,
  "stdout_bytes": 2143,
  "exit_code": 0,
  "timed_out": false,
  "failure_class": "capacity|quota|invocation",
  "git_status": ["M file.go", "A new_file.go"]
}
```

`capability`, `output`, `input_kind`, `input_ref`, and `input_hash`
are set by the capability path. The legacy `rincon run` path leaves
those capability-specific fields empty. `harness` is the resolved
harness name; `command` is the binary from the resolved
`[harness.<name>].command`. `git_status` is `git status --porcelain`
output — the authoritative signal for whether work happened.
`artifact_id` and `artifact_url` are set when Rincon lands a forge
artifact. `timed_out` indicates whether Rincon killed the process.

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
Only Tier A and Tier B capabilities are executable in the shipped path.
Tier C remains post-MVP.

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

No harness ships per-harness Go code. Each harness is a struct literal
in `internal/harness/harness.go`. Eight primary harnesses plus three
aider variants are shipped by default:

| Harness | Notes |
|---------|-------|
| `pi` | Explicit tool allowlist via `{pi_tools}` |
| `pi-ask` | `--no-tools --no-skills --no-extensions` for Tier A pipe |
| `pi-nav` | `--tools read,grep,find,ls --no-skills --no-extensions` for Tier B nav |
| `codex` | Real sandbox via `{codex_sandbox}`; best structured output |
| `claude` | Requires curated `.claude/settings.json` |
| `gemini` | `--yolo --prompt-file` headless mode; CLI in flux |
| `opencode` | Open-source; generic contract sufficient |
| `llm` | Pipe-shaped only (Tier A); `stdin_from = "prompt"` |
| `aider-ask` | `--edit-format ask --map-tokens 0 --no-git` for Tier A pipe |
| `aider-nav` | `--edit-format ask` for Tier B read-only nav |
| `aider-edit` | Default aider invocation for Tier B edit |

Adding a new harness is a Go struct literal plus docs — no backend
churn. Override or extend via `[harness.<name>]` in `.rincon.toml`.
