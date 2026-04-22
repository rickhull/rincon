# Aider Plan

## Goal

Make Aider the primary agent backend for the harness. Codex remains available
as an alternative.

## Why Aider as primary

- `--message "..."` gives clean non-interactive invocation — prompt in, edits,
  exit. Same shape as `codex exec` but with better file-scoped context
- repo map provides cross-file awareness without loading everything
- `--read` files and conventions docs — hooks for injecting Rincon policy
- `--yes-always` — timer-safe, no interactive prompts
- git-native: commits, branches, diffs are first-class concepts
- modes map to Rincon phases: `/ask` (plan), `/code` (edit), `/architect`
  (plan + delegate)
- mature, stable CLI; less version churn than codex

Aider does not provide: artifact model, multi-step orchestration, external
system integration, policy layer, structured memory. That's Rincon's job.

## Auth and keys

Aider uses the user's existing LLM provider setup. Rincon does not manage API
keys for the agent backend. The user configures their provider (OpenAI,
Anthropic, etc.) through aider's own configuration — `~/.aider.conf.yml`,
environment variables like `OPENAI_API_KEY` or `ANTHROPIC_API_KEY`, or
aider's model settings.

Rincon's responsibility:
- confirm aider is installed and responsive (`backend_check_aider`)
- pass the prompt and repo path
- capture output and exit code

If aider can't reach the LLM, that surfaces as a backend check failure.

## Aider flags for Rincon

| Flag | Purpose |
|------|---------|
| `--message "$prompt"` | non-interactive single-shot prompt |
| `--yes-always` | auto-approve all actions (no interactive prompts) |
| `--no-auto-commits` | Rincon controls when to commit |
| `--model "$model"` | user-specified model |
| `--read FILE` | inject policy/conventions files |

## Sandbox mapping

Aider doesn't have codex-style sandbox modes:

| Rincon mode | Aider behavior |
|-------------|---------------|
| `dev` | no restrictions, edit freely |
| `run` | `--no-auto-commits`; file scope via prompt |
| `research` | `--no-auto-commits`; file scope via prompt |

## Model handling

Aider uses its own model names (e.g., `gpt-4o`, `claude-sonnet`). Pass the
`model=` value through directly. If aider doesn't recognize it, that's a user
configuration issue.

Default model in `lib/cli.sh` changes from `gpt-5.4-mini` to an
aider-appropriate default.

## Output capture

Aider's `--message` mode writes to stdout. Capture to `$tmp_out` for the
outcome JSON summary field.

## Commits

Aider auto-commits by default. Use `--no-auto-commits` for all Rincon modes.
Rincon decides when to commit based on outcome evaluation, not the agent.

## Aider backend implementation

```sh
backend_check_aider() {
  need_cmd aider
  aider --version >/dev/null 2>&1 || fatal_error ...
  printf 'aider: ready\n'
}

backend_run_aider() {
  need_cmd aider
  need_cmd timeout
  timeout "$timeout_sec" \
    aider --message "$full_prompt" \
      --yes-always \
      --no-auto-commits \
      --model "$model" \
      >"$tmp_out" 2>&1 \
    || {
      exit_code=$?
      [ "$exit_code" -eq 124 ] && timed_out=1
    }
}
```

## Verification

```sh
just test
rincon run check                          # aider (new default)
rincon run check harness=codex            # codex still works
rincon run repo=OWNER/REPO task=task_cwd_list.txt
rincon run repo=OWNER/REPO task=task_cwd_list.txt harness=codex
```
