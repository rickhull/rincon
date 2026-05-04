# Provider Catalog

Providers are the LLM backends that Rincon can route to. Each has a key,
an API base URL, and an environment variable for authentication. The
provider metadata lives in `internal/provider/providers.overlay` (hand-maintained
defaults) and `internal/provider/models.json` (snorkel-generated catalog from
pi). The generated Go catalog is `internal/provider/catalog_generated.go`.

## Provider inventory

### Direct providers

These operate their own models on their own infrastructure.

| Provider | Key | Env var | API style | Notes |
|---|---|---|---|---|
| Anthropic | `anthropic` | `ANTHROPIC_API_KEY` | anthropic-messages | Claude family; also supports OAuth token |
| Cerebras | `cerebras` | `CEREBRAS_API_KEY` | openai-completions | Fast inference on custom silicon; small catalog |
| DeepSeek | `deepseek` | `DEEPSEEK_API_KEY` | openai-completions | Strong reasoning models; very cheap per-token |
| Google | `google` | `GEMINI_API_KEY` | google-generative-ai | Gemini + Gemma; free AI Studio tier for open models |
| Google Vertex | `google-vertex` | `GOOGLE_CLOUD_API_KEY` | google-generative-ai | Same models, GCP billing; enterprise SLAs |
| Groq | `groq` | `GROQ_API_KEY` | openai-completions | LPU inference; extremely fast; free tier available |
| Mistral | `mistral` | `MISTRAL_API_KEY` | openai-completions | API key grants limited free access to full catalog; subscription-like free tier |
| OpenAI | `openai` | `OPENAI_API_KEY` | openai-completions | GPT family; largest ecosystem |
| xAI | `xai` | `XAI_API_KEY` | openai-completions | Grok family |
| ZAI | `zai` | `ZAI_API_KEY` | openai-completions | GLM family |

### Regional providers

Direct providers with China-specific endpoints.

| Provider | Key | Env var | Notes |
|---|---|---|---|
| MiniMax (CN) | `minimax-cn` | `MINIMAX_CN_API_KEY` | CN endpoint for MiniMax models |
| Moonshot (CN) | `moonshotai-cn` | `MOONSHOT_API_KEY` | CN endpoint for Moonshot/Kimi models |

### Gateways and aggregators

These proxy requests to many underlying providers through a single API key.

| Provider | Key | Env var | Notes |
|---|---|---|---|
| OpenRouter | `openrouter` | `OPENROUTER_API_KEY` | 270+ models from all major providers; `:free` suffix models are zero-cost but rate-limited |
| Vercel AI Gateway | `vercel-ai-gateway` | `AI_GATEWAY_API_KEY` | 160+ models; some models genuinely $0 per token; also $5/month credit for paid models |
| Cloudflare AI Gateway | `cloudflare-ai-gateway` | `CLOUDFLARE_API_KEY` | Proxied access to other providers via Cloudflare network |

### Ecosystem providers

Access models through a cloud platform or subscription.

| Provider | Key | Env var | Notes |
|---|---|---|---|
| Amazon Bedrock | `amazon-bedrock` | AWS credentials | 90+ models; Bedrock Converse API; per-request billing |
| Azure OpenAI | `azure-openai-responses` | `AZURE_OPENAI_API_KEY` | OpenAI models via Azure; enterprise compliance |
| GitHub Copilot | `github-copilot` | `COPILOT_GITHUB_TOKEN` / `GH_TOKEN` | Copilot models via GitHub token; subscription, not per-token |
| Cloudflare Workers AI | `cloudflare-workers-ai` | `CLOUDFLARE_API_KEY` | Hosted open models on Workers; serverless billing |
| Fireworks | `fireworks` | `FIREWORKS_API_KEY` | Hosted open models; fast inference; competitive pricing |
| HuggingFace | `huggingface` | `HF_TOKEN` | Serverless inference for open models; some free models |

### Agent gateways

These are agent-specific endpoints rather than raw model APIs.

