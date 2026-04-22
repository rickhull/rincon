# Agent Harness

Rincon is a scheduler/dispatcher, not an LLM. It runs bounded agent tasks on a
timed basis with authenticated forge access, scoped execution, and auditable
output.

## Harness contract

1. wake up on schedule (`systemd --user`)
2. establish execution context (repo, `PATH`, `XDG_*`, config)
3. establish forge auth (`GH_TOKEN` via `rincon mint_token`)
4. run one bounded agent task non-interactively
5. emit structured outcome (JSON to stdout, outcome file to disk)

## Harness properties

- **Headless-first**: no TTY or UI assumptions; takes a prompt and exits
- **Deterministic**: explicit inputs, explicit timeout, no hidden state
- **Least privilege**: scoped token, minimal filesystem/network scope
- **Auditable**: structured JSON output, clear success/failure exit codes
- **Composable**: Rincon owns routing and auth; the agent backend is swappable

Architecture:

```
systemd timer -> rincon run -> lib/harness.sh -> agent backend
```

`rincon run` prepares env/auth, invokes one harness action, and emits a
structured JSON outcome. Output is captured by journald or a log file.

## Agent backends

The harness dispatches to agent backends by name via the `harness=` parameter.
Each backend implements two operations:

- **check** — probe whether the backend is available and responsive
- **run** — execute a bounded task given prompt, repo, model, sandbox, timeout

### Codex CLI (`codex exec`)

Primary harness. Supports true non-interactive invocation, preconfigurable
approval modes, and bounded single-action execution.

```sh
rincon run check harness=codex
rincon run repo=OWNER/REPO task=task_cwd_list.txt harness=codex
```

Invocation pattern:

```sh
GH_TOKEN=<token> \
timeout <seconds> \
codex exec "<prompt>" \
  -C <repo-path> \
  -c 'ask_for_approval="never"' \
  -s <sandbox> \
  --ephemeral \
  -o <output-file>
```

Key flags:

| Flag | Value | Purpose |
|---|---|---|
| `-C` | repo path | Scoped working directory |
| `-c ask_for_approval` | `never` | No interactive prompts (timer-safe) |
| `-s` | `workspace-write` | Read-only network; write within repo only |
| `--ephemeral` | — | No persisted session files |
| `-o` | file path | Captures final agent message |
| `--json` | — | JSONL event stream on stdout |
| `-m` | model name | Override model |

Sandbox modes:

| Mode | Meaning |
|---|---|
| `read-only` | No writes anywhere |
| `workspace-write` | Writes within working dir only |
| `danger-full-access` | Unrestricted (dev mode only) |

### Aider (`aider --message`)

Patch sidecar for targeted file-edit jobs. Viable as a bounded worker for
single-file or small-scope edits.

```sh
rincon run check harness=aider
rincon run repo=OWNER/REPO task=task_cwd_list.txt harness=aider
```

Aider gives intelligent local editing; Rincon decides when to run, what context
to provide, and what to do with the result. They compose cleanly because they
are orthogonal: Aider is a pure function with side effects on a repo, not a
framework or platform.

### Backend selection criteria

A backend fails for Rincon if it violates any of these:

1. **Job semantics**: one invocation, one work item, one result, exit.
2. **Preconfigured approvals**: a timer cannot click "yes."
3. **Scoped workspace**: the backend receives a repo root or worktree, not
   open-ended filesystem access.
4. **Boring failure modes**: Rincon must distinguish success, no-op, retryable
   failure, permanent failure, and timeout.

## Execution modes

Controlled by `mode=` parameter:

| Mode | Sandbox | Capture |
|---|---|---|
| `dev` | `danger-full-access` | JSON log + output file |
| `run` | `workspace-write` | output file only |
| `research` | `workspace-write` | output file only |

## Outcome shape

Every harness run emits JSON to stdout:

```json
{
  "status": "success|timeout|retryable_failure",
  "work_item_id": "optional identifier",
  "harness": "codex|aider",
  "model": "...",
  "mode": "dev|run|research",
  "repo": "OWNER/REPO",
  "task": "task file name",
  "summary": "agent output",
  "exit_code": 0
}
```

## Prompt composition

Prompts are composed from files under `share/prompts/`:

```
share/prompts/preamble.txt  — system context, always prepended
share/prompts/<task>.txt    — task-specific prompt, selected by task= param
```

`run_task` concatenates preamble + task file into the full prompt passed to
the agent backend.
