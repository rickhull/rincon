# Staircase

Status: active roadmap. Forward-looking only. See `docs/STAIRCASE_MODEL.md` for
the planning philosophy.

Companion docs: `VISION.md`, `MVP.md`, `CAPABILITIES.md`,
`READINESS_MODEL.md`, `CONTEXT_BUDGET.md`, `TOKEN_PREDICTION.md`,
`PI_PIVOT.md`, `GATEWAY_PIVOT.md`.

## Finish Line

The product MVP is still a closed unattended repo loop:

> A user can configure one repository, run or schedule Rincon, have it pick one
> piece of work, execute it through an available harness, sync the result back to
> the configured forge, record state, and exit without leaving manual cleanup.

The active staircase is no longer "try free routes first." The current pivot is
more basic: Rincon needs a truthful service model before it can make good route
choices.

Models come from providers. Providers can be reached directly or through
gateways. Gateways are distinct services, and some gateways, such as Groq, also
offer first-party models. Rincon currently uses "service" as the umbrella term
for provider or gateway.

## Current Vantage Point

**What we know:**

- Pi's catalog (`models.generated.ts`) provides a flat list of 26 services.
  Every service has a model catalog. There is no structural distinction between
  "provider" and "gateway" in pi's data — that classification is something
  Rincon's exhale pipeline imposes based on model ID addressing conventions
  (slash-separated upstream prefix = gateway, flat IDs = provider).
- `models.json` faithfully represents all 26 services. The problem is downstream
  in `snorkel exhale`, which filters and omits services at two points:
  1. Gateway model catalogs are stripped from the generated `models` map
     entirely. But a gateway's models are reachable models —
     `openrouter/deepseek/deepseek-v4-flash` is a real route with its own auth,
     latency, and pricing. It should be in the model table.
  2. `Provider` structs are only generated for services that have overlay
     entries (7 of 26). Services without overlay config get no struct at all,
     so `LookupService` can't find them and `rincon services` doesn't show them.
- `rincon services` shows `models`, `upstreams`, `first_party_models` columns,
  but `FirstPartyModelCount` is zero for all providers because
  `serviceFromProvider` never sets it. For a direct provider, all models are
  first-party by definition — the field should equal `ModelCount`.
- 7 providers have Rincon overlay entries (auth, default model, harness
  routing). The overlay adds hand-maintained fields that pi's data doesn't
  provide. Services without overlay config should still get structs — they just
  won't have key_env, harnesses, or default_model until someone adds an overlay
  entry.
- Route resolution (`ResolveRoute`) still carries old provider-only assumptions.
  It does not know whether it resolved through a gateway or a direct provider.
- The MVP bottleneck is not catalog metadata — it is route viability. We have
  not exercised enough harness x provider x model combinations to know what
  actually works.

**What we want:**

- A resolved route that records service kind and posture alongside harness and
  model token.
- At least one known-good route per first-class provider, validated at runtime.
- A playtesting basis grounded in observed behavior, not catalog hope.
- Route policy that is explainable and based on service truth, not hidden
  defaults.

**What changed since the last staircase:**

- S1 (posture overlay) is done. Posture is in code, CLI, and docs.
- S2a is the new current stair. The service model is not truthful because
  `snorkel exhale` filters pi's 26-service catalog down to 13. Gateway models
  are stripped from the model table, and services without overlay config get no
  struct at all. `rincon services` can't show what pi knows about.
- The free-tier staircase was trying to optimize routes before the service model
  was truthful enough. Posture replaces the old `public_platform` /
  `cloud_provider` vocabulary with something that actually answers: do we know
  what this is, and should Rincon care about it now?
- The MVP doc and this staircase are now aligned: the next stairs are about
  making routes truthful (S2) and then finding out which ones work (S3).
- `provider_discussion.txt`, `PI_SERVICES_SORTED.txt`, and `next_steps.txt`
  were dissolved into code and `docs/SERVICES.md`.

## Main Spine

