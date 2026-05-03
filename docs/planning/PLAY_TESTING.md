# Play Testing

Status: historical.

This file used to describe field trials for the old `rincon do` MVP
phases. That work produced useful evidence:

- capabilities are valuable as repeatable units of work
- prompt/model/harness combinations need empirical validation
- `scan_repo` and `triage_issue` are more important to the autonomous-loop
  MVP than a broad Tier A menu
- forge output matters more than local reports for the product surface

The active planning question is no longer "which individual `rincon do`
calls are playable?" It is:

> Can Rincon wake up, choose a configured work item, run an available
> harness route, sync the result with the forge, record state, and sleep?

Future play-testing should therefore be written against `rincon tick` and
the loop in `MVP.md`, not the old manual capability phase plan.
