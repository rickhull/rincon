# docs/

Rincon is a Go CLI for agent-managed repository artifacts: pull requests,
issues, and comments across forge families. It is designed for scheduled,
maintainer-controlled agent activity and a user-level deployment model.

This describes the docs/ system, which is primarily composed of Working Docs (docs/*.md)
and Planning Docs (docs/planning/*.md)

## Working Docs

`docs/*.md` describe the current implementation. Keep them accurate to what is
running. When code changes, update the corresponding doc.

## Planning Docs

`docs/planning/` holds forward-looking material: designs, proposals, and plans
for work not yet implemented. These files may intentionally describe older or
future shapes.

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
