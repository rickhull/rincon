# Test Checklist

Track the highest-value tests that are still missing.

## Command Routing

- Cover `auth token` end to end, including token storage for a non-GitHub CLI.
- Keep `run check` covered at the top level.
- Add explicit coverage for forge-default resolution through the CLI entry
  point.

## Adapter Dispatch

- Keep `adapter.NewAdapter` covered for `gh`, `glab`, `fj`, `tea`, and
  unsupported CLIs.

## Forge Resolution

- Add edge cases for `forge.ResolveDefaults`: host-only, forge-only, and
  mismatch cases.

## Adapter Plumbing

- Add a focused test for shared marker/body/guard behavior if the base helper
  starts drifting from the concrete adapters.
- Add at least one failure-path verify test per adapter so the JSON shape stays
  stable when auth or tool lookup fails.

## Utility Behavior

- Cover malformed numeric args in `ParseArgs`.
- Cover malformed token-cache contents and token-expiry boundaries.
- Add a supported/unsupported harness selection test if harness routing changes
  again.
