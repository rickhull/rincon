# Rincon MVP

Status: active planning anchor, aligned with `STAIRCASE.md`.

## Product MVP

> A user can configure one repository, run or schedule Rincon, have it pick one
> piece of work, execute it through an available harness, and sync the result
> back to the configured forge without manual cleanup.

That MVP does not require every capability, every forge, every harness, or
perfect autonomy. It requires one credible unattended loop over a real repo
with honest status and recoverable failures.

## What Exists

- `.rincon.toml` loading and repo discovery
- `rincon init` bootstraps config, outcomes dir, RINCON.md
- built-in harness catalog, token substitution, generic runner
- capability catalog (24 entries across Tier A/B/C) with prompt templates
- Tier A `rincon do` works with `llm` harness
- `triage_issue` and `scan_repo` Tier B shapes exist but mostly untested
- `rincon status` gives readiness summary
- harness route resolution via `internal/route` (single authority)
- provider/model catalog generated from pi (~913 models, 26 services)
- provider/gateway/service split with posture overlay in the catalog
- forge adapters for gh, glab, fj, tea
- token prediction: cost estimation, calibration store, real-usage reporting

## The Gap

The gap is not forge sync mechanics or catalog breadth. The gap is route
viability: we do not yet know which harness x provider x model combinations
actually produce useful results for which capabilities.

The staircase addresses this directly:

- **S2 (current):** annotate resolved routes with service kind and posture so
  outcomes carry the truth about what was used.
- **S3 (next):** run routes against first-class providers and record what
  happens. One known-good route per first-class provider is enough to proceed.
- **S4:** build route policy on top of validated routes, not catalog hope.

## What We Need To Learn

### Route Viability

Run the same capability through multiple harness x provider x model
combinations and compare:

- Did the harness execute successfully? (exit 0, no timeout)
- Did the output make sense? (not empty, not gibberish)
- How fast was it? (duration, tokens/sec)
- How much did it cost? (token count, $/MTok from catalog)
- Did rate limiting or auth errors occur?

The calibration store and outcome JSON schema already capture most of this
data. The gap is running the experiments.

### Priority Order (by posture)

1. **First-class providers** — anthropic, google, openai, openai-codex,
   google-gemini-cli
2. **Broad-access gateways** — openrouter, groq, vercel-ai-gateway
3. **Community providers** — deepseek, mistral, xai, zai, cerebras, etc.
4. **Catalog-only** — visible, not prioritized until a user need appears

### Concrete First Experiments

- `llm` + `google` + `gemini-2.5-flash` (free, overlay-configured)
- `llm` + `deepseek` + `deepseek-v4-flash` (cheap, overlay-configured)
- `llm` + `mistral` + `mistral-large-latest` (free-tier, overlay-configured)
- `llm` + `xai` + `grok-4-latest` (overlay-configured)
- `dirac` + `anthropic` + `claude-sonnet-4-6`
- `dirac` + `openai` + `gpt-4o-mini`

Each against a simple Tier A capability (`review_file` or `spelling_grammar`).

## Basic Unattended Safety

Regardless of the MVP shape, unattended runs need:

- Per-repo run lock (exists)
- Outcome recording (exists)
- Rate-limit detection and retry classification (exists, untested)
- Clean failure when no route is runnable (exists)

The forge sync mechanics (comment dedup, issue markers) are not a priority
until the loop produces results worth syncing.

## Relationship To Staircase

The MVP is the finish line at the top of the staircase. Each stair brings us
closer but does not need to ship a complete product. The staircase is the
path; this doc is the destination.

```text
S2 (annotate routes)  → know what was used
S3 (validate routes)  → know what works
S4 (route policy)     → know what to choose
S5 (outcome state)    → know what happened and what to retry
MVP                   → one working unattended loop
```
