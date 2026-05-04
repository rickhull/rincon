# Reasoning In Rincon

This document defines how Rincon should treat "reasoning" and "thinking"
across providers, models, and harnesses.

## Core distinction

- `reasoning` is a coarse model trait: the model is generally designed for
  multi-step problem solving.
- `thinking` is usually a provider-specific mode, output format, or product
  surface for that process.
- `reasoning_effort` (or equivalent) is a request-time control, not a synonym
  for either trait above.

Practical implication: `reasoning=true` does **not** imply that a model accepts
`reasoning_effort` or any thinking-specific request fields.

## Why this matters in Rincon

- Routing and model selection need coarse filters (`reasoning`) for candidate
  quality.
- Request building needs precise capability gates (`SupportsReasoningEffort`,
  `ThinkingFormat`, `SupportedParameters`, `HasCompat`).
- Error handling must map provider rejections (e.g. unsupported parameter) to
  actionable failure classes rather than generic timeouts.
- Playtesting must capture per-provider/per-model behavior drift over time.

## Provider-considerations

Providers differ in terminology and wire-contracts. Treat parameter support as
provider+model specific.

### OpenAI-style APIs

- May expose reasoning controls (`reasoning.effort`-style knobs), but support
  is model-dependent and evolves by model family/version.
- "Reasoning model" in naming can indicate intended behavior, not necessarily
  uniform parameter support.

Rincon implications:

- Do not infer support only from name or `reasoning=true`.
- Gate reasoning controls behind explicit per-model support fields.

### Anthropic-style APIs

- "Thinking" is often surfaced as an explicit mode/feature.
- Thinking output and control semantics differ from OpenAI-style reasoning
  effort.

Rincon implications:

- Keep "thinking" format/mode separate from generic reasoning trait.
- Preserve provider-specific compat markers rather than flattening to one bool.

### Google Gemini

- "Thinking" controls can be separate from generic generation controls.
- Model variants may differ in which controls are accepted.

Rincon implications:

- Request builders must map capability flags to provider-native parameter names.
- Validation should fail early when model contract does not include requested
  control.

### Groq

- Supports OpenAI-compatible API shape, but model-level support for
  `reasoning_effort` is not universal.
- We observed provider-side `400 reasoning_effort is not supported with this model`
  in successful process exits from `pi --mode json`.

Rincon implications:

- Treat provider error payload as authoritative over process exit code.
- Distinguish contract failure from capacity/timeouts for retry policy.

### Mistral

- Free-tier playtesting is viable, but operational behavior may differ by quota
  and model constraints.

Rincon implications:

- Track observed reasoning behavior by model in playtests; do not overfit to
  free-tier behavior for production assumptions.

### Gateway providers (OpenRouter, Vercel AI Gateway, Cloudflare AI Gateway)

- They normalize interfaces but retain heterogeneous upstream semantics.
- Catalog fields can reflect gateway metadata that may lag/abstract upstream
  contract details.

Rincon implications:

- Capability assumptions from gateway catalogs require runtime verification.
- Keep retry/error classes specific enough to reveal upstream contract mismatch.

## Model-considerations

Model-level capability should be treated as a tuple, not a single boolean.

Recommended model fields for decisioning:

- `Reasoning` (coarse trait)
- `SupportedParameters` (exact request controls surfaced in metadata)
- `HasCompat` (whether compat block exists)
- `SupportsReasoningEffort` (explicit contract flag)
- `ThinkingFormat` (provider-specific thinking contract)
- Existing context/output/cost fields

### Rules for model selection

- Use `Reasoning` for coarse ranking/filtering only.
- Use `SupportsReasoningEffort` and/or `SupportedParameters` when deciding
  whether to emit reasoning control fields.
- If `HasCompat=false`, treat missing compat as unknown, not false support.
- If `ThinkingFormat` is set, request builder must honor that format/mode.

### Fallback behavior

- If requested reasoning control is unsupported:
  - Either strip reasoning control and retry once with explicit downgrade note,
    or fail fast with a contract error (preferred for deterministic playtests).
- If model is reasoning-capable but no control support is known:
  - Run with default provider behavior and record observed outcome.

### Scoring implications

- Capability score should not collapse reasoning trait and control support into
  one metric.
