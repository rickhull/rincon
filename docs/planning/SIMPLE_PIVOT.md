# Simple Pivot

Status: planning, replacing the provider/gateway/service/harness model.

## Four Harnesses

Rincon invokes one of four tools, each a self-contained agent that knows its
own model addressing:

| Harness | Reach | Auth |
|---|---|---|
| `claude` | anthropic (possibly bedrock) | `ANTHROPIC_API_KEY` |
| `codex` | openai (possibly azure) | `OPENAI_API_KEY` |
| `gemini` | google (possibly vertex) | `GEMINI_API_KEY` |
| `pi` | all 26 providers | per-provider keys |

First-party providers get their dedicated tool. Everything else goes through
`pi`, which can reach the full catalog natively.

No more `llm`, `dirac`, `aider` as first-class harness targets. Those were
generic harness abstractions requiring per-plugin model translation. The four
tools above are specific products that handle their own model addressing.

## Provider-Slug : Model-String

Every route is `(provider, model)` where:

- `provider` is a slug from pi's catalog: `anthropic`, `google`, `openai`,
  `openrouter`, `deepseek`, `amazon-bedrock`, etc.
- `model` is whatever that provider's API expects: `claude-sonnet-4-6`,
  `deepseek/deepseek-v4-flash`, `us.anthropic.claude-sonnet-4-6-v1`, etc.

```
rincon do provider=anthropic model=claude-sonnet-4-6
rincon do provider=openrouter model=deepseek/deepseek-v4-flash
rincon do provider=amazon-bedrock model=us.anthropic.claude-sonnet-4-6-v1
rincon do provider=groq model=compound
```

No prefix, no qualification, no normalization. The catalog stores the
provider-native model string. Rincon passes it through.

### What this removes

- `gateway` / `service` as distinct concepts. Everything is a provider.
- `Prefix`, `NoModelPrefix`, `QualifyModel`, `NativeModelID`.
- `LLMHints` (plugin, key bridging, refresh, model prefix).
- The overlay `harnesses` field per provider.
- The per-harness model ID translation layer.

### What this keeps

- The 26-provider catalog from pi (models.json).
- Model metadata: context window, cost, capabilities, base URL.
- Posture (first_class, broad_access, community, etc.) for prioritization.
- Auth config per provider (key env, auth style).

### Mapping table

The routing decision is: given a provider, which harness and what auth?

| Provider | Harness | Notes |
|---|---|---|
| anthropic | claude | first-party tool |
| openai | codex | first-party tool |
| openai-codex | codex | same tool, different provider slug |
| google | gemini | first-party tool |
| google-gemini-cli | gemini | same tool, different provider slug |
| * (everything else) | pi | universal reach |

Providers without a dedicated tool go through `pi`. Enterprise providers
(amazon-bedrock, azure-openai-responses, google-vertex) are structurally
visible but require enterprise auth. Community providers (deepseek, mistral,
xai, etc.) are reachable through pi or through gateway providers (openrouter,
groq) via pi.
