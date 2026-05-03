# docs/

Rincon is a Go CLI for agent-managed repository artifacts: pull requests,
issues, and comments across forge families. It is designed for scheduled,
maintainer-controlled agent activity and a user-level deployment model.

## Working Docs

`docs/*.md` describe the current implementation. Keep them accurate to what is
running. When code changes, update the corresponding doc.

Current working docs:

- `ARCHITECTURE.md` — Go dispatch flow, package layout, build/test entry points
- `AGENT_HARNESS.md` — codex harness, execution modes, outcome shape
- `FORGEJO.md` — Forgejo/Codeberg auth flow, `fj` adapter notes
- `GITEA.md` — Gitea auth flow, `tea` adapter notes
- `GITHUB.md` — GitHub App auth, setup, commands
- `GO_LOG.md` — shell-to-Go absorption log
- `TERMINOLOGY.md` — glossary of forge, artifact, harness terms
- `PROPOSAL_LOG.md` — append-only historical implementation log
- `REPOS.md` — repository targets per forge key

## Planning

`docs/planning/` holds forward-looking material: designs, proposals, and plans
for work not yet implemented. These files may intentionally describe older or
future shapes.

## Promote

Move planning content into working docs after confirming implementation.

1. Confirm the code actually does what the planning section describes.
2. Identify completed content worth keeping.
3. Promote it into the appropriate working doc.
4. Remove the promoted section from `docs/planning/`.

## Dissolve

Remove a document whose content is already captured elsewhere or superseded.
Incorporate useful details into the target document first, then delete the
source.

## Drift And Sync

During fast-paced development, docs will get out of date. Prefer a dedicated
docs-update pass over interrupting active implementation work.