```text
Stair S1 -- service posture overlay (DONE)
   |
   v
Stair S2a -- full service ingestion (CURRENT)
   |
   v
Stair S2 -- route truth from provider/gateway/service facts
   |
   v
Stair S3 -- service-aware runtime validation
   |
   v
Stair S4 -- explicit route policy and pragmatic defaults
   |
   v
Stair S5 -- unattended outcome state and retry behavior
   |
   v
Re-evaluate MVP -- what routes are real enough to automate
```

Sideways stairs, available when they clarify the spine:

- A1: rename or retire "service" if a better umbrella term emerges.
- A2: promote useful planning artifacts into working docs as code catches up.
- A3: capability query output that explains route/service eligibility.
- A4: second queue/source shape, after route state is credible.
- A5: forge sync idempotency, only when actual output creates forge noise.

## Stair S1 - Service Posture Overlay (DONE)

**Goal:** separate structural kind from support priority.

The structural kind is `provider` or `gateway`. Support posture answers a
different question: is this service first-class, broadly accessible, community
useful, a runtime candidate, or merely catalog-visible?

**What was done:**

- Added `ServicePosture` type and `postureForService` static lookup in
  `internal/provider/catalog.go` with all 26 service posture assignments.
- Exposed `posture` column in `rincon services`, `rincon providers`, and
  `rincon gateways` tabular and JSON output.
- Added `posture=VALUE` filter support for all three commands.
- Updated `docs/SERVICES.md` with posture tables and filter documentation.

## Stair S2a - Full Service Ingestion

**Goal:** every service in pi's catalog is visible and queryable in Rincon.

**Problem:** `snorkel exhale` currently filters the 26-service catalog down to
13. Two filtering decisions lose services:

1. Gateway model catalogs are stripped from the generated `models` map. This is
   wrong — a gateway's models are reachable models with their own routing,
   auth, and pricing. The model table should contain all 26 services' models.
2. `Provider` structs are only generated for services that have overlay entries.
   Services without overlay config get nothing, so `LookupService` can't find
   them and `rincon services` omits them. Every service should get a struct.

A secondary bug: `FirstPartyModelCount` is zero for all providers because
`serviceFromProvider` never sets it. For a direct provider, all models are
first-party — the field should equal `ModelCount`.

**Work:**

- In `snorkel exhale` (`cmd/snorkel/main.go`):
  - Remove the gateway filter that skips gateway models in the model table.
    All 26 services' models go into the generated `models` map.
  - Generate a struct for every service, not just the ones with overlay entries.
    For services without overlay config, auto-derive `Key`, `APIBase`, and
    `Prefix` from the model data. Leave `KeyEnv`, `Harnesses`, `DefaultModel`,
    etc. empty until someone adds an overlay entry.
  - Gateway structs still exist and still carry `UpstreamCount` and
    `FirstPartyModelCount` from the slash-prefix heuristic. Provider structs
    carry `FirstPartyModelCount = ModelCount`.
- In `internal/provider/catalog.go`:
  - Fix `serviceFromProvider` to set `FirstPartyModelCount` from the model map.
- Update `docs/SERVICES.md` overlay table to note which fields are overlay-only
  vs. auto-derived.
- Update `docs/HARNESS_MATRIX.md` to cover all 26 services.

**Success:**

- `rincon services` lists all 26 services with accurate model counts.
- `LookupService` returns a result for every service in pi's catalog.
- `FirstPartyModelCount` is non-zero for providers.
- Gateway models appear in `LookupModel` results.
- Existing tests continue to pass.

**Effort estimate:** 2-3 hours.

**Depends on:** nothing (independent of S2, but should land first).

## Stair S2 - Route Truth From Service Facts

**Goal:** a resolved route records service kind and posture alongside the
existing harness and model token.

**Scope:** minimal annotation pass. Do not refactor the whole resolution path.
Just make the resolved route carry service truth.

**What it solves:** `ResolveRoute` currently returns provider-shaped facts
regardless of whether the service is a provider or gateway. A route should
record:

