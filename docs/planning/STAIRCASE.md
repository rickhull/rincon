# Staircase

Status: active roadmap. See `docs/STAIRCASE_MODEL.md` for the planning
philosophy.

## Finish Line

The product MVP is a closed unattended repo loop:

> A user can configure one repository, run or schedule Rincon, have it pick one
> piece of work, execute it through an available harness, sync the result back to
> the configured forge, record state, and exit without leaving manual cleanup.

## Current Vantage Point

**What we know:**

- Tick scheduling works. `.rincon.toml` defines named slots with capability,
  alias, interval, and ordering. A single `rincon tick` iterates slots in
  order, selects work, runs one, records state, and exits.
- State tracking works. `state.json` records a Processed map (source:id to
  timestamp) and a LastRun map (capability to timestamp). Items are skipped
  when recently processed; capabilities are skipped when not yet due.
- Two queue sources are wired: oldest-labeled forge issue (InputArtifact) and
  random file picker (InputFile). The random file picker uses `git ls-files`,
  filters via the Processed map, and picks randomly.
- Harness/alias routing works. The alias system in `.rincon.toml` gives
  per-slot control over harness, provider, model, and passthrough flags.
  `ResolveAliasForSlot` resolves these at tick time.
- Calibration is collecting data. Token predictions use priors from the
  capability catalog and update from observed outcomes. The prediction feeds
  into context-window checks and cost estimates.
- The capability catalog has 22 entries across Tier A/B/C. The newest is
  `repo_file_audit` (Tier B, InputFile) — LLM classifies a random file and
  reviews it appropriately.
- Forge adapters (gh, glab, fj, tea) handle create, read, list, select,
  comment, label, close, reopen. Forge detection walks git remotes and matches
  against embedded metadata.

**What we want:**

- A tick loop that can run unattended (cron, systemd timer) and reliably
  produce useful work without manual intervention or cleanup.
- Enough known-good routes that the default experience is success, not
  debugging.
- State that helps the next tick make better decisions — not just dedup, but
  avoidance of known-bad routes, rate-limited providers, and repeated failures.
- Real utility from the capabilities that actually run. A tick that produces
  a useful issue or finding, not just a log line.

**What changed recently:**

- The service-catalog staircase (S1-S5 in the old staircase) was about making
  provider/gateway routing truthful. That work landed partially: posture
  overlay is done, but full service ingestion and route validation did not
  complete. The pivot to harness/alias routing sidestepped the catalog truth
  problem by letting the user specify routes directly in `.rincon.toml`.
- Random file picker added a second queue source, collapsing three capability
  ideas (impl review, test coverage, doc accuracy) into one smart capability
  (`repo_file_audit`). This validated the pattern: Rincon picks, LLM
  classifies.
- Git clean/smudge filters now manage tab/space conversion, removing the
  manual `just fmt-space` step.

## Main Spine

```text
Stair T1 -- exercise the loop end to end (CURRENT)
   |
   v
Stair T2 -- outcome quality and structured contracts
   |
   v
Stair T3 -- unattended reliability
   |
   v
Re-evaluate MVP -- is the loop useful enough to automate?
```

Sideways stairs, available when they clarify the spine:

- X1: runtime route validation — systematically test harness x provider x
  model combinations and record pass/fail.
- X2: richer outcome classification — rate_limited, auth_error, timeout,
  provider_error beyond the current success/error/no_work.
- X3: free-tier preference as a routing policy layer.
- X4: PR output / write-capable loop (propose_fix, housekeeping_pr).

## Stair T1 - Exercise The Loop End To End

**Goal:** run `rincon tick` on a real repo, with a real harness and provider,
and have it produce a useful result that syncs back to the forge.

**Problem:** the tick loop has been built incrementally but has not been
exercised as a complete workflow. Each piece works in isolation (state,
queue, harness, calibration) but the full cycle — tick selects work, harness
executes, outcome is recorded, state is updated, forge is synced — has not
been validated as a single unattended run.

**Work:**

- Configure a real repo with at least two tick slots: one forge-issue
  (triage_issue) and one random-file (repo_file_audit).
- Run `rincon tick` against a real harness (claude, codex, or gemini) with a
  known-good provider.
- Verify the full cycle: state.json is updated, outcome is written, forge
  comment or issue is created (or dry-run=1 confirms the shape).
- Fix whatever breaks when pieces meet.

**Success:**

- One successful end-to-end tick run on a real repo with a real harness.
- State correctly records the processed item and capability run.
- Outcome is inspectable (file or forge artifact).

**Effort estimate:** 2-3 hours.

**Depends on:** nothing — all pieces are in place.

## Stair T2 - Outcome Quality And Structured Contracts

**Goal:** capabilities that run through the tick loop produce output that is
actually useful — findings that can become issues, comments that add value,
reviews that surface real problems.

**Problem:** structured contracts (Recommendation/Finding count headers) are
defined for some capabilities but the tick loop does not parse or act on the
output. An outcome is recorded as success/error, but the content is opaque to
Rincon. The next tick cannot tell whether the last run produced findings worth
acting on.

**Work:**

- Parse structured contract output from tick outcomes. Extract Recommendation
  and Finding count.
- When a capability recommends `create_issue` with findings, automatically
  create a forge issue (or prepare one for dry-run review).
- When `no_issue` with zero findings, record as a clean pass — no forge noise.
- Validate this with `review_file` and `repo_file_audit` on real files.

**Success:**

- A tick run that produces findings automatically creates a forge issue.
- A tick run that produces no findings records a clean pass without forge noise.
- The user can see what happened without reading raw harness output.

**Effort estimate:** 3-4 hours.

**Depends on:** T1.

## Stair T3 - Unattended Reliability

**Goal:** `rincon tick` can run on a schedule (cron, systemd timer) for days
without manual intervention.

**Problem:** single failures halt the tick. Rate limits, provider errors, and
transient issues cause the loop to stop rather than defer. There is no retry
logic, no backoff, no route fallback.

**Work:**

- Classify failures: distinguish rate limits, auth errors, timeouts, and hard
  failures. Record classification in state.
- For rate-limited providers, defer the slot (skip for a configurable cool-down
  period) instead of failing the tick.
- For hard failures, record and move on — do not halt the entire tick loop.
- Add `rincon tick --all` to attempt all eligible slots instead of stopping
  after the first success.

**Success:**

- A scheduled tick runs for a week without manual intervention.
- Rate limits are handled gracefully (defer, not fail).
- Hard failures are recorded and do not block subsequent slots.

**Effort estimate:** 3-5 hours.

**Depends on:** T2.

## Deferred Stairs

These are real but downstream of a working loop:

- route validation across all harness x provider combinations
- free-tier routing preference
- PR output (propose_fix, housekeeping_pr as tick capabilities)
- idempotent forge sync
- second forge (GitLab, Forgejo) support beyond GitHub
