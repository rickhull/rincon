# Rincon Vision

Status: active working draft, tightened after MVP-2. This doc keeps the
north star visible, but it now centers the currently believable staircase
rather than the full speculative menu.

## North Star

Rincon is an async, human-scale orchestrator for coding agents. It runs
the user's installed harnesses against the user's repos, on the user's
schedule, using the user's credentials and rate limits. It ships a catalog
of pre-baked **capabilities** — named intents like *review a file* or
*summarize a diff* — that meet the user where they are.
The user steers Rincon through `.rincon.toml` (structured config) and
`RINCON.md` (an agent log and free-form guidelines). The forge — issues,
PRs, comments — is the daily UX. The CLI is the operator surface.

Async is the load-bearing assumption. Patience is free, so free-tier
providers and rate-limited models are first-class. Coverage compounds while
the human sleeps.

## The Tight Core

The believable core is now narrower than the earlier draft implied:

- a built-in capability catalog
- truthful capability discovery on this machine
- Tier A execution through `rincon do`
- report-only output (`stdout` + `outcome.json`)
- play-testing to decide whether outputs are worth landing on the forge

Everything else is subordinate to that core. If a feature does not make
the Tier A loop clearer, safer, or more useful, it is not on the next stair.

## The Forge Is the Interaction Point

The repo owner interacts with Rincon through the forge — issues, pull
requests, comments, labels — the same surface they already use to
collaborate with humans. They do not track which branch an agent was on,
inspect `git status`, or open a terminal to find out what happened. They
open their issue tracker.

This inverts the sync-tool model. In Claude Code or Codex, the human's
interaction surface is the local working tree and the chat transcript. In
Rincon, the local working tree is **Rincon's internal bookkeeping** — a
detail of how a capability gets executed safely. The artifact that lands
on the forge is the only thing the user is meant to see.

Consequences:

- Rincon-owned branches are ephemeral and named for machine consumption,
  not human navigation. The user never has to know they exist.
- `git status`, branch hygiene, and worktree cleanup are Rincon's problem,
  not the user's. A failed run leaves no trace the user has to clean up.
- Every capability whose output isn't `report` produces a forge artifact
  with a stable dedup key, so re-runs update in place rather than
  cluttering the tracker. The forge stays manageable at human scale.
- The CLI exists for operators bootstrapping, debugging, and one-off
  invocations — not for daily use.

The mental model: Rincon is a remote teammate who only ever communicates
through the issue tracker.

## Core Model

### Capability

A capability is a named intent with a declared output shape. It is the unit
the user invokes and the unit the catalog enumerates.

A capability binds together:

- **input contract** — what the caller must supply (e.g. a file path, a
  config path, nothing)
- **prompt template** — the instructions handed to the agent, with
  Rincon-managed substitutions
- **model invocation** — which harnesses and which models can satisfy this
  capability, in priority order
- **initial git state** — clean worktree on a Rincon-owned branch, by
  default; some capabilities may declare read-only intent
- **output model** — what the result becomes: a stdout report, an issue, a
  PR, a comment on an existing artifact, or nothing if the agent finds no
  action to take

Rincon's job during a capability run is exactly four things:

1. **Manage input.** Compose the prompt, set up the worktree, choose a
   harness×model that's actually available, set the timeout.
2. **Kick off.** Exec the harness through the generic runner (already
   implemented in `internal/harness`).
3. **Interpret robustly.** Read the harness exit, captured output, and
   `git status --porcelain`. Classify into one of a small set of outcomes
   (success-with-changes, success-clean / agent declined, policy
   violation, hard failure, timeout). Survive any agent failure mode
   without corrupting the worktree.
4. **Land output.** On success, create or update the declared forge
   artifact. On non-success, record the outcome and move on; the next
   cycle will try again.

A capability's **model invocation** is a *priority list* of (harness, model)
tuples, not a single binding. One capability can be satisfied by several
harnesses; Rincon picks the highest-priority one whose binary is on PATH and
whose API key is set. This is what makes the catalog view interesting: the
same `review_file` may resolve to `llm` + Gemini Flash on a laptop with
nothing installed, and to `codex` + Sonnet on a fully-tooled workstation.
For Tier A capabilities (see below), the priority list typically starts
with `llm` (cheapest, simplest) and falls back to tool-using harnesses.

### Catalog

Rincon ships a built-in catalog, embedded in the binary the same way forge
metadata is embedded today (`internal/forge/forges.config` precedent).
Capabilities are TOML-shaped and live in a known location under
`internal/capabilities/`.

The catalog is opinionated. Right now the important distinction is not
"how many ideas fit in the catalog," but "which entries are genuinely
part of the near-term product surface." The answer today is:

- Tier A is the shipped and playable core.
- Tier B is planned work for after forge output proves worthwhile.
- Tier C is even further out and should not steer near-term design.

The full catalog can stay larger than the current core, but the roadmap
should not pretend those entries are equally real.

