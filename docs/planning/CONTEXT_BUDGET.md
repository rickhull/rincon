# Context Budget

Status: active planning note.

Companion: `TOKEN_PREDICTION.md`.

Context window is a capability-route constraint, not a standalone product
surface. Most direct providers used for agent-oriented models can be treated
as having sufficient context for the first autonomous loop. The critical
problem space is smaller:

- gateways whose selected upstream model varies
- free-tier model pools with mixed context windows
- harnesses that add hidden prompt/tool overhead
- oversized queue items, diffs, repo scans, or injected instructions

The purpose of context probing is to keep `rincon tick` from choosing a
route that cannot fit the selected work item.

## Policy

Use three confidence levels:

| Level | Meaning | Example |
|---|---|---|
| `known` | Rincon has provider/model metadata with a context window | OpenRouter model list entry |
| `assumed_sufficient` | Direct agent-oriented route is known to be large enough for MVP use | Anthropic or DeepSeek agent route |
| `unknown` | Rincon cannot determine the window and should avoid broad-context work | unprobed gateway or opaque harness default |

Direct high-context providers should not consume much implementation
attention unless a real failure contradicts the assumption. For example,
DeepSeek's small model set can be represented as static catalog data, and
Anthropic-style agent routes can be treated as sufficient for the first
loop.

Gateways and variable pools need real metadata.

## Provider Strategy

### Static Catalog

Use static provider metadata when the provider/model family is small,
stable, and known to be large-context.

Good fits:

- `deepseek`: small model set, large context
- direct frontier/agent routes where Rincon only needs "enough for MVP"

Static facts should include:

- provider
- model id or model family
- context window
- max output when known
- source note and freshness date if copied from docs

### Model List Metadata

Use REST model-list APIs when the response exposes per-model context data.

Good fits:

- `openrouter`
- `vercel`
- `groq`
- future gateways or routers

Normalize provider-specific fields into:

```go
type ModelInfo struct {
    ID            string
    ContextTokens int
    OutputTokens  int
    ToolUse       string // yes | no | unknown
    Free          string // yes | no | unknown
}
```

The current `ModelInfo` only stores `ID`. Extending it keeps context facts
next to the existing model cache rather than inventing a second cache.

### Opaque Harness Defaults

Some harnesses may hide the actual model or add significant prompt/tool
overhead. Rincon should record this as uncertainty, not false precision.

If the harness can report session stats or model info cheaply, use it as a
lazy probe. Otherwise keep the route eligible for small work and degraded
for broad-context work.

## Effective Context

Advertised model context is not the usable budget. Effective context is:

```text
model window
- harness/system overhead
- capability prompt
- injected repo instructions
- queue item or artifact body
- selected repo evidence
- output headroom
```

Initial planning bands:

| Effective context | Route class |
|---|---|
| `<10k` | too small for unattended repo work except tiny Tier A |
| `10k` | short issue triage or one small file |
| `25k` | ordinary issue triage, one medium file, focused diff |
| `50k` | multi-file evidence pack |
| `100k` | curated repo scan or large diff |
| `200k+` | broad repo/doc pass |

These are routing bands, not quality claims.

### Bands As Rendering, Not Storage

The five anchors `10k / 25k / 50k / 100k / 200k` are roughly log-spaced
(each is ~2x the previous). They are useful as **labels** for human
display and for the `context_required` field in the prediction slot — not
as a storage format.

Storage stays raw observed token counts. Summaries are computed on demand:

- routing math runs in **log space** (mean and standard deviation of
  `log2(tokens)`), which matches the band geometry and behaves better at
  small N than linear stats over a heavy-tailed mixture
- routing decisions read a single upper bound (e.g. P95 in log space),
  not a full distribution
- bands are derived from observed counts at presentation time, with two
  flavors:
  - **hard band**: a sample maps to exactly one anchor (the smallest band
    that contains it)
  - **fuzzy band**: a sample contributes fractional weight to the two
    nearest anchors in log space — useful when N is small and hard
    histograms are too lumpy to read

The first implementation should expose hard bands. Fuzzy weights can be
added later if the displayed histogram is too jagged at small N.

## Tick Behavior

For a selected work item, `tick` should eventually estimate:

- capability prompt tokens
- configured instruction excerpt tokens
- artifact body or local queue item tokens
- selected files/diff/evidence tokens
- reserved output headroom

Then it can decide:

- `fit`: send direct context
- `summarize`: compress input before the harness run
- `retrieve`: use an agentic harness to inspect files lazily
- `split`: defer into multiple work items/ticks
- `reject`: route cannot safely run this work item

The first implementation does not need exact tokenization. Approximate byte
or word counts are enough to avoid obviously bad routes, especially for
gateways with known small windows.

## Self-Tuning Estimates

Each capability should eventually calibrate its own context predictions.
The simplest flywheel has two explicit slots:

- **prediction** — what Rincon expects before the run
- **outcome summary** — what Rincon learned after the run

Every time the outcome summary is updated, Rincon mechanically updates the
next prediction. This keeps calibration transparent: the user can inspect
the prediction, inspect the evidence behind it, and understand why the next
tick chose a route or narrowed scope.

Before a run, Rincon records a prediction:

```text
capability + route + input shape + scope band -> predicted token demand
```

After the run, Rincon records observed facts when available:

