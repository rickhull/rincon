# Services: Provider/Gateway Classification

## Overview

The pi catalog (`models.generated.ts`) provides a flat list of 26 services and
their models. Rincon classifies each service as either a **provider** or a
**gateway** based on model ID addressing conventions.

### Classification rule

A service is a **gateway** if any of its model IDs carry an upstream provider
namespace — a prefix before `/` that identifies a different provider. Otherwise
it's a **provider**.

A gateway may also have first-party models with flat IDs (no upstream prefix).
A provider's model IDs are always flat.

### Expectation enforcement

Rincon maintains a static expectation of each known service's classification.
`snorkel exhale` confirms expectations against the catalog and complains loudly
when they're violated. This catches cases where a provider adds upstream
addressing (becoming a gateway) or a gateway drops it (becoming a provider).

New services from pi that aren't in the expectation list are classified by the
heuristic and reported for review.

## Support Posture

The structural kind (provider or gateway) is separate from support posture.
Posture answers a different question: is this service known, important, and
something Rincon should prioritize?

### Posture levels

| Posture | Meaning |
|---|---|
| `first_class` | Known, important, and worth strong Rincon support |
| `broad_access` | Gateway-oriented access path broadly reachable by ordinary users |
| `community` | Known enough to support well, but not the first integration target |
| `runtime_candidate` | Product/runtime surface worth studying before promotion |
| `catalog_only` | Visible in the pi catalog, but not prioritized until a user need appears |

### CLI usage

Posture is visible in `rincon services`, `rincon providers`, and `rincon gateways`
output. Filter with `posture=VALUE`:

```
rincon services posture=first_class
rincon providers posture=community
rincon gateways posture=broad_access
```

## Pi Catalog Survey

As of the latest `snorkel inhale`: 26 services, 913 models.

### Providers (20 services, 393 models)

| Service | Posture | API | Base URL | Models |
|---|---|---|---|---|
| `amazon-bedrock` | catalog_only | bedrock-converse-stream | `bedrock-runtime.us-east-1.amazonaws.com` | 93 |
| `anthropic` | first_class | anthropic-messages | `api.anthropic.com` | 23 |
| `azure-openai-responses` | catalog_only | azure-openai-responses | (user-configured) | 42 |
| `cerebras` | community | openai-completions | `api.cerebras.ai/v1` | 4 |
| `deepseek` | community | openai-completions | `api.deepseek.com` | 2 |
| `github-copilot` | catalog_only | anthropic-messages | `api.individual.githubcopilot.com` | 26 |
| `google` | first_class | google-generative-ai | `generativelanguage.googleapis.com/v1beta` | 27 |
| `google-antigravity` | catalog_only | google-gemini-cli | `daily-cloudcode-pa.sandbox.googleapis.com` | 9 |
| `google-gemini-cli` | first_class | google-gemini-cli | `cloudcode-pa.googleapis.com` | 7 |
| `google-vertex` | catalog_only | google-vertex | `{location}-aiplatform.googleapis.com` | 13 |
| `kimi-coding` | community | anthropic-messages | `api.kimi.com/coding` | 3 |
| `minimax` | community | anthropic-messages | `api.minimax.io/anthropic` | 2 |
| `minimax-cn` | community | anthropic-messages | `api.minimaxi.com/anthropic` | 2 |
| `mistral` | community | mistral-conversations | `api.mistral.ai` | 26 |
| `openai` | first_class | openai-responses | `api.openai.com/v1` | 42 |
| `openai-codex` | first_class | openai-codex-responses | `chatgpt.com/backend-api` | 10 |
| `opencode` | runtime_candidate | anthropic-messages | `opencode.ai/zen` | 38 |
| `opencode-go` | runtime_candidate | openai-completions | `opencode.ai/zen/go/v1` | 14 |
| `xai` | community | openai-completions | `api.x.ai/v1` | 24 |
| `zai` | community | openai-completions | `api.z.ai/api/coding/paas/v4` | 5 |

### Gateways (6 services, 520 models)

| Service | Posture | API | Base URL | Upstreams | First-party | Total |
|---|---|---|---|---|---|---|
| `cloudflare-workers-ai` | catalog_only | openai-completions | `api.cloudflare.com/.../ai/v1` | `@cf` | 0 | 8 |
| `fireworks` | community | anthropic-messages | `api.fireworks.ai/inference` | `accounts` | 0 | 19 |
| `groq` | broad_access | openai-completions | `api.groq.com/openai/v1` | `meta-llama`, `moonshotai`, `openai`, `qwen` | 8 | 18 |
| `huggingface` | community | openai-completions | `router.huggingface.co/v1` | `MiniMaxAI`, `Qwen`, `XiaomiMiMo`, `deepseek-ai`, `moonshotai`, `zai-org` | 0 | 22 |
| `openrouter` | broad_access | openai-completions | `openrouter.ai/api/v1` | 40 upstream families | 1 (`auto`) | 271 |
| `vercel-ai-gateway` | broad_access | anthropic-messages | `ai-gateway.vercel.sh` | 21 upstream families | 0 | 163 |

### Notes

- **groq** is the only gateway with significant first-party models (8 flat IDs
  including `llama-3.3-70b-versatile`, `deepseek-r1-distill-llama-70b`). The
  remaining 10 models carry upstream addressing.
- **openrouter** has one first-party model (`auto`, the meta-router). The other
  270 are upstream-addressed.
- **cloudflare-workers-ai** uses `@cf/` as its upstream namespace — a platform
  prefix rather than a provider name, but the addressing convention is the same.
- **fireworks** uses `accounts/` as its upstream namespace — an account-scoped
  prefix.

## Rincon Overlay Services

The following services have Rincon overlay entries (hand-maintained configuration
for auth, harness support, default models, etc.):

| Service | Key Env | Default Model | Harnesses |
|---|---|---|---|
| `anthropic` | `ANTHROPIC_API_KEY` | `claude-sonnet-4-6` | dirac, llm, aider |
| `deepseek` | `DEEPSEEK_API_KEY` | `deepseek-v4-flash` | dirac, llm, aider |
| `google` | `GEMINI_API_KEY` | `gemini-2.5-flash` | dirac, llm, aider |
| `mistral` | `MISTRAL_API_KEY` | `mistral-large-latest` | dirac, llm, aider |
| `openai` | `OPENAI_API_KEY` | `gpt-4o-mini` | dirac |
| `xai` | `XAI_API_KEY` | `grok-4-latest` | dirac, llm, aider |
| `zai` | `ZAI_API_KEY` | `glm-4.6` | dirac |

Services not in the overlay are catalog-only: they have model metadata from pi
but no Rincon routing config. See `docs/planning/GATEWAY_PIVOT.md` for plans to
make all catalog services visible by default.
