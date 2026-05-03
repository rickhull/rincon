# Implementation Checklist

This is the remaining simplification work that still looks worth doing.

## Done

- Typed the verify/status reports and the artifact read/list/select surface.
- Typed the main user-input enums for `artifact`, `state`, `mode` in
  `internal/cli`. `harness` type removed; harness is now config-driven.
- Kept the CLI contract unchanged while removing the last major map-shaped
  adapter responses.
- Generic runner replaces per-harness backends. `Backend` interface and
  `HarnessName` enum deleted. Harness invocation comes from `.rincon.toml`.

## P0

- Split `internal/adapter.Adapter` into smaller interfaces or smaller result
  types if the broad interface keeps forcing unrelated callers to depend on too
  much.

## P1

- Keep `cmd/rincon/main.go` routing compact as new action families appear.
- Simplify `internal/forge/command.go` if the switch keeps growing.
- Reduce config-file plumbing in `internal/auth/setup.go` and
  `internal/auth/jwt.go` where the current shape is still carrying shell-era
  baggage.
- Decide whether `internal/harness` should adopt the same command runner seam
  as `internal/adapter`. (Done: generic runner reads from config.)

## P2

- Revisit `internal/adapter/base.go` only if the shared helper starts hiding
  more than it saves.
- Consider a parallel verify fan-out only if the user-visible latency matters.

## Non-Goals

- Do not introduce channels unless there is a concrete coordination problem to
  solve.
- Do not introduce generics just to reduce repetition in tests or helpers.
- Do not adopt `go-gh` as a special GitHub path unless it removes real code or
  real risk.
- Do not freeze a larger abstraction surface before the code shows it needs
  one.
