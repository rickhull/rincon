# Capabilities Planning

Status: active planning note.

Working capability behavior is documented in `docs/CAPABILITIES.md`.
This file tracks capability questions that affect the new autonomous-loop
MVP described in `MVP.md`.

Capabilities are no longer just a manual `rincon do` menu. They are the
payloads that `rincon tick` can select, run, classify, and sync to the
forge.

## Role In The New MVP

The MVP does not need a broad catalog. It needs one or two capabilities
that exercise the full loop:

- queue item in
- repo/artifact context prepared by Rincon
- available harness route selected
- result classified
- forge artifact updated
- state recorded

The best current candidates are:

| Capability | Why it matters | MVP fit |
|---|---|---|
| `triage_issue` | Starts from a forge artifact and returns a comment/update | strongest first loop |
| `scan_repo` | Proves repo navigation and structured findings | good read-only analysis loop |
| `review_file` / `spelling_grammar` | Proven issue-style structured output | useful regression checks |
| `propose_fix` | Proves PR/write-capable loop | defer until PR/worktree stair |

## Active Decisions

### 1. First Tick Capability

Lean: `triage_issue`.

Reason: it starts from a forge issue, uses the forge as the queue, and
syncs naturally back to that same artifact as a comment. That matches the
product loop better than a file-only report.

### 2. Forge Artifact Prefetch

For artifact-shaped inputs, Rincon should fetch the issue/PR body through
the forge adapter before invoking the harness. Do not grant broad forge CLI
access to the agent for the first loop.

This keeps:

- forge tokens in Rincon's process
- prompt shape harness-agnostic
- retry/error behavior under Rincon control

### 3. RINCON.md Injection

Instruction injection should be capability-aware.

Lean:

- off or minimal for small Tier A pipe-shaped tasks
- on for repo-navigation, issue triage, and write-capable work
- recorded in outcome metadata
- configurable later per capability/route

### 4. Route Selection

Capabilities should be able to run with the user's actual tools:

- subscription harness, no API key
- API-key route, no subscription harness
- free gateway route
- explicit repo override

The capability catalog should express route preferences, but the status/tick
surface must explain why a route was or was not chosen.

### 5. Context Budget

Context window is a first-class capability input. A route is not just
`capability + harness + model`; it is:

```text
capability + input scope + instructions + harness overhead + model context
```

Rincon should reason in usable context budgets, not advertised maximums.
The effective budget is the model window minus:

- system/developer prompt or harness preamble
- capability prompt
- injected `RINCON.md` excerpt
- queue item/artifact body
- repo snippets, diffs, or file contents
- output headroom
- any hidden harness/tool overhead Rincon knows or can estimate

Approximate planning bands:

| Usable context | Reasonable capability shape |
|---|---|
| `10k` | Small Tier A transforms, issue triage with short body, one small file, terse instructions |
| `25k` | Richer issue triage, one medium file, focused diff review, compact repo instructions |
| `50k` | Multi-file review, small repo map plus selected files, more evidence before summarization |
| `100k` | Repo scan over curated evidence, larger diffs, multi-artifact triage, stronger self-checking |
| `200k` | Broad repo/documentation pass, large roadmap plus evidence pack, fewer forced summaries |

These bands are not quality guarantees. Some 200k routes are worse than a
25k route with a better harness, model, and prompt. The point is to make
scope decisions explicit:

- what input can fit directly
- what must be summarized
- what should be retrieved lazily by an agentic harness
- what should be split across ticks
- how much output headroom is reserved

Capability estimates should become self-tuning. Rincon can record predicted
token demand before a run, observed token use after the run when the harness
or provider exposes it, and rolling distribution summaries per
capability/route/input shape. Route selection should prefer conservative
quantiles such as P90/P95 over simple averages. The preferred shape is
explicit: one prediction slot before the run, one outcome-summary slot after
the run, and a mechanical recalculation of the next prediction whenever the
outcome summary changes.

For `tick`, Rincon should not depend on preserving a live model context
between invocations. The durable continuation state should be external:
`.rincon/state.json`, outcome files, forge artifacts, and concise summaries
or references. A future harness may support session continuation, but that
should be treated as an optimization with an explicit freshness/expiry
record, not as the source of truth for the next tick.

For provider probing, do not spend equal effort everywhere. Direct
agent-oriented providers with known large windows can be marked
`assumed_sufficient` for MVP routing. The important probes are gateways and
variable model pools where a selected model may have 8k, 32k, 128k, or much
larger context depending on live availability. See `CONTEXT_BUDGET.md`.

### 6. Output Contract

The autonomous loop needs a small set of output classifications:

- success with findings/action
- success with no findings
- success with changes
- policy violation
- timeout
- provider/rate-limit retry
- hard failure

The exact stdout format can vary by capability, but Rincon must classify
the result before publishing or retrying.

### 7. Write-Capable Capabilities

`propose_fix` and `housekeeping_pr` should wait for the PR/worktree stair.
They need branch lifecycle, path guardrails, commit policy, and PR
create/update behavior. Do not let them steer the first tick loop.

## Deferred Schema Work

Capability overlays remain plausible but are not required for the first
autonomous-loop MVP.

Possible future overlay shape:

```toml
[capability.triage_issue]
output = "comment"
instructions = true
timeout_seconds = 300
min_context_tokens = 10000
preferred_context_tokens = 25000
priority = ["pi-nav", "codex", "claude"]

[capability.scan_repo]
output = "issue"
allowed_tools = ["read", "grep"]
model_class = "medium"
min_context_tokens = 25000
preferred_context_tokens = 100000
```

Commit to overlay schema only after the loop proves which fields users
actually need to tune.

## Model Classes

Model/cost classes are useful later, especially for free-tier routing, but
they are not an MVP blocker.

Potential classes:

| Class | Use |
|---|---|
| `tiny` | summaries, spelling, low-risk reports |
| `small` | file review, doc drift |
| `medium` | issue triage, repo scan |
| `large` | rare high-value analysis |

For now, route readiness and explicit user choice matter more than automatic
cost optimization.

## Capability Drill-Down

`rincon status` answers "is this repo generally ready?" A future
capability drill-down should answer:

```sh
rincon capabilities cap=triage_issue
```

Expected information:

- required input and output channel
- estimated prompt/input/output token budget
- minimum and preferred context window
- configured queue compatibility
- candidate harness/model routes
- missing keys/auth/subscription status
- whether the configured input will fit, summarize, retrieve, or split
- expected instruction injection
- reason for chosen route or failure
