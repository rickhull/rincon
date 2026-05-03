# Type Refactor

This plan tracks the bottom-up Go typing effort. The goal is not to type
everything. The goal is to type the values that are already acting like closed
sets, then let the code structure simplify around those types.

See also:

- [docs/TERMINOLOGY.md](/home/rwh/git/rincon/docs/TERMINOLOGY.md) for the
  enum inventory and borderline cases.
- [docs/planning/IMPLEMENTATION_CHECKLIST.md](/home/rwh/git/rincon/docs/planning/IMPLEMENTATION_CHECKLIST.md)
  for the broader simplification backlog.

## Guiding Rule

Type values when all of these are true:

- the set is closed or registry-backed
- validation is centralized
- the value drives control flow or routing
- the resulting type reduces branching, not just syntax

Leave values as strings when they are user data, free-form identity, or
open-ended provider input.

## Sequencing

### Phase 1: Strong Enums — DONE

Implemented in `internal/cli/kinds.go` and `internal/cli/errors.go` and
`internal/harness/harness.go`:

- `ArtifactKind`, `StateKind`, `RunMode` — `internal/cli/kinds.go`
- `ActionName`, `CLIName`, `ForgeKey` — `internal/cli/kinds.go`
- `FatalCode` — `internal/cli/errors.go`
- `OutcomeStatus` — `internal/harness/harness.go`
- `Tier` — `internal/capabilities/catalog.go`

Each has parse helpers at the boundary and `String()` methods. See also
`docs/ARCHITECTURE.md` "Typed Enums" section.

### Phase 2: Registry-Backed Identifiers (post-MVP)

Type the values that are finite today because they come from metadata or a
dispatch table:

- `cli`
- `forge`
- `action`

These are not exactly domain enums, but they are stable enough to benefit from
explicit types or typed registries.

Expected shape:

- model `cli` and `forge` as typed identifiers, not arbitrary strings
- keep the metadata tables as the source of truth
- decide whether `action` wants a typed registry, a typed command descriptor,
  or only light validation

Likely code pressure:

- `cmd/rincon/main.go` may want a smaller command registry
- `forge.ResolveDefaults` may want typed keys rather than string juggling
- `harness` selection may become a typed dispatch table

### Phase 3: Re-evaluate Control-Plane Structures

Once the core types exist, re-check whether the current string-based routing
still looks right:

- `actionHandlers`
- `normalizeActionArgs`
- `shouldResolveForgeDefaults`
- ~~`harness.NewBackend`~~ — removed. Generic runner reads from config.
- adapter dispatch on `cfg.CLI`

This phase is not about forcing a new abstraction. It is about using the typed
boundary to reveal whether the current structure is the simplest one.

### Phase 4: Stop Where the ROI Drops

Do not keep typing values just because more typing is available.

Stop when the remaining items are clearly open-ended:

- `host`
- `repo`
- `label`
- `model`
- `branch`
- `id`
- `work_item_id`
- `marker`
- `token` / `value`

If one of these later becomes a true bounded set, type it then. Do not preempt
that decision now.

## Candidate Types

Likely useful Go types, in rough order:

1. `FatalCode`
2. `CLIName`
3. `ActionName`
4. `ForgeKey`
5. `OutcomeStatus`

Already-typed or currently typed equivalents:

- `ArtifactKind`
- `StateKind`
- `RunMode`
- ~~`HarnessName`~~ — removed. Harness is now config-driven from `.rincon.toml`.

## Acceptance Criteria

- CLI syntax remains unchanged.
- Validation happens at the boundary, not deep in the call graph.
- The code uses typed values for closed sets instead of raw strings.
- Control-flow switches shrink or become obviously table-driven.
- New types do not create ceremony around free-form user data.

## Non-Goals

- Do not type everything in `cli.Config`.
- Do not introduce channels or concurrency as part of the typing effort.
- Do not add generics just to reduce boilerplate.
- Do not create new abstractions until a type makes the need obvious.
- Do not change external command names or JSON shapes unless a later phase
  explicitly calls for it.
