# RINCON.md

Status: active planning note.

`RINCON.md` is optional repo-local context for Rincon and its agents. It is
paired with `.rincon.toml`, but it is not required to be the only queue or
control surface.

The current vision allows three queue/control sources:

- forge artifacts, such as issues labeled `rincon`
- scheduled capabilities declared in `.rincon.toml`
- local Markdown items in `RINCON.md` or another configured file

`RINCON.md` exists because some repo knowledge is better as prose than TOML:
project overview, validation commands, conventions, risky areas, escalation
rules, and roadmap notes.

## Relationship To `.rincon.toml`

`.rincon.toml` is machine-readable policy:

- forge identity
- labels and markers
- harness/model defaults
- queue selection rules
- state/output paths
- guardrails
- schedule

`RINCON.md` is human/agent-readable context:

- what this project is
- how the agent should interpret work
- which commands validate changes
- what the maintainer wants Rincon to avoid
- what "done" should look like
- optional task items or roadmap sections

Runtime state belongs under `.rincon/`, not in either source file.

## Recommended Shape

```markdown
# Rincon Instructions

## Project Context

Brief description of the repository and architecture.

## Workflow

How Rincon-labeled issues, roadmap items, or scheduled capabilities should
be interpreted.

## Validation

Commands the agent should run or recommend before publishing changes.

## Guardrails

Areas that require care, escalation, or no automated edits.

## Reporting

What useful issue comments, PR bodies, and summaries should contain.

## Queue

- [ ] Optional local task item.
- [ ] Another optional task item.
```

This format is intentionally conventional Markdown. Rincon should not invent
a DSL unless plain Markdown fails a real user story.

## Injection Policy

Rincon should not blindly stuff large instruction files into every prompt.

Initial policy:

- Tier A pipe-shaped capabilities can opt out by default to control token
  cost.
- repo-navigation and write-capable capabilities should include relevant
  instructions by default.
- direct `tick` runs should include a concise project/instruction excerpt
  when one is configured.
- users can disable instruction injection for a capability or route if it
  causes worse output.

The implementation should record whether instructions were injected so
debugging prompt behavior is possible.

## Optional Markdown Queue

If `RINCON.md` is used as a queue, the simplest viable format is GitHub
task-list items under headings:

```markdown
## Active

- [ ] Triage flaky tests around `internal/harness`.
- [ ] Review `docs/CAPABILITIES.md` for stale output-channel language.

## Someday

- [ ] Design metrics export.
```

Initial rules:

- `- [ ]` means open
- `- [x]` means done
- `## Someday` is ignored
- section names may later map to harnesses or priorities
- backticked paths are hints, not a full routing language

Completion can be recorded either by updating the task item or by syncing a
forge artifact and leaving the Markdown untouched. The configured queue
source decides which behavior is authoritative.

## Open Questions

- Should the default instructions file be `RINCON.md` or
  `.rincon/instructions.md`?
- Should Markdown task queues be implemented before or after forge-label
  queues?
- Should Rincon ever rewrite user-authored Markdown by default?
- How much of `RINCON.md` should be injected into small Tier A prompts?