**Tier A — `llm`-friendly.** Pipe-shaped: 1–3 files in, text or markdown
out, no tool use, no repo navigation. Runs on free-tier providers (Gemini
Flash, OpenRouter `:free`, Groq) at trivial cost. Fallback harnesses can
also do these — they just don't *need* tools.

| Capability | Input | Output |
|---|---|---|
| `review_file` | one file | report |
| `review_diff` | git diff of branch / commit range | PR comment |
| `summarize_file` | one file | markdown summary |
| `commit_message` | staged diff | suggested message |
| `pr_description` | branch diff | suggested title + body |
| `release_notes` | diff between tags | markdown notes |
| `explain_test_failure` | test file + failure log | analysis |
| `spelling_grammar` | one doc file | corrections list |
| `doc_vs_code` | doc + referenced code file | drift report |

**Tier B — tool-using.** Needs to read the worktree, grep, follow imports,
or write files. Runs on `pi`, `opencode`, `codex`, `claude`, or
`gemini-cli`. Pi and opencode are the free-tier stars here; codex and
claude are the heavyweight fallbacks.

| Capability | Notes |
|---|---|
| `scan_repo` | find files matching a declared smell or pattern |
| `trace_config` | pick a config or task file, trace entries through source |
| `find_dead_code` | repo-wide grep for unreferenced symbols |
| `triage_issue` | read open issue + grep repo → comment |
| `docs_drift` | find docs referencing removed or renamed symbols |
| `dependency_audit` | parse manifest + scan usage → report |
| `test_coverage_gaps` | functions without tests → issue list |
| `propose_fix` | single-file PR fixing one named concern |
| `housekeeping_pr` | small mechanical cleanup PR |

**Tier C — meta / coordination.** Mostly `llm` plus `gh` piping; lightweight
cross-cutting summaries.

| Capability | Notes |
|---|---|
| `daily_digest` | past day's commits → markdown comment on log issue |
| `stale_issue_check` | issues with no activity in N days → flag |
| `morning_briefing` | open issues + PRs assigned to user → comment |

Prompt templates for Tier A capabilities live in
`internal/capabilities/prompts/`, embedded at build time. The earlier
`just <harness>::<capability>` recipes have been replaced by the Go-side
catalog and runner.

### Overlay

Status: post-core. Useful, but not on the immediate staircase.

The user can modify or extend the catalog without forking Rincon. The
overlay is data, not code.

```toml
# .rincon.toml
[capability.review_file]
# Override: this repo prefers codex over claude for reviews
harness_priority = ["codex", "pi", "claude"]
prompt_append = "Pay special attention to error handling in adapter code."

[capability.house_style]
# Add: a brand-new capability, only this repo has it
extends = "review_file"
prompt_append_file = "docs/HOUSE_STYLE.md"
output = "issue"
```

Two operations are supported:

- **override** — modify fields of an existing catalog capability (priority,
  prompt suffix, model list, output channel, timeout)
- **extend** — define a new capability by inheriting from a catalog one and
  layering changes on top

This remains a plausible direction, but it is not required to validate the
current core. Keep it out of the critical path until Tier A play-testing
and forge output settle.

### `.rincon.toml` vs `RINCON.md`

`.rincon.toml` is *how* Rincon is configured for this repo: forge target,
harness selection, capability overlays, scheduling hints. Structured.
Machine-readable.

`RINCON.md` is *what's happening here* — agent log entries, less-structured
guidelines, prose context the agent should know about this codebase.
Markdown. Human-first, agent-readable. It is appended to the capability
prompt as context. It is not the structured backlog from earlier proposals
(that idea is parked; the forge is the backlog now).

## The Capabilities Surface

```
$ rincon capabilities
```

Cross-references four sources to produce a single table:

1. **Catalog view** (today: built-in catalog; later: built-in + overlay)
2. **Local harness probe** — which of `aider`, `claude`, `codex`, `dirac`,
   `gemini`, `llm`, `opencode`, `pi` are on PATH (extends
   `internal/diagnostics`)
3. **Provider-key probe** — which API keys are set (`ANTHROPIC_API_KEY`,
   `GEMINI_API_KEY`, `GROQ_API_KEY`, `OPENROUTER_API_KEY`,
   `DEEPSEEK_API_KEY`, etc.; the FREE_TIER.md list is the source)
4. **Repo policy** — `.rincon.toml` `[forge]` and capability overlays

Today the key requirement is simpler: the surface must clearly separate
"runnable now" from "cataloged but planned." Anything richer than that is
secondary.

## Execution Flow

```
$ rincon do review_file file=internal/adapter/gh.go
```

1. **Resolve.** Look up `review_file` in the catalog. Pick the highest-priority
   runnable harness.
2. **Compose.** Build the prompt from the capability template plus caller input.
3. **Run.** Exec the harness with timeout and capture stdout/stderr plus
   `git status --porcelain`.
4. **Record.** Write `outcome.json` and print the report.
5. **Later: land output.** Dispatch on the capability's declared output:
   - `report` → print to stdout / write to outcome dir, no forge call
   - `issue` → check for an existing open Rincon issue with the same dedup
     key (capability name + input hash); update if exists, create if not
   - `pull_request` → push the branch, open or update the PR with the
     `rincon` label
   - `comment` → post on the named artifact
   - `none` → record outcome, no forge call (e.g. agent declined, nothing
     to report)
