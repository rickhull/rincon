# Capabilities — Open Questions and Post-MVP Work

Status: the v1 catalog (21 entries) and Tier A execution shipped
2026-04-25. Reference docs:

- `docs/CAPABILITIES.md` — implemented catalog, schema, dispatch, prompts
- `docs/HARNESS_TUNING.md` — harness invocation catalog
- `docs/AGENT_HARNESS.md` — runner contract

This doc tracks the open capability decisions that still affect the
near-term staircase. It is no longer the place to grow the catalog in
the abstract.

Companion: `MVP.md` (phased plan), `VISION.md` (north star).

## Tight-Core Questions

### 1. `gh-read` carve-out vs prefetch

For `triage_issue`-class capabilities (input shape `artifact`):

- Rincon runs `gh issue view N --json ...` outside the harness, pipes
  the result in (Tier A shape, no carve-out).
- Harness gets a sandboxed `gh` allowlist (Tier B + extra trust).

**Lean:** prefetch. Smaller permission surface, harness-agnostic. The
implemented `prepareInput` dispatch in `internal/harness/do.go`
returns `FATAL_ERROR_UNSUPPORTED` for `artifact` today; the prefetch
implementation lands as part of MVP-4.

### 2. Diff fetch: harness or Rincon

For Tier A diff-shaped capabilities (`review_diff`, `commit_message`,
`pr_description`), Rincon currently runs `git diff` outside the
harness and pipes the result in.

The alternative — granting the harness `subprocess` to run `git`
itself — is rejected for now. Keeping the no-subprocess invariant for
Tier A is what makes `llm` viable as a Tier A harness.

### 3. First Tier B slice

The question is no longer "what is the full Tier B design," but "which
single Tier B capability should prove the next shape after forge output?"

Candidates:

- `triage_issue` — strongest forge fit, but needs `artifact` prefetch
- `scan_repo` — simplest repo navigation shape
- `propose_fix` — most ambitious, but highest implementation cost

**Lean:** do not choose until Tier A forge output proves useful.

### 4. Network as a capability flag vs harness flag

Today network access is a harness-config decision (e.g. codex's
`sandbox_permissions=["network"]`). If a capability declares
`network = true`, do we propagate that into harness args, or refuse
to schedule on harnesses that can't enforce a network boundary?

**Lean:** capability-level flag, refuse on harnesses without
enforcement. Lands when `dependency_audit` becomes real.

### 5. Capability inputs schema

Today the `do` action accepts a fixed set of input keys (`file=`,
`files=`, `diff_base=`, `diff_head=`). A more declarative shape would
be per-capability typed parameters with names like `target_file`,
`base_ref`, etc., enabling `rincon do --explain review_file` to print
expected inputs.

**Lean:** declared, simple types only (string, path, ref, int).
Defer until the Tier B execution work surfaces a concrete need.

### 6. Per-capability timeout

Should each capability declare its own timeout, or inherit from
harness? Tier A is short (≤2 min); Tier B `propose_fix` may need ≥10.

**Lean:** per-capability override post-MVP, with sensible defaults
per tier. See `HARNESS_TUNING.md` planning §"Open Questions" item 2 for
the resolution-order proposal.

### 7. `review_file_to_issue` as a separate capability

The vision listed `review_file_to_issue` as distinct from
`review_file`. With output declared in the capability, two flavors are
two capabilities. Acceptable, but it doubles the catalog size for
every `report → issue` pair.

**Lean:** keep them as separate names; they need different prompts
(one summarizes, the other proposes a forge title). Add as needed
during MVP-3 when forge-channel output ships.

### 8. Where does `RINCON.md` get injected

Always, or only when the capability opts in? Token cost vs context
value. Tier A is most sensitive to token bloat.

**Lean:** opt-in per capability, default off for Tier A, default on
for Tier B. RINCON.md injection itself is post-MVP.

## Deferred Schema Work

Everything below is explicitly post-core. Keep it as a parking area, not
as a driver of the current roadmap.

## Cost / Model Class

