# Data Model

This document describes the core data model behind Rincon's harness,
provider, auth, model, and endpoint chain. It mostly documents shipped
behavior; sections that remain forward-looking are called out inline.

Companion docs:

- `docs/HARNESS_TUNING.md` — current harness invocation catalog
- `docs/AGENT_HARNESS.md` — runner contract
- `docs/CAPABILITIES.md` — capability catalog and dispatch
- `docs/FREE_TIER.md` — current free-tier harness/provider guidance
- `docs/FREE_TIER_MODELS.md` — model and provider reference notes
- `docs/planning/HARNESS_SPECIFICS.md` — parked adapter-heavy design

## Why This Exists

Rincon has grown past a simple "pick a harness binary and run it"
mental model.

What actually determines whether a run works is a chain:

```text
harness -> provider -> auth material -> model spec -> provider endpoint
```

But that is only half of the real story. Rincon does not invoke generic
"AI runs"; it invokes named capabilities from the embedded capability
catalog. So the practical model is:

```text
capability -> harness -> provider -> auth material -> model spec -> provider endpoint
```

The current code and docs already touch all of these pieces, but they
are spread across multiple files and implementation seams. This doc
puts the whole model in one place so future work can be judged against
one coherent picture.

One practical conclusion now follows from this more clearly than it did
before:

- `provider` is now a first-class Rincon component, addressable on the
  CLI as `provider=KEY` (key or alias) alongside `forge=` and `model=`

Two terminology clarifications matter here:

- a capability produces `findings` or no findings
- Rincon may then turn those findings into a forge `issue`

And two failure classes should remain distinct:

- `capacity` failure — transient upstream shortage
- `quota` failure — predictable usage limit

## The Core Chain

### 1. Harness

A harness is the local execution tool Rincon invokes.

Examples:

- `claude`
- `codex`
- `gemini`
- `llm`
- `opencode`
- `pi`
- `dirac`
- `aider`

In the current codebase, a harness is primarily:

- a name
- a command
- an argv template
- a timeout
- optional stdin mode
- optional model override

Current struct:

```go
type HarnessConfig struct {
    Command        string
    Args           []string
    Provider       string
    Providers      []string
    TimeoutSeconds int
    StdinFrom      string
    Model          string
}
```

`Provider` is the default provider for the harness. `Providers` is the
fan-out list used by reachability when the harness can address multiple
providers (`llm`, `dirac`). `StdinFrom` is a string (`"prompt"` today)
rather than a bool so future modes (`"context_dump"`, etc.) can be
added without a schema break.

This is enough to execute a process, but not enough to fully explain
why that process will or will not work.

It is also not enough to explain which capabilities a harness can
reasonably satisfy.

### Harness kind

Not all harnesses sit at the same layer.

Useful planning categories:

- `frontier_commercial`
  - single-provider frontier harness with commercial auth expectations
  - examples: `claude`, `codex`, `gemini`
- `community_agentic`
  - provider-flexible agentic harness with tool use and repo navigation
  - examples: `pi`, `opencode`, `dirac`
- `task`
  - text-centric or edit-centric task harness without a full agent loop
  - examples: `llm`
  - likely also `aider`

These are planning labels, not current code, but they help explain why
two harnesses with similar "can answer a prompt" behavior may differ
substantially in capability fit.

### 2. Provider

A provider is the upstream service the harness ultimately talks to.

Examples:

- `anthropic`
- `openai`
- `google`
- `openrouter`
- `groq`

This is the right abstraction boundary for network reachability and auth.

Why:

- the harness chooses the invocation shape
- the provider chooses the API family
- the provider determines which auth material is valid
- the provider determines which endpoint is relevant

The same harness can often speak to multiple providers.

Examples:

- `pi` can be used with OpenRouter, Groq, Google, OpenAI, and others
- `opencode` can also be provider-flexible
- `llm` depends on installed plugins and provider choice

That means "what endpoint should Rincon probe?" is fundamentally a
provider question, not a harness question.

This also means the data model should distinguish:

- `supported_providers` — what the harness could use
- `resolved_provider` — what this run will actually use

And the provider should not remain only an implication of argv
templates. Rincon should eventually know, as data:

