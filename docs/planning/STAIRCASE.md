# Staircase

Status: active working note. Forward-looking only. Completed work is not
recorded here — it lives in the working docs under `docs/`. See
`docs/STAIRCASE_MODEL.md` for the planning method.

Companion: `MVP.md`, `VISION.md`, `PLAY_TESTING.md`,
`docs/CAPABILITIES.md`, `docs/AIDER.md`, `docs/DIRAC.md`.

## Current Vantage Point

What is now true:

- Provider catalog, llm lifecycle, harness-aware probes, issue-first
  output path, direct provider model enumeration, and reachability are
  all shipped (see `docs/CAPABILITIES.md`, `docs/HARNESS_TUNING.md`,
  `docs/LLM_SETUP.md`).
- Eight harnesses are wired and on PATH: `llm`, `pi`, `opencode`,
  `dirac`, `aider`, `gemini`, `claude`, `codex`. Aider ships three
  variants: `aider-ask` (Tier A/C pipe), `aider-nav` (Tier B read-only),
  `aider-edit` (Tier B edit). The bare `aider` entry remains as
  `aider-edit` for back-compat.
- Dirac is integrated but not viable as a default harness (DB-001
  through DB-007). Pi is the default agentic harness for both tiers
  (`docs/DIRAC.md`, `docs/HARNESS_COMPARISON.md`).
- `pi` ships with `pi-ask` (Tier A, no tools), `pi-nav` (Tier B,
  selective tools), and bare `pi` variants. Default prompt is ~1KB;
  the prior "32K" framing was pi-with-skills-and-extensions.
- Provider inference is shipped for qualified model strings. Token
  expansion and `RouteResolution.RequestedProvider` now derive the
  provider from the effective model when possible, falling back to the
  harness default only for unqualified models. Gateway `Resolved*`
  fields remain future work.
- G-012 (opencode spurious forge issue) closed: `Outcome.Summary` now
  uses stdout-only (no stderr contamination), and the HasBody check only
  counts lines after the `Finding count:` header.
- Per-capability timeout override is shipped in the catalog schema.
  Capability `TimeoutSeconds` wins over the harness timeout, then
  Rincon falls back to the CLI/default timeout.
- Action surface evaluated. Five Phase-1 actions overlap significantly;
  `rincon status` aggregator recommended as the operator-facing entry
  point. Full proposal at `docs/planning/ACTION_SURFACE.md`.
- VISION.md three known-stale spots are corrected (harness list,
  just-recipe paragraph, review_file output column).
- Source tree converted from tabs to spaces (commit `464a41d`). Claude's
  Edit tool cannot reliably match tab-indented Go code, so spaces are
  the working format on master. This deviates from gofmt convention.
  The reconciliation path is not yet decided: options include a
  pre-commit hook that re-tabs before gofmt, a release branch that
  runs gofmt before tagging, or accepting the deviation permanently.
  The decision can wait until an external consumer (module import,
  goreleaser, etc.) actually cares about formatting.

What we still want, unchanged:

- One harness/provider/model route proven per capability before
  expanding.
- Issue-first Tier A path stays the proof template.
- Free-tier-friendly defaults: routes that work without a paid key.

What has sharpened:

- Pi is the default agentic harness for both Tier A and Tier B.
  `pi-ask` validated on Tier A, `pi-nav` validated on Tier B (both
  scored 5/5/5/5 on mistral-large-latest). See `docs/HARNESS_COMPARISON.md`.
- Dirac is not viable on any tier (DB-001 through DB-007). Pi's
  `--no-tools` / `--tools <allowlist>` knobs make it strictly more
  flexible than dirac's always-on tool layer. See `docs/DIRAC.md`.
- Opencode shares dirac's DB-005 exit-code bug (exits 0 on provider
  errors). Pi does not.
- `scan_repo` is proven as the first Tier B capability: pi-nav +
  mistral produced a clean structured report with 4 actionable findings.
- `scan_repo` prompt uses the `spelling_grammar`-style structured
  recommendation/finding-count contract, validated by Rincon before
  accepting success.
- `review_file` is the second issue-emitting Tier A capability, also
  using the structured contract. Three users now share that shape
  (`spelling_grammar`, `scan_repo`, `review_file`) — stable enough to
  treat as the canonical contract for issue-emitting capabilities.
- `artifact` joins `file`, `files`, `diff`, and `none` in the input-
  shape dispatch. `triage_issue` is the first capability to use it: a
  forge `Read()` plus a small header/body formatter, keyed on `id=`.
- `comment` output channel ships (no dedup; appends per run). The
  managed body carries the rincon marker so a future stair can add
  update-in-place. `triage_issue` is now end-to-end: prefetch → harness
  walk → Rincon-posted comment.
- `rincon status` ships as the operator-facing readiness summary. It is
  a thin aggregator over existing probes: harness PATH status, provider
  key presence, forge config, capability state counts, plus
  `verbose=1` for the full reachability matrix.

## Dependency Map

```text
Immediate                Short-term                Medium-term
─────────                ──────────                ───────────
Stair 6b ── pull_request  Stair 8 ── MVP-5 daily
   output channel             loop (rincon tick)
   │                         │
   v                         v
(worktree/branch          (state.json + scheduler
 lifecycle; pairs with     + tick action)
 Stair 8 worktree work)

Sideways/parallel:
  S3  ── RouteResolution `Resolved*` population (gateway resolution)
  6c  ── comment dedup (ListComments + UpdateComment adapter surface)
  S6  ── harness override merge semantics (parked)
  S7  ── Vercel AI Gateway catalog/provider entry (parked)
```

