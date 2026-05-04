# State And Locks

Rincon writes generated runtime state under the project-scoped XDG data
directory:

`${XDG_DATA_HOME:-$HOME/.local/share}/rincon/projects/<hash>/`

## Run Lock

`rincon tick` creates `state/run.lock` with the current PID and creation time
under the project data directory. If the lock already exists, tick exits with
`FATAL_ERROR_UNAVAILABLE`. The lock is advisory and is removed when the tick
process exits normally.

## State File

`rincon tick` records the last tick in `state/state.json` (under project data)
using an atomic temp-file-and-rename write.

Current shape:

```json
{
  "last_tick": {
    "checked_at": "2026-04-29T16:50:19Z",
    "status": "success",
    "source": "forge_issue",
    "capability": "triage_issue",
    "artifact": "issue",
    "id": "1",
    "url": "https://github.com/OWNER/REPO/issues/1",
    "title": "Test Issue"
  }
}
```

This is intentionally minimal. Future scheduler work will add retry,
rate-limit, and next-run metadata.

## Calibration File

`rincon tick` accumulates per-bucket token observations in
`calibration.json` (under project data). Each bucket is keyed by
`capability|harness|input_kind|scope_band` and holds a rolling window of
the last 50 observed token totals plus a `last_updated` timestamp.

```json
{
  "buckets": {
    "triage_issue|pi|artifact|10k": {
      "samples": [4321, 5102, 4870],
      "last_updated": "2026-04-29T17:10:00Z"
    }
  }
}
```

Observations are estimated from prompt + stdout byte counts (4
bytes/token) until harnesses report usage data directly. Predictions
are written into each outcome's `prediction` field; matched observations
land in `outcome_summary`. See
`docs/planning/TOKEN_PREDICTION.md` and
`docs/planning/CONTEXT_BUDGET.md`.