Only steps 1-4 are load-bearing for the current core. The rest should not
shape near-term decisions until play-testing says the outputs are worth
landing.

## Robustness

The agent is assumed to be unreliable. Rincon's job is to make agent
failure cheap.

- **Worktree is the truth.** `git status --porcelain` is authoritative;
  stdout is advisory. This is already the harness contract.
- **No forge tokens leak to the agent.** `GH_TOKEN` etc. stay in Rincon's
  process. Forge writes happen only in step 5, in Rincon's code.
- **Idempotency by dedup key.** Forge artifacts carry a hidden marker
  (capability name + input hash) so re-runs update rather than spam.
- **Rate limits are retries.** A 429 from any provider is a
  classification, not a failure. The next cycle picks a different
  (harness, model) tuple from the priority list, or naps.

Branch-per-run, commit collapse, and full worktree hygiene still belong in
the vision, but they are not part of the current core and should stay
parked behind MVP-3/MVP-4 evidence.

## Phases

### Phase 0 — Ground (today) — IMPLEMENTED

Already in tree:

- `internal/harness/harness.go` — generic runner, timeout, outcome JSON
- `internal/adapter/*` — GH/GitLab/Forgejo/Gitea forge adapters
- `internal/diagnostics` — PATH and forge-remote probing
- `internal/forge/forges.config` — embedded metadata precedent for
  catalog embedding
- Reference harness invocations in code and docs

### Phase 1 — Catalog data model and view — IMPLEMENTED

- Define the capability schema (TOML, embedded under
  `internal/capabilities/`)
- Embed an initial catalog: `review_file`, `scan_repo`, `trace_config` (3
  capabilities, enough to validate the model)
- Add `rincon capabilities` action. The key property is truthful
  separation between runnable and planned entries.

### Phase 2 — Tier A execution — IMPLEMENTED

- `rincon do` exists
- Tier A prompt templates exist
- diff/file/files input preparation exists
- `outcome.json` exists
- non-Tier-A capabilities are rejected explicitly

**Acceptance:** `rincon do review_file file=X` produces a report and
`outcome.json`. The capability surface is truthful about what is runnable.

### Phase 3 — Play-test and tighten

- Run Tier A repeatedly on real inputs
- Improve prompts, defaults, and outcome shape based on findings
- Keep the operator docs and capability surface truthful

**Acceptance:** each Tier A capability has a clear call:
- ship as-is
- revise prompt
- or defer

### Phase 4 — Forge output

- Implement output channels `issue`, `pull_request`, `comment`, `none`
- Hidden-marker dedup (capability + input hash) for idempotent re-runs
- Wire to existing forge adapters

**Acceptance:** running `review_file_to_issue` twice in a row creates one
issue, not two. Running `propose_fix` opens a labeled PR with one
structured commit.

### Phase 5 — Tier B execution

- Add prompt templates and execution wiring for selected Tier B entries
- Add the worktree/setup cleanup machinery that write-capable runs need
- Keep the scope narrow; do not promote the whole Tier B menu at once

**Acceptance:** one or two Tier B capabilities are genuinely runnable and
worth keeping, rather than a large notional menu.

### Phase 6 — Scheduling and the daily loop

- A `rincon tick` action that walks `.rincon.toml`'s scheduled
  capabilities and runs whichever are due
- Per-repo run lock to prevent overlap
- Adaptive nap: if every capability is rate-limited, back off; if any
  succeeded, normal cadence
- Systemd timer wrapper

**Acceptance:** a user-systemd timer firing hourly drives a multi-repo
loop. The human sees forge artifacts in the morning. Rate limits cause
retries, not errors.

## Final Acceptance State

A user with at least one working harness:

1. Drops `.rincon.toml` into each of N repos (`forge`, optional capability
   overlays).
2. Runs `rincon capabilities` and sees a real menu of what's possible
   *for this repo on this machine*.
3. Spot-checks a Tier A capability by hand.
4. Enables a user-systemd timer.
5. Reviews forge artifacts each morning. Rate-limited cycles silently
   retry. Failed agent runs leave no mess. The same standards apply to
   every repo on every cycle.

The CLI surface stays small, the core loop stays understandable, and new
stairs are earned by proving the current one.

## Open Questions for Stage 2 (Plan)

1. **What is the minimum outcome contract MVP-3 needs?** Answered.
   The issue-first contract shipped; see `docs/CAPABILITIES.md`
   § "Forge output: issue-first".
2. **Which Tier A capabilities are actually worth landing on the forge?**
   Play-testing should cut this list down if needed.
3. **Which single Tier B capability is first after forge output?** Pick
   one, not the whole menu.

## Parked Ideas

These may come back, but they are explicitly off the immediate staircase:

- capability overlays and inheritance
- large per-harness adapter architecture
- full model/provider taxonomy
- rich `RINCON.md` injection policy
- broad Tier C automation