Main spine: 6b → 8. S3, 6c, S6, and S7 are sideways stairs that
fire when blocked, when bandwidth allows, or when a concrete user
report makes the issue urgent.

## Stair 6b — `pull_request` output channel

`comment` is shipped (Stair 6, no-dedup). `pull_request` is the heavier
half — it requires the worktree/branch lifecycle that Stair 8 also
needs, so the two should land near each other.

Open shape question inherited from earlier planning:

- PR re-run behavior: update branch in place, or close-and-replace?

Unblocks `propose_fix` and `housekeeping_pr`.

## Sideways: Stair 6c — comment dedup

`comment` ships without dedup: every successful run appends a new
comment. The body already carries the rincon marker, so the lookup
side is the missing piece. Needs adapter surface:

- `ListComments(artifact, id) ([]Comment, error)`
- `UpdateComment(commentID, body) error`

across gh / glab / fj / tea. Fire when a user reports comment spam, or
before unattended cadence (Stair 8) is the default.

Working-doc impact: `internal/adapter/*.go`, `docs/CAPABILITIES.md`
"Forge output" section.

## Stair 8 — MVP-5 daily loop (`rincon tick`)

The largest medium-term slab. Per `MVP.md`:

- `state.json` schema and atomic writes (`internal/state`).
- Scheduler gate (`internal/scheduler`) — what's due, what to skip.
- `rincon tick` action: load state → gate → pick capability → RunDo
  → record.
- Per-repo run lock under `.rincon/`.
- Adaptive nap on rate-limit cycles.
- Systemd timer wrapper for unattended cadence.

Success: a user-systemd timer firing hourly across multiple repos,
producing forge artifacts overnight, with rate limits handled as
retries rather than errors.

Working-doc impact: large. New working docs likely (`docs/SCHEDULER.md`,
`docs/STATE.md`); `docs/CLI.md` grows `tick` and lock semantics;
`docs/RINCON_WALKTHRU.md` gains the unattended-loop story.

## Sideways: Stair S3 — RouteResolution `Resolved*` population

The `RouteResolution` struct in `internal/harness/harness.go` has
truthful `RequestedProvider`/`RequestedModel` values for qualified and
unqualified model strings. `RequestedProvider` is inferred from the
effective model when the model has a known provider prefix, otherwise it
falls back to the harness provider.

`ResolvedProvider` and `ResolvedModel` still stay empty until
harness-specific stdout parsing or another resolution source lands. This
matters for gateway providers like openrouter — when `openrouter/free`
resolves to `minimax/minimax-m2.5:free`, the user should see that.

Open question: should resolution come from harness stdout parsing
(brittle, harness-specific) or from a post-run provider-side query
(slower, requires extra API call)?

Working-doc impact: `docs/DATA_MODEL.md` § "Not reliable
enough yet" loses an entry; `docs/CAPABILITIES.md` outcome example
grows the resolved fields.

## Parked: Stair S7 — Vercel AI Gateway provider

Vercel AI Gateway remains a good future gateway-provider entry:

- public model discovery at `https://ai-gateway.vercel.sh/v1/models`
- canonical auth env var `AI_GATEWAY_API_KEY`
- $5/month included AI Gateway Credits on the free tier
- all models available on the free tier, paid per request from credits
- useful low-cost routes such as `deepseek/deepseek-v4-flash`

It is parked because the local team currently authenticates to
`/v1/credits` but receives `customer_verification_required` on inference.
The account should qualify for free credits, but something appears
blocked on Vercel's side. Docs and chatbot guidance suggest a failed or
pending small card verification charge is possible. Hobby accounts do
not get direct support for this path and are redirected to community
support.

Do not buy AI Gateway Credits as an activation workaround. Vercel's
pricing docs say that buying credits transitions the account to the paid
tier and the monthly free credit no longer applies.

Unpark when:

- a tiny Gateway inference request succeeds with `AI_GATEWAY_API_KEY`
- `/v1/credits` reports usable free credit or nonzero usage
- `docs/VERCEL.md` is updated with the working activation path

Working-doc impact: `internal/provider/providers.config`,
`docs/FREE_TIER.md`, `docs/LLM_SETUP.md` if an `llm` route exists,
and `docs/VERCEL.md`.

## Parked: Stair S6 — harness override merge semantics

`.rincon.toml` per-harness overrides currently replace the embedded
entry wholesale. That means users must copy a complete harness block to
tweak one field.

No user has hit this yet, so this stays parked. Field-merge semantics
should be designed only after a concrete override story appears.

Working-doc impact: `docs/HARNESS_TUNING.md` per-repo override section.

## Working Rule

When a stair is climbed:

- delete the stair from this doc (it is now history, not plan).
- update the working docs listed in that stair's "Working-doc impact".
- add a one-line note to `docs/PROPOSAL_LOG.md` if the stair changed
  shipped behavior.
- redraw the dependency map honestly from the new vantage point.
- add newly discovered active gaps here as stairs, not in a separate
  tracker.

This doc holds only what is ahead. The past lives in the working docs.
