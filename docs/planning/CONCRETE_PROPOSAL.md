# Concrete Proposal: Remaining Steps

Status of the structural alignment from FINAL_PROPOSAL:

- `forge` standalone, pure — done
- `rincon` sole operational entry point — done
- no `rincon-run` — done
- `lib/` segmentation with real module boundaries — done
- harness absorbed into `lib/harness.sh` — done
- auth in `lib/auth/` — done
- adapter in `lib/adapter/` — done
- artifact vocabulary in `lib/artifact/` — done
- `forge_meta.sh`, `dispatch.sh`, `cli.sh`, `output.sh`, `validate.sh`, `diagnostics.sh` — done
- install/uninstall Justfile targets — done
- command surface aligned (verify_*, list, id=) — done

What remains falls into three categories:
1. complete the forge boundary (missing artifact actions)
2. generalize the harness (agent-agnostic, not codex-only)
3. build the orchestration layer (work item selection, outcome handling, scheduling)

---

## Design decision: artifact module layout

FINAL_PROPOSAL specified per-action files (`lib/artifact/{create,update,read,...}.sh`).
The implemented layout is per-concern (`common.sh`, `create.sh`, `capture.sh`).

Keep the per-concern layout. Rationale:
- the portable helpers (marker_text, body_with_marker, artifact_subcommand, capture)
  are genuinely cross-cutting — splitting them per action would duplicate logic
- the actual action implementations are forge-specific `gh` calls that belong in
  the adapter, not in portable modules
- adding new actions means adding functions to the adapter, not new files

The per-concern layout is what we have and it works. No refactor needed.

---

## Phase 9: Complete artifact actions

Implement the five missing artifact actions. These are adapter-level `gh` calls
dispatched from `adapter_dispatch`. The portable helpers in `lib/artifact/` are
already available.

### New actions

| Action | gh command | Adapter function |
|--------|-----------|------------------|
| `read` | `gh pr/issue view --json` | `do_read()` |
| `update` | `gh pr/issue edit` | `do_update()` |
| `label` | `gh pr/issue edit --add-label/--remove-label` | `do_label()` |
| `close` | `gh pr/issue close` | `do_close()` |
| `reopen` | `gh pr/issue reopen` | `do_reopen()` |

### Changes

**Modify: `lib/adapter/github.sh`**
- Add five functions, one per action
- Add five cases to `adapter_dispatch`
- `read` and `update` sub-dispatch on `$RINCON_ARTIFACT` (like `create` does)
- `label` takes `add=` and `remove=` params (comma-separated label names)
- `close` and `reopen` sub-dispatch on `$RINCON_ARTIFACT`

**Modify: `lib/cli.sh`**
- Add defaults for `add`, `remove` params (for label action)
- Add to `parse_args`
- Add to `print_usage`
- Add new actions to usage text

**Modify: `bin/rincon`**
- Add `read|update|label|close|reopen` to action whitelist

### Verification
```sh
just test
rincon read forge=github artifact=issue repo=OWNER/REPO id=42
rincon close forge=github artifact=issue repo=OWNER/REPO id=42
```

---

## Phase 10: Agent backend abstraction

The harness currently hardcodes `codex` as the only agent backend. Refactor to
a backend dispatch model with aider as default. See [AIDER_PLAN.md](AIDER_PLAN.md)
for aider-specific design (auth, flags, model handling).

### Backend interface

Each backend implements two functions and lives in `lib/harness/<name>.sh`:

- `backend_check_<name>` — probe availability
- `backend_run_<name>` — execute a bounded task; write output to `$tmp_out`;
  set `exit_code` and `timed_out`

`lib/harness.sh` dispatches by `harness=` parameter:
- `run_check` → source backend, call `backend_check_$harness`
- `run_task` → source backend, call `backend_run_$harness`
- keeps prompt composition, mode mapping, mint_token, outcome JSON

### New layout

```
lib/harness/
  codex.sh    — extracted from current lib/harness.sh
  aider.sh    — new, see AIDER_PLAN.md
```

### Changes

**New: `lib/harness/codex.sh`** — codex backend extracted from current harness
**New: `lib/harness/aider.sh`** — aider backend (AIDER_PLAN.md has implementation)

**Modify: `lib/harness.sh`** — remove inline codex logic, add backend dispatch
**Modify: `lib/cli.sh`** — change default `harness=` from `codex` to `aider`;
  change default `model=` to aider-appropriate value