| Provider | Key | Env var | Notes |
|---|---|---|---|
| OpenAI Codex | `openai-codex` | `OPENAI_API_KEY` | Codex-specific coding agent endpoints |
| OpenCode | `opencode` | `OPENCODE_API_KEY` | Agentic coding gateway; includes some free models |
| OpenCode Go | `opencode-go` | `OPENCODE_API_KEY` | Go-specific opencode variant |

### Coding-specific providers

| Provider | Key | Env var | Notes |
|---|---|---|---|
| Kimi Coding | `kimi-coding` | `KIMI_API_KEY` | Moonshot AI coding-focused models |
| MiniMax | `minimax` | `MINIMAX_API_KEY` | M2.x reasoning models |
| Moonshot AI | `moonshotai` | `MOONSHOT_API_KEY` | Kimi family reasoning models |

## Cheap models

These are the most cost-effective models for Rincon's async capabilities.
Cost is per million tokens (input/output). All prices from catalog metadata.

| Provider | Model | Cost (I/O) | Context / Output | Notes |
|---|---|---|---|---|
| google | gemini-1.5-flash-8b | $0.0375/$0.15 | 1M / 8k | cheapest long-context; older/small |
| openrouter | openai/gpt-oss-120b | $0.039/$0.18 | 131k / 4k | cheap reasoning; output cap is the drawback |
| openrouter | nvidia/nemotron-3-nano-30b-a3b | $0.05/$0.20 | 262k / 228k | reasoning; huge output budget |
| fireworks | accounts/fireworks/models/gpt-oss-20b | $0.05/$0.20 | 131k / 32k | direct provider alternative; smaller model |
| openrouter | qwen/qwen3.5-flash-02-23 | $0.065/$0.26 | 1M / 65k | reasoning + image; DeepSeek-like shape |
| openrouter | qwen/qwen3-235b-a22b-2507 | $0.071/$0.10 | 262k / 16k | strongest price-per-size candidate |
| openrouter | qwen/qwen3-coder-30b-a3b-instruct | $0.07/$0.27 | 160k / 32k | code-focused; worth testing for code tasks |
| openrouter | mistralai/mistral-small-3.2-24b-instruct | $0.075/$0.20 | 128k / 16k | solid cheap generalist |
| openrouter | google/gemma-3-27b-it | $0.08/$0.16 | 131k / 16k | cheap vision-capable open model |
| deepseek | deepseek-v4-flash | $0.14/$0.28 | 1M / 384k | anchor / current ceiling |

## Free models

These models are genuinely $0 per token for API usage. The distinction from
"free trial" or "subscription included" is important: these models charge
nothing per request within their rate limits.

### Google AI Studio (GEMINI_API_KEY)

Google serves its open Gemma models at no cost via AI Studio. These are the
strongest free options -- large context, good quality, no rate-limit
surprises.

| Model | Context | Reasoning | Notes |
|---|---|---|---|
| gemma-4-31b-it | 256k | yes | best free model available; 31B dense |
| gemma-4-26b-a4b-it | 256k | yes | MoE variant; good throughput |
| gemma-3-27b-it | 131k | no | older generation; still solid |

### Groq (GROQ_API_KEY)

Groq offers free-tier access. These compound models are $0 in the catalog
and may be free-tier routing rather than permanently zero-cost.

| Model | Context | Output | Reasoning | Notes |
|---|---|---|---|---|
| groq/compound | 131k | 8k | yes | free-tier router model |
| groq/compound-mini | 131k | 8k | yes | smaller free variant |

### ZAI (ZAI_API_KEY)

ZAI offers GLM-4.6V-Flash as a permanently free model. Confirmed by their
docs: it is listed under the "free models" category on open.bigmodel.cn.

| Model | Context | Reasoning | Vision | Notes |
|---|---|---|---|---|
| glm-4.6v-flash | 128k | yes | yes | free; multimodal; strongest truly free direct-provider model |

### HuggingFace (HF_TOKEN)

| Model | Context | Notes |
|---|---|---|
| zai-org/GLM-4.7-Flash | 200k | free serverless inference; $0 cost |

### Vercel AI Gateway (AI_GATEWAY_API_KEY)

