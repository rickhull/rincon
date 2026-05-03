# Pi Pivot: pi-ai As Dev-Time Catalog Source

Status: active planning note.

## Decision

pi is rincon-dev's default harness. pi-ai (`@mariozechner/pi-ai`) is a
**dev dependency only**. Its model registry generates rincon's embedded
provider/model/pricing catalog at build time. No pi installation is needed
at rincon runtime.

Rincon ships its own catalog. Every rincon harness (pi, llm, aider, codex,
claude, gemini, opencode, dirac) has an adapter that maps between the
harness's native model/provider identifiers and rincon's catalog.

## Why

pi-ai's registry has 876 models across 24 providers with pricing, context
windows, capabilities, and API mappings. Rincon's current
`providers.config` has 10 providers with static metadata and runtime
`/models` fetching that only works for some providers (openrouter, groq)
and carries no pricing for most.

Building rincon's token prediction, cost accounting, context-budget
routing, and capability matching on top of pi-ai's data gives rincon a
much richer foundation without any runtime dependency on pi.

## Ingestion

pi-ai's `models.generated.ts` is a TypeScript file with one large object
literal keyed by provider, then by model ID. Each model entry has:

```typescript
{
  id: string,
  name: string,
  api: string,           // e.g. "openai-completions", "anthropic-messages"
  provider: string,
  baseUrl: string,
  reasoning: boolean,
  input: ("text" | "image")[],
  cost: {
    input: number,       // USD per million tokens
    output: number,
    cacheRead: number,
    cacheWrite: number,
  },
  contextWindow: number, // tokens
  maxTokens: number,     // max output tokens
}
```

### Options

1. **Parse `models.generated.ts` directly**. Write a Go program or
   script that extracts the object literal and produces a JSON or Go
   source file. Fragile if pi-ai changes the file format, but the file
   is auto-generated from a stable schema, so the shape is unlikely to
   change without a major version bump.

2. **Write a small Node script that imports pi-ai**. Something like:

   ```js
   import { getProviders, getModels } from "@mariozechner/pi-ai";
   const catalog = {};
   for (const p of getProviders()) {
     catalog[p] = getModels(p).map(m => ({
       id: m.id, name: m.name, api: m.api,
       provider: m.provider, baseUrl: m.baseUrl,
       reasoning: m.reasoning, input: m.input,
       cost: m.cost, contextWindow: m.contextWindow,
       maxTokens: m.maxTokens
     }));
   }
   process.stdout.write(JSON.stringify(catalog, null, 2));
   ```

   This uses pi-ai's public API, so it's stable across internal format
   changes. Requires node + pi-ai installed at dev time.

3. **Parse `models.generated.ts` at Go build time with `go generate`**.
   A `go generate` directive runs the extraction script and writes a
   `.go` file with an embedded var. Cleanest integration but ties the
   Go build to having node available.

### Recommended: option 2, with `go generate`

A `just generate-catalog` recipe (and corresponding `go:generate`
directive) runs the node script, pipes JSON to a small Go converter that
writes `internal/provider/catalog_generated.go` with an embedded
`map[string][]CatalogModel`. This file is checked in and versioned.
The generation step runs on cadence (daily CI or monthly manual), not on
every build.

Runner-up: option 1 as a fallback if node/pi-ai is not installed. The
TypeScript file is plain enough to parse with a regex or a simple
recursive-descent extractor.

## Rincon-Native Catalog

The generated catalog is rincon's canonical model/provider data. It is a
strict projection of pi-ai for now — same fields, same structure. If
rincon later needs to drop or reshape fields, the generation script is the
place to do it, not a runtime transform.

### Shape

Flat slice, one entry per model. A lookup index for the hot path (point
query by provider+model). No nesting, no maps of maps.

```go
type CatalogModel struct {
  ID            string
  Name          string
  Provider      string
  API           string  // "openai-completions", "anthropic-messages", etc.
  BaseURL       string
  Reasoning     bool
  InputImage    bool
  CostIn        float64 // USD per MTok
  CostOut       float64
  CacheRead     float64
  CacheWrite    float64
  ContextWindow int
  MaxOutput     int
  Free          bool    // inferred: CostIn == 0 && CostOut == 0
}
```

The generated file holds two vars:

```go
var catalogModels = []CatalogModel{ ... }  // flat, every model

// lookup: "provider/modelID" → index into catalogModels
var catalogIndex = map[string]int{ ... }
```

876 models at ~200 bytes/model is ~170 KB as Go source. Trivial.

### Why flat + index, not nested maps

- **Simple**: one type, one slice, one index. Easy to read, easy to
  generate, easy to reason about.
- **Small N**: 876 models. A linear scan is microseconds. No need for
  columnar storage, sorted indexes, or SQLite.
- **Cross-provider queries are natural**: `for _, m := range catalogModels`
  — no nested loops, no flattening.
- **Point lookups are still O(1)**: `catalogIndex["mistral/mistral-small-latest"]`
  gives you the exact entry.
- **One generated file**: the slice literal and the index literal are
  written by the generation script. No `//go:embed`, no JSON parsing at
  init time, no file I/O.

### What pi-ai has that rincon adds

pi-ai's model entries do not carry some things rincon needs:

- **Key environment variable name** (`OPENAI_API_KEY`, `GROQ_API_KEY`,
  etc.) — pi-ai reads these internally but doesn't expose the mapping in
  the model data. Rincon carries this in a small overlay (see below).