### Verification
```sh
just test
rincon run check                          # aider (new default)
rincon run check harness=codex            # codex still works
rincon run repo=OWNER/REPO task=task_cwd_list.txt
rincon run repo=OWNER/REPO task=task_cwd_list.txt harness=codex
```

---

## Phase 11: Work item selection and outcome handling

This is the orchestration layer — where Rincon adds value beyond thin forge
wrappers. The harness can already run a bounded task; this phase connects task
execution to forge state.

### Outcome files

When a harness run completes, write a structured outcome file. The schema:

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
  "exit_code": 0,
  "branch": "branch name if agent created one",
  "commit": "commit sha if agent committed",
  "files_changed": ["list of changed files"]
}
```

Outcome files written to `${RINCON_OUTCOME_DIR:-.rincon/outcomes}/` with
timestamped filenames: `outcome-$(date +%Y%m%d-%H%M%S).json`.

### Work item selection

A new `select` action that queries the forge for candidate work items and picks
one based on configurable criteria.

```sh
rincon select forge=github repo=OWNER/REPO artifact=issue label=rincon
```

This:
1. Lists open artifacts matching criteria (label, state, etc.)
2. Picks one (by default: oldest open, configurable later via policy)
3. Outputs the selected item as JSON (id, title, body, labels)

The `select` action is the bridge between the forge and the harness:
a scheduled run calls `rincon select` to find work, then `rincon run` to
execute it.

### Changes

**Modify: `lib/harness.sh`**
- After `run_task`, write outcome file to `RINCON_OUTCOME_DIR`

**Modify: `lib/adapter/github.sh`**
- Add `do_select()` — query and pick a work item
- Add `select` to `adapter_dispatch`

**Modify: `lib/cli.sh`**
- Add `RINCON_OUTCOME_DIR` default
- Add `select` to usage text

**Modify: `bin/rincon`**
- Add `select` to action whitelist

### Verification
```sh
just test
rincon select forge=github repo=OWNER/REPO artifact=issue label=rincon
rincon run repo=OWNER/REPO task=task_cwd_list.txt
ls .rincon/outcomes/
```

---

## Phase 12: Scheduling and lifecycle

Connect the pieces into a scheduled loop. This is the deployment target:
a systemd timer wakes rincon, which selects work, runs an agent, and reports.

### New: `share/scripts/rincon-loop.sh`

A thin orchestration script:
```sh
#!/bin/sh
# rincon-loop — select a work item, run an agent, report results
item=$(rincon select forge=github repo="$REPO" artifact=issue label=rincon)
[ -n "$item" ] || exit 0
id=$(printf '%s' "$item" | jq -r '.id')
rincon run repo="$REPO" task="$TASK" work_item_id="$id"
```

### Systemd integration

User-level systemd units for scheduled execution:
- `~/.config/systemd/user/rincon.service` — runs `rincon-loop.sh`
- `~/.config/systemd/user/rincon.timer` — schedule (e.g., every 2 hours)

The `rincon diagnostics` command already checks systemd user state.

### Verification
```sh
just test
rincon select forge=github repo=OWNER/REPO artifact=issue label=rincon
systemctl --user start rincon
```

---

## Open questions (deferred)

These are real design questions but they don't block the phases above:

1. **Outcome file schema stability** — the schema above is a starting point.
   It will evolve as we learn what the harness actually produces.

2. **Token scope from policy** — `.rincon.toml` can wait. The current env var
   approach (RINCON_* in rincon.config) works. Add policy layer when the
   system is running and we can see what actually needs configuring.

3. **Work item selection strategy** — start with "oldest open with label".
   Add sophistication (priority, assignment, staleness) when we have real
   usage data.

4. **Follow-on runs** — start with one-shot: select, run, report.
   Follow-on (automatic re-run for failures, or chain PR → review → merge)
   requires the outcome schema and selection logic to be stable first.

5. **Prompt library layering** — the current `share/prompts/` with preamble +
   task file works. Add layering (defaults, mode chunks, user overrides)
   when the basic loop is proven.

---

## Summary

| Phase | Scope | New files |
|-------|-------|-----------|
| 9 | Missing artifact CRUD (read, update, label, close, reopen) | — |
| 10 | Agent backend abstraction (aider primary, codex alt) | `lib/harness/codex.sh`, `lib/harness/aider.sh` |
| 11 | Work item selection, outcome files | — |
| 12 | Scheduled loop, systemd integration | `share/scripts/rincon-loop.sh` |

Phases 9-10 complete the forge boundary and harness. Phases 11-12 build the
orchestration layer that makes Rincon useful as a scheduled agent system.
