# Rincon Vision (First Draft)

Status: working draft, intended to iterate. Stage 1 of three: vision →
formal plan → execution. This doc describes the mountaintop and the
stair-stepped ascent to it.

## North Star

Rincon is an async, human-scale orchestrator for coding agents. It runs
the user's installed harnesses against the user's repos, on the user's
schedule, using the user's credentials and rate limits. It ships a catalog
of pre-baked **capabilities** — named intents like *review a file* or
*trace a config back to its source* — that meet the user where they are.
The user steers Rincon through `.rincon.toml` (structured config) and
`RINCON.md` (an agent log and free-form guidelines). The forge — issues,
PRs, comments — is the daily UX. The CLI is the operator surface.

Async is the load-bearing assumption. Patience is free, so free-tier
providers and rate-limited models are first-class. Coverage compounds while
the human sleeps.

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

The catalog is opinionated. It covers the obvious intents:

- `review_file` — review a single file, produce a report
- `review_file_to_issue` — same, output is a forge issue (deduped)
- `scan_repo` — find files of interest matching a declared filter
- `trace_config` — pick a config or task file, trace every entry back
  through source code (analysis only)
- `propose_fix` — open a PR fixing a single named concern in a single file
- `triage_issue` — read an open issue, post a comment with analysis

This list is illustrative for the vision; the formal plan will lock the v1
catalog.

#### Capability Catalog (v1 brainstorm)

The slate below is the working brainstorm. It is organized into three tiers
by what shape of harness can satisfy it. The six capabilities in the
"Catalog" subsection above are the cross-tier subset chosen as the v1
implementation slate; the rest is the menu we might grow into.

**Tier A — `llm`-friendly.** Pipe-shaped: 1–3 files in, text or markdown
out, no tool use, no repo navigation. Runs on free-tier providers (Gemini
Flash, OpenRouter `:free`, Groq) at trivial cost. Fallback harnesses can
also do these — they just don't *need* tools.

| Capability | Input | Output |
|---|---|---|
| `review_file` | one file | report or issue |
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

Stubs of these capabilities exist as `just <harness>::<capability>` recipes
across `claude.just`, `codex.just`, `gemini.just`, `opencode.just`,
`pi.just`, and `llm.just` — useful for eyeballing what each looks like per
harness before committing to a Go-side schema.

### Overlay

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

The merged result is the **catalog view**. It is what `rincon capabilities`
shows and what `rincon do <name>` resolves against. The base catalog is
read-only; the view is computed each invocation. There is no "merge
conflict" because overrides are field-level and extension creates a new
named entry.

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

1. **Catalog view** (built-in catalog + user overlay, merged)
2. **Local harness probe** — which of `claude`, `codex`, `gemini`, `pi`,
   `opencode` are on PATH (extends `internal/diagnostics`)
3. **Provider-key probe** — which API keys are set (`ANTHROPIC_API_KEY`,
   `GOOGLE_API_KEY`, `GROQ_API_KEY`, `OPENROUTER_API_KEY`,
   `DEEPSEEK_API_KEY`, etc.; the FREE_TIER.md list is the source)
4. **Repo policy** — `.rincon.toml` `[forge]` and capability overlays

For each capability in the view, output one of:

- **available** — at least one (harness, model) tuple satisfies local +
  policy. Show the chosen tuple.
- **available with fallback** — the preferred tuple is unreachable, but a
  lower-priority one works. Show what's preferred and what would actually
  run.
- **unavailable** — show *why* and *what would unlock it* ("install
  `codex`", "set `GOOGLE_API_KEY`", "add `forge` to `.rincon.toml`",
  "disabled by overlay").

The "could be" hint is important: this is also the onboarding surface.

A `--json` flag emits the same data structured, so wrappers and dashboards
can consume it.

## Execution Flow

```
$ rincon do review_file file=internal/adapter/gh.go
```

1. **Resolve.** Look up `review_file` in the catalog view. Apply repo
   overlay. Pick the highest-priority (harness, model) tuple that is
   currently available. If none, exit with a clear reason.
2. **Stage.** Create a Rincon-owned branch from the default ref:
   `rincon/review_file/<hash>-<ts>`. Compose the prompt: capability
   template + `RINCON.md` context + caller inputs. Write to a temp file.
3. **Run.** `harness.Run` execs the harness with substitutions, enforces
   timeout, captures stdout/stderr and `git status --porcelain`. Already
   implemented.
