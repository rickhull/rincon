# Harness × Service Matrix

Tracking which harnesses work with which services, and what's needed to
bridge them. Services are grouped by posture. Gateways are listed separately
since they route through to upstream providers.

Status legend:
- **works** — probe passed in a real run
- **blocked** — infrastructure issue (missing key, quota, etc.)
- **stale** — plugin installed but model catalog is behind upstream
- **no-plugin** — no llm plugin exists for this service
- **todo** — not yet tested
- **n/a** — service doesn't support this harness and shouldn't

## Direct Providers

| Service | Posture | dirac | llm | aider | Notes |
|---|---|---|---|---|---|
| anthropic | first_class | todo | todo | todo | llm plugin: llm-anthropic |
| google | first_class | todo | blocked | todo | llm plugin: llm-gemini; free-tier quota hit during probe |
| openai | first_class | todo | todo | n/a | llm has built-in openai support (no plugin); key not yet tested |
| openai-codex | first_class | n/a | n/a | n/a | catalog-only for now, no harness routes |
| deepseek | community | todo | stale | todo | llm plugin (llm-deepseek) installed but only knows deepseek-chat/coder/reasoner, not v4-flash |
| mistral | community | todo | works | todo | llm plugin: llm-mistral; confirmed working |
| xai | community | todo | todo | todo | llm plugin: llm-grok; key not yet tested |
| zai | community | todo | no-plugin | n/a | no llm plugin; openai-compatible API but llm can't target it directly |

## Gateways

| Service | Posture | dirac | llm | aider | Notes |
|---|---|---|---|---|---|
| openrouter | broad_access | n/a | works | n/a | llm plugin: llm-openrouter; works for upstream routing |
| groq | broad_access | n/a | todo | n/a | llm plugin: llm-groq; needs `llm groq refresh` before models visible |
| vercel-ai-gateway | broad_access | n/a | n/a | n/a | no llm plugin; API key not available for testing |
| huggingface | community | n/a | n/a | n/a | no llm plugin |
| fireworks | community | n/a | n/a | n/a | llm-fireworks exists but not installed (no key) |
| cloudflare-workers-ai | catalog_only | n/a | n/a | n/a | no llm plugin |

## Known Issues

### llm-deepseek model lag (2026-05-01)

The llm-deepseek plugin (v0.1.6) registers only three models:
`deepseek-chat`, `deepseek-coder`, `deepseek-reasoner`. DeepSeek's actual
catalog includes `deepseek-v4-flash`, `deepseek-v4-pro`, and others that the
plugin doesn't know about. Direct probing via llm requires using a model name
the plugin recognizes. OpenRouter routing (`openrouter/deepseek/deepseek-v4-flash`)
works as a fallback since openrouter's model list is independently maintained.

### llm-groq cache refresh

The groq plugin requires `llm groq refresh` to populate its model cache.
Until that runs, `llm models` shows no groq entries and any groq model ID
is rejected as "Unknown model". This is a one-time setup step, not a
per-session requirement.

### Google free-tier quota

The gemini-2.0-flash-lite probe hit a free-tier rate limit during testing.
The probe itself is correct — the limit is per-account and resets. The
probe correctly surfaces this as a real runtime condition.

### OpenAI built-in llm support

llm has built-in OpenAI support (no plugin needed). Rincon's overlay now
declares `openai.harnesses=dirac,llm` to reflect this. The probe uses the
bare model name `gpt-4o-mini`.

### Zai indirect routing

Zai has no llm plugin. Its API is OpenAI-compatible but llm can't target it
directly. Probing is done through the openrouter gateway:
`openrouter/z-ai/glm-5.1`. Direct llm support would require either a custom
plugin or llm's openai-compatible model registration.

## Harness Notes

### dirac

Rincon's primary harness. All providers with a dirac harness entry are
expected to work through dirac's OpenAI-compatible routing. Provider-specific
aliases are declared in the catalog (e.g. openai → openai-native).

### llm

Simon Willison's `llm` CLI. Requires provider-specific plugins for non-built-in
providers. Key env bridging is handled by `internal/provider.LLMKeyEnvMapping()`.
Some plugins need a refresh step before models become visible.

### aider

Aider's native LLM backend. Only declared for providers with known aider
support. Not yet probed.