- **Per-harness aliases** — pi calls groq "groq", llm calls it
  "groq/llama-3.3-70b-versatile" via a plugin, aider calls it something
  else. These mappings live in the harness adapter layer.
- **Free-tier detection** — inferred from `CostIn == 0 && CostOut == 0`
  at generation time and stored as a bool on the model entry.

### Rincon-specific overlays

Provider metadata that pi-ai doesn't carry (key env vars, per-harness
aliases, routing hints) stays in a small `providers.config`-style overlay.
This overlay merges on top of the generated catalog at init time. It is
hand-maintained and much smaller than the current `providers.config`
because the generated catalog carries everything pi-ai knows.

### What pi-ai has that rincon adds

pi-ai's model entries do not carry some things rincon needs:

- **Key environment variable name** (`OPENAI_API_KEY`, `GROQ_API_KEY`,
  etc.) — pi-ai reads these internally but doesn't expose the mapping in
  the model data. Rincon needs to maintain this separately, either in
  `providers.config` (which becomes a small overlay) or in the
  generation script.
- **Per-harness aliases** — pi calls groq "groq", llm calls it
  "groq/llama-3.3-70b-versatile" via a plugin, aider calls it something
  else. These mappings live in the harness adapter layer.
- **Free-tier detection** — pi-ai marks free as cost=0. Rincon needs to
  know whether a model is free-tier (rate-limited, possibly lower
  quality) vs. genuinely zero-cost. This can be inferred from
  `cost.input == 0 && cost.output == 0` with a provider-level flag for
  "free tier pool" providers like openrouter.

### Rincon-specific overlays

A small `providers.config` (or equivalent) remains as an overlay for
rincon-specific metadata that pi-ai doesn't carry: key env vars,
per-harness aliases, harness-specific routing hints. This overlay merges
on top of the generated catalog.

## Harness Adapters

Each harness has an adapter that translates between rincon's catalog and
the harness's native identifiers. These are small functions, not a heavy
abstraction — a `map[string]string` or a switch statement is fine.

```go
// HarnessAdapter maps rincon catalog IDs to/from a harness's native form.
type HarnessAdapter struct {
  // ModelArg returns the argument value for the harness's model flag.
  // For pi: "provider/model" (qualified).
  // For llm: "provider/model" (via plugin).
  ModelArg func(provider, modelID string) string

  // ProviderArg returns the argument value for the harness's provider flag.
  // For pi: "groq" (same as catalog).
  // For llm: not applicable (llm infers from model).
  ProviderArg func(provider string) string

  // KeyEnvOverride returns the harness-specific env var name for a
  // provider's API key, or empty when the standard name is used.
  KeyEnvOverride func(provider string) string
}
```

Registered once at init:

```go
var adapters = map[string]HarnessAdapter{
  "pi":     piAdapter,
  "pi-ask": piAdapter,   // shares pi's adapter
  "pi-nav": piAdapter,
  "llm":    llmAdapter,
  "aider":  aiderAdapter,
}
```

The pi adapter is near-identity. The llm adapter adds key-env remapping.
The aider adapter translates to `--model` and `--openai-api-base` flags.
Each is a handful of lines.

Current state: this mapping already exists piecemeal in
`CapabilityTokens`, `RouteResolution`, `providers.config` aliases, and
`LLMKeyEnvMapping`. The adapter pattern consolidates it into one place
per harness.

## Downstream Consumers

Several rincon subsystems build on the catalog:

- **Token prediction** (`internal/calibration`): `EstimateUSD` uses
  per-MTok pricing from the catalog instead of needing OpenRouter's
  `/models` response at runtime.
- **Context-budget routing**: `ContextWindow` and `MaxOutput` enable
  per-route context fitting without probing.
- **Capability matching**: `Reasoning` and `InputImage` tell rincon
  whether a model can handle a capability's requirements.
- **Cost accounting**: cost fields enable accurate dollar tracking per
  outcome.
- **Route readiness**: provider key env vars and `Free` status feed into
  readiness probes without runtime API calls.

## Migration Path

1. ~~Write the generation script that dumps pi-ai's registry as JSON.~~
   Shipped: `bin/snorkel catalog` shells out to `pi --list-models`, parses
   tabular output in Go, writes `catalog_generated.go` directly. No JSON
   intermediate, no pi-ai imports.
2. ~~Write a Go generator that writes `catalog_generated.go`.~~
   Shipped: `cmd/snorkel/main.go` — `snorkel catalog` subcommand.
3. ~~Wire `internal/provider` lookups to use the embedded catalog.~~
   Shipped: `catalog.go` with `LookupModel`, `ModelContextWindow`,
   `ModelCapabilities`. `buildTickPrediction` in `cmd/rincon/main.go` uses
   `LookupModel` for context window.
4. Add the provider overlay (key env vars, harness aliases) alongside.
5. Implement harness adapters, starting with pi (near-identity).
6. Extend `EstimateUSD` and context-budget routing to use catalog data.
7. Retire runtime `/models` fetching for providers covered by the
   catalog.

## Open Questions

- How often to regenerate? Daily CI, monthly manual, or on pi-ai version
  bump?
- All 876 models, or a curated subset?
- Merge `providers.config` overlay into the generation script or keep as
  a separate hand-maintained file?
- Models that appear in pi-ai with cost=0 that are actually paid — how to
  detect?
