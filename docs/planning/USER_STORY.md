# User Story And Deployment Plan

Status: absorbed.

The useful parts of this document have moved into the active planning
anchors:

- `VISION.md` — product model and user-facing loop
- `MVP.md` — current MVP definition and acceptance criteria
- `STAIRCASE.md` — next implementation stairs
- `RINCON_MD.md` — optional instructions/roadmap/queue role

The current user story is:

1. A user installs Rincon.
2. In a target repository, the user creates or generates `.rincon.toml`
   and optionally `RINCON.md`.
3. Rincon discovers that repo config from the working directory.
4. `rincon status` reports readiness for the user's actual harnesses,
   models, keys, and forge.
5. `rincon tick` selects one configured work item, runs an available
   harness route, syncs the result with the forge, records state, and
   exits.

Do not extend this file with new planning. Update the active anchors
instead.