4. **Classify.** A single `outcome.Classify` decides one of:
   `success_with_changes`, `success_clean`, `policy_violation`,
   `hard_failure`, `timeout`. Decision is a function of (exit code,
   timed_out, git_status, capability's declared output model).
5. **Land.** Dispatch on the capability's declared output:
   - `report` → print to stdout / write to outcome dir, no forge call
   - `issue` → check for an existing open Rincon issue with the same dedup
     key (capability name + input hash); update if exists, create if not
   - `pull_request` → push the branch, open or update the PR with the
     `rincon` label
   - `comment` → post on the named artifact
   - `none` → record outcome, no forge call (e.g. agent declined, nothing
     to report)
6. **Teardown.** Reset the worktree on failure paths. Always emit
   `outcome.json`.

## Robustness

The agent is assumed to be unreliable. Rincon's job is to make agent
failure cheap.

- **Worktree is the truth.** `git status --porcelain` is authoritative;
  stdout is advisory. This is already the harness contract.
- **Branch per run.** Every capability invocation is on its own ephemeral
  branch. `git reset --hard` + `git clean -fd` always cleans. No partial
  state survives a failed run.
- **One Rincon commit, ever.** If the agent commits, `git reset --soft`
  collapses agent commits into staged changes; Rincon makes one structured
  commit with provenance.
- **No forge tokens leak to the agent.** `GH_TOKEN` etc. stay in Rincon's
  process. Forge writes happen only in step 5, in Rincon's code.
- **Idempotency by dedup key.** Forge artifacts carry a hidden marker
  (capability name + input hash) so re-runs update rather than spam.
- **Rate limits are retries.** A 429 from any provider is a
  classification, not a failure. The next cycle picks a different
  (harness, model) tuple from the priority list, or naps.

## Phases

### Phase 0 — Ground (today) — IMPLEMENTED

Already in tree:

- `internal/harness/harness.go` — generic runner, timeout, outcome JSON
- `internal/adapter/*` — GH/GitLab/Forgejo/Gitea forge adapters
- `internal/diagnostics` — PATH and forge-remote probing
- `internal/forge/forges.config` — embedded metadata precedent for
  catalog embedding
- Reference harness invocations in `harness.toml`

### Phase 1 — Catalog data model and view — IMPLEMENTED

- Define the capability schema (TOML, embedded under
  `internal/capabilities/`)
- Embed an initial catalog: `review_file`, `scan_repo`, `trace_config` (3
  capabilities, enough to validate the model)
- Add `rincon capabilities` action: cross-references catalog × harness
  probe × provider-key probe × repo policy. Plain-text and `--json`
  output.
- No execution yet. This phase is about visibility.

**Acceptance:** a fresh checkout on a system with `codex` installed and
`GOOGLE_API_KEY` set shows a sensible table. Removing `codex` from PATH
flips the relevant rows to *unavailable* with a reason.

### Phase 2 — Overlay merge

- Read `[capability.*]` blocks from `.rincon.toml`
- Implement override (field-level merge) and extend (inheritance + layered
  changes)
- The catalog view is the merged result; `rincon capabilities` reflects it
- Validate overlay errors with line numbers

**Acceptance:** an overlay that adds a new capability appears in
`rincon capabilities`; an override that disables a harness for one
capability flips its preferred tuple.

### Phase 3 — Capability execution

- Add `rincon do <name>` (or `rincon run capability=<name>` — naming is an
  open decision)
- Implement branch-per-run, prompt composition (capability template +
  `RINCON.md` + inputs), tuple selection, harness invocation
- Implement `outcome.Classify` against the five-state table
- Output channel: `report` only in this phase

**Acceptance:** `rincon do review_file file=X` produces a stdout report on
clean exit; agent failure leaves the worktree untouched on the original
branch.

### Phase 4 — Forge output

- Implement output channels `issue`, `pull_request`, `comment`, `none`
- Hidden-marker dedup (capability + input hash) for idempotent re-runs
- Wire to existing forge adapters

**Acceptance:** running `review_file_to_issue` twice in a row creates one
issue, not two. Running `propose_fix` opens a labeled PR with one
structured commit.

### Phase 5 — Scheduling and the daily loop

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

A user with `codex` installed and a Google AI Studio free-tier key:

1. Drops `.rincon.toml` into each of N repos (`forge`, optional capability
   overlays).
2. Runs `rincon capabilities` and sees a real menu of what's possible
   *for this repo on this machine*.
3. Runs `rincon do review_file_to_issue file=...` once to spot-check.
4. Enables a user-systemd timer.
5. Reviews forge artifacts each morning. Rate-limited cycles silently
   retry. Failed agent runs leave no mess. The same standards apply to
   every repo on every cycle.

The CLI surface is small, the data model is data, the execution path is
the same five steps every time, and the work happens while the human is
not watching.

## Open Questions for Stage 2 (Plan)

1. **Capability invocation verb.** `rincon do <name>` vs.
   `rincon run capability=<name>`. The latter fits the existing
   `key=value` convention; the former reads better in shell history.
2. **Inputs schema in capability TOML.** Free-form `key=value` passthrough
   vs. declared parameters with types and validation.
3. **Multi-repo orchestration.** A `rincon tick` that targets one repo, or
   a control repo that knows about N targets. Probably the former for v1.
4. **`RINCON.md` injection scope.** Always, or only when the capability
   opts in? Token cost vs. context value.
5. **Lock file format and location.** `.rincon.lock` in the repo, or
   under `$XDG_RUNTIME_DIR`?
6. **Capability discovery for users.** `rincon capabilities` is good, but
   a `rincon explain <capability>` for the prompt template, output shape,
   and example would help.
