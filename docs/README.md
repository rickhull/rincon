# docs/

Rincon is a Go CLI for agent-managed repository artifacts: pull requests,
issues, and comments across forge families. It is designed for scheduled,
maintainer-controlled agent activity and a user-level deployment model.

This describes the docs/ system, which is primarily composed of Working Docs (docs/*.md)
and Planning Docs (docs/planning/*.md)

## Working Docs

`docs/*.md` describe the current implementation. Keep them accurate to what is
running. When code changes, update the corresponding doc.

Current working docs:

- `ARCHITECTURE.md` — Go dispatch flow, package layout, build/test entry points
- `DATA_MODEL.md` — capability/harness/provider/auth/model/endpoint chain
- `CLI.md` — action enumeration, argument keys, dispatch notes
- `CAPABILITIES.md` — capability catalog, `rincon do` dispatch, prompt templates, permission matrix
- `HARNESS_TUNING.md` — built-in harness defaults, schema, brace-token substitution, per-repo overrides
- `AGENT_HARNESS.md` — generic runner, harness contract, invocation, outcome shape
- `HARNESS_PROPOSAL.md` — accepted proposal: pivot to config-driven generic runner, architecture, open decisions
- `HARNESS_APPENDIX.md` — detailed flows, outcome states, scary pathways, robustness principles, Alice example
- `FORGEJO.md` — Forgejo/Codeberg auth flow, `fj` adapter notes
- `GITEA.md` — Gitea auth flow, `tea` adapter notes
- `GITHUB.md` — GitHub App auth, setup, commands
- `GITLAB.md` — GitLab auth flow, `glab` adapter notes
- `LLM_SETUP.md` — `llm` CLI provider plugin layout, install command, env vars, verification
- `AIDER.md`, `DIRAC.md`, `GEMINI.md`, `GROQ.md`, `MISTRAL.md`, `OPENCODE.md`, `PI.md`, `VERCEL.md`, `FREE_TIER.md` — per-harness/provider and free-tier reference notes
- `DIRAC_BUGS.md` — compiled dirac issues for triage and possible upstream filing
- `HARNESS_COMPARISON.md` — structural comparison of dirac/pi/opencode (Stair 3 Phase 3a output)
- `GO_LOG.md` — shell-to-Go absorption log
- `TERMINOLOGY.md` — glossary of forge, artifact, harness terms
- `PROPOSAL_LOG.md` — append-only historical implementation log
- `REPOS.md` — repository targets per forge key
- `RINCON_WALKTHRU.md` — end-to-end usage walkthrough
- `DEPENDENCIES.md` — runtime and build-time dependency notes
- `STATE.md` — `.rincon/` runtime state and tick lock behavior
- `TOKEN_COSTS.md` — token usage and cost reporting capabilities per harness/provider

## Planning Docs

`docs/planning/` holds forward-looking material: designs, proposals, and plans
for work not yet implemented. These files may intentionally describe older or
future shapes.

Current planning anchors:

- `planning/VISION.md` — north-star product shape: decoupled forge-syncing
  agent orchestration
- `planning/MVP.md` — current MVP definition: one unattended repo loop
- `planning/STAIRCASE.md` — active staircase and gap tracker for next work
- `planning/RINCON_MD.md` — optional repo instructions, roadmap, or
  Markdown queue role
- `planning/CAPABILITIES.md` — capability decisions for the autonomous loop
- `planning/READINESS_MODEL.md` — shared setup/readiness fact model beneath
  status, diagnostics, reachability, tools, and capabilities
- `planning/CONTEXT_BUDGET.md` — context-window probing and effective
  context budgeting for capability routes
- `planning/TOKEN_PREDICTION.md` — prediction/outcome-summary calibration
  approaches for token demand

## Dissolve / Absorb

Dissolve and absorb describes the process of document consolidation.  A donor document
is dissolved into its constituent parts, and those parts are absorbed into other
documents.
Either term can be used to describe the entire process, but technically, it goes
dissolve then absorb.

### Promotion

Promotion describes the dissolution of a planning doc into a working doc, at the
appropriate time, as plans are executed.
Only dissolve planning content after confirming that planning content has been
implemented.
The language should change from forward-looking planning language, to documented
reference behavior.

## Drift And Sync

During fast-paced development, docs will get out of date. Prefer a dedicated
docs-update pass over interrupting active implementation work.
