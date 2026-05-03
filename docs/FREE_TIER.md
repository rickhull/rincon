# Free Tier Strategy for Rincon

Rincon runs agents in async delegation mode: tasks run on schedule, the human
reviews outcomes later. This makes patience free — rate limits are a retry, not
a blocker. Free-tier providers become production-viable when you're not in a
hurry.

## Why free tiers work for Rincon

Rincon runs bounded agent tasks on a schedule — daily or hourly wakeups, not
real-time user interaction. This changes the economics fundamentally:

- **Retry is free.** Rate-limited? Rincon waits and retries next cycle. No human
  is blocked.
- **Tasks are small.** Most harness invocations are narrow: review a file, list
  issues, check for patterns. Token counts are modest.
- **Patience pays.** A free tier with 50 requests/day is plenty when you spread
  work across hours and can fall back to another provider.
- **Fallback chains multiply capacity.** With 3 free providers, you get the sum
  of their daily limits — not just one.

The key insight: **Rincon's scheduling model makes free tiers production-viable.**

---

## Free tier providers

### Provider matrix

This is the practical current map for providers Rincon models in its provider
catalog.

| Provider | In Rincon catalog? | Free API tier? | How expansive is it? |
|-------|---|---|---|
| OpenRouter | Yes | Yes | Broadest free catalog. As of 2026-04, `llm openrouter models --free --json` returns 30 free models spanning NVIDIA Nemotron, Tencent Hunyuan 3, Google Gemma 4, OpenAI gpt-oss, Qwen3 Coder, Z.ai GLM 4.5 Air, Poolside Laguna (coding), InclusionAI Ling 2.6, MiniMax M2.5, Llama 3.x, and more. |
| Vercel AI Gateway | No | Yes | Gateway candidate. Official docs say team accounts get $5/month in free AI Gateway credits and all models are available. Public model discovery endpoint requires no auth; request auth uses `AI_GATEWAY_API_KEY`. |
| Google Gemini | Yes | Yes | Broad direct free tier with published limits across text, live, image, TTS, embeddings, and Gemma models. |
| Groq | Yes | Yes | Broad free access to many open-weight models plus Groq systems like `groq/compound` and `groq/compound-mini`. |
| Mistral | Yes | Yes | Direct free Experiment plan exists; this local `MISTRAL_API_KEY` is an Experiment-plan key with no credits attached, so direct Mistral use can rate-limit but should not lose money. |
| Anthropic | Yes | No general free API tier | Paid API with spend/rate tiers. |
| DeepSeek | Yes | No general free API tier | Cheap paid API, but not a standard published free tier. |
| xAI | Yes | No normal free API tier | Paid API with spend-based tiers; occasional credits/promos may exist, but not a broad free inference tier. |
| OpenAI | Yes | No general free API tier | Paid API. |

### Special free-tier features

Not all free tiers are shaped the same. Two providers stand out for Rincon's
use case:

- **OpenRouter** offers `openrouter/free`, a free meta-router that selects from
  currently available free models and filters for needed capabilities such as
  tool use or structured outputs. See "OpenRouter Free Router" below for details.
- **Vercel AI Gateway** offers a unified gateway with monthly free credits.
  The models endpoint (`https://ai-gateway.vercel.sh/v1/models`) is public
  and returns model IDs, context windows, tags, and pricing metadata. The
  canonical request auth variable is `AI_GATEWAY_API_KEY`; `VERCEL_API_KEY`
  may exist as a local shadow/legacy alias but should not be the catalog name.
  Vercel is not yet in Rincon's provider catalog, but is a strong candidate
  for a future gateway route. See `docs/VERCEL.md` for Gateway credit,
  pricing, and DeepSeek route notes.
- **Groq** offers `groq/compound` and `groq/compound-mini`, which are not
  free-model routers but higher-level systems with built-in tools like web
  search and code execution.

No other provider we currently model offers a direct equivalent to
`openrouter/free`:

- Google Gemini has a strong direct free API but no free-model router
- Mistral has a direct free Experiment plan but no router-style free
  abstraction; OpenRouter also hosts separate Mistral `:free` models
