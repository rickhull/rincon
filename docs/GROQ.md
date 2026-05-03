# Groq Provider

API endpoint: `https://api.groq.com/openai/v1`
Auth: `GROQ_API_KEY`
Default model: `llama-3.3-70b-versatile`

## Model catalog

16 models total (2026-04-28). All share 128k context window.

### Text generation (8)

Rincon-relevant models. All `ctx=131072` (128k).

| Model ID | Owner | Max output | Notes |
|----------|-------|-----------|-------|
| `llama-3.3-70b-versatile` | Meta | 32k | Rincon default |
| `llama-3.1-8b-instant` | Meta | 131k | Fastest, full-length output |
| `llama-4-scout-17b-16e-instruct` | Meta | 8k | Scout, MoE 16 experts |
| `qwen/qwen3-32b` | Alibaba | 40k | Qwen3, strong multilingual |
| `openai/gpt-oss-120b` | OpenAI | 65k | Largest model |
| `openai/gpt-oss-20b` | OpenAI | 65k | Mid-size |
| `groq/compound` | Groq | 8k | Groq compound-beta |
| `groq/compound-mini` | Groq | 8k | Smaller compound |

### Audio/speech (4)

| Model ID | Owner | Context | Purpose |
|----------|-------|---------|---------|
| `whisper-large-v3` | OpenAI | 448 | Speech-to-text |
| `whisper-large-v3-turbo` | OpenAI | 448 | Faster STT |
| `canopylabs/orpheus-v1-english` | Canopy Labs | 4k | TTS English |
| `canopylabs/orpheus-arabic-saudi` | Canopy Labs | 4k | TTS Arabic |

### Guard/safety (3)

| Model ID | Owner | Context | Purpose |
|----------|-------|---------|---------|
| `meta-llama/llama-prompt-guard-2-86m` | Meta | 512 | Prompt injection detection |
| `meta-llama/llama-prompt-guard-2-22m` | Meta | 512 | Smaller prompt guard |
| `openai/gpt-oss-safeguard-20b` | OpenAI | 128k | Content safety |

### Not text-gen (1)

| Model ID | Owner | Context | Purpose |
|----------|-------|---------|---------|
| `allam-2-7b` | SDAIA | 4k | Arabic language model |

## API notes

- Follows OpenAI `/v1/models` convention
- All models returned under `data[]` with `id`, `owned_by`, `context_window`,
  `max_completion_tokens`, `active`
- No `tool_use` or `capabilities` field in the response — no way to discover
  tool support from the model list alone
- Rate limited; free tier has lower caps
- No family segment needed in model IDs — direct provider

## Rincon integration

- `QualifyModel("groq", "llama-3.3-70b-versatile")` → `groq/llama-3.3-70b-versatile`
- `llm` harness requires plugin `llm-groq` and `llm groq refresh` before models visible
- `pi` and `opencode` pass the qualified model directly; no plugin dependency