- Capacity score should account for actual run reliability, not just list price.
- Keep separate observed fields in playtest artifacts:
  - `reasoning_trait_observed`
  - `reasoning_control_supported`
  - `thinking_mode_observed`

## Harness-considerations

Rincon harnesses must preserve enough structured output to classify reasoning
related failures correctly.

### `pi` harness

Key behavior:

- Process may exit `0` while JSON events indicate provider error.
- Critical fields include `stopReason` and `errorMessage`.

Required behavior:

- Parse JSON event stream and treat `stopReason=error` as failure.
- Surface provider error text directly in stderr tail and structured failure.
- Map unsupported-parameter messages to contract failure class.

### Web-auth harnesses (gemini/codex/claude)

- May hang, throttle, or fail with non-API style errors.
- Not suitable for API-key contract inference.

Rincon implications:

- Keep them in separate reliability category from API-key harnesses.
- Do not infer provider contract support from web-auth harness anomalies.

### LLM/general harness

- Best for broad prompt behavior testing, not authoritative parameter-contract
  testing unless request schema is directly controlled.

Rincon implications:

- Use API-contract-sensitive harnesses (`pi` for current workflow) when testing
  reasoning control support.

## Failure taxonomy for reasoning/thinking

Recommended normalized classes:

- `contract_unsupported_parameter`
- `contract_invalid_value`
- `provider_validation_error`
- `capacity_rate_limit`
- `capacity_quota_exceeded`
- `timeout_upstream`
- `empty_output`
- `empty_summary`

Guidance:

- Contract classes: fail fast, no blind retries.
- Capacity/timeouts: retry with backoff (bounded attempts).
- Empty output/success-without-summary: treat as internal/harness error unless
  provider explicitly indicates completion content was empty by design.

## Retry policy guidance

- Unsupported reasoning controls: no automatic retry with same payload.
- Optional downgrade path:
  - remove reasoning/thinking controls once
  - annotate run metadata as downgraded
  - compare quality separately from non-downgraded runs
- Timeouts: bounded retry only when no contract error was observed.

## Catalog and snorkel guidance

`snorkel inhale/exhale` should preserve provider-model contract signals from pi
catalog rather than flattening them away.

Current practical baseline:

- Preserve `supported_parameters`
- Preserve compat-derived fields including:
  - `supportsReasoningEffort`
  - `thinkingFormat`
- Preserve `HasCompat` to distinguish absent vs explicit false

Future enhancements:

- Capture additional compat semantics if present (developer role support,
  strict mode behavior, token-field variants).
- Add validation checks that detect breaking schema drift in upstream pi data.

## Capability prompt considerations

Reasoning-heavy capabilities are sensitive to verbosity, time budget, and
output schema strictness.

Practical prompt guidance:

- Ask for concise, structured output first, reasoning depth second.
- Prefer explicit format constraints (headings/JSON keys) to avoid empty
  summaries or malformed outputs.
- For slow models/capabilities, tune prompt complexity before increasing
  timeouts.

## Reachability and probes

Reasoning support should be probed in layers:

- Auth reachability: key valid
- Model reachability: model callable
- Contract reachability: reasoning/thinking controls accepted

Probe recommendations:

- Add targeted probe case per provider for reasoning-control acceptance.
- Record both success and exact rejection message.
- Keep probe fixtures minimal to avoid conflating contract errors with token
  limits or latency.

## Observability and reporting

Capture per run:

- provider/model/harness
- requested reasoning controls
- normalized failure class
- raw provider error excerpt
- downgraded retry flag (if used)
- latency and token usage when available

This enables:

- separating contract issues from capacity issues
- updating playtest `Capacity` and `Capability` scores with evidence
- deciding when to adjust prompts vs routing vs probe expectations

## Implementation checklist

- [x] Preserve richer reasoning/thinking fields in catalog model metadata.
- [x] Surface `pi` JSON error events as failures even on exit code 0.
- [x] Treat empty summary on success as explicit error.
- [ ] Add contract-specific probe cases for reasoning controls by provider.
- [ ] Add normalized error-code mapping for unsupported reasoning controls.
- [ ] Thread catalog reasoning-control fields into request builders to avoid
  sending unsupported parameters.
- [ ] Record downgrade retries separately in run artifacts/reports.
