# docs/

Rincon is a POSIX shell dispatcher for agent-managed repository artifacts (pull
requests and issues) across multiple forge families (GitHub, GitLab,
Gitea/Forgejo, Codeberg). Designed for scheduled, agentic activity by a
repository owner or maintainer, deployed via user-level systemd units.

## Working docs

`docs/*.md` describe the current implementation. Keep them accurate to what's
running. When code changes, update the corresponding doc.

## Planning

`docs/planning/` holds forward-looking material — designs, proposals, plans
for work not yet implemented.

## Promote

Move planning content into working docs after confirming implementation.

1. **Confirm impl** — verify the code actually does what the planning section
   describes
2. **Identify completed content** — find sections or whole docs whose content
   is now running code
3. **Promote into docs/** — add the content to the appropriate working doc,
   filtering on significance. Not everything deserves a migration — if the
   working doc already covers it, or the detail was only relevant during
   planning, skip it
4. **Remove from docs/planning/** — promotion always removes the promoted
   content. If the whole doc is promoted, delete it. If partial, remove the
   promoted sections and keep what remains forward-looking

## Dissolve

Remove a document whose content is already captured elsewhere or superseded.

Source and target can be anywhere in `docs/` or `docs/planning/`:

- dissolve a working doc into another working doc
- dissolve a planning doc into a working doc
- dissolve a working doc into a planning doc
- dissolve a planning doc into another planning doc

1. Check each section for content not yet captured in the target location
2. Incorporate anything worth keeping (if hesitation, incorporate)
3. Delete the source file

Bias towards removal. Dissolve is for content that never needed a separate
promote step because the target already covers it, or a newer document
supersedes it.

## Drift and Sync

During fast-paced development, docs will get out of date. This is tolerable.
Don't interrupt a development flow to fix docs. Instead, do a dedicated
docs-review or docs-update pass to bring everything back into sync.

## Current state

Working docs:

- `ARCHITECTURE.md` — dispatch flow, module layout, shell style
- `AGENT_HARNESS.md` — codex harness, execution modes, outcome shape
- `GITHUB.md` — GitHub App auth, setup, commands
- `TERMINOLOGY.md` — glossary of forge, artifact, harness terms
- `PROPOSAL_LOG.md` — append-only implementation history
- `REPOS.md` — repository targets per forge key

Planning:

- `CONCRETE_PROPOSAL.md` — remaining implementation phases
- `AIDER_PLAN.md` — backend abstraction and aider integration
