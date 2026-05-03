# Staircase

Status: active roadmap. Forward-looking only. See `docs/STAIRCASE_MODEL.md` for
the planning philosophy.

Companion docs: `VISION.md`, `MVP.md`, `CAPABILITIES.md`, `READINESS_MODEL.md`,
`CONTEXT_BUDGET.md`, `TOKEN_PREDICTION.md`, `PI_PIVOT.md`.

## Finish Line

The product MVP is a closed unattended repo loop:

> A user can configure one repository, run or schedule Rincon, have it pick one
> piece of work, execute it through an available harness, sync the result back to
> the configured forge, record state, and exit without leaving manual cleanup.

The loop is not closed merely because `rincon tick` can run once. It is closed
when repeated ticks converge:

- the same work item updates an existing Rincon-managed artifact instead of
  spamming the forge
- success, no-work, no-findings, timeout, rate-limit, provider failure, policy
  violation, and hard failure become explicit state
- the next tick can make a reasonable choice from that state
- the operator can see why Rincon is or is not ready to run
- timer invocation is boring: no overlapping runs, no confusing local mess, no
  hidden credential exposure to the agent

After that, the staircase shifts from **close the loop** to **enhance the loop**:
more queue sources, better route choice, richer capabilities, write-capable PR
output, and multi-repo scheduling.

## Current Vantage Point

**What we now know:**

- Foundation is in place: repo discovery, config defaults, tick lock, outcome
  recording, and state persistence work
- Route resolution logic is consolidated (`internal/route` package), unblocking
  context-budget work and reducing coupling
- Tests run fast: diagnostics integration tests reduced from 24+ to ~14 seconds
  via deterministic sampling; smoke tests run in ~100ms
- Adapter interface can list and update comments; all four forges support the
  operation
- Token prediction foundation exists: cost estimation, calibration store,
  real-usage reporting for pi harnesses

**What we still want:**

- Repeated ticks do not spam the forge (idempotent sync, dedup by marker)
- Failures and no-op outcomes are visible and retryable (outcome classification,
  state recording)
- Running unattended is safe (lock semantics, clean worktree checks, credential
  isolation)

**What has changed since last stair:**

- R-Cap-1, R-Cap-2, R-Cap-3 complete; S4 now unblocked
- Refactor 1 resolved a critical seam in route logic; now a single authority
  (`internal/route`) serves harness, diagnostics, and reachability
- S0 (slow tests) exposed and removed a test bottleneck via sampling, making
  local development faster
- Foundation work (QuickWin 0, Refactor 1) unblocked the close-the-loop phase

**The immediate gap:** can Rincon wake up repeatedly without degrading the repo?
That requires idempotent sync first, then state visibility, then safe unattended
execution.

## Main Spine

```text
Stair 1 ── idempotent forge sync (CURRENT)
   |
   v
Stair 2 ── outcome classification + retry state
   |
   v
Stair 3 ── unattended runner contract
   |
   v
MVP checkpoint ── one repo can run repeated scheduled ticks credibly
   |
   v
Enhance the loop
   |
   v
Stair 4 ── route readiness for tick (context-budget routing)
   |
   v
Stair 5 ── second queue/source shape
   |
   v
Stair 6 ── PR output / write-capable loop
```

Sideways stairs available when they unblock or clarify the spine:

- S1: RouteResolution `Resolved*` population (gateway truth)
- S2: harness override merge semantics (config UX)
- S3: Vercel AI Gateway provider (once inference works)
- S4: capability query tool, e.g. `rincon capabilities cap=name` (debug; now UNBLOCKED)
- S5: readiness data model (facts beneath status/diagnostics/reachability)

## Stair 1 — Idempotent Forge Sync

**Goal:** repeated unattended runs update existing Rincon-managed artifacts
instead of appending duplicates.

**Why this is first:** a loop that can spam the collaboration surface is not
closed. Idempotent sync is the difference between a demo and something a
maintainer can schedule.

**Work:**

- Define the hidden marker/dedup key for comment output: queue source + work
  item id + capability + input hash
- Make `triage_issue` comment output update in place on the selected issue
- Use `ListComments()` + `UpdateComment()` adapter methods (already added; all
  four forges support them)
- Document which output channels are idempotent (comment) and which are
  append-only (issue body)
- Align existing issue marker behavior with new dedup rules

**Success:**

- running `rincon tick` twice against the same selected issue updates one
  Rincon-managed comment, not creates a second
- a missing old comment creates exactly one new comment
- per-forge behavior differences are documented

**Effort estimate:** 4–6 hours (marker design, comment update logic, test
coverage)

**Blockers/dependencies:** None. Comment interface is in place.

## Stair 2 — Outcome Classification And Retry State

**Goal:** state records what happened in a way the next tick can use.

**What it solves:** failures and no-op outcomes become visible without reading
raw logs; rate limits defer future work instead of creating repeated failed runs.

**What we need:**

- classify outcomes as: `success`, `no_work`, `no_findings`, `timeout`,
  `rate_limited`, `provider_error`, `policy_violation`, `hard_failure`
- extend `.rincon/state.json` to record classification, retry counters, next
  eligible run time
- decide behavior when the same issue fails repeatedly

**Success:**

- state is still small enough for a human to inspect
- the next tick can use state to avoid repeating the same mistake
- rate limits defer work instead of creating forge noise

**Effort estimate:** 3–4 hours (state schema, classification logic, retry
tracking)

**Depends on:** Stair 1 (needs clean state boundaries between runs)

