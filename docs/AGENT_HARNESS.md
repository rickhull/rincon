# Agent Harness for Rincon

## Problem Statement

Rincon is a scheduler/dispatcher, not an LLM itself. It needs a reliable
way to run an agent on a timed basis with authenticated forge access,
bounded scope, and auditable output.

The core harness contract:

1. wake up on schedule (`systemd --user`)
2. establish execution context (repo, `PATH`, `XDG_*`, config)
3. establish forge auth (`GH_TOKEN` via `bin/rincon mint_token`)
4. run one bounded agent task non-interactively
5. capture output and exit with a clear status code

## What a Good Harness Looks Like for Rincon

- **Headless-first**: no TTY or UI assumptions; takes a prompt and exits
- **Deterministic**: explicit inputs, explicit timeout, no hidden state
- **Least privilege**: scoped token, minimal filesystem/network scope
- **Auditable**: structured logs, clear success/failure exit codes
- **Composable**: Rincon owns routing and auth; the harness is swappable

Architecture:

```
systemd timer -> bin/rincon-run wrapper -> harness CLI
```

The wrapper prepares env/auth, invokes one harness action, and stores
output in journald or a log file.

## Harness Tiers

### Tier 1 — Primary harness candidates

These support true non-interactive invocation, preconfigurable approval
modes, and bounded single-action execution:

- **Codex CLI** (`codex exec`) — strongest match for batch worker semantics
- **Gemini CLI** (`-p/--prompt`) — viable; requires hard timeout and watchdog
- **opencode** (`opencode run`) — promising; pilot before standardizing

### Tier 2 — Patch sidecar

- **aider** (`--message`) — excellent for targeted file-edit jobs; not a
  general harness

### Tier 3 — Transform/utility layer

- **Simon Willison's `llm`** — strong for deterministic prompt-in/text-out
  steps (summaries, drafts, classification); not a repo-editing harness

### Tier 4 — Autonomous runtime (deferred)

- **Pi (OpenClaw)** — a session-based embedded agent runtime, not a CLI
  harness; relevant only if Rincon evolves into a control plane over a
  stateful agent platform; not the right shape for one-shot timer jobs

### Deferred milestone

- **Claude-compatible backend** — a major compatibility target once the
  harness contract is stable; broadens deployable agent backends

## Key Requirements for Any Harness

A harness fails for Rincon if it violates any of these:

1. **Job semantics**: one invocation, one work item, one result, exit.
   Anything requiring a sticky session or human "continue?" is wrong.

2. **Preconfigured approvals**: a timer cannot click "yes." Approval must
   be set in advance or the task must be read-only.

3. **Scoped workspace**: hand the harness a repo root or disposable
   worktree, not an open-ended filesystem.

4. **Boring failure modes**: the scheduler must be able to distinguish
   success, no-op, retryable failure, permanent failure, and timeout.
   A harness that hangs silently makes Rincon untrustworthy.

## Rincon Worker Contract (target)

```
rincon-run \
  --repo /path/to/repo \
  --work-item-id 123 \
  --mode update-artifact \
  --target docs/FOO.md \
  --harness codex \
  --timeout 900
```

Expected output shape:

```json
{
  "status": "success|noop|retryable_failure|permanent_failure|timeout",
  "artifact_paths": ["docs/FOO.md"],
  "changed_files": ["docs/FOO.md"],
  "summary": "...",
  "exit_code": 0
}
```

Rincon owns the semantics; the harness adapter maps into them.

## Build Order

1. Phase 1: thin shell harness contract + `bin/rincon` commands + auth
2. Phase 2: pilot Codex CLI and Gemini CLI as primary harnesses
3. Phase 3: add opencode backend after proving unattended repo-edit cases
4. Phase 4: Claude-compatible backend as milestone compatibility target
