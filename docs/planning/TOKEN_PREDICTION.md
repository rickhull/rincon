# Token Prediction

Status: active planning note.

This document expands the prediction/outcome-summary flywheel from
`CONTEXT_BUDGET.md`.

The goal is not perfect token accounting. The goal is good enough
prediction for `rincon tick` to choose, narrow, split, summarize, or reject
a route before context overflow becomes a failed unattended run.

## Core Shape

Every run can carry two explicit fields:

```text
prediction       what Rincon expects before the run
outcome_summary  what Rincon learned after the run
```

After the outcome summary is written, Rincon mechanically updates the next
prediction. This makes the system transparent:

- the prior is visible
- the observation is visible
- the update rule is visible
- the next prediction is explainable

The fields can live first in outcome JSON. Rolling summaries can later move
to `.rincon/calibration.json` or `.rincon/state.json`.

## Prediction Field

Minimal shape:

```json
{
  "metric": "total_tokens",
  "value": 5400,
  "interval": [3200, 7800],
  "confidence": "local_observed",
  "source": "p90",
  "sample_count": 7
}
```

Possible metrics:

- `prompt_tokens`
- `output_tokens`
- `total_tokens`
- `harness_overhead_tokens`
- `repo_evidence_tokens`

Prediction can start with one number and grow into intervals and
quantiles.

## Outcome Summary Field

Minimal shape:

```json
{
  "metric": "total_tokens",
  "predicted": 5400,
  "observed": 4800,
  "measurement": "reported",
  "fit": "fit",
  "context_overflow": false
}
```

Measurement modes:

| Mode | Meaning |
|---|---|
| `reported` | provider or harness returned usage data |
| `estimated` | Rincon estimated from text bytes/words/tokens |
| `partial` | only prompt or output was observed |
| `missing` | no useful token observation |

Even estimated observations are useful if they are consistently produced.

## Baseline Update Rules

### Last Observation

Rule:

```text
next = latest_observed
```

Good for bootstrapping:

- no samples: prior says `7`
- first run observes `15`
- next prediction becomes `15`

Weakness: volatile. A single outlier can dominate.

### Max So Far

Rule:

```text
next = max(observations)
```

Good for avoiding context overflow in very small samples.

Example:

- prior: `7`
- observations: `15`, `194`
- next prediction: `194`

Weakness: pessimistic if the outlier came from a different hidden scope.

### Padded Max

Rule:

```text
next = max(observations) * safety_factor
```

Good when context overflow is costly and sample count is tiny.

Reasonable initial safety factors:

- `1.10` for stable Tier A text transforms
- `1.25` for artifact triage
- `1.50` for repo/diff evidence packs

Weakness: can reject viable routes too aggressively.

### Empirical Quantile

Rule:

```text
next = p90 or p95 over local observations
```

Good once there are enough samples. A threshold such as 20 observations is
reasonable before exposing quantiles as more than hints.

Weakness: sparse data and changing inputs can make quantiles misleading.

## Bayesian Framing

Bayesian framing is useful because Rincon often starts with a prior and
only a few local observations.

The practical framing:

```text
posterior belief = prior belief updated by observed outcomes
```

The prior can come from:

- capability defaults
- model/provider known context bands
- static prompt size
- input kind and scope band
- shared project defaults
- previous runs in other repos, if ever enabled

The observations come from outcome summaries.

### Simple Bayesian-Like Weighted Prior

Use a prior as pseudo-observations:

```text
next_mean = (prior_mean * prior_weight + sum(observed)) /
            (prior_weight + sample_count)
```

Example:

- prior prediction: `7`
- prior weight: `1`
- first observation: `15`
- posterior mean: `(7*1 + 15) / 2 = 11`

For routing, central tendency is not enough. Pair this with a conservative
bound:

```text
next_bound = max(posterior_mean + margin, max_observed)
```

This preserves the useful prior without ignoring observed spikes.

### Prior As Distribution

Instead of one prior number, Rincon can store a prior distribution summary:

```json
{
  "count": 5,
  "p50": 7000,
  "p90": 12000,
  "p95": 16000
}
```

Local observations are merged with that prior until local data is strong
enough to dominate. This is useful when a capability has shipped defaults
but a new repo has no history.