- Google Cloud now presents this pricing under Agent Platform / Gemini
  Enterprise Agent Platform. It is a Google Cloud route for Gemini and
  agent runtime work, not the same thing as the Gemini API free-tier smoke
  path, and should be modeled separately if Rincon needs Google
  Cloud-specific auth/routing.
- Anthropic, DeepSeek, xAI, and OpenAI do not publish a comparable free-router
  feature

---

## Provider details and rate limits

### Google Gemini (GEMINI_API_KEY)

Free API key at [aistudio.google.com](https://aistudio.google.com). No credit
card required. All Gemini models have a free tier.

| Model | Context | Max Output | Thinking | Free Limits |
|-------|---------|------------|----------|-------------|
| Gemini 2.5 Flash | 1M | 65K | Yes | 15 RPM, 1.5K RPD |
| Gemini 2.0 Flash | 1M | 8K | No | 15 RPM, 1.5K RPD |
| Gemini 2.0 Flash Lite | 1M | 8K | No | 30 RPM, 1.5K RPD |

Paid pricing for overflow: $0.10/$0.40 per 1M tokens (2.5 Flash Lite), up to
$0.30/$2.50 (2.5 Flash).

### OpenRouter (OPENROUTER_API_KEY)

Free signup at [openrouter.ai](https://openrouter.ai). Models suffixed `:free`
cost $0. Requires an API key but no payment.

#### OpenRouter rate limits

**Account-level daily cap** (applies across all free models combined):
- **No credits purchased:** 50 requests/day total
- **After a one-time $10 credit purchase:** 1,000 requests/day total (you keep this elevated limit even if balance drops to zero)

**Per-model limits** (stacked on top of account cap):
- **200 requests/day** per model
- **20 requests/minute** per model
- Failed requests (429 errors) **still count** against your daily quota

**Key implications:**
- Model-hopping is **explicitly supported** as a valid strategy. Rotating across 10–15 free models can give you 2,000–3,000 theoretical requests/day (bounded by the account-level cap).
- The `openrouter/free` router auto-selects an available free model per request, filtering for required capabilities (tool use, vision, etc.). It trades model control for automatic rotation.
- Free models may be added, removed, or have limits adjusted without notice. Not recommended for production.

### OpenRouter free models

Surveyed 2026-04-28. Highlights (context/output in tokens):

| Model | Context | Max Output | Thinking | Notes |
|-------|---------|------------|----------|-------|
| Tencent Hunyuan 3 Preview | 262K | 262K | — | Largest combined ctx + output |
| NVIDIA Nemotron 3 Super 120B-A12B | 262K | 262K | Yes | Strong reasoning/programming |
| NVIDIA Nemotron 3 Nano Omni 30B-A3B | 256K | 64K | Yes | Multimodal text+image+audio+video |
| InclusionAI Ling 2.6 1T | 262K | 32K | — | 1T MoE, broad capability |
| Qwen3 Coder | 262K | 262K | No | Coding-specialized |
| Google Gemma 4 31B IT | 262K | 32K | — | New Gemma 4 generation |
| Google Gemma 4 26B-A4B IT | 262K | 32K | — | MoE variant |
| OpenAI gpt-oss-120b | 131K | 131K | Yes | Tool use |
| OpenAI gpt-oss-20b | 131K | 8K | Yes | Smaller gpt-oss |
| Z.ai GLM 4.5 Air | 131K | 96K | Yes | |
| Poolside Laguna M.1 | 131K | 8K | Yes | Coding agent (efficient) |
| Poolside Laguna XS.2 | 131K | 8K | Yes | Smallest coding agent |
| MiniMax M2.5 | 197K | 8K | Yes | |
| Meta Llama 3.3 70B Instruct | 65K | — | No | |
| NVIDIA Nemotron Nano 12B v2 VL | 128K | 128K | — | Vision-language |

Full live list: `llm openrouter models --free --json | jq -r '.[].id'`.

### OpenRouter coding models (detailed benchmark table)

> Data sourced April 2026 from OpenRouter collections, BenchLM.ai, Lushbinary, Scale SWE-bench Pro, official model blogs. Tier = estimated capability cluster (S/A/B).

| Model | Model ID | Tier | Context | SWE-bench V | HumanEval | Params (total/active) | Tool use | License | Notes |
|---|---|---|---|---|---|---|---|---|---|
| MiniMax M2.5 | `minimax/minimax-m2.5:free` | S | 197K | **80.2%** | 89.6% | 230B / 10B | ✓ | Proprietary | Highest SWE-bench. Trained in real agentic environments. |
| Qwen3 Coder 480B A35B | `qwen/qwen3-coder:free` | S | 262K | ~66.5% | — | 480B / 35B | ✓ | Apache 2.0 | Purpose-built for agentic coding, repo-level reasoning. Largest free model by params. |
| DeepSeek V3.2 | `deepseek/deepseek-v3:free` | S | 128K | 67.8% | — | 685B / 37B | ✓ | Non-standard | Free via OpenRouter partnership. **Legacy: v3 is EOL on DeepSeek-direct.** Data privacy caveats apply. |
| DeepSeek R1 (0528) | `deepseek/deepseek-r1:free` | A | 164K | ~49% | 90.2% | 671B / 37B | ✓ | MIT | Best free reasoning model. Shows thinking chain. MATH-500 97.3%. |
| NVIDIA Nemotron 3 Super 120B | `nvidia/nemotron-3-super-120b-a12b:free` | A | 262K | 60.5% | — | 120B / 12B | ✓ | NVIDIA Open | Hybrid Mamba-Transformer MoE. 2.2x throughput. MATH-500 97.4. #4 on OpenRouter usage. |
| Google Gemma 4 31B | `google/gemma-4-31b-it:free` | A | 262K | 61.4% | 92.1% | 31B dense | ✓ | Apache 2.0 | Dense model, no MoE. Multimodal. Configurable thinking. Cleanest license. |
| OpenAI GPT-OSS 120B | `openai/gpt-oss-120b:free` | A | 131K | 62.4% | 88.3% | 117B / 5.1B | ✓ | Apache 2.0 | First open-weight from OpenAI. AIME 97.9%. Fine-tunable. |
| Qwen3 Next 80B A3B | `qwen/qwen3-next-80b-a3b-instruct:free` | A | 262K | — | — | 80B / 3B | ✓ | Apache 2.0 | Best Pass@5 among free open models. Only ~3B active params — very fast. |
| Tencent Hy3 Preview | `tencent/hy3-preview:free` | A | 262K | — | — | Unknown MoE | ✓ | Unknown | #13 programming on OpenRouter. Configurable reasoning. |
| inclusionAI Ling-2.6-1T | `inclusionai/ling-2.6-1t:free` | A | 262K | — | — | ~1T flagship | ✓ | Unknown | AIME26 SOTA claimed. #16 programming usage. |
| Google Gemma 4 26B A4B | `google/gemma-4-26b-a4b-it:free` | B | 262K | — | — | 25.2B / 3.8B | ✓ | Apache 2.0 | MoE variant. Near-31B quality. Natural fallback. |
| Z.ai GLM 4.5 Air | `z-ai/glm-4.5-air:free` | B | 131K | — | — | Compact MoE | ✓ | Unknown | Lightweight GLM-4.5 variant. Thinking + non-thinking. |
| inclusionAI Ling-2.6-flash | `inclusionai/ling-2.6-flash:free` | B | 262K | — | — | 104B / 7.4B | ✓ | Unknown | Fast-inference compact MoE. #15 programming usage. |
| Meta Llama 3.3 70B | `meta-llama/llama-3.3-70b-instruct:free` | B | 66K | — | — | 70B dense | ✓ | Llama 3 | Most mature ecosystem. Reliable workhorse. |
| NVIDIA Nemotron 3 Nano 30B A3B | `nvidia/nemotron-3-nano-30b-a3b:free` | B | 256K | — | — | 30B / 3B | ✓ | NVIDIA Open | Large context in small footprint. MMLU-Pro 78.1. |
| OpenAI GPT-OSS 20B | `openai/gpt-oss-20b:free` | B | 131K | — | — | 21B / 3.6B | ✓ | Apache 2.0 | Consumer-GPU target. Fine-tunable. |
| NVIDIA Nemotron Nano 9B V2 | `nvidia/nemotron-nano-9b-v2:free` | B | 128K | — | — | 9B | ✓ | NVIDIA Open | Unified reasoning + non-reasoning. Thinking trace togglable. |
| Google Gemma 3 27B | `google/gemma-3-27b-it:free` | B | 131K | 11.4% | — | 27B dense | ✗ | Apache 2.0 | No tool use. Vision capable. Older than Gemma 4. |

**Top 5 recommendations for OpenRouter coding work:**

1. **MiniMax M2.5** — Highest SWE-bench of any free model (80.2%). Best for autonomous bug fixing, PR resolution, complete loops.
2. **Qwen3 Coder 480B** — Purpose-built for agentic coding. Largest free model. Best for function calling and repo-level reasoning.
3. **DeepSeek V3.2** — Strong all-rounder (67.8% SWE-bench). Data privacy caveats apply.
4. **DeepSeek R1** — Best free reasoning model for algorithm/math-heavy code. Visible chain-of-thought reasoning.
5. **NVIDIA Nemotron 3 Super 120B** — Cleanest option. Frontier-class coding without DeepSeek privacy concerns or MiniMax proprietary licensing.

### Groq (GROQ_API_KEY)

Free signup at [console.groq.com](https://console.groq.com). Ultra-fast
inference (300–1,000 tokens/sec on custom LPU hardware).

#### Groq rate limits

**Per-organization limits** (not per API key):
- Limits are **per model, per organization** — creating additional keys within the same org does not multiply quota

**Standard per-model limits:**
| Dimension | Standard models | Notes |
|---|---|---|
| Requests/minute (RPM) | 30 | One request every ~2 seconds |
| Tokens/minute (TPM) | 6,000 | **The binding constraint** — large context can consume entire minute budget in one call |
| Requests/day (RPD) | 1,000 | Resets daily |

**Per-model exceptions (April 2026):**
| Model | RPM | TPM | RPD |
|---|---|---|---|
| Llama 3.1 8B Instant | 30 | 6,000 | 14,400 |
| Qwen3 32B | 60 | 6,000 | 1,000 |
| Llama 4 Maverick | 30 | 6,000 | 500 |
| Gemma 2 9B | 30 | 15,000 | 14,400 |

**Key implications:**
- Rotating between models gives you separate pools (e.g., 1,000 req/day per model independently).
- The **6,000 TPM cap** is the real bottleneck for coding. Long prompts with large context windows will exhaust per-minute token budget in a single call.
- Speed advantage is genuine: at 300+ t/s, interactive coding loops feel near-instant.
- **No proprietary models.** Groq runs open-weight only — no GPT, Claude, or Gemini.

### Groq coding models (detailed table)

| Model | Groq Model ID | Tier | Context | SWE-bench V | HumanEval | Speed (t/s) | RPM | TPM | RPD | License | Notes |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Kimi K2 | `kimi-k2-instruct` | S | 262K | 76.8% | 99.0% | ~300 | 30 | 6,000 | 1,000 | MIT | Best Pass@1 on SWE-rebench. 1T total / 32B active. Strong agentic coding. |
| Llama 3.3 70B Versatile | `llama-3.3-70b-versatile` | A | 128K | — | — | ~276 | 30 | 6,000 | 1,000 | Llama 3 | Most reliable all-rounder. GPT-4 level. Best quality/speed for general coding. |
| Llama 4 Scout | `llama-4-scout-17b-16e-instruct` | A | 10M | — | — | ~400 | 30 | 6,000 | 1,000 | Llama 4 | 10M context — longest on Groq. MoE (17B active / 109B total). Repo-scale analysis. |
| DeepSeek R1 Distill 70B | `deepseek-r1-distill-llama-70b` | A | 128K | — | 90.2% | ~250 | 30 | 6,000 | 1,000 | MIT | Visible chain-of-thought. Strong math/algorithm coding. |
| Qwen3 32B | `qwen3-32b` | A | 131K | — | — | ~350 | **60** | 6,000 | 1,000 | Apache 2.0 | Double the RPM (60 vs 30). Thinking mode. High-frequency exchanges. |
| Llama 3.1 8B Instant | `llama-3.1-8b-instant` | B | 128K | — | — | **~1,000+** | 30 | 6,000 | **14,400** | Llama 3 | 14.4× more daily requests than 70B. Fastest on Groq. High-volume tasks. |
| DeepSeek R1 Distill Qwen 32B | `deepseek-r1-distill-qwen-32b` | B | 128K | — | — | ~350 | 30 | 6,000 | 1,000 | MIT | Smaller distill. Good reasoning at lower compute. |
| Qwen QwQ 32B | `qwen-qwq-32b` | B | 131K | — | — | ~350 | 30 | 6,000 | 1,000 | Apache 2.0 | Reasoning-focused. Strong on math and problem solving. |
| Mistral Saba 24B | `mistral-saba-24b` | B | 32K | — | — | ~400 | 30 | 6,000 | 1,000 | Apache 2.0 | Efficient mid-size. Good for structured generation. |
| Gemma 2 9B | `gemma2-9b-it` | B | 8K | — | — | ~500 | 30 | **15,000** | 14,400 | Apache 2.0 | 2.5× higher TPM (15K vs 6K). Long-prompt coding. |
| Llama 3.3 70B SpecDec | `llama-3.3-70b-specdec` | B | 8K | — | — | ~400 | 30 | 6,000 | 1,000 | Llama 3 | Speculative decoding. Faster TTFT. Short context limits. |
| Allam 2 7B | `allam-2-7b` | C | 4K | — | — | ~800 | 30 | 6,000 | 1,000 | Apache 2.0 | Arabic-focused. Very small context. Limited utility. |

**Top 5 recommendations for Groq coding work:**

1. **Kimi K2** — Strongest on Groq (76.8% SWE-bench, 99.0% HumanEval). MIT licensed. 262K context.
2. **Llama 3.3 70B Versatile** — Most reliable workhorse. GPT-4 level. Broadest community tooling.
3. **Llama 4 Scout** — Uniquely capable for large codebases. 10M token context window.
4. **DeepSeek R1 Distill 70B** — Best for algorithm/proof-of-correctness thinking. Visible reasoning.
5. **Qwen3 32B** — Most request-efficient. Double RPM (60 vs 30). Good for rapid iteration.

### DeepSeek (DEEPSEEK_API_KEY)

Not free, but effectively free for Rincon's workload. DeepSeek Flash is
cheap enough that dozens of short Rincon smoke iterations can cost only
fractions of a cent to a few cents, depending on prompt size and cache
hits:

| Model | Input $/M | Output $/M | Context | Max Output | Thinking |
|-------|-----------|------------|---------|------------|----------|
| DeepSeek V4 Flash | $0.14 | $0.28 | 1M | 384K | Yes |
| DeepSeek V4 Pro | $0.435 | $0.87 | 1M | 384K | Yes |

Cache hits are $0.028/M input tokens. A typical small harness task costs
well under $0.01. Large agentic harnesses may still send much larger
system prompts, so measure the harness route rather than only the model.

### Z.ai (ZAI_API_KEY)

Z.ai is in the Rincon provider catalog (`zai`) and can be a cheap
subscription/API-key route. In this environment it is used as a Claude
front end with environment-variable overrides and includes a useful free
tier. Treat it as a first-class cheap exploration route when available,
but keep the auth model distinct from Anthropic's own API key and Claude
subscription credentials.

### OpenRouter free router: `openrouter/free`

The special `free` meta-router automatically selects from available free models
meeting your capability requirements.

**How capability filtering works:**
The free router automatically infers required capabilities from your request:
- **Tool use**: triggered by presence of `tools` parameter
- **Vision**: triggered by image attachments in request
- **Structured output**: triggered by `response_format` parameter
- **Reasoning**: triggered by `reasoning_effort` parameter

No explicit capability declaration is needed — the router analyzes your request
shape and filters to models that support what you're asking for. If no free
models match your requirements, the request fails gracefully.

**⚠️ Important caveat — llm-openrouter limitations:**
The `llm` harness with `llm-openrouter` plugin does NOT properly support
the `openrouter/free` meta-router. See `docs/planning/GATEWAY_TRIPLE.md`
for details on why the llm+openrouter combo is cursed. **Use pi instead of
llm for production tasks.**

**When to use the free router:**
The upstream router may choose different backing models over time, so
requested-vs-resolved model truth becomes softer. For Rincon, `openrouter/free`
is a good bounded fallback or manual override when:
- You want automatic rotation across multiple free models
- Consistency of model identity matters less than cost
- You need to test whether your capability works with *any* free model

For production, use explicit models (e.g., `qwen/qwen3-coder:free`) when you
need predictability.

---

## Auth and cost are separate axes

Rincon users commonly have subscription-backed CLIs:

- Claude Code may work through Claude web/subscription credentials. That
  is separate from `ANTHROPIC_API_KEY`, which bills the Anthropic API.
- Codex may work through OpenAI web/subscription credentials. That is
  separate from `OPENAI_API_KEY`, and many Codex users will not have an
  OpenAI API key exported.
- Gemini CLI has both interactive OAuth and API-key modes. Rincon's
  headless path prefers API-key mode, and Gemini Flash has a strong free
  API tier.
- Z.ai can behave like a Claude-style front end while using a provider
  API key and cheap/free subscription allowance.

So "subscription available", "API key exported", "free tier", and
"pay-per-token" should be tracked independently. For dev-testing,
prefer free or cheap routes, but do not avoid all direct API routes:
DeepSeek Flash and Z.ai can be cheap enough for repeated iteration.

---

## Free models by harness

### pi (`pi --print --no-session`)

Pi supports all providers above and has built-in entries for the free OpenRouter
models (`:free` suffix). Config in `~/.pi/agent/settings.json`:

```json
{
  "model": "gemini-2.5-flash",
  "thinkingLevel": "low"
}
```

Available free models via pi:

- **Gemini direct**: `gemini-2.5-flash`, `gemini-2.0-flash`, `gemini-2.0-flash-lite`
- **OpenRouter**: `nvidia/nemotron-3-super-120b-a12b:free`, `openai/gpt-oss-120b:free`,
  `qwen/qwen3-coder:free`, `z-ai/glm-4.5-air:free`, `minimax/minimax-m2.5:free`,
  `meta-llama/llama-3.3-70b-instruct:free`, `openrouter/free`
- **Groq**: `groq/compound`, `groq/compound-mini`
- **DeepSeek** (cheap, paid direct): `deepseek-v4-flash` (heavy default) and
  `deepseek-v4-pro`. These are the entirety of the current DeepSeek-direct
  catalog. Older `deepseek-chat`/`deepseek-reasoner`/`deepseek-v3.x` aliases
  are EOL on the direct API; surviving free-tier appearances of v3.x are
  third-party (OpenRouter, gateway).

### OpenCode (`opencode run --dangerously-skip-permissions`)

OpenCode supports provider/model selection via `--model` flag or config:

```json
{
  "provider": {
    "gemini": { "apiKey": "$GEMINI_API_KEY" },
    "openrouter": { "apiKey": "$OPENROUTER_API_KEY" }
  },
  "agent": {
    "build": { "model": "gemini/gemini-2.5-flash" }
  }
}
```

Available free: same models as pi when configured with matching providers.

### Gemini CLI (`gemini --yolo --prompt`)

Only supports Gemini models. Free with `GEMINI_API_KEY`. Requires `api-key` auth type — see [GEMINI.md](GEMINI.md) for
the `rincon enable_gemini` fix.

Available free: `gemini-2.5-flash`, `gemini-2.0-flash`, `gemini-2.0-flash-lite`.

### Claude Code (`claude --print --dangerously-skip-permissions`)

Uses Claude's own local subscription/web credentials in common setups.
`ANTHROPIC_API_KEY` is a separate paid API route and should not be
treated as equivalent to a Claude Pro subscription. Good for users who
already have Claude subscription auth, but not a free API route.

### Codex (`codex exec --ephemeral`)

Uses Codex/OpenAI local web-style auth in common setups. `OPENAI_API_KEY`
is a separate paid API route and may be absent even when Codex works.
Good for users who already have the subscription-backed CLI, but not a
free API route.

### llm (Simon Willison) — accessory only

```sh
pip install llm
llm install llm-gemini llm-groq
```

[llm](https://github.com/simonw/llm) is a CLI tool and Python library for
interacting with LLMs. It is not an agent harness — no tool execution, no
session state — but it excels at single-turn text-in/text-out tasks and has
features that make it useful for Rincon exploration:

- **Templates**: reusable prompt + model + system prompt combinations (`--save`)
- **Fragments**: compose prompts from files, URLs, or stdin (`-f`)
- **Schemas**: structured JSON output (`--schema`) for parseable results
- **Tools**: Python functions the model can call (`--tool`, `--functions`)
- **SQLite logging**: all prompts/responses logged by default, queryable
- **OpenAI-compatible config**: add any OpenAI-compatible API endpoint

**Use llm for quick testing of providers/models, not for production tasks.**
See `docs/planning/GATEWAY_TRIPLE.md` for why llm + OpenRouter is problematic.

Available free plugins:

| Plugin | Provider | Free models | Notes |
|--------|----------|-------------|-------|
| `llm-gemini` | Gemini | All free tier models | Reliable, recommended |
| `llm-groq` | Groq | Compound, Compound Mini, standard models | Fast, consistent |
| `llm-openrouter` | OpenRouter | All `:free` models | **⚠️ Does NOT support openrouter/free properly; avoid for production** |
| `llm-deepseek` | DeepSeek | Paid but cheap | $0.14/$0.28 per 1M |

Keys are stored via `llm keys set <provider>` or read from environment variables
(`GEMINI_API_KEY`, `OPENROUTER_API_KEY`, etc.).

**What `llm` can and cannot tell us:**

What it tells us reliably:
- which plugins are installed: `llm plugins`
- which provider/model routes are registered: `llm models`
- for OpenRouter specifically, richer model metadata via `llm openrouter models --free --json`

What it does **not** reliably tell us:
- provider-wide daily quotas
- provider-wide RPM/TPM/RPD account limits
- whether a limit is per account, per organization, or per model
- stable benchmark quality rankings across providers

In practice:
- use `llm` to enumerate models and inspect route-level metadata
- use provider docs and curated reference docs for quotas and policy
- treat `llm` as a probe, not the canonical source for free-tier economics

---

## Recommended setup

The goal: maximize free usage, with cheap fallbacks when free tiers are
exhausted.

### API keys needed

Rincon never ships or proxies keys. Each user supplies their own credentials in
their environment; Rincon reads them via the `key_env` field declared in
`internal/provider/providers.config`. Free tiers below cost the user nothing
beyond signup.

| Key | Cost | Where |
|-----|------|-------|
| `GEMINI_API_KEY` | Free | [aistudio.google.com](https://aistudio.google.com) |
| `OPENROUTER_API_KEY` | Free | [openrouter.ai](https://openrouter.ai) |
| `GROQ_API_KEY` | Free | [console.groq.com](https://console.groq.com) |
| `DEEPSEEK_API_KEY` | Pay-per-use | [platform.deepseek.com](https://platform.deepseek.com) |
| `ZAI_API_KEY` | Cheap/free subscription-dependent route | Z.ai account |
| `AI_GATEWAY_API_KEY` | $5/month free credits, then pay-as-you-go | Vercel AI Gateway |

These are independent from subscription-backed Claude/Codex auth. Register
for the API routes you want Rincon to exercise; use subscription-backed
CLIs where their local auth is already available.

### Harness priority

| Priority | Harness | Model | Cost | Best for |
|----------|---------|-------|------|----------|
| 1 | **pi** | Gemini 2.5 Flash | Free | General tasks, large context, autonomous |
| 2 | **pi** | Groq Llama 3.3 | Free | Consistent Tier A text, fast |
| 3 | **pi** | Nemotron 3 Super (`:free`) | Free | Coding, reasoning |
| 4 | **pi** | groq/compound | Free | Fast short responses, tool-using |
| 5 | **pi** | DeepSeek V4 Flash | ~$0.01/task | Overflow, heavy reasoning |
| 6 | **llm** (quick testing only) | Gemini direct or Groq gateway | Free | Simple text analysis, quick testing |

### Fallback strategy

```
task arrives
  → try pi with Google Gemini (free, 1.5K RPD)
  → on rate limit, try pi with Groq (free)
  → on rate limit, try pi with explicit OpenRouter model (free)
  → on rate limit, try pi with DeepSeek V4 Flash (~$0.01/task)
  → all exhausted? retry next cycle
```

Each free tier is independent — you don't lose Google quota by using Groq.
With three free providers, combined capacity is 3K+ requests/day before spending
anything.

### Example tasks and harness selection

Different tasks need different harnesses. Here's how to pick:

**Single-file code review** — pipe to llm for quick testing:

```sh
cat src/auth.go | llm -m gemini-2.0-flash-lite "Review for security issues"
```

**Repo-wide XSS scan** — agent needs tool use to read files:

```sh
pi --no-session --print --model gemini-2.5-flash \
  "Survey this repo for XSS vulnerabilities. Check all template files and user input handlers."
```

**Misspelling check** — simple, fast, llm is sufficient:

```sh
cat src/auth.go | llm -m gemini-2.0-flash-lite "Find misspellings in comments and string literals"
```

**Code duplication detection** — large context, explicit OpenRouter model:

```sh
pi --no-session --print --model openrouter/nvidia/nemotron-3-super-120b-a12b:free \
  -f src/harness.go -f src/runner.go -f src/observer.go \
  "Find duplicated code patterns across these files"
```

**Structured security audit** — with explicit model:

```sh
pi --no-session --print --model gemini-2.5-flash \
  -f src/auth.go "Find all security vulnerabilities. Output as JSON."
```

**Issue triage** — needs `gh` tool access, full agent required:

```sh
pi --no-session --model gemini-2.5-flash \
  "Use gh to list open issues for rickhull/rincon. Categorize them by type."
```

### Task → harness decision guide

| Task needs | Harness | Why |
|-----------|---------|-----|
| Text analysis of piped content | **llm** (quick testing only) | Lightest weight; not for production |
| Structured output (JSON) | **pi** `--mode json` | Native agent support |
| File system access | **pi** | Agents can read/write files |
| Tool execution (`gh`, shell) | **pi** | Agents have tool use |
| Repo-wide search | **pi** | Agents can grep/find |
| Multi-step reasoning | **pi** | Agents chain tool calls |
| Gemini-only, no setup | **gemini** CLI | Native Gemini support |
| **Production task automation** | **pi** (primary harness) | Full control, autonomous, reliable |

---

## Cost estimation

For Rincon's typical workload (10-50 tasks/day, each ~500 input + 500 output
tokens):

| Provider | Daily cost | Notes |
|----------|-----------|-------|
| Google free | $0 | Up to 1.5K requests |
| Groq free | $0 | Rate-limited |
| OpenRouter free (explicit models) | $0 | Up to 1K requests (with $10 credits) |
| DeepSeek V4 Flash overflow | ~$0.05-0.25 | Only when free tiers exhausted |
| **Total** | **~$0** | Free tiers cover typical usage |

Even at peak sustained usage with DeepSeek as sole provider, monthly cost would
be under $10.

---

*Sources: OpenRouter (Apr 2026), Groq (Apr 2026), BenchLM.ai, Lushbinary, Scale SWE-bench Pro, SWE-rebench, MiniMax blog, Qwen blog, NVIDIA model cards, TokenMix, AwesomeAgents.*
