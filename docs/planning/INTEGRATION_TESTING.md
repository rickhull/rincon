# Integration Testing Strategy

Status: planning recommendation for Stair S3.

## The Problem

Rincon has a catalog of 26 services, 913 models, and 7 overlay-configured
providers, but has exercised almost none of them at runtime. The MVP depends
on knowing which routes work, and we can't learn that without hitting real
APIs. But hitting APIs costs money or consumes free-tier quota.

The goal: a sustainable test pattern that validates routes without burning
through credits or free-tier limits.

## Cost Landscape

Three tiers of provider by cost per probe:

| Tier | Providers | Cost per ~500-token probe | Daily free budget |
|---|---|---|---|
| **Free** | Google Gemini, Groq, Mistral, OpenRouter (free models) | $0 | 1.5K–3K+ requests combined |
| **Near-free** | DeepSeek ($0.14/$0.28 per MTok), Z.ai | <$0.001 per probe | Effectively unlimited for testing |
| **Paid** | Anthropic, OpenAI, xAI | $0.003–$0.01 per probe | No free tier; use sparingly |

A single probe is a ~250-token prompt + ~250-token completion. At those sizes,
even paid providers cost well under a cent. The real risk is not cost — it's
consuming free-tier daily quota that production Rincon ticks also need.

## Recommended Pattern: Tiered Probe Cadence

### Tier 1: Smoke (every run, ~5 probes, $0)

One request per free provider to confirm the route is alive. This is the
`llm` or `pi` equivalent of a health check — not a full capability run.

```
google + gemini-2.0-flash-lite     → 1 probe (free)
groq  + llama-3.1-8b-instant       → 1 probe (free)
mistral + mistral-large-latest     → 1 probe (free)
openrouter + meta-llama/llama-3.3-70b-instruct:free → 1 probe (free)
```

Total: 4 free probes. Under 1% of any provider's daily free budget. Can run
every build without concern.

### Tier 2: Validation (daily or on-demand, ~10 probes, <$0.01)

One request per first-class and broad-access service, using the provider's
default model through the harness Rincon would actually route through.

```
first_class:
  anthropic + claude-sonnet-4-6 via dirac   → ~$0.005
  google + gemini-2.5-flash via llm         → free
  openai + gpt-4o-mini via dirac            → ~$0.001
  openai-codex via dirac (if key available) → ~$0.001

broad_access:
  openrouter + explicit free model via llm  → free
  groq + compound via llm                   → free
  vercel-ai-gateway (if key available)      → free credits

community (sample):
  deepseek + deepseek-v4-flash via llm      → ~$0.0003
  mistral + mistral-large-latest via llm    → free
  xai + grok-4-latest via dirac             → ~$0.001
```

Total: ~$0.01/day. This is sustainable indefinitely.

### Tier 3: Capability (weekly or on-demand, ~20 probes, ~$0.05–0.10)

Run an actual `rincon do` capability through validated routes. This is the
S3 playtesting stair — not just "does the API respond" but "does the output
make sense."

Pick one Tier A capability (`review_file` or `spelling_grammar`) and run it
through each first-class and broad-access route. Record outcomes in the
calibration store.

```
rincon do capability=spelling_grammar provider=google model=gemini-2.5-flash
rincon do capability=spelling_grammar provider=anthropic model=claude-sonnet-4-6
rincon do capability=spelling_grammar provider=openai model=gpt-4o-mini
rincon do capability=spelling_grammar provider=deepseek model=deepseek-v4-flash
rincon do capability=spelling_grammar provider=mistral model=mistral-large-latest
rincon do capability=spelling_grammar provider=xai model=grok-4-latest
```

Total: ~$0.05–0.10 per weekly run. Well within normal development budgets.

## Implementation

### Test structure

Add a `//go:build provider` build tag for tests that hit real provider APIs.
This keeps them separate from `//go:build integration` (which hits local
network/forge endpoints).

```
test.just:
  provider:
    go test -tags=provider -count=1 ./internal/provider/ ...
```

### Probe function

A minimal probe sends a short prompt ("Say hello in one word.") through the
configured harness and checks for a non-empty response with exit 0. It records:

- provider key, model, harness
- exit code
- wall-clock duration
- token count (when the harness reports it)
- success/failure class

This is not a full `rincon do` invocation. It's a direct harness call with a
trivial prompt. Fast, cheap, deterministic enough for CI.

### Quota awareness

Tests that hit free-tier providers should:

- Run sequentially within a provider (avoid bursting against RPM limits)
- Use the cheapest/lightest model for each provider (flash-lite, 8b, etc.)
- Not run on every commit — run on a cadence or manually via `just test::provider`

Paid-provider tests should be opt-in only. If `ANTHROPIC_API_KEY` is set and
the user runs `just test::provider`, it hits Anthropic. If the key is absent,
the test skips. No surprises.

### What to record

Each probe result should be persisted somewhere that survives the test run.
Options:

1. **Calibration store** (`.rincon/calibration.json`) — already exists, already
   records provider/harness/token data. A probe is just a small calibration
   sample.
2. **A simple test output file** (`internal/provider/testresults.json`) —
   lighter weight, not mixed with real workload data.

Recommendation: use the calibration store. It already has the right shape, and
mixing test probes with real workload samples is fine — the probe's token count
and cost are real data points.

## Build Tag Strategy

| Tag | What it hits | When to run |
|---|---|---|
| (none) | Unit tests, no network | Every commit |
| `integration` | Local network, forge reachability | CI or manual |
| `provider` | Real provider APIs, costs tokens | Manual / scheduled |

The `provider` tag is the new one. Tests behind it must:

- Check for the required API key env var, skip if absent
- Use the cheapest available model for the provider
- Assert non-empty response and exit 0, nothing more
- Run sequentially within a provider (no parallelism against the same API key)

## Summary

| Tier | When | Probes | Cost | What it proves |
|---|---|---|---|---|
| Smoke | Every manual test run | 4 | $0 | Free routes are alive |
| Validation | Daily / before releases | 10 | <$0.01 | Each service route works |
| Capability | Weekly / S3 playtesting | 20 | ~$0.05–0.10 | Routes produce useful output |

Monthly burn: ~$1–3 for daily validation + weekly capability runs. Free-tier
consumption: under 10% of any provider's daily budget. This is sustainable
indefinitely.
