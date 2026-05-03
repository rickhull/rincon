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

For the deeper model-by-model catalog, especially OpenRouter and Groq coding
models, see `docs/FREE_TIER_MODELS.md`.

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
  tool use or structured outputs.
- **Vercel AI Gateway** offers a unified gateway with monthly free credits.
  The models endpoint (`https://ai-gateway.vercel.sh/v1/models`) is public
  and returns model IDs, context windows, tags, and pricing metadata. The
  canonical request auth variable is `AI_GATEWAY_API_KEY`; `VERCEL_API_KEY`
  may exist as a local shadow/legacy alias but should not be the catalog name.
  Vercel is not yet in Rincon's provider catalog, but is a strong candidate
  for a future gateway provider. See `docs/VERCEL.md` for Gateway credit,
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

Surveyed 2026-04-28 via `llm openrouter models --free --json`. Highlights:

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

Free limits: 20 RPM. 50 RPD (no credits) or 1K RPD (with $10+ credits
purchased). Promotional models may expire — check the listings periodically.

OpenRouter also offers `openrouter/free`, a meta-router that automatically picks
among available free models.

### Groq (GROQ_API_KEY)

Free signup at [console.groq.com](https://console.groq.com). Ultra-fast
inference (hundreds of tokens/sec).

| Model | Context | Max Output | Thinking |
|-------|---------|------------|----------|
| Compound | 131K | 8K | Yes |
| Compound Mini | 131K | 8K | Yes |

Free tier with per-minute/per-day rate limits. Main advantage is speed; main
limitation is the 8K max output window.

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

### llm (Simon Willison)

```sh
pip install llm
llm install llm-gemini llm-openrouter llm-groq llm-deepseek
```

[llm](https://github.com/simonw/llm) is a CLI tool and Python library for
interacting with LLMs. It is not an agent harness — no tool execution, no
session state — but it excels at single-turn text-in/text-out tasks and has
features that make it a strong fit for Rincon:

- **Templates**: reusable prompt + model + system prompt combinations (`--save`)
- **Fragments**: compose prompts from files, URLs, or stdin (`-f`)
- **Schemas**: structured JSON output (`--schema`) for parseable results
- **Tools**: Python functions the model can call (`--tool`, `--functions`)
- **SQLite logging**: all prompts/responses logged by default, queryable
- **OpenAI-compatible config**: add any OpenAI-compatible API endpoint

```sh
# Piped input — stdin content prepended to prompt
cat src/auth.go | llm -m gemini-2.5-flash "Review for security issues"

# Fragment from file
llm -f src/auth.go -m gemini-2.5-flash "Find misspellings"

# System prompt for consistent task framing
cat file.go | llm -s "You are a security auditor. Report XSS patterns only." \
  -m gemini-2.0-flash-lite

# Schema for structured output
llm --schema 'file path, line_number int, severity, description' \
  -m gemini-2.5-flash -f src/auth.go "Find security issues"

# Template — save once, reuse
llm -s "Review this code for XSS vulnerabilities" --model gemini-2.5-flash \
  --save xss-review
cat src/auth.go | llm -t xss-review
```

Available free plugins:

| Plugin | Provider | Free models |
|--------|----------|-------------|
| `llm-gemini` | Gemini | All Gemini free tier models |
| `llm-openrouter` | OpenRouter | All `:free` models |
| `llm-groq` | Groq | Compound, Compound Mini |
| `llm-deepseek` | DeepSeek | Paid but cheap ($0.14/$0.28 per 1M) |

Keys are stored via `llm keys set <provider>` or read from environment variables
(`GEMINI_API_KEY`, `OPENROUTER_API_KEY`, etc.).

### What `llm` can and cannot tell us

`llm` is useful for provider discovery, but it is not a complete free-tier
catalog by itself.

What it can tell us reliably:

- which plugins are installed: `llm plugins`
- which provider/model routes are registered: `llm models`
- for OpenRouter specifically, richer model metadata via:

```sh
llm openrouter models --free --json
```

That OpenRouter JSON includes fields such as:

- model ID
- context length
- max completion tokens (`top_provider.max_completion_tokens`)
- supported parameters
- zero pricing for `:free` models
- expiration date for promotional free models when OpenRouter exposes one

What it does **not** reliably tell us:

- provider-wide daily quotas
- provider-wide RPM/TPM/RPD account limits
- whether a limit is per account, per organization, or per model
- stable benchmark quality rankings across providers

In practice:

- use `llm` to enumerate models and inspect route-level metadata
- use provider docs and curated reference docs for quotas and policy
- treat `llm` as a probe, not the canonical source for free-tier economics

### `openrouter/free` in `llm`

`llm-openrouter` can route through `openrouter/free` the same way it routes to
named OpenRouter models. This is useful when free-tier continuity matters more
than exact model identity.

The tradeoff is that the upstream router may choose different backing models
over time, so requested-vs-resolved model truth becomes softer. For Rincon,
that makes `openrouter/free` a good bounded fallback or manual override, but
not the universal default for every OpenRouter-backed route.

For Rincon, llm is the right choice when a task is text-only and doesn't need
tool execution or file system access: code review, misspelling checks, pattern
matching, classification, summarization. It's lighter and faster than spinning
up a full agent session.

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
| 1 | pi or opencode | Gemini 2.5 Flash | Free | General tasks, large context |
| 2 | aider-ask or llm | Mistral Large / Groq Llama 3.3 | Free/experiment | Consistent Tier A text routes |
| 3 | pi or opencode | Nemotron 3 Super (`:free`) | Free | Coding, reasoning |
| 4 | pi or opencode | groq/compound | Free | Fast short responses |
| 5 | pi or opencode | DeepSeek V4 Flash | ~$0.01/task | Overflow, heavy reasoning |
| 6 | llm | Gemini 2.0 Flash Lite | Free | Simple text analysis |

### Fallback strategy

```
task arrives
  → try Google Gemini (free, 1.5K RPD)
  → on rate limit, try OpenRouter free (50-1K RPD)
  → on rate limit, try Groq (free)
  → on rate limit, try DeepSeek V4 Flash ($0.01/task)
  → all exhausted? retry next cycle
```

Each free tier is independent — you don't lose Google quota by using OpenRouter.
With three free providers, combined capacity is 3K+ requests/day before spending
anything.

### Example tasks and harness selection

Different tasks need different harnesses. Here's how to pick:

**Single-file code review** — pipe to llm, no agent overhead:

```sh
cat src/auth.go | llm -m gemini-2.0-flash-lite "Review for security issues"
```

**Multi-file pattern survey** — fragment several files into llm:

```sh
llm -f src/auth.go -f src/handler.go -f src/middleware.go \
  -m gemini-2.5-flash "Find XSS vulnerabilities across these files"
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

**Code duplication detection** — large context, OpenRouter free:

```sh
llm -m nvidia/nemotron-3-super-120b-a12b:free \
  -f src/harness.go -f src/runner.go -f src/observer.go \
  "Find duplicated code patterns across these files"
```

**Structured security audit** — schema for parseable output:

```sh
cat src/auth.go | llm -m gemini-2.5-flash \
  --schema 'file path, line_number int, severity, description' \
  "Find all security vulnerabilities"
```

**Issue triage** — needs `gh` tool access, full agent required:

```sh
opencode run --dangerously-skip-permissions --model gemini/gemini-2.5-flash \
  "Use gh to list open issues for rickhull/rincon. Categorize them by type."
```

### Task → harness decision guide

| Task needs | Harness | Why |
|-----------|---------|-----|
| Text analysis of piped content | **llm** | Lightest weight, fastest startup |
| Structured output (JSON) | **llm** `--schema` | Native schema support |
| Reusable prompts | **llm** `--save` templates | Define once, invoke repeatedly |
| File system access | **pi** or **opencode** | Agents can read/write files |
| Tool execution (`gh`, shell) | **pi** or **opencode** | Agents have tool use |
| Repo-wide search | **pi** or **opencode** | Agents can grep/find |
| Multi-step reasoning | **pi** or **opencode** | Agents chain tool calls |
| Gemini-only, no setup | **gemini** CLI | Native Gemini support |

## Cost estimation

For Rincon's typical workload (10-50 tasks/day, each ~500 input + 500 output
tokens):

| Provider | Daily cost | Notes |
|----------|-----------|-------|
| Google free | $0 | Up to 1.5K requests |
| OpenRouter free | $0 | Up to 1K requests (with $10 credits) |
| Groq free | $0 | Rate-limited |
| DeepSeek V4 Flash overflow | ~$0.05-0.25 | Only when free tiers exhausted |
| **Total** | **~$0** | Free tiers cover typical usage |

Even at peak sustained usage with DeepSeek as sole provider, monthly cost would
be under $10.