Independent of harness, capabilities should declare a *minimum model
class* below which results are not worth filing.

| Class | Examples | Use for |
|---|---|---|
| `tiny` | Gemini Flash Lite, Llama 3.3 70B, Groq Compound Mini | Tier A & C summaries, commit messages |
| `small` | Gemini 2.0 Flash, OR `:free` mid-tier | Tier A reviews, doc drift |
| `medium` | DeepSeek V4 Flash, OR `:free` heavy, Sonnet | Tier B analysis, triage |
| `large` | Opus, GPT-4 class | (none in v1) |

For each priority-list entry, Rincon should pick the lowest model in
the acceptable class that has free quota remaining. This is what makes
free tiers production-viable. Not implemented; lands when provider-key
probing does (post-MVP).

## Tier B / Tier C Execution (post-core)

The catalog declares 9 Tier B and 3 Tier C entries. They have catalog
data, but they should remain planned until the core loop earns them.

### Tier B prerequisites

- 9 Tier B prompt templates under `internal/capabilities/prompts/`
- Worktree setup/teardown (`internal/worktree`)
- `allowed_writes` enforcement and post-hoc restore
- `artifact` input shape (forge prefetch — see open question 1)
- HEAD-movement detection and `git reset --soft <base>` collapse
  (`docs/HARNESS_APPENDIX.md` §B.5)

### Tier C prerequisites

- 3 Tier C prompt templates
- Forge prefetch helpers (issue list, PR list)
- `git log` since-cutoff helper
- Persistent "last cutoff" state (probably under `.rincon/state.json`)

## Post-Core Capability Schema

When the open questions above stabilize, the schema converges on
something like this (illustrative; not yet committed):

```toml
# user-overlay shape, not the embedded catalog
[capability.review_file]
tier            = "A"             # A | B | C
input           = "file"          # none | file | files | diff | artifact
output          = "report"        # report | issue | pull_request | comment | none
tools           = []              # subset of read/edit/write/subprocess/network
network         = false
inject_rincon_md = false
timeout_seconds = 120
priority        = ["llm", "pi", "opencode", "gemini", "codex", "claude"]
model_class     = "small"         # tiny | small | medium | large
prompt          = "..."           # template, optional override
```

A user overlay in `.rincon.toml` could override any of these fields or
extend the catalog with new capabilities. The merged catalog view is
what `rincon capabilities` would show.

The schema becomes commit-able when:

- All 21 v1 catalog entries fill in cleanly, no surprises
- The cross-cutting dimensions stop growing (no new "we forgot X")
- The harness fit table is stable across two iterations
- The permission matrix has no `maybe` cells

We are not there yet. Treat this as a parking area, not an active design
target.

## Per-Harness Capability Card (planning notes)

Quick reference for which harness brings what. The implementation is
in `internal/harness/harness.toml`; this section captures the
rationale.

### `llm` (Tier A only)

Pipe in, text out. Zero tool use. Provider-agnostic via plugin
ecosystem (`llm install llm-gemini`, etc.). Cheapest path; doesn't
help with anything that needs to look around the repo.

### `pi`

Explicit `--tools` allowlist (driven by `{pi_tools}`) is the cleanest
security model. `--print` + `--no-session` for one-shot. Best for
read-mostly Tier B work. Doesn't ship with web fetch.

### `opencode`

Open-source. Generic harness contract works without special
configuration. `--dangerously-skip-permissions` for headless. Good
fallback when `pi` isn't installed.

### `codex`

`exec --ephemeral` + `workspace-write` sandbox (driven by
`{codex_sandbox}`) is the strongest worktree bound. Network is opt-in
via `sandbox_permissions=["network"]`. Best fit for `propose_fix` and
`housekeeping_pr` because file edits are sandboxed.

### `claude`

Powerful but needs `.claude/settings.json` curated for headless safe
use. Defer until the canonical settings file exists (see
`HARNESS_PROPOSAL.md` §6.3).

### `gemini`

`--yolo --prompt-file` for headless. CLI is in flux. Treat as
analysis-only first; hold off on letting it write.
