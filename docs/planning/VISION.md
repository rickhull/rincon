# Rincon Vision

Status: active planning anchor.

Rincon is a forge-syncing orchestrator for coding agents. A user gives a
repository a small amount of Rincon policy, usually `.rincon.toml` and
optionally `RINCON.md` or another queue/instructions file. Rincon wakes
up, decides what work is due, runs an available agent harness, syncs the
result back to the forge, records state, and goes back to sleep.

The product is closer to GitHub Actions than to a single assistant. It can
run many kinds of work, with good or bad results depending on the user's
configuration, prompts, harnesses, models, keys, and repo policy. Rincon's
job is not to guarantee perfect engineering judgment out of the box. Its
job is to make agent work repeatable, bounded, observable, and synchronized
with the collaboration surface the project already uses.

## Why Rincon Exists

GitHub will almost certainly fold more Rincon-like agent capability into
GitHub Actions, Copilot, and issue/PR workflows. Rincon's reason to exist
is decoupling:

- multiple forges: GitHub, GitLab, Forgejo, Gitea, Codeberg
- any local harness the user can install: pi, codex, claude, aider,
  opencode, gemini, llm, and future tools
- any provider/model/key shape: direct API keys, gateway keys, paid
  subscriptions, local defaults, or no API keys at all
- user-owned scheduling and credentials
- repo-local policy rather than platform-owned automation

This matters because projects are not all on GitHub, and more open-source
projects are moving to GitLab and Codeberg. It also matters because users
arrive with different constraints. One user may have a Claude subscription
and no provider API keys. Another may have OpenRouter free models. Another
may want a self-hosted Forgejo repo and a local harness. Rincon should meet
the user where they are.

## Control Plane

The minimal control plane is a repo-local pair:

```text
.rincon.toml   machine-readable policy and defaults
RINCON.md      optional human/agent-readable instructions, roadmap, or queue
```

`.rincon.toml` says how Rincon should run for this repository:

- forge identity and label/marker defaults
- preferred harness/model/mode
- queue source and selection policy
- output behavior: issue, comment, pull request, report, none
- guardrails: clean worktree, allowed paths, blocked paths, push policy
- state/output paths under `.rincon/`

`RINCON.md` is optional context. It can be:

- repo instructions for agents
- a human-readable roadmap
- a lightweight task queue
- escalation and validation guidance
- project conventions and testing notes

The forge can also be the queue. A GitHub/GitLab/Forgejo issue label may be
enough. Rincon should not force every repo into a Markdown backlog. The
policy question is: where should Rincon look next, and how should it report
what happened?

## The Loop

The defining product loop is:

1. **Wake.** A timer, cron, systemd unit, or manual command invokes Rincon.
2. **Discover.** Rincon finds the repo root, loads `.rincon.toml`, reads
   state, and probes available harnesses/providers.
3. **Select.** Rincon chooses one due work item from the configured queue:
   a forge issue, a local roadmap item, a scheduled capability, or a direct
   command.
4. **Run.** Rincon prepares a bounded worktree/prompt and invokes the best
   available harness/model route for the selected capability.
5. **Classify.** Rincon interprets harness output, exit status, timeout,
   worktree changes, and policy violations into a small outcome set.
6. **Sync.** Rincon creates or updates the configured forge artifact:
   issue, comment, pull request, or no-op/report.
7. **Record.** Rincon writes durable state/outcome metadata.
8. **Sleep.** Rate limits and failures become retry state, not manual
   cleanup.

The user should be able to review Rincon's work in the forge. The CLI is
the operator/debug surface, not the daily collaboration surface.

## Capabilities

A capability is Rincon's unit of repeatable work. It binds:

- input shape: file, files, diff, artifact, repo, none
- prompt/template
- harness/model route preferences
- timeout and tool/write expectations
- output channel
- success/no-findings contract

Capabilities are both product surface and research instrument.

As product surface, they give the user named jobs such as `review_file`,
`scan_repo`, `triage_issue`, or `propose_fix`.

As research instrument, they let Rincon test which combinations of prompt,
model, provider, and harness are actually useful. The current catalog is
larger than the initial autonomous-loop MVP requires because it helped
map the capability space. That is acceptable as long as the docs separate
"cataloged" from "proven for unattended use."

## Harness Reality

The original generic-runner ambition remains right, but the implementation
has shown that harnesses are not interchangeable.

Rincon should keep the generic core:

- invoke a configured command
- substitute tokens
- capture stdout/stderr/exit
- enforce timeout
- record outcome

But harness-specific knowledge is unavoidable where it protects users or
unlocks real routes:

- pi has useful tool allowlists
- codex has sandbox modes
- claude/codex may be available through subscription without API keys
- llm is excellent for pipe-shaped Tier A work
- opencode and dirac have different failure semantics
- gateway models need provider/model resolution care

The planning bar is not "no harness-specific behavior." The bar is "keep
harness-specific behavior explicit, documented, and behind the same Rincon
capability/route abstraction."

## Forge Sync

Rincon's durable user-visible output is a forge artifact:

- issue for findings, bugs, feature requests, or reports
- comment for updates on an existing issue/PR
- pull request for code changes
- label/state changes when configured

Re-runs should update in place when possible. Artifact bodies should carry
a hidden Rincon marker or dedup key so unattended runs do not spam a repo.
When update-in-place is not implemented for a channel, the docs should say
so plainly.

## MVP Definition

The old MVP phases produced useful implementation, but they did not yet
deliver the product MVP. The new MVP is:

> A user can configure one repository, run or schedule Rincon, have it pick
> one piece of work, execute it through an available harness, and sync the
> result back to the configured forge without manual cleanup.

That MVP does not require every capability, every forge, every harness, or
perfect autonomy. It requires one credible unattended loop over a real repo
with honest status and recoverable failures.

## Product Principles

- **Meet the user where they are.** API keys are optional when a harness can
  operate through an existing subscription or local auth.
- **Forges are peers.** GitHub support is important, but GitLab, Forgejo,
  Gitea, and Codeberg are not afterthoughts.
- **Policy is user-owned.** Rincon provides mechanisms; users decide what
  to run, what to trust, and what to publish.
- **Failures are state.** Timeouts, rate limits, model errors, and policy
  violations should be recorded and retried or skipped deliberately.
- **Small loops beat broad menus.** One working unattended route is more
  valuable than a large catalog that cannot safely wake up on its own.
- **Truthful surfaces matter.** `rincon status`, capability state, and
  outcome records must distinguish installed, configured, runnable,
  proven, and failed.

## Non-Goals

- Rincon is not a hosted CI platform.
- Rincon is not GitHub-only automation.
- Rincon is not a promise that arbitrary agents will produce correct code.
- Rincon is not a replacement for user review of PRs and issues.
- Rincon should not hide meaningful harness/provider limitations behind a
  fake universal abstraction.