## Stair 3 — Unattended Runner Contract

**Goal:** `rincon tick` is suitable for cron/systemd/manual repetition.

**What it solves:** repeated scheduled invocations do not overlap; stale locks
are diagnosable; read-only loop leaves no local cleanup task.

**What we need:**

- define stale-lock behavior and recovery
- add clean-worktree preflight when configured for write-capable routes
- verify the agent process receives only the context and credentials it needs
- document the minimal timer invocation contract

**Success:**

- running `rincon tick` multiple times via cron works safely
- stale locks can be diagnosed and recovered without manual intervention
- operator sees a clear contract for what they need to set up

**Effort estimate:** 4–5 hours (lock semantics, preflight checks, docs)

**Depends on:** Stair 2 (needs state to distinguish fresh vs. stale runs)

## MVP Checkpoint

When Stairs 1, 2, 3 are done, the first MVP is reached. The sequence should be
boring:

```sh
cd target-repo
rincon init
$EDITOR .rincon.toml RINCON.md
rincon status
rincon tick
rincon tick  # updates comment, not duplicate
```

Expected: config is discovered, one issue is selected, capability runs,
Rincon-managed comment is created then updated, outcome and state explain what
happened, no worktree cleanup is required, command shape is ready for a timer.

## Sideways R-Cap-1 — Optimize Capability Lookup & Caching

**Status: ✅ COMPLETE**

## Sideways R-Cap-2 — Extract Capability Query Interface

**Status: ✅ COMPLETE**

## Sideways R-Cap-3 — Partition do.go Into Logical Units

**Status: ✅ COMPLETE**

## Sideways S4 — Capability Query Tool

**Status: 🔓 UNBLOCKED** (R-Cap-1 ✅ R-Cap-2 ✅)

**Goal:** debug tool to understand capability availability and route choices.

**Problem:** discovering which capabilities are runnable, why others are not,
which harnesses support a given capability — currently requires reading docs or
grepping output.

**Work:**

- add `capabilities cap=PATTERN` subcommand to CLI
- pattern matching: `cap=triage_issue` (exact), `cap=*_pr` (glob), `cap=*` (all)
- filtering: `cap=NAME tier=B input=file output=issue state=runnable`
- output format: for each matching capability:
  - name, tier, input, output, summary
  - available harnesses (from status) with paths
  - unavailable harnesses (from priority list) with reason
  - execution state (runnable, no_harness, planned, broken)
  - prompt preview (first 100 chars)

**Success:**

- `rincon capabilities cap=triage_issue` shows full detail: I/O, available
  harnesses, why each unavailable one cannot run
- `rincon capabilities cap=*_pr` lists all PR-generating capabilities and their
  runnable status
- pattern matching is fast (O(1) per capability via R-Cap-1)

**Effort estimate:** 2–3 hours (after R-Cap-1 & R-Cap-2)

## Stair 4 — Route Readiness For Tick

**Goal:** `tick` can explain and eventually choose a runnable capability route
from the user's actual setup and the selected work item's context demand.

**Unblocked by:** Refactor 1 (route resolution now has a single authority)

**What it solves:** when `tick` cannot run, the user sees the missing
prerequisite (auth, harness, model, context); when multiple routes exist, the
chosen route is explainable.

**Key pieces already in place:**

- token prediction: cost estimation, calibration store, real-usage reporting
- embedded provider/model catalog with cost data
- route resolution consolidated in `internal/route`

**Remaining work:**

- context-budget routing decision logic (fit / summarize / retrieve / split /
  reject)
- per-capability local route readiness (installed, configured, authenticated,
  runnable, proven, failed)
- distinguish route eligibility from route quality
- populate `RouteResolution.Resolved*` for gateway/harness truth
- merge state facts (retry/rate-limit) into route eligibility

**Effort estimate:** 6–8 hours (routing logic, readiness per-capability,
integration)

**Depends on:** Stair 3 (needs stable state before routing decisions)

## Stair 5 — Second Queue Or Source Shape

**Goal:** prove the loop is not hard-coded to one forge-label workflow.

**What it solves:** demonstrates that queue abstraction is real, not accidental.

**Candidate slices:**

- scheduled capability from `.rincon.toml`, probably `scan_repo`
- unchecked task item from `RINCON.md`
- alternate forge query, such as PR triage

**Decision rule:** pick the source that adds the most product confidence with
the least new machinery. Do not build a full queue DSL before the second source
proves the abstraction.

**Success:**

- queue normalization handles at least two real sources
- each source records enough identity for idempotent sync and retry state
- docs tell users which source is authoritative

**Effort estimate:** 3–4 hours (new source integration, queue normalization)

**Depends on:** Stair 3 (needs retry state to handle diverse sources)

## Stair 6 — PR Output / Write-Capable Loop

**Goal:** Rincon can safely publish code changes as a pull request.

**What it solves:** closes the loop for write-capable capabilities like
`propose_fix` or `housekeeping_pr`.

**What we need:**

- worktree/branch lifecycle
- branch naming and cleanup
- push policy from `.rincon.toml`
- PR create/update adapter behavior
- commit/collapse policy
- guardrail enforcement for allowed/blocked paths

**Success:**

- a configured write-capable run opens or updates one labeled PR
- a failed run leaves no local cleanup task for the user
- blocked path or dirty-worktree violations are recorded and not pushed

**Effort estimate:** 6–8 hours (worktree logic, PR lifecycle, guardrails)

**Depends on:** Stair 5 (PR writes should not block other queue sources)
