# OpenRouter Provider

API endpoint: `https://openrouter.ai/api/v1`
Auth: `OPENROUTER_API_KEY`
Default model: `openrouter/free`
Kind: `gateway`

## Model catalog

367 models total (2026-04-28). No auth required for the model list endpoint.

### Model entry fields

```
id, name, description, canonical_slug, hugging_face_id,
context_length, architecture, pricing, top_provider,
supported_parameters, default_parameters, per_request_limits,
knowledge_cutoff, expiration_date, links
```

Key fields for filtering:

| Field | What it tells you |
|---|---|
| `pricing.prompt` / `pricing.completion` | Per-token cost; `"0"` = free, `"-1"` = varies |
| `supported_parameters` | Array including `"tools"`, `"reasoning"`, `"structured_outputs"` etc. |
| `architecture.modality` | `"text->text"`, `"text+image->text"`, etc. |
| `context_length` | Input context window |
| `top_provider.max_completion_tokens` | Max output tokens |
| `expiration_date` | Non-null = deprecated, remove |

### Families

Models are namespaced `family/model` or `family/model:free`.

Top families by count:

```
openai:       64
qwen:         51
google:       29
mistralai:    24
meta-llama:   14
deepseek:     13
z-ai:         13
anthropic:    12
nvidia:       10
x-ai:         10
```

### Routers

OpenRouter provides meta-models that dynamically select from available models:

| Router | Behavior |
|---|---|
| `openrouter/free` | Picks randomly from free-tier models matching request capabilities. Supports tools. |
| `openrouter/pareto-code` | Picks a strong coding model based on `min_coding_score`. No declared parameters. |
| `openrouter/bodybuilder` | Beta router. No declared parameters. |

## Free tier

27 models with `:free` suffix (pricing = `0/0`).

### Free + tools + ctx >= 128k

The Rincon-relevant free models. 13 models:

```
inclusionai/ling-2.6-1t:free              ctx=262144
tencent/hy3-preview:free                  ctx=262144
inclusionai/ling-2.6-flash:free           ctx=262144
google/gemma-4-26b-a4b-it:free            ctx=262144
google/gemma-4-31b-it:free                ctx=262144
nvidia/nemotron-3-super-120b-a12b:free    ctx=262144
qwen/qwen3-next-80b-a3b-instruct:free     ctx=262144
qwen/qwen3-coder:free                     ctx=262000
nvidia/nemotron-3-nano-30b-a3b:free       ctx=256000
minimax/minimax-m2.5:free                 ctx=196608
openai/gpt-oss-120b:free                  ctx=131072
openai/gpt-oss-20b:free                   ctx=131072
z-ai/glm-4.5-air:free                     ctx=131072
```

### Free + no tools but notable

```
google/gemma-3-27b-it:free                ctx=131072  text+image
meta-llama/llama-3.2-3b-instruct:free     ctx=131072  text
nousresearch/hermes-3-llama-3.1-405b:free ctx=131072  text
google/lyria-3-pro-preview                ctx=1048576 text+image+audio
```

Hermes 405B at 131k context with no tool support is still potentially
useful for Tier A (pipe-only) capabilities where tools aren't needed.

## Models without tools

99 models don't declare tool support. Reasons vary:

- **Router/meta-models** — `pareto-code`, `bodybuilder` (no parameters at all)
- **Image/audio generation** — `gpt-5-image`, `lyria-3-pro` (output modalities)
- **Guard/safety** — `llama-guard-4-12b`, `llama-guard-3-8b`
- **Reasoning-focused** — `deepseek-v3.2-speciale` (legacy v3, EOL on
  DeepSeek-direct but still served via OpenRouter), `qwen3.6-35b-a3b`
- **Large context** — `grok-4.20-multi-agent` (2M ctx), `llama-4-maverick` (1M ctx)
- **Small/old** — `gemma-3-4b`, `llama-3.2-3b`

Some are still useful for Rincon Tier A (no tools needed). The tools filter
should be inclusive by default, with a secondary list of no-tools models
worth considering.

## Suggested filters

For `rincon models` command:

1. **Exclude**: `expiration_date != null` (9 deprecated)
2. **Exclude**: `id` starts with `~` (8 aliases/redirects)
3. **Include**: `pricing.prompt` as numeric, accept broad range (not just free)
4. **Include**: `"tools" in supported_parameters` (default on, can disable)
5. **Include**: `context_length >= 131072` (128k minimum)

With all five: 367 → ~200 models. Add free-only: → 13 models.

## Rincon integration

- `QualifyModel("openrouter", "qwen/qwen3-coder:free")` → `openrouter/qwen/qwen3-coder:free`
- `QualifyModel("openrouter", "openrouter/free")` → `openrouter/openrouter/free`
- All harnesses (llm, pi, opencode) receive the same qualified model string
- OpenRouter API model IDs do NOT include the Rincon provider prefix — strip it before API calls
- No plugin or refresh step needed (unlike llm+groq)

## API notes

- No auth required for `GET /api/v1/models`
- Response follows OpenAI convention: `{object: "list", data: [...]}`
- `supported_parameters` is OpenRouter-specific, not part of OpenAI spec
- Pricing in USD per token; negative values mean "varies" or "passthrough"
- Model list changes frequently; don't cache long