### Conservative Bayesian Routing

For unattended routing, choose the upper bound, not the posterior mean.

Possible rule:

```text
if samples < 3:
  next = max(prior_p90, max_observed)
elif samples < 20:
  next = max(local_max, prior_p90)
else:
  next = local_p90
```

This is not pure Bayesian inference. It is Bayesian-inspired calibration
with explicit safety bias.

## Distribution Choices

Do not start by fitting named distributions. Token demand is often a
mixture:

- short issue versus long issue
- small file versus generated file
- no `RINCON.md` versus long injected instructions
- direct context versus agentic retrieval
- prompt-only harness versus tool-heavy harness

If observations look bimodal or heavy-tailed, first ask whether the bucket
is too broad.

Better first response:

```text
split bucket by explanatory variable
```

Candidate bucket keys:

- capability
- input kind
- input size band
- artifact type
- harness
- provider/model family
- instruction injection on/off
- repo scope: file, diff, artifact, repo

Only after bucket splits fail should Rincon consider explicit distribution
families.

### Log-Space Summaries

Token demand spans roughly two orders of magnitude across capability
routes. Linear-space statistics (mean, stddev) are heavy-tailed and
misleading at small N. Compute summaries on `log2(tokens)` instead — this
matches the routing band geometry described in
`CONTEXT_BUDGET.md` (10k / 25k / 50k / 100k / 200k are ~uniform in log
space) and gives well-behaved central tendency even with 3-7 samples.

Storage stays raw counts; the log-space transform happens at summary
time. P95 of `log2(tokens)`, exponentiated, is the routing upper bound.

## Recommended Initial Algorithm

Start simple:

1. compute a heuristic prior from capability + input kind + scope band
2. write prediction into outcome metadata before run
3. write observed token summary after run
4. update a local calibration bucket
5. choose next prediction:
   - 0 samples: prior
   - 1 sample: latest observation
   - 2-19 samples: padded max or max(prior_p90, local_max)
   - 20+ samples: local P90/P95, with max and overflow signals visible

This is transparent, stable enough for routing, and easy to replace later.

## Failure Signals

Token prediction should learn from more than successful runs.

Important signals:

- context overflow
- truncation
- harness compaction
- provider rejected prompt as too large
- output cut off
- model downgraded by gateway
- summarization inserted
- route changed after prediction

These should influence confidence even if exact token counts are missing.

## Open Questions

- Should calibration live in `.rincon/state.json` or a separate
  `.rincon/calibration.json`?
- Should shared defaults ever be distributed with Rincon, or should
  calibration remain repo-local?
- What is the minimum sample count before reporting P90/P95 as meaningful?
- Should failed/context-overflow runs count as lower bounds even when exact
  observed tokens are unknown?
- How much prompt/harness overhead can Rincon estimate without provider
  usage data?

## Addendum: Variable-N Scheme

A useful pragmatic scheme is to change the update rule by sample count.

### Phase 1: `N < 5`

Use a max-biased median, or `median-max(T)`, where `T` is the sample set.
The point is to be robust but still conservative:

- if the samples are stable, this behaves like a central tendency
- if one sample is clearly larger, it leans upward instead of ignoring it

This phase is still bootstrap territory. The decision rule should remain
simple and defensive.

### Phase 2: `5 <= N < 15`

Use a broad Gaussian-like center. Do not overclaim normality; use the term
as a working approximation, not a statistical vow.

Practical interpretation:

- center = mean or median
- spread = stddev or MAD-derived spread
- prediction = center plus a conservative margin

This phase gives the model some structure without pretending the data is
already mature.

### Phase 3: `N >= 15`

Choose a distribution or split the bucket.

At this point Rincon can:

- inspect skew, tails, and outliers
- prefer empirical quantiles when the shape is simple
- fit a named distribution only if it is actually helpful
- split the bucket if the data looks mixed

The important bias is still the same: route against an upper bound, not a
bare center.

### Practical Reading

This scheme is a good shorthand for the calibration flywheel:

```text
small N  -> robust conservative summary
mid N    -> broad center with margin
large N  -> empirical shape or explicit distribution
```

It is useful because it prevents premature statistical sophistication while
still giving Rincon a clear path from prior, to early observations, to
shape-aware prediction.
