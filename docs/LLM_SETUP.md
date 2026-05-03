# LLM Setup

This repo uses Simon Willison's `llm` CLI installed as a `uv` tool when doing
provider discovery and development-time probing. It is useful, but should be
treated as an optional tool rather than a hard Rincon runtime dependency.

Provider plugins must be installed into the same tool environment as the `llm`
executable.

## Layout

- `llm` executable: `/home/rwh/.local/bin/llm`
- `uv` tool environment: `~/.local/share/uv/tools/llm`
- Plugin mechanism: Python packages exposing `llm` entry points

In practice, this means `uv tool install llm --with ...` is the authoritative
way to add providers.

## Role In Rincon

`llm` is currently most useful as:

- a provider discovery tool
- a model-list probe
- a lightweight text-only harness

Rincon should stay decoupled from it:

- Rincon owns the provider catalog
- Rincon owns per-harness model-routing rules
- `llm` is optional and especially useful for development, diagnostics, and
  cold-start verification

## Installed Providers

As of April 27, 2026, the tool environment includes:

- `llm-openrouter==0.6`
- `llm-grok==1.4.2`
- `llm-groq==0.9`
- `llm-gemini==0.30`
- `llm-anthropic==0.25`
- `llm-deepseek==0.1.6`
- `llm-mistral==0.15`

`llm-fireworks` was not installed because `FIREWORKS_API_KEY` was not present.

## Required Environment Variables

Set the standard provider API key vars. Rincon automatically bridges
them to the plugin-specific names that each `llm` plugin actually reads:

| Standard var (set this) | llm plugin var (Rincon sets this at exec time) |
|---|---|
| `OPENROUTER_API_KEY` | `OPENROUTER_KEY` |
| `GROQ_API_KEY` | `LLM_GROQ_KEY` |
| `GEMINI_API_KEY` | `LLM_GEMINI_KEY` |
| `ANTHROPIC_API_KEY` | `ANTHROPIC_API_KEY` (no mapping needed) |
| `MISTRAL_API_KEY` | `LLM_MISTRAL_KEY` |
| `DEEPSEEK_API_KEY` | `LLM_DEEPSEEK_KEY` |
| `XAI_API_KEY` | `XAI_API_KEY` (no mapping needed) |

The mapping is defined in `internal/provider.LLMKeyEnvMapping()` and
applied only to the child process env when `hc.Command == "llm"`. Setting
the llm-specific var directly also works and takes precedence.

`llm keys list` shows only keys stored in `llm`'s own key store. The env
var path is preferred for Rincon use.

## Install Or Reinstall Providers

Use this command to rebuild the shared `llm` tool environment with the current
provider set:

```sh
UV_CACHE_DIR=/tmp/uv-cache uv tool install --reinstall llm \
  --with llm-openrouter \
  --with llm-groq \
  --with llm-gemini \
  --with llm-anthropic \
  --with llm-mistral \
  --with llm-deepseek \
  --with llm-grok
```

Add another provider by appending another `--with <package>` argument and
re-running the command.

## Verify Setup

List installed plugins:

```sh
llm plugins
```

List models:

```sh
llm models
```

Useful spot checks:

```sh
llm models | rg '^Grok:'
llm models | rg '^Anthropic Messages:'
llm models | rg '^GeminiPro:'
llm models | rg '^Mistral:'
```

Example direct models observed after installation:

- Grok: `grok-4-latest`
- Anthropic: `anthropic/claude-sonnet-4-6`
- Gemini: `gemini/gemini-1.5-pro-latest`
- Mistral: `mistral/mistral-large-latest`

## OpenRouter Free Router

The default model for OpenRouter is `openrouter/free`. This is a router, not
a specific model — it randomly selects from available free-tier models that
match the request's requirements (vision, tool use, etc.). The underlying
model may change between requests.

Advantages:

- No cost
- No API key spending
- Automatically picks a model with the right capabilities

Limitations:

- Rate limited
- Output quality varies with whatever model is selected
- Intended for testing, not production

When the free router is rate limited, use a direct provider plugin instead
(groq, mistral, etc.) or specify a specific paid OpenRouter model.

## Plugin Model Caches

Some plugins fetch their model list from the provider API and cache it
locally. Groq is the primary example: models are not registered until
`llm groq refresh` has been run at least once. Until then, `llm` will
reject any groq model ID with "Unknown model".

Rincon does not manage this lifecycle. Run the refresh once after
installing a plugin that requires it:

```sh
llm groq refresh
```

Signs that a cache is missing or stale: `llm models` shows no entries
for a provider despite its plugin being installed.

## Operational Notes

- OpenRouter remains useful as the broadest model catalog and free-model router.
- Direct provider plugins are preferable when a provider has its own free tier,
  better latency, or a model not exposed the same way through OpenRouter.
- If a provider does not appear in `llm models`, first confirm the plugin is
  present in `llm plugins`, then confirm the matching API key is exported in the
  shell that launches `llm`, then check whether the plugin requires a refresh
  step.
- Rincon's `llm` reachability checks should be read as optional probe signals,
  not as proof that `llm` is required for every harness route.
