# Agent Harness for Rincon

## Problem Statement

Rincon is not an LLM itself. It is a scheduler/dispatcher that needs a reliable way to run an agent on a timed basis, with authenticated forge access (`gh`, later `glab`/`tea`), bounded scope, and auditable outputs.

The core harness problem is:

1. wake up on schedule (`systemd --user`)
2. establish execution context (repo, `PATH`, `XDG_*`, config)
3. establish forge auth (`GH_TOKEN` or `gh auth` context)
4. run one bounded agent task non-interactively
5. capture logs/results and exit with clear status

## Shape of a Good Harness for Rincon

For Rincon, a harness should be:

- **Headless-first**: no TTY/UI assumptions.
- **Deterministic**: explicit prompt template, explicit inputs, explicit timeout.
- **Least privilege**: scoped token and minimal filesystem/network scope.
- **Auditable**: structured logs, command transcript, clear success/failure exit codes.
- **Composable**: Rincon keeps owning routing (`forge`, `host`, `cli`, artifact) while harness swaps are possible.

A practical architecture is:

- `systemd` timer -> `bin/rincon-run` wrapper -> agent CLI
- wrapper prepares env/auth and then executes exactly one action run
- wrapper stores output in journald + file log

## Primary Open-Source Candidates

Rincon should prioritize open-source harnesses first, with a common wrapper contract.

## 1) opencode

Pros:
- Strong automation surface (`run` style workflows, headless/server-oriented usage).
- Good fit for bounded, non-interactive scheduled runs.
- Open ecosystem and easier local instrumentation.

Cons:
- Operational behavior still depends on model/provider adapters.
- Needs disciplined timeout/log policy in Rincon wrapper.

## 2) Pi (OpenClaw runtime)

Pi should be treated as the OpenClaw execution runtime, not as a standalone CLI harness.

Pros:
- Powerful agent runtime with tools/session model when embedded in an OpenClaw control plane.
- Good fit if Rincon eventually wants stateful, long-lived agent sessions.

Cons:
- Not a simple one-shot subprocess harness for timer-driven jobs.
- Session/branching model is the opposite of Rincon’s preferred “single bounded action, then exit” contract.
- Adopting Pi implies an architectural shift (Rincon as policy/control layer over OpenClaw), not just a backend swap.

## 3) gemini-cli

Pros:
- Headless usage is straightforward for scripted runs.
- Good candidate for first-pass automation in scheduled contexts.
- Open client surface with practical CLI ergonomics.

Cons:
- Provider/API coupling still affects portability.
- Need clear output normalization for Rincon logs/artifacts.

## 4) codex

Pros:
- Strong coding-agent alignment and non-interactive execution path.
- Open client surface and active ecosystem.
- Good long-term fit for repository operations.

Cons:
- Behavior and flags may evolve; pin versions and validate in CI.
- Must enforce strict guardrails for bounded execution and parseability.

## Secondary / Milestone Target

## Claude-compatible (deferred)

Rincon should initially background Claude-specific integration.  
However, **Claude-compatible operation is a major milestone** because it materially broadens deployable agent backends. Treat this as a compatibility target once the open-source harness contract is stable.

## Focused Scriptable CLI Tools (Sidecar Layer)

These are command-line tools with narrower, script-first interaction models.
They are useful for Rincon orchestration glue, targeted generation, and patch flows, even when they are not the primary full harness.

## Simon Willison `llm` family

Pros:
- Strong shell/script ergonomics.
- Good for deterministic prompt-in / text-out steps.
- Easy to compose into existing wrapper pipelines.

Cons:
- Not a full autonomous coding harness by default.
- Multi-step stateful behavior must be built externally.

Rincon fit:
- Excellent sidecar for summaries, issue/PR draft text, classification, and lightweight transforms.

## aider

Pros:
- Practical CLI flow for patch-oriented coding tasks.
- Scriptable enough for bounded repo edits.
- Good for focused “edit this file set” interactions.

Cons:
- Interaction model is narrower than full agent harnesses.
- May need additional wrappers for richer event/telemetry output.

Rincon fit:
- Useful for targeted code-change jobs when the task is explicitly patch-centric.

## Similar command-line oriented tools

Other scriptable CLIs in this class can be adopted under the same sidecar contract:

- deterministic stdin/stdout behavior
- explicit timeout and exit code semantics
- easy integration with Rincon logs and artifact metadata

These tools complement full harnesses; they do not replace the primary harness contract for scheduled autonomous runs.

## Decision Matrix (Rincon-Oriented)

| Harness | Headless/Non-Interactive | Bounded Execution Fit | Automation Accessibility | Near-Term Rincon Priority |
|---|---|---|---|---|
| opencode | strong | strong | strong | high |
| Pi (OpenClaw runtime) | medium | low (for one-shot) | medium | low unless architecture shifts |
| gemini-cli | strong | strong | strong | high |
| codex | strong | strong | medium-strong | high |
| Claude-compatible | strong | strong | medium | deferred milestone |

## Recommendation for Rincon

Start with a **thin shell harness contract** and keep backend choice pluggable:

1. Phase 1: deterministic wrapper + `bin/rincon` commands + auth checks.
2. Phase 2: pilot `opencode` and `gemini-cli` as primary open-source harnesses.
3. Phase 3: add `codex` backend and normalize outputs across harnesses.
4. Phase 4: land Claude-compatible backend as milestone compatibility target.

## Architectural Fork: CLI Harness vs Runtime Platform

Rincon currently aligns with:

- stateless job execution
- one bounded action per wake-up
- strict timeout + exit semantics

That favors CLI harnesses.

Pi/OpenClaw aligns with:

- stateful sessions
- internal task decomposition and tool chains
- longer-lived runtime control

That is a different operating model.  
If Rincon later adopts Pi, treat it as a deliberate platform shift, not a drop-in harness replacement.

This keeps Rincon simple, testable, and backend-agnostic while still enabling full agentic operation.
