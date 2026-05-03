# Rincon MVP

Status: active planning anchor.

The previous MVP phases shipped useful foundations: capability catalog,
`rincon do`, harness routing, issue output, comment output, `triage_issue`,
`scan_repo`, and `rincon status`. They did not yet produce the product MVP:
an unattended repo loop that selects work, runs an agent, syncs with the
forge, and sleeps.

This document defines the new MVP target.

## MVP Statement

A user can configure one repository, run or schedule Rincon, have it pick
one piece of work, execute it through an available harness, and sync the
result back to the configured forge without manual cleanup.

The first MVP may be narrow:

- one repo
- one queue source
- one or two output channels
- one proven harness route per selected capability
- conservative scheduling

It must still be a real autonomous loop.

## Current Baseline

Implemented foundations live in working docs, especially
`docs/CAPABILITIES.md`, `docs/CLI.md`, `docs/HARNESS_TUNING.md`, and
`docs/AGENT_HARNESS.md`.

Planning can assume:

- `.rincon.toml` exists for `[forge]` and `[harness]` loading
- repo discovery applies `.rincon.toml` defaults from inside a target repo
- `rincon init` can bootstrap `.rincon.toml`, `.rincon/outcomes/`, and
  `RINCON.md`
- built-in harness catalog and token substitution exist
- capability catalog and prompt templates exist
- Tier A `rincon do` works
- `scan_repo` and `triage_issue` have proven important Tier B-ish shapes
- `issue` output exists with deterministic marker/dedup behavior
- `comment` output exists but still lacks update-in-place dedup
- `rincon status` gives a readiness summary
- `rincon tick dry_run=1` selects the oldest labeled forge issue
- `rincon tick` can run the selected `triage_issue`, post a comment, write
  an outcome file, and record last-tick state
- forge adapters exist for the main forge families

The MVP should build on those pieces rather than restart the design.

## MVP Requirements

### 1. Repo Control Plane

Rincon needs first-class project discovery and config loading.

Minimum:

- discover repo root by walking up for `.rincon.toml`
- fall back to git root when config is missing
- load repo defaults from `.rincon.toml`
- apply explicit CLI args as overrides
- define generated state/output locations under `.rincon/`
- provide `rincon init` or equivalent bootstrap

The initial schema should stay small. Use existing `[forge]` and
`[harness]` where possible, then add only the fields needed for the loop:
queue, instructions path, guardrails, schedule/state paths.

### 2. Queue Selection

Rincon needs a way to choose one work item.

Acceptable MVP queue sources:

- forge issue/PR query, such as oldest open item with label `rincon`
- local `RINCON.md` unchecked task item
- scheduled capability from `.rincon.toml`

The implementation can start with one source, but the design should not
make the other sources impossible. The queue result should normalize to:

- stable work item id
- title/body/context
- desired capability or route hint
- target artifact for updates, when applicable

### 3. Harness Route Selection

Rincon should select a route that can run on the user's actual machine.

Minimum:

- prefer configured harness/model when present
- fall back to catalog priority when no explicit route is configured
- support users with subscription harnesses and no provider API keys
- support users with API-key routes and no subscription harness
- record requested and resolved route information as honestly as possible

The MVP does not need perfect automatic model choice. It does need clear
failure messages when no route is runnable.

### 4. Worktree And Guardrails

Unattended runs require cleanup and boundaries.

Minimum:

- per-repo run lock
- clean-worktree preflight when configured
- isolated or recoverable worktree for write-capable runs
- path guardrails before publishing changes
- no forge token exposure to the agent process unless explicitly required

Read-only report/comment capabilities can land before full PR worktree
machinery, but the MVP loop must not leave confusing local mess.

### 5. Forge Sync

The user-visible result should land on the forge.

Minimum:

- create or update an issue for findings/report output
- comment on an existing artifact for triage/update output
- preserve Rincon marker/dedup information
- record no-findings as a deliberate outcome
- record failure without spamming the forge

PR output is valuable and likely needed soon after, but the first MVP can
ship without PRs if issue/comment sync proves the loop.

### 6. State And Sleep

Rincon needs durable state so unattended runs behave predictably.

Minimum:

- state file under `.rincon/`
- atomic writes
- last-run/next-run or retry metadata
- rate-limit classification as retry state
- timeout/failure classification as outcome state
- command suitable for timer invocation, probably `rincon tick`

Systemd integration can be a wrapper around this command. The product MVP
is the loop, not the packaging.

## First MVP Slice

The recommended first slice is deliberately narrow, and is now partially
implemented:

1. repo discovery and `.rincon.toml` defaults
2. `rincon init` or documented manual bootstrap
3. queue source: forge issues with label `rincon`
4. selected capability: `triage_issue` or `scan_repo`
5. output: update/comment on the selected issue
6. state: per-repo lock plus last outcome
7. invocation: `rincon tick`

This slice exercises the actual product loop without requiring PR branch
lifecycle first.

The remaining MVP gap is repeatability. A single successful tick is useful,
but the loop is not product-complete until repeated ticks update in place,
classify outcomes, and leave state that the next tick can use.

## Acceptance Criteria

A user can:

```sh
cd target-repo
rincon init
$EDITOR .rincon.toml RINCON.md
rincon status
rincon tick
```

And observe:

- Rincon discovers repo config without repeated `repo=...` args
- Rincon selects one configured work item
- Rincon runs through an available harness route
- Rincon updates or creates one forge artifact
- Rincon records local state/outcome
- A second run does not duplicate the same artifact unnecessarily
- Failures and rate limits leave actionable state, not manual cleanup

## Deferred Until After MVP

- broad capability expansion
- full capability overlay/inheritance
- sophisticated model-cost optimization
- multi-repo scheduler
- rich `RINCON.md` parser if forge queue is enough for the first slice
- PR output if issue/comment sync is sufficient for the loop proof
- hosted service behavior