- access service: the provider or gateway key used for the request
- service kind: `provider` or `gateway`
- service posture: `first_class`, `broad_access`, etc.
- model provider: who owns the model identity (may differ from access service
  when going through a gateway)
- model token: exact model string handed to the harness or API

**Work:**

- Add service kind and posture fields to the route resolution result.
- When the resolved service is a gateway, record the gateway key and posture.
  When it is a provider, record the provider key and posture.
- Propagate these fields into outcome recording so state and calibration know
  which service was used.
- Do not change routing behavior yet. Just annotate.

**Success:**

- `rincon do` output includes the resolved service kind and posture.
- Outcome JSON records these fields.
- Failure output names the failing service kind and key.

**Effort estimate:** 1-2 hours (focused annotation, not a refactor).

**Depends on:** Stair S1.

## Stair S3 - Service-Aware Runtime Validation

**Goal:** test routes against actual runtime behavior, ordered by posture
priority.

**What it solves:** a generated catalog can be structurally correct and still
wrong for auth, model names, URLs, harness prefixes, quotas, or output quality.
We need at least one known-good route per first-class provider before we can
trust unattended routing.

**Work:**

- Validate first-class services first:
  - `anthropic` + claude-sonnet-4-6 through dirac/llm
  - `google` + gemini-2.5-flash through llm (free)
  - `openai` + gpt-4o-mini through dirac
- Validate broad-access gateways next:
  - `openrouter` through llm
  - `groq` through llm
- Each experiment records: exit code, duration, output quality, cost, failure
  class.
- Validate community services opportunistically.
- Keep catalog-only services visible but do not spend route-design energy there.

**Success:**

- Each first-class provider has at least one known-good model route for a
  simple capability (`review_file` or `spelling_grammar`).
- Validation output records auth failures, quota failures, bad model names, and
  harness mismatch distinctly.
- The next routing stair is grounded in observed behavior, not catalog hope.

**Effort estimate:** 2-4 hours.

**Depends on:** Stair S2.

## Stair S4 - Explicit Route Policy And Pragmatic Defaults

**Goal:** choose routes in a way that is understandable, explicit when needed,
and still convenient when the answer is obvious.

**What it solves:** the old plan centered free-tier preference. Free and cheap
routes still matter, but the more important rule is that route choice should be
explainable and based on service truth.

**Work:**

- Define precedence for explicit `harness=`, `provider=`, `gateway=`,
  `service=`, and `model=`.
- Add free/cheap preference only after service selection is clear.
- Keep sensible local defaults where they do not hide a material decision.
- Add route explanation output for dry-run or diagnostics.

**Success:**

- A user can force a direct provider, force a gateway, or let Rincon choose
  among known-good routes.
- Default behavior is sparse, documented, and explainable.
- Free-tier selection is a policy layer, not mixed into catalog identity.

**Effort estimate:** 3-5 hours.

**Depends on:** Stair S3.

## Stair S5 - Outcome Classification And Retry State

**Goal:** state records what happened in a way the next tick can use.

**What it solves:** failures and no-op outcomes become visible without reading
raw logs; rate limits defer future work instead of creating repeated failed
runs.

**Work:**

- Classify outcomes as `success`, `no_work`, `no_findings`, `timeout`,
  `rate_limited`, `provider_error`, `gateway_error`, `auth_error`,
  `policy_violation`, or `hard_failure`.
- Extend `.rincon/state.json` to record classification, retry counters, next
  eligible run time, and resolved service facts.
- Decide behavior when the same work item fails repeatedly.

**Success:**

- State is still small enough for a human to inspect.
- The next tick can avoid repeating the same route mistake.
- Rate limits and service failures defer or reroute work without forge noise.

**Effort estimate:** 3-4 hours.

**Depends on:** Stair S4.

## Deferred Stairs

These are still real, but they are downstream of route/service truth:

- free-tier routing and rate-limit fallback
- second queue or source shape
- PR output / write-capable loop
- idempotent forge sync

They should come back into the main spine after routes are truthful enough to
trust unattended behavior.