- provider name (canonical, following pi's registry)
- provider kind (`direct` vs `gateway`)
- auth env vars (from `providers.overlay`, merged at generation time)
- API base (from pi's `models.generated.ts`, harvested by `snorkel inhale`)
- per-harness slug aliases (only where a harness diverges from canonical names)
- optional discovery or auth-ack surfaces

### 3. Auth Material

Auth material is the credential state that allows a provider or forge
to accept a request.

At least three practical forms exist:

#### API-key auth

Examples:

- `ANTHROPIC_API_KEY`
- `OPENAI_API_KEY`
- `GEMINI_API_KEY`
- `OPENROUTER_API_KEY`
- `GROQ_API_KEY`
- `DEEPSEEK_API_KEY`
- `ZAI_API_KEY`

Rincon's current security boundary is correct here: presence-only checks,
never reading or logging the secret bytes.

API-key auth does not imply a user subscription, and a subscription does
not imply an API key. For example, `ANTHROPIC_API_KEY` bills Anthropic's
API separately from a Claude Pro subscription, and `OPENAI_API_KEY` is
separate from Codex/OpenAI web auth.

#### Subscription / local credential auth

Examples:

- `claude` local credential file
- `codex` local auth file
- `gh` stored login
- GitHub App PEM + installation ID

This form is different from env-var auth and should remain modeled
separately.

#### Subscription front end with API-key override

Examples:

- Z.ai used as a Claude-style front end with provider API-key overrides
- Gemini CLI when configured away from interactive OAuth and into API-key
  mode for headless runs

This form matters because it can be cheap/free like a subscription while
still presenting as provider API-key auth to Rincon.

The cost model should therefore track separate axes:

- credential mechanism: API key, local subscription auth, OAuth, or
  provider-specific config
- billing mode: free tier, subscription allowance, or pay-per-token
- dev-test suitability: cheap enough for repeated iteration, or reserved
  for deliberate validation

### 4. Model Spec

A model spec is the model string Rincon or the harness intends to use.

### Canonical provider names

Rincon's canonical provider names follow pi's model registry, which is the
source of the embedded model catalog harvested by `snorkel inhale` into
`internal/provider/models.json`. This catalog is the single source of truth
for provider identity, base URLs, cost data, context windows, and capability
flags.

The canonical names and the full provider slug cross-reference across harnesses
are documented in `docs/HARNESS_TUNING.md` §"Provider slug cross-reference".
Three divergences require aliases:

| Canonical (pi) | Harness | Alias | Reason |
|---|---|---|---|
| `google` | llm | `gemini` | llm's plugin uses `gemini/` as the model prefix |
| `google` | pi | `google` | explicit no-op for clarity |
| `openai` | dirac | `openai-native` | dirac distinguishes native from gateway-routed |

All other providers use the canonical name across all harnesses.

### Model ID structure

Model IDs follow a `<provider>/<native_model_id>` shape. The native model ID
is whatever the provider uses internally — for gateways this often contains a
slash (e.g. `anthropic/claude-sonnet-4.6` under openrouter), while direct
providers use bare IDs (e.g. `claude-sonnet-4-6` under anthropic).

Examples:

- `openrouter/openrouter/free` — provider=openrouter, native model ID=`openrouter/free`
- `openrouter/qwen/qwen3-coder:free` — provider=openrouter, native model ID=`qwen/qwen3-coder:free`
- `groq/llama-3.3-70b-versatile` — provider=groq, native model ID=`llama-3.3-70b-versatile`
- `mistral/mistral-large-latest` — provider=mistral, native model ID=`mistral-large-latest`
- `groq/meta-llama/llama-4-maverick-17b-128e-instruct` — provider=groq, native model ID contains a slash but is NOT a family segment

The "family" concept from earlier versions of this doc is an interpretation
layer, not a stored field. For gateways, the first segment of the native ID
happens to be the upstream provider name. For direct providers hosting
third-party models (e.g. groq hosting meta-llama), the slash is just part of
the model's namespace. The snorkel catalog stores `{Provider, ID}` as two flat
fields and does not attempt to parse the family segment.

The `openrouter/free` router is a meta-model: it dynamically selects from
available free-tier models matching the request's requirements. The
resolved model varies between requests.

This field matters because:

- the provider must recognize it
- the harness may require a specific syntax
- model choice can imply provider choice
- model choice can imply capability fit, cost, latency, or rate limits

The same conceptual model may appear in different string forms depending
on harness:

- bare form
- `provider/model`
- `provider/family/model`
- provider-specific shorthand
- harness-default when no explicit model is passed

So the data model should treat "model spec" as a meaningful first-class
field, not just an opaque CLI arg.

Resolution precedence (as implemented in `harness.ResolveRoute`):

1. explicit `provider=` on the CLI wins over qualified-model inference
2. otherwise, a qualified `model=` (e.g. `groq/llama-...`) infers the
   provider from its prefix
3. otherwise, the harness config's default provider is used
4. when no model is set, the resolved provider's `default_model` from
   the catalog fills it in

This makes `provider=openrouter model=mistral-large-latest` route via
the OpenRouter gateway distinct from `provider=mistral
model=mistral-large-latest` hitting Mistral directly — same model
string, different upstream.

For future harnesses like `aider` and `dirac`, model selection may be
partly owned by the harness's own config and provider stack rather than
fully by Rincon's argv composition. That does not invalidate the model
field; it means Rincon must sometimes treat it as:

- declared by Rincon
- inferred from harness config
- or unresolved until runtime

Gateway providers make another distinction useful:

- `requested_provider`
- `resolved_provider`
- `requested_model`
- `resolved_model`

Examples:

- requested provider `openrouter`, requested model `openrouter/free`
- resolved provider `openrouter`, resolved model
  `minimax/minimax-m2.5:free`
- requested provider `vercel`, requested model
  `anthropic/claude-sonnet-4.6`
- resolved provider `vercel`, resolved model may stay the same

### 5. Provider Endpoint

The provider endpoint is the actual network target the current process
must resolve and reach.

Examples:

- `https://api.anthropic.com`
- `https://api.openai.com`
- `https://generativelanguage.googleapis.com`
- `https://openrouter.ai/api/v1`
- `https://api.groq.com/openai/v1`

This is what `rincon reachability` should primarily probe at
`level=network`.

## Findings vs Issue

The data model should not treat agent discoveries and forge artifacts as
the same thing.

### Finding

A `finding` is what a capability discovers.

Examples:

- a misspelling
- a grammar error
- a docs/code mismatch
- a suspicious code path

Findings belong to the capability result.

### Issue

An `issue` is one specific forge artifact type.

A capability may recommend:

- `create_issue`
- `no_issue`

based on its findings, but the findings themselves are not the issue.

This distinction matters because:

- some capabilities should produce findings but no forge artifact
- a zero-findings result should not create a forge issue
- future structured output should describe findings first, then
  recommendation/output behavior

## The Forge Side

Forges follow a similar but simpler chain:

```text
forge -> auth material -> target repo/artifact -> forge API endpoint
```

Examples:

- `github` -> GitHub App token or `gh` auth -> `OWNER/REPO` -> `https://api.github.com`
- `gitlab` -> `GITLAB_TOKEN` / `glab` auth -> project -> `https://gitlab.com/api/v4`
- `codeberg` -> Forgejo token -> repo -> `https://codeberg.org/api/v1`
- `gitea` -> Tea auth -> repo -> `https://gitea.com/api/v1`

For current planning purposes, forge and harness/provider should share
the same reachability and escalation vocabulary:

- `network`
- `auth`
- `model` or `target`

## What Rincon Knows Today

### Reliable today

- harness binary names
- harness invocation templates
- capability catalog entries
- per-capability harness priority lists
- forge keys and default hosts/CLIs
- provider key presence
- default community model string (`openrouter/free`)
- direct endpoint reachability

### Partially reliable today

- which provider a flexible harness is really using
- whether a local credential file implies working auth
- whether a model string is accepted by the provider
- whether a PATH-available harness is truly runnable for a specific
  capability
- how well harnesses like `aider` or `dirac` map onto Rincon's
  current capability tiers (aider added; dirac and aider still need
  per-capability play-testing)
- whether a route failure is best understood as `capacity` or `quota`
- which model a gateway provider actually resolved

### Not reliable enough yet

- machine-checked model acceptance without a lightweight probe
- full end-to-end readiness from one shallow command
- resolved provider/model reporting for gateway routes
  (`RouteResolution.Requested*` is populated; `Resolved*` still awaits
  harness stdout parsing or another resolution source)

## The Current Conceptual Entities

The following entities are enough to explain most of the system.

### Harness

```go
// Planning shape only. The fields that exist in code today live on
// HarnessConfig (Command, Args, Provider, Providers, TimeoutSeconds,
// StdinFrom, Model). Kind and ContextStrategy remain planning-only
// metadata and are not yet a config or schema field. SupportedProviders
// is realized today as HarnessConfig.Providers.
type Harness struct {
    Name             string
    Kind             string // planning-only
    Command          string
    Args             []string
    TimeoutSeconds   int
    StdinFrom        string
    DefaultProvider  string   // HarnessConfig.Provider
    DefaultModel     string   // HarnessConfig.Model
    Providers        []string // HarnessConfig.Providers
    ContextStrategy  string   // planning-only
}
```

Current and likely examples:

- `llm`
  - `Kind = "model_cli"`
  - `ContextStrategy = "prompt_only"`
- `pi`, `opencode`
  - `Kind = "coding_agent"`
  - `ContextStrategy = "tool_runtime"`
- `aider`
  - likely `Kind = "edit_agent"`
  - likely `ContextStrategy = "repo_map"`
- `dirac`
  - likely `Kind = "agent_platform"`
  - likely `ContextStrategy = "tool_runtime"`

The first good spike for explicit provider work is `llm`, not the whole
harness fleet:

- it already exposes provider choice through plugins and
  OpenAI-compatible endpoints
- it is narrow enough to reason about
- it lets Rincon learn provider truthfulness without first solving
  `pi`, `opencode`, `aider`, and `dirac`

### Provider

```go
type Provider struct {
    Key          string
    Alias        string
    Kind         Kind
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

This is the current code shape in `internal/provider/catalog.go`. The
generated table in `internal/provider/catalog_generated.go` is built by
`snorkel exhale` from `internal/provider/models.json` plus
`internal/provider/providers.overlay`.

Possible auth kinds:

- `api_key`
- `subscription`
- `cli_login`
- `app_token`

Possible provider kinds:

- `direct`
  - example: `anthropic`, `openai`, `google`, `groq`
- `gateway`
  - example: `openrouter`, `vercel`

Current catalog (generated from `models.json` + `providers.overlay`):

- `anthropic`
- `deepseek`
- `google` (alias: `gemini`)
- `groq` (gateway-compatible OpenAI API surface)
- `mistral`
- `openai`
- `openrouter` (gateway)
- `xai`
- `zai`

Aspirational, not yet in catalog:

- `vercel` (gateway)
- `dirac` (first-party Dirac account auth — Dirac CLI also exposes a
  `dirac` provider distinct from OpenRouter routing; see
  `docs/DIRAC.md`)

Possible discovery surfaces:

- `models_endpoint`
- `auth_ack`
- `credits_endpoint`
- `none`

### Model

```go
type Model struct {
    ID             string
    Name           string
    API            string
    Provider       string
    BaseURL        string
    ContextWindow  int
    MaxOutput      int
    Reasoning      bool
    InputImage     bool
    CostInput      float64
    CostOutput     float64
    CostCacheRead  float64
    CostCacheWrite float64
}
```

This is the current embedded model metadata shape. Lookups are keyed by
provider plus native model ID: `LookupModel(provider, modelID)`. The
model ID's internal slash structure is not parsed into a stored
`Family` field.

For gateway-aware routing, one more shape is now implemented in code:

```go
type RouteResolution struct {
    RequestedProvider string
    ResolvedProvider  string
    RequestedModel    string
    ResolvedModel     string
}
```

The struct lives in `internal/harness/harness.go` and is populated on every
Outcome. `RequestedProvider` and `RequestedModel` are filled from the
harness config and model token. `Resolved*` fields stay empty until
harness-specific stdout parsing is added.

### Finding Result

```go
type FindingResult struct {
    Recommendation string // create_issue | no_issue | later others
    FindingCount   int
    Body           string // human-readable details, often markdown
}
```

This is closer to the contract a forge-writing Tier A capability
actually wants than unstructured prose alone.

### Reachability Resource

```go
type ReachabilityResource struct {
    Kind        string // forge | provider
    Name        string
    Harness     string
    Provider    string
    Model       string
    APIBase     string
    Source      string // static | config-derived | runtime-introspected
}
```

### Reachability Stage

```go
type Stage string

const (
    StageNetwork = "network"
    StageAuth    = "auth"
    StageModel   = "model"
)
```

### Failure Class

```go
type FailureClass string

const (
    FailureNone       FailureClass = ""
    FailureCapacity   FailureClass = "capacity"
    FailureQuota      FailureClass = "quota"
    FailureInvocation FailureClass = "invocation"
)
```

These match `internal/harness/harness.go`. Network and auth are
reachability stages, not harness failure classes — a harness invocation
that reaches the network stage cleanly but fails on auth surfaces as
`invocation` plus the staged reachability result. Collapsing those into
a single failure-class enum would lose the staged distinction reachability
relies on.

- `capacity`
  - route is valid
  - upstream is temporarily unable to serve it
  - typical example: transient `429` on a free model
- `quota`
  - route is valid
  - account/key/model/provider limit is exhausted
  - potentially predictable and avoidable

### Capability

```go
type CapabilityRoute struct {
    Name              string
    Tier              string
    Input             string
    Output            string
    RequiredTools     []string
    HarnessPriority   []string
    TimeoutSeconds    int
}
```

This mirrors today's actual catalog more closely than a pure
harness/provider model does.

## Resolution Layers

The same chain can be resolved from multiple places.

### Layer 1: Embedded defaults

What Rincon ships in code:

- built-in harness names and invocations
- embedded forge metadata
- generated provider/model catalog from `models.json`
- provider overlay metadata for key env vars, default models, harness
  support, aliases, auth style, and free-tier classification
- default provider and model values for cataloged providers
- default endpoint catalog derived from the generated provider table

### Layer 2: Repo config

What `.rincon.toml` can override:

- forge key
- forge host
- forge repo
- harness command/args/timeouts
- harness model override

Likely future additions:

- harness provider override
- model class or model policy

### Layer 3: Local machine state

What the current process environment contributes:

- provider key presence
- CLI availability
- local auth files
- user-global harness config
- network reachability

### Layer 4: Runtime introspection

What could be learned dynamically if the resource exposes it cheaply:

- active provider
- accepted model
- current account identity
- endpoint override

This should be optional and per-resource. It is not safe to assume all
harnesses can answer these questions in a stable, machine-readable way.

## Relationship to Capabilities

This is the part the earlier versions of this doc understated.

Rincon does not ask "which harnesses exist?" and then hand them
arbitrary work. It ships a fixed capability catalog, and every
capability declares:

- a tier
- an input shape
- an output channel
- an optional minimum tool set
- a per-capability harness priority list

For forge-writing capabilities, the route also wants a clear distinction
between:

- findings
- recommendation
- output channel

That is implemented today in [internal/capabilities/catalog.go](/home/rwh/git/rincon/internal/capabilities/catalog.go:1)
and documented in [docs/CAPABILITIES.md](/home/rwh/git/rincon/docs/CAPABILITIES.md:1).

So the first-class relation is:

```text
capability <-> harness
```

not just:

```text
harness -> provider
```

### What the capability catalog says today

Current catalog reality:

- Tier A capabilities are pipe-shaped
  - they prioritize `llm`, then `pi`, `opencode`, `dirac`, `gemini`,
    `codex`, `claude`
- Tier B capabilities are tool-using
  - they exclude `llm`
  - they prioritize harnesses with broader repo-navigation and edit
    behavior
- Tier C capabilities are meta/coordinating
  - they are cataloged, but not yet executable

For `spelling_grammar`, the recent live play-testing clarified an
important modeling point:

- the capability should speak in findings
- Rincon decides whether those findings justify creating a forge issue

This yields an important rule:

- some harnesses can satisfy many capabilities
- some harnesses can satisfy only a narrow subset
- some capabilities can be satisfied by nearly every harness
- some capabilities can only be satisfied by broad, tool-using harnesses

Examples from today's catalog:

- `commit_message`
  - Tier A
  - all current harnesses are listed, including `llm`
- `scan_repo`
  - Tier B
  - `llm` is excluded
- `propose_fix`
  - Tier B, requires `edit` and `write`
  - prefers `codex`, `opencode`, `dirac`, `claude`

### Capability fit is not identical to harness breadth

It is tempting to think of harnesses only as "narrow" or "broad", but
capability fit is more specific than that.

- `llm`
  - narrow
  - good fit for Tier A
  - not a fit for Tier B in the current catalog
- `pi`, `opencode`, `dirac`
  - broad
  - fit for Tier A and intended Tier B
- `claude`, `codex`, `gemini`
  - broad enough in Rincon's current usage to appear across Tier A and
    Tier B priority lists
- `aider`
  - broader than `llm`
  - narrower than `pi`/`opencode` for generic tool use
  - strong fit for edit-heavy and repo-context capabilities
  - added to Tier A, Tier B edit-shaped, and Tier B read-only
  - not yet added to Tier C
- `dirac`
  - broad
  - included in the catalog at parity with `pi` and `opencode`
  - all 9 dirac/provider routes are visible in `rincon reachability`
    (anthropic, deepseek, gemini, groq, mistral, openai, openrouter,
    xai, zai); capability-by-capability play-testing remains the bar
    for claiming quality parity

So future harnesses like `aider` should not just be added to a global
harness list. Dirac has baseline inclusion, but its quality should still
be evaluated capability-by-capability.

### Capability support model

The data model should evolve toward something like:

```go
type CapabilitySupport struct {
    CapabilityName   string
    HarnessName      string
    Supported        bool
    Confidence       string // known | expected | experimental
    Constraints      []string
}
```

Examples:

- `llm`
  - supports all current Tier A entries
  - does not support current Tier B entries
- `aider`
  - supports all Tier A entries
  - supports Tier B edit-shaped and read-only entries
  - not yet added to Tier C
- `dirac`
  - supports all current Tier A and Tier B entries by inclusion in the
    catalog priority lists; quality parity with `pi`/`opencode` per
    capability still needs play-testing

### Capability route versus harness availability

This is also why `rincon capabilities` currently reports more than "is
the binary on PATH?".

A truthful route decision eventually wants to answer:

- is the capability cataloged?
- is the capability executable in the shipped product yet?
- is there a compatible harness on this machine?
- is that harness valid for this capability tier and tool set?
- is the provider/auth/model chain good enough for this route?
- is the model context window large enough for the capability prompt,
  selected input, repo instructions, harness overhead, and output headroom?
- if the route failed, was it `capacity`, `quota`, `auth`, `network`,
  or invocation shape?

That is a stronger notion than raw harness availability.

## Static Catalog vs Runtime Introspection

For now, the model should prefer:

1. static embedded catalog
2. config-derived override
3. runtime introspection only where the resource is stable and cheap

That order matters because it keeps Rincon:

- predictable
- testable
- offline-friendly where possible
- honest about what it actually knows

Examples:

- forge default host: static
- `.rincon.toml` forge host override: config-derived
- `pi` active provider from a future stable machine-readable command:
  runtime-introspected
- `llm` provider/model route from a declared plugin or
  OpenAI-compatible config: partly config-derived, partly
  runtime-introspected

## What `reachability` Should Mean

`reachability` should be scoped carefully.

### `level=network`

Ask only:

- can this process resolve the target hostname?
- can it open TCP?
- can it get an HTTP response?

This is the current implemented meaning.

### `level=auth`

Ask:

- does the auth material produce an ACK/NACK?

Examples:

- forge token recognized
- provider key accepted
- subscription credential usable

This is deeper than network, but still shallower than a real task run.

### `level=model`

Ask:

- is the selected model accepted by the provider?

This is the first level that exercises the full chain in a meaningful way.

It should be explicitly opt-in because it may consume quota or trigger
real provider validation.

## Near-Term Implications

The following planning conclusions fall directly out of this model.

### 1. Provider is first-class

Rincon no longer treats provider only as an accidental property hidden
inside args. It is an explicit CLI/config/reporting concept where the
route can be resolved.

The current provider catalog is generated from pi's model registry via
`snorkel inhale` / `snorkel exhale`, then merged with a small
hand-maintained overlay for Rincon-specific fields.

### 2. Model is not just a string override

The model spec participates in routing, validation, cost, capability fit,
and eventually reachability escalation.

### 3. Capability fit is first-class

Rincon should not treat all harnesses as globally interchangeable.

At minimum, the planning model should recognize:

- `llm` is Tier-A-friendly but not Tier-B-capable in the current catalog
- future harnesses like `aider` may support only a subset of
  capabilities; Dirac has baseline inclusion but still needs route proof
- capability support should be tracked explicitly, not inferred only
  from "binary exists"

### 4. Findings and forge artifacts should stay distinct

Capabilities discover findings. Rincon may then choose to emit a forge
artifact such as an issue.

That distinction should remain explicit in prompt contracts, outcome
interpretation, and terminology.

### 5. Capacity and quota should stay distinct

Not all `429`-like failures mean the same thing.

- `capacity` suggests retry/fallback policy
- `quota` suggests route selection, budgeting, or preflight awareness

Rincon should not collapse both into one generic "rate-limited" bucket.

### 6. Reachability should stay staged

Do not overload one shallow probe to imply:

- network
- auth
- model acceptance
- end-to-end harness success

Those are separate checks.

### 7. JSON is an implementation detail, not the user-facing contract

The internal report structs can remain structured, but the default CLI
presentation should stay human-first and line-oriented unless a machine
consumer appears.

## Model ID Resolution

### The problem

Rincon qualifies model IDs with a provider prefix: `openrouter/qwen/qwen3-coder:free`,
`deepseek/deepseek-v4-flash`, `groq/llama-3.3-70b-versatile`. Two tokens expand model IDs
in harness argv templates:

- `{model}` — fully qualified: `openrouter/qwen/qwen3-coder:free`
- `{provider_model}` — native ID (prefix stripped): `qwen/qwen3-coder:free`

The `{provider_model}` token is used by `llm`, `pi`, `pi-ask`,
`pi-nav`, and `dirac`. These multi-provider harnesses have a default
provider, but a qualified `model=` or explicit `provider=` can select a
different provider for the run.

When a user passes `model=deepseek/deepseek-v4-flash` through the `llm` harness,
`NativeModelID("openrouter", "deepseek/deepseek-v4-flash")` previously checked only
for the `openrouter/` prefix. It didn't match, so the model was returned unchanged.
The `llm` CLI then failed with `Unknown model: deepseek/deepseek-v4-flash` because it
needs just `deepseek-v4-flash`.

### Current solution

`ResolveRoute` is the single authority for route resolution:

1. explicit `provider=` wins and is resolved by provider key or alias
2. otherwise, a qualified model prefix is parsed with `InferProvider`
3. otherwise, the harness default provider is used
4. when no model is supplied, the resolved provider's catalog
   `DefaultModel` fills it in

`NativeModelID` then strips the resolved provider's catalog `Prefix`
from the requested model. This means `model=deepseek/deepseek-v4-flash`
through the `llm` harness resolves provider first, then produces
`provider_model=deepseek-v4-flash`, `provider_slug=deepseek`, and
`requested_provider=deepseek`.

If a caller explicitly sets `provider=openrouter
model=deepseek/deepseek-v4-flash`, the explicit provider wins. The
native ID remains `deepseek/deepseek-v4-flash`, which is the intended
shape for a gateway route through OpenRouter.

## Open Questions

These remain unresolved and should be answered incrementally.

1. How should Rincon represent provider overrides in `.rincon.toml`?
2. Which harnesses support safe runtime provider introspection?
3. Which providers support a cheap model-acceptance ACK/NACK probe?
4. Which generated model fields need hand-authored interpretation in
   docs or overlays?
5. Should capability selection become explicitly provider-aware, or only
   readiness-aware at first?
6. How should Rincon encode future harness support for `aider`: global
   inclusion in the harness catalog, or explicit per-capability opt-in?
   **Answered:** per-capability opt-in. Aider is added to Tier A, Tier B
   edit-shaped, and Tier B read-only priority lists. Tier C is excluded
   pending play-testing.
7. Should harness kind and context strategy become real config/schema
   fields, or remain planning-only metadata?
8. Should Rincon support bounded fallback across provider/model routes
   when a route fails for transient reasons like rate limiting?
9. How should Rincon represent gateway providers like `openrouter` and
   `vercel`: as ordinary providers plus extra route-resolution fields,
   or as a distinct provider subclass?

## Recommended Next Steps

1. Keep the capability catalog as the primary truth for harness fit.
2. Keep `providers.overlay` small and limited to Rincon-specific fields
   pi does not carry.
3. Extend provider overrides to `.rincon.toml` only after the CLI route
   behavior stays stable.
4. Continue using `llm` as the provider-work spike:
   - support setup from a cold start
   - document plugin installation and key setup
   - make requested provider/model explicit
   - report resolved provider/model where possible
5. `aider` was added capability-by-capability: Tier A, Tier B edit-shaped,
   and Tier B read-only. Tier C excluded pending play-testing.
6. Define whether transient provider failures should trigger a bounded
   retry on an alternate provider/model route.
7. Implement `reachability level=auth` for forge and provider resources.
8. Add model-acceptance probes only where they are cheap and safe.
9. Keep the default CLI output line-oriented and human-readable.
