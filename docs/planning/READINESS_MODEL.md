# Readiness Data Model

Status: active planning note.

Rincon has several commands that answer related setup questions:

- `tools`
- `diagnostics`
- `capabilities`
- `reachability`
- `status`

These commands are reasonable as user-facing views. The structural problem
is that they collect overlapping facts independently. The long-term shape
should be shared readiness facts with multiple renderers.

## Principle

Separate **fact collection** from **views**.

Rincon should have one internal readiness snapshot that records what is
known about the current project, tools, harnesses, providers, forges,
capabilities, and routes. Commands then render slices of that snapshot.

```text
readiness snapshot
  ├── tools view          rincon tools
  ├── diagnostics view    rincon diagnostics
  ├── capabilities view   rincon capabilities
  ├── reachability view   rincon reachability
  └── summary view        rincon status
```

Do not collapse the commands just because the data model is shared. The
views serve different jobs:

- `tools` is a raw PATH inventory.
- `diagnostics` is a local/debug dump.
- `capabilities` is catalog readiness.
- `reachability` is route/network/auth detail.
- `status` is the operator summary.

## Snapshot Shape

Illustrative, not committed:

```go
type Snapshot struct {
  Project      ProjectStatus
  Tools        map[string]ToolStatus
  Harnesses    map[string]HarnessStatus
  Providers    map[string]ProviderStatus
  Forges       map[string]ForgeStatus
  Capabilities []CapabilityStatus
  Routes       []RouteStatus
}
```

Every fact should carry enough context to explain itself:

```go
type Fact struct {
  Status    string
  Source    string
  CheckedAt time.Time
  Level     ReadinessLevel
  Detail    string
  Error     string
  Hint      string
}
```

The exact Go types should emerge from implementation pressure. The core
requirement is that a fact can say:

- what was checked
- how deep the check went
- where the answer came from
- whether the result is usable, missing, degraded, deferred, or failed
- what the user can do next

## Levels

Readiness checks have different cost and risk. A local summary should not
silently perform expensive provider/model calls.

Proposed levels:

| Level | Meaning |
|---|---|
| `local` | filesystem, config, PATH, environment presence |
| `network` | DNS, TCP, HTTP endpoint reachability |
| `auth` | token/key presence or lightweight validation |
| `model` | model acceptance or route-specific provider checks |

`rincon status` should stay cheap by default. `status verbose=1` or
`reachability level=model` can ask for deeper facts.

## Route Readiness

The most important derived fact is route readiness:

```text
capability × input scope × harness × provider/model × context budget × repo policy
```

`capabilities` currently answers mostly from catalog state and harness
binary availability. `reachability` answers network/provider questions.
The scheduler will need the combined answer:

> Can this capability run here, now, through this route?

Route readiness should eventually include:

- harness binary availability
- subscription/API-key auth status
- requested provider/model
- resolved provider/model when known
- advertised and effective context window when known
- estimated context demand for the selected capability/input
- context confidence: `known`, `assumed_sufficient`, or `unknown`
- calibration confidence from prior predicted-versus-observed token demand
- capability input/output compatibility
- tool/write/network requirements
- repo guardrail compatibility
- rate-limit or retry state

This is the bridge from operator reporting to `rincon tick`.

## Renderers

Once a snapshot exists, each command becomes mostly rendering logic:

- `tools`: print `Tools`
- `diagnostics`: print project, config, local paths, and debug facts
- `capabilities`: print capability and route readiness
- `reachability`: print route facts at requested depth
- `status`: print rollups and hints

This also makes `format=json` easier to add later, because the JSON shape
comes from the shared snapshot rather than ad hoc command output.

## Implementation Posture

Do not implement a giant eager `ProbeEverything`.

Prefer:

- lazy or level-scoped collection
- composable probe functions
- stable fact/result structs
- renderers that tolerate missing/deferred facts
- no network/model checks unless the requested level requires them

## First Refactor Slice

The first useful implementation should be small:

1. create `internal/readiness` — shipped
2. move project discovery, tool PATH probes, provider key presence, and
   harness PATH probes into a local-level snapshot
3. make `rincon status` render that snapshot — shipped
4. leave `reachability` deep probes in place, but adapt reports into
   route-level facts — shipped

Avoid changing user-visible output substantially during the first slice.
The goal is structural consolidation, not a UI redesign.

Current state: `rincon status` renders from the local readiness snapshot.
`rincon tools` and the `[tools]` section in `diagnostics` share the
readiness tool probe. `diagnostics` also renders project/config discovery
from readiness. `reachability` remains the deep network/auth/model probe
path, but its report now converts into readiness route facts for future
scheduler/capability consumers.

## Open Questions

- Should `diagnostics` remain a one-off debug dump or become a renderer
  over `Snapshot`?
- Should route readiness be materialized eagerly or computed per
  capability drill-down? Current lean: keep deep reachability lazy and
  convert reports into route facts when requested.
- How should cached model/provider facts report freshness?
- What status vocabulary is shared across probes: `ok`, `missing`,
  `degraded`, `deferred`, `failed`, `retry_later`?
- How should scheduler state, especially rate limits, merge into readiness?
- How should context estimates be represented when the harness hides part
  of the prompt or model route?