- prompt/input tokens
- output tokens
- total tokens
- harness overhead estimate
- truncation/context-overflow signals
- summarization or split decisions
- route/model actually used
- outcome classification

The useful artifact is not a single average. It is a small statistical
summary accumulated over time. Candidate shape:

```go
type TokenDistribution struct {
    Count int
    Min   int
    P50   int
    P90   int
    P95   int
    Max   int
    Mean  float64
}

type ContextCalibration struct {
    Capability string
    Harness    string
    Provider   string
    ModelBand  string
    InputKind  string
    ScopeBand  string
    Prompt     TokenDistribution
    Output     TokenDistribution
    Total      TokenDistribution
}
```

For route selection, Rincon should prefer conservative quantiles over
means. A route that fits the mean but exceeds context at P90 is not a good
unattended default.

Initial storage can be simple:

- per-run prediction and observation in the outcome JSON
- rolling summaries in `.rincon/state.json` or a separate
  `.rincon/calibration.json`
- global/shared defaults later if local data is sparse

Privacy posture matters: store counts and token summaries, not prompt text.
The calibration key should use coarse scope bands and model/provider ids
instead of retaining user content.

### Prediction Slot

The prediction slot should be small and directly useful to routing:

```json
{
  "capability": "triage_issue",
  "route": "pi/openrouter/qwen/qwen3-coder:free",
  "input_kind": "artifact",
  "scope_band": "issue-short",
  "expected_prompt_tokens_p90": 4200,
  "expected_output_tokens_p90": 1200,
  "expected_total_tokens_p90": 5400,
  "context_required": "10k",
  "confidence": "local_observed",
  "sample_count": 7,
  "updated_from": "outcome-summary"
}
```

This slot is allowed to start crude. Early predictions can come from static
defaults or byte/word-count heuristics. As outcome summaries accumulate, the
prediction becomes local and empirical.

### Outcome Summary Slot

The outcome summary slot records what actually happened, without storing
prompt text:

```json
{
  "capability": "triage_issue",
  "route": "pi/openrouter/qwen/qwen3-coder:free",
  "input_kind": "artifact",
  "scope_band": "issue-short",
  "predicted_total_tokens": 5400,
  "observed_prompt_tokens": 3900,
  "observed_output_tokens": 900,
  "observed_total_tokens": 4800,
  "fit": "fit",
  "outcome": "success",
  "context_overflow": false
}
```

If exact token counts are unavailable, the summary can store estimated
counts and mark `measurement = "estimated"`. Harnesses or providers that
return usage data can mark `measurement = "reported"`.

### Mechanical Update

The update step should be boring and deterministic:

1. append or merge the latest outcome summary into the calibration bucket
2. recompute distribution summaries for prompt, output, and total tokens
3. write the next prediction using conservative quantiles
4. preserve the source: `static`, `heuristic`, `local_observed`, or
   `shared_default`

This can run in-process at the end of `tick` or as a later maintenance
command. The important property is that prediction follows outcome summary,
not hidden intuition.

### Small-Sample Bootstrap

The first few runs should use a simple rule rather than pretend Rincon
knows the distribution.

Example:

1. no local samples: predict the prior, e.g. `7`
2. first observed run returns `15`: predict `15` for the next run
3. second observed run returns `194`: now there are two samples, `15` and
   `194`

At that point Rincon can choose a conservative small-sample strategy:

- use `max` until there are enough samples for quantiles
- use a padded max, such as `max * 1.25`, when context failure is costly
- use a broad empirical interval, such as `[min, max]`, and classify route
  confidence as low
- keep central tendency visible, but do not route solely on it

The early rule should bias toward not overflowing context. With two samples,
there is no honest way to know whether the distribution is normal, heavy
tailed, bimodal, or simply under-sampled. Distribution selection can come
later. The first useful behavior is transparent:

```text
prior -> first observation -> small-sample conservative bound -> empirical quantiles
```

Once sample count crosses a threshold, for example 20 local observations,
Rincon can expose P50/P90/P95 summaries and eventually detect shape hints:

- wide spread means keep conservative headroom
- repeated low/high clusters may indicate different scope bands
- outliers may indicate wrong input classification rather than model
  variance

If the data looks bimodal, the first response should not be a fancy
distribution fit. It should usually be to split the calibration bucket by
the missing explanatory variable: input size band, artifact type, harness,
model family, instruction injection, or repo scope.

## State Across Ticks

Do not rely on preserving live model context between ticks.

Durable continuity belongs in:

- `.rincon/state.json`
- outcome files
- forge artifacts/comments
- concise summaries or references produced by Rincon

Harness session continuation can be useful later, but it should be an
optimization with explicit freshness and expiry. It must not be the only
memory the next tick needs.

## Implementation Slices

1. Extend cached `ModelInfo` with context/output/tool/free metadata where
   available.
2. Parse gateway model-list fields for OpenRouter, Vercel, and Groq.
3. Add static context facts for direct high-context providers where useful.
4. Add a route-readiness field: `context_confidence` and
   `effective_context_tokens`.
5. Add a capability estimate function that returns demand bands.
6. Record predicted and observed token demand in outcome metadata.
7. Accumulate per-capability statistical summaries for future predictions.
8. Teach `tick` to reject or degrade routes when a selected item clearly
   exceeds the effective budget.

Keep this out of the critical path for idempotent forge sync. Context
budget matters most once route readiness begins steering `tick`.
