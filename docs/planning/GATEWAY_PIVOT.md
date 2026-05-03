# Gateway Pivot: Providers and Gateways as Separate Concepts

## Core Principle

**Providers are always direct.** A provider exposes its own API, authenticates
with its own key, and serves its own models. There is no "kind" of provider.

**Gateways are not providers.** A gateway is a routing layer that multiplexes
requests to models from multiple providers through a single API endpoint. A
gateway is a separate concept with its own data type, its own lookup, and its
own role in resolution.

The two are not variants of the same thing. They are different things.

## Implemented Data Model

The target data model from this pivot is now the actual data model. See
`docs/SERVICES.md` for the full catalog survey.

### Provider — direct only

```go
type Provider struct {
  Key          string
  Alias        string
  APIBase      string
  DefaultModel string
  KeyEnv       string
  Prefix       string
  Harnesses    []string
  Aliases      map[string]string
  LLM          *LLMHints
  ModelsPath   string
  AuthStyle    string
  FreeTier     string
}
```

No `Kind` field. Every `Provider` is direct by definition.

### Gateway — separate type

```go
type Gateway struct {
  Key                  string
  APIBase              string
  DefaultModel         string
  KeyEnv               string
  Prefix               string
  Harnesses            []string
  LLM                  *LLMHints
  ModelsPath           string
  AuthStyle            string
  FreeTier             string
  ModelCount           int
  UpstreamCount        int
  FirstPartyModelCount int
}
```

### Service — union view with posture

```go
type Service struct {
  Kind                 ServiceKind    // provider or gateway
  Posture              ServicePosture // first_class through catalog_only
  Key                  string
  APIBase              string
  DefaultModel         string
  KeyEnv               string
  Prefix               string
  Harnesses            []string
  ModelsPath           string
  AuthStyle            string
  FreeTier             string
  ModelCount           int
  UpstreamCount        int
  FirstPartyModelCount int
}
```

`Service` is a read model for the common operational surface. Route logic
branches on provider vs gateway, not on a `Kind` field embedded in `Provider`.

### Two separate catalogs

```go
// catalog_generated.go
var providers = map[string]Provider{...}
var gateways  = map[string]Gateway{...}
```

`snorkel exhale` classifies each pi service using a static expectation table.
`postureForService` in `catalog.go` assigns support posture independently of
structural kind.

### Lookup API

```go
func LookupProvider(key string) (Provider, bool)
func LookupGateway(key string) (Gateway, bool)
func LookupService(key string) (Service, bool)  // checks both maps
```

## How Routing Works

The user targets a service. Rincon determines whether it's a provider or a
gateway and routes accordingly.

```
User says:  service=anthropic model=claude-sonnet-4-6

Rincon resolves:
  1. LookupService("anthropic") → Provider
  2. Route directly: hit api.anthropic.com with claude-sonnet-4-6

User says:  service=groq model=meta-llama/llama-4-maverick-17b-128e-instruct

Rincon resolves:
  1. LookupService("groq") → Gateway
  2. Route through gateway: hit api.groq.com with meta-llama/llama-4-maverick-...

User says:  model=groq/meta-llama/llama-4-maverick-17b-128e-instruct

Rincon resolves:
  1. InferService("groq/meta-llama/...") → "groq"
  2. LookupService("groq") → Gateway
  3. Strip gateway prefix → "meta-llama/llama-4-maverick-..."
  4. Route through gateway with upstream model ID
```

The resolution path branches on the type of service, not on a field value.

## Phased Plan

### Phase 1: Static classification (DONE)

snorkel exhale uses an explicit expectation table. The `providers` map contains
direct providers only. The `gateways` map contains known gateways. `LookupService`
and `AllServices` expose the union view. `rincon services`, `rincon providers`,
and `rincon gateways` expose the split. Support posture is a separate overlay.

### Phase 2: Split the catalog (breaking internal API)

**Goal:** Separate `Provider` and `Gateway` types, separate maps, separate
lookups.

**Work:**

- Gateway overlay metadata is added once gateway routes are ready.
- Call sites that truly need the union move to `LookupService` / `AllServices`.
- Update all call sites:
  - `provider.Lookup("anthropic")` → `provider.LookupProvider("anthropic")`
  - Route resolution checks gateway map when provider lookup fails
  - Diagnostics reachability uses the appropriate lookup
  - Token computation uses the appropriate type
- `rincon models provider=anthropic` and `rincon models gateway=openrouter`
  both work.

### Phase 3: Gateway-aware resolution (behavior change)

**Goal:** `ResolveRoute` handles triple-slug parsing and gateway routing.

**Work:**

- Teach `ResolveRoute` to parse three-part slugs (`gateway/upstream/model`).
- Two-part slug where the prefix is a known gateway: `gateway/model` form.
- Two-part slug where the prefix is a known provider: `provider/model` form.
- Token substitution produces correct downstream model IDs for both paths.
- Free-tier routing preference considers gateway latency/reliability.

### Phase 4: All services visible (expansion)

**Goal:** Every pi catalog service is usable without manual overlay.

**Work:**

- Services without overlay entries get sensible defaults derived from pi data.
- Overlay becomes purely additive (override defaults, add Rincon-specific config).
- `rincon providers` shows all 20 pi providers, `rincon gateways` shows all 6.

## What Doesn't Change

- `snorkel inhale` — still fetches from pi, writes models.json
- The `Model` struct — per-model metadata from the catalog
- Harness configs in `.rincon.toml` — no changes
- Token names — same names, derived from the new resolution logic
- GATEWAY_TRIPLE slug semantics — this pivot implements them properly

## Relationship To Staircase

This pivot's staircase has been absorbed into `docs/planning/STAIRCASE.md`.
The pivot-specific S0 (current state) and S1 (route truth) maps to the main
staircase S2. The pivot's S2 (gateway metadata) and S3 (vocabulary checkpoint)
are sideways stairs in the main staircase.

## Resolved Questions

1. **Is groq a provider or a gateway?** Gateway. It uses upstream provider
   addressing (`meta-llama/`, `moonshotai/`, `qwen/`). Its own models
   (`compound`, `llama-3.3-70b-versatile`) are first-party models on the
   gateway, not provider models.

2. **Is Amazon Bedrock a provider or a gateway?** Provider. Flat dot-separated
   model IDs, no upstream addressing.

3. **What about gateway first-party models?** `groq/compound` is a model on
   the groq gateway with no upstream prefix. The slug is `groq/compound`.
   Internally: gateway=groq, model=compound. No provider involved.

4. **What's the user-facing term?** Service. `rincon providers` lists providers,
   `rincon gateways` lists gateways. `provider=KEY` and `gateway=KEY` are the
   filter parameters. The umbrella term "service" covers both in docs and
   resolution.
