# Rincon MVP — Remaining Phases

Status: MVP-1 (per-capability prompts) and MVP-2 (`rincon do`
execution skeleton) shipped 2026-04-25. Reference docs for the shipped
work:

- `docs/CAPABILITIES.md` — capability catalog, dispatch, prompts
- `docs/HARNESS_TOML.md` — embedded harness invocation catalog
- `docs/AGENT_HARNESS.md` — runner contract, outcome shape

This doc tracks the phases still ahead — MVP-3 through MVP-5 — and
what lands beyond them.

Companion: `VISION.md` (north star), `CAPABILITIES.md` (catalog spec
including Tier B/C and post-MVP open questions), `HARNESS_TOML.md`
(open invocation-catalog questions).

## What Shipped

The `rincon do` loop runs end-to-end on the 9 Tier A capabilities.
Output is `report` only — stdout plus `outcome.json`. Forge writes,
Tier B repo navigation, branch hygiene, scheduling, and overlays are
all clearly-shaped follow-up slabs that drop into the existing
skeleton.

## Phase MVP-3: Forge output

Wire `Output = issue | comment | pull_request` channels to the
existing adapter layer. Idempotency markers (capability + input hash)
so re-runs update rather than spam. Tier A capabilities that declare
these outputs (e.g. `spelling_grammar` → issue) become real.

Open shape questions:

- Where does the marker live? Issue body footer, label, or external
  state file. Lean: HTML-comment footer in the issue/comment body —
  simple to grep, no extra storage.
- Re-run behavior: update existing artifact, or close-and-replace?
  Lean: update for `issue`/`comment`; replace branch for
  `pull_request`.
- Forge selection: per-capability override, or always the
  `[forge]` block from `.rincon.toml`? Lean: always `.rincon.toml`,
  no per-capability override in MVP-3.

## Phase MVP-4: Tier B execution

Repo-navigation capabilities: `scan_repo`, `triage_issue`,
`docs_drift`, etc. Requires the harness contract's full path (no
special llm shortcut). Branch-per-run for capabilities that edit
(`propose_fix`, `housekeeping_pr`). Worktree reset on failure.

Prerequisites:

- Tier B prompt templates (12 of them, post the Tier A approach but
  for tool-using prompts — different shape, different brevity)
- Worktree setup/teardown package (`internal/worktree`)
- HEAD-movement detection and `git reset --soft <base>` collapse
  (HARNESS_APPENDIX §B.5)
- `allowed_writes` enforcement and post-hoc restore

`triage_issue` requires the `artifact` input shape — Rincon prefetches
the issue via the forge adapter and pipes the JSON in. See
`CAPABILITIES.md` planning §"Open Questions" item 1 for the prefetch
vs. carve-out discussion.

## Phase MVP-5: Daily loop

Adaptive cadence, per-repo run lock, systemd timer wrapper, `rincon
tick` action. Multi-repo orchestration. Free-tier rate limit handling
as retries.

Prerequisites:

- `state.json` schema and atomic writes (`internal/state`)
- Scheduler gate (`internal/scheduler`)
- `rincon tick` action that wraps "load state → gate → pick item →
  RunDo → record"
- RINCON.md backlog parser (`internal/backlog`)
- Per-repo run lock — file-based, advisory; path under `.rincon/`

This is the phase where Rincon stops being a CLI you type into and
starts being a systemd timer firing on its own.

## Beyond MVP

`.rincon.toml` capability overlay (add / override). Provider-key
probing. `RINCON.md` injection. `rincon explain <name>`. User
extension of the catalog. Per-capability timeout overrides. Cost
accounting (`[limits].daily_usd`). Lint/test as first-class gates.

The endpoint stays the vision: a user-systemd timer firing hourly,
multi-repo, free-tier, surfacing forge artifacts in the morning while
the human sleeps.
