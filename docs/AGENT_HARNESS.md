# Agent Harness

Rincon runs bounded agent tasks with authenticated forge access, scoped
execution, and auditable output. Currently backed by Codex CLI only.

## Harness contract

1. wake up on schedule (`systemd --user`)
2. establish execution context (repo, `PATH`, `XDG_*`, config)
3. establish forge auth (`GH_TOKEN` via `rincon mint_token`)
4. run one bounded agent task non-interactively
5. emit structured JSON outcome to stdout

## Codex CLI

The only implemented backend. Invoked via `codex exec` with:

- headless approval (`ask_for_approval=never`)
- scoped sandbox (`workspace-write` or `danger-full-access` by mode)
- hard timeout via `timeout(1)`
- ephemeral session (no persisted state)
- output capture to temp file

### Invocation

```sh
rincon run check                      # probe codex availability
rincon run repo=OWNER/REPO task=task_cwd_list.txt
```

```sh
GH_TOKEN=<token> \
timeout <seconds> \
codex exec "<prompt>" \
  -C <repo-path> \
  -m <model> \
  -c 'ask_for_approval="never"' \
  -s <sandbox> \
  --ephemeral \
  -o <output-file>
```

### Flags

| Flag | Value | Purpose |
|---|---|---|
| `-C` | repo path | Scoped working directory |
| `-c` | `ask_for_approval=never` | No interactive prompts (timer-safe) |
| `-s` | sandbox mode | Filesystem/network scope |
| `--ephemeral` | — | No persisted session files |
| `-o` | file path | Captures final agent message |
| `--json` | — | JSONL event stream (dev mode) |
| `-m` | model name | Override model |

### Sandbox modes

| Mode | Meaning |
|---|---|
| `read-only` | No writes anywhere |
| `workspace-write` | Writes within working dir only |
| `danger-full-access` | Unrestricted (dev mode only) |

## Execution modes

Controlled by `mode=` parameter:

| Mode | Sandbox | JSON capture |
|---|---|---|
| `dev` | `danger-full-access` | yes |
| `run` | `workspace-write` | no |
| `research` | `workspace-write` | no |

## Outcome shape

Every run emits JSON to stdout:

```json
{
  "status": "success|timeout|retryable_failure",
  "work_item_id": "",
  "harness": "codex",
  "model": "...",
  "mode": "dev",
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

`run_task` concatenates preamble + task file into the full prompt.