Vercel marks certain models as "free" in their catalog -- these are $0 per
token, not just covered by the monthly credit. Requires a Vercel account but
the free models themselves cost nothing.

| Model | Context | Reasoning | Vision | Notes |
|---|---|---|---|---|
| zai/glm-4.6v-flash | 125k | yes | yes | same free GLM model via Vercel |
| zai/glm-5-turbo | 200k | yes | no | large free model via Vercel |
| zai/glm-5.1 | 200k | yes | no | latest GLM free via Vercel |
| perplexity/sonar | 124k | no | no | search-augmented; free via Vercel but direct access requires Perplexity Pro ($20/mo) |
| perplexity/sonar-pro | 195k | yes | no | reasoning search; same subscription caveat |
| meituan/longcat-flash-chat | 125k | no | no | long-context chat; free via Vercel |

Note: Perplexity Sonar models are "free" on Vercel but accessing them
directly from Perplexity requires a Perplexity Pro subscription. The "free"
designation may reflect Vercel's subsidization rather than Perplexity's
pricing, so treat these as subject to change.

### OpenRouter :free models (OPENROUTER_API_KEY)

OpenRouter marks certain models with a `:free` suffix. These are genuinely
$0 per token but are heavily rate-limited (typically ~20 requests/minute,
low daily token caps). Useful for experimentation and low-volume async tasks.
Quality varies -- these are subsidized by the model owners for visibility.

Most promising for Rincon capabilities:

| Model | Context | Notes |
|---|---|---|
| google/gemma-4-31b-it:free | 262k | same Gemma 4 31B, rate-limited |
| google/gemma-4-26b-a4b-it:free | 262k | same Gemma 4 26B MoE, rate-limited |
| nvidia/nemotron-3-super-120b-a12b:free | 262k | 120B MoE reasoning; strong if within rate limits |
| openai/gpt-oss-120b:free | 131k | 120B reasoning model |
| qwen/qwen3-coder:free | 262k | 480B MoE code specialist |
| meta-llama/llama-3.3-70b-instruct:free | 65k | 70B but only 65k context |
| nvidia/nemotron-3-nano-30b-a3b:free | 256k | smaller but generous context |

Less promising but notable:

| Model | Context | Notes |
|---|---|---|
| minimax/minimax-m2.5:free | 196k | also available on HuggingFace |
| poolside/laguna-m.1:free | 131k | code-focused; newer |
| z-ai/glm-4.5-air:free | 131k | also available direct from ZAI |

### Not included: "free" models that aren't free for API use

Several providers advertise "free" access that actually means something
different from $0 per-token API usage:

- **Mistral** -- API key grants limited free access to the full catalog, but
  this is a promotional tier with opaque limits, not a permanently free
  pricing line. Treat as "free trial" rather than "free model."
- **GitHub Copilot** -- subscription-included, not per-token. Free if you
  already pay for Copilot; otherwise $10-19/month.
- **Vercel AI Gateway** -- some models are genuinely $0 per token (see table
  above). Vercel also offers a separate $5/month credit for paid models.
  The credit activation system has had issues; the free models may work
  without it.
- **Cloudflare Workers AI** -- free tier exists but is billed per
  neuron/second after limits. Not a $0 line item in the pricing table.

### Heuristic for detecting true free models

Not every model with `$0` cost in the catalog is genuinely free for API
use. The following signals help distinguish:

| Signal | Likely free | Likely subscription/trial |
|---|---|---|
| Model ID ends in `:free` (OpenRouter) | yes | -- |
| Cost all zeros *and* hosted by open-model provider (HuggingFace, Google Gemma) | yes | -- |
| Cost all zeros *and* proprietary provider (ZAI GLM-4.6V-Flash, Groq compound) | verify | may be genuinely free or promo tier |
| Provider requires subscription (Copilot, Perplexity) | -- | subscription-included |
| Provider offers monthly credit (Vercel) for *some* models | mixed | credit covers paid models; separate free-$0 models exist |
| "Free" in model name but proprietary | -- | marketing; verify terms |
