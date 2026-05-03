# Model Slug Semantics: The Gateway Triple

A clean breakdown of how Rincon resolves model identifiers across direct
providers, gateways, and shortcuts.

## Root Principle

**`provider/model` is the foundational slug format.** It applies universally:
all providers (direct or gateway) and all harnesses understand this form.

- `provider` = catalog key (e.g., `anthropic`, `openrouter`, `groq`)
- `model` = upstream model ID (e.g., `claude-opus-4-6`, `free`, `llama-3.3-70b-versatile`)

## The Three Cases

### 1. Direct Provider — `model` (optional provider prefix)

Direct providers (`anthropic`, `google`, `gemini`, `openai`, `deepseek`) expose
their own APIs. You can refer to models two ways:

**Bare form** (provider implicit from context):
```
claude-opus-4-6
gemini-2.5-flash
gpt-4o-mini
```

**Qualified form** (explicit provider prefix):
```
anthropic/claude-opus-4-6
google/gemini-2.5-flash
openai/gpt-4o-mini
```

Both resolve to the same upstream API call. The bare form relies on context
(harness config, CLI default, or repo config) to establish which provider is
active. The qualified form is unambiguous.

**Harness behavior:**
Direct harnesses (`claude`, `gemini`, `codex`) expect bare model names.
Rincon harness routing applies `NoModelPrefix=true` so they receive the bare
form even when stored as qualified `provider/model` internally.

---

### 2. Gateway — `provider/model` (explicit family/vendor)

Gateways (`openrouter`, `groq-as-gateway`) multiplex across many upstream
providers and models. The gateway is selected (explicit or implicit from
plugin). You refer to models by their upstream provider/family:

**Qualified form** (always required with gateways):
```
nvidia/nemotron-3-super-120b-a12b:free
qwen/qwen3-coder:free
meta-llama/llama-3.3-70b-instruct:free
kimi-k2-instruct
```

The first part is the upstream model family/vendor (not the gateway name).
The gateway context is established separately (e.g., via `llm-openrouter` plugin).

**Gateway shortcuts:**
Gateways may provide special meta-routers or shortcuts that don't require a
family/vendor prefix:

```
free                    # OpenRouter free model router
openrouter/free         # Rincon's qualified form of the above
compound                # Groq's compound tool-using model
```

When a gateway context is implicit (established by harness choice or plugin),
the shortcut works as-is: `free` or `compound`. When context is not yet
established, use the qualified form: `openrouter/free` or `groq/compound`.

**Harness behavior:**
Gateway harnesses that support provider prefixes (like `llm-openrouter`) expect
the `provider/model` form. Some may support the shortcut form (just `model`)
depending on gateway-specific conventions. Rincon's `NoModelPrefix` setting
handles the transformation.

---

### 3. No Context Selected — `gateway/provider/model` (full triple)

When neither the gateway nor the direct provider is pre-selected, use the full
three-part form to be unambiguous. Rincon can then infer which to use:

```
openrouter/nvidia/nemotron-3-super-120b-a12b:free
openrouter/free
groq/meta-llama/llama-3.3-70b-instruct
anthropic/claude-opus-4-6
google/gemini-2.5-flash
```

Rincon's routing layer parses this, identifies the gateway/provider, and
selects the appropriate harness or routes the request accordingly.

---

## Decision Tree

```
Given a model slug, how does Rincon interpret it?

1. Does the slug contain "/" ?
   ├─ No  → Bare model name
   │        Infer provider from harness config or default
   │
   └─ Yes → Count the "/" separators
            ├─ One "/"  → provider/model form
            │             Infer from context: is it a gateway or direct?
            │             Harness choice or plugin establishes context.
            │
            └─ Two "/"  → gateway/provider/model form
                          Explicit: parse gateway, then provider, then model

2. Resolve the provider key to a Provider struct
   ├─ If Provider.LLM.NoModelPrefix is true (and harness is llm):
   │   Strip provider prefix before invoking harness
   │
   └─ Otherwise:
       Pass provider/model qualified form to harness

3. Invoke harness with resolved model identifier
```

---

## Examples

### Direct Provider: Anthropic

```
# All three are equivalent when anthropic is the active provider context:
claude-opus-4-6
anthropic/claude-opus-4-6

# Explicit context selection:
anthropic/claude-opus-4-6
```

Harness: `claude` (direct)
Invocation: bare model `claude-opus-4-6`

---

### Gateway: OpenRouter Free Router

```
# With llm-openrouter plugin (gateway context implicit):
free

# Rincon internal qualified form:
openrouter/free

# Explicit context selection (no plugin preselection):
openrouter/free

# Explicit provider/family within OpenRouter:
nvidia/nemotron-3-super-120b-a12b:free
qwen/qwen3-coder:free
```

Harness: `llm` with `llm-openrouter` plugin
Invocation: bare shortcut `free` (via `NoModelPrefix` stripping)

---

### Gateway: OpenRouter Named Family

```
# With context (llm-openrouter plugin established):
nvidia/nemotron-3-super-120b-a12b:free

# Explicit selection (no plugin context yet):
openrouter/nvidia/nemotron-3-super-120b-a12b:free
```

Harness: `llm` with `llm-openrouter` plugin
Invocation: qualified `nvidia/nemotron-3-super-120b-a12b:free` (no prefix stripping)

---

### Groq gateway:

```
# Groq first-party gateway model:
llama-3.3-70b-versatile
groq/llama-3.3-70b-versatile

# Groq via OpenRouter gateway:
openrouter/groq/llama-3.3-70b-versatile
```

Harness: `llm` with `llm-groq` or `llm-openrouter` plugin
Invocation: provider/model form or bare model depending on plugin and context

---

## Provider Catalog Conventions

When defining a provider in `providers.overlay` or `catalog.go`:

```toml
# Direct provider: minimal model prefix
google.prefix=google/
google.default_model=gemini-2.5-flash    # or google/gemini-2.5-flash
google.llm.no_model_prefix=true           # llm receives bare model

# Gateway: requires provider/model downstream
openrouter.prefix=openrouter/
openrouter.default_model=openrouter/free # special shortcut
openrouter.llm.no_model_prefix=true       # llm receives bare shortcut
openrouter.llm.plugin=llm-openrouter

# Gateway family explicit:
openrouter.default_model=nvidia/nemotron-3-super-120b-a12b:free
openrouter.llm.no_model_prefix=false      # llm receives qualified provider/model
```

---

## Implications for Harness Routing

1. **Direct harnesses** (`claude`, `gemini`, `codex`): 
   - Accept only bare model names
   - `NoModelPrefix=true` is required
   - Provider context is implicit or from env var

2. **Gateway harnesses** (`llm-openrouter`, `llm-groq`, `dirac`):
   - Accept `provider/model` form (or shortcuts if gateway supports them)
   - `NoModelPrefix=false` (default) preserves the prefix
   - Gateway context is established by plugin choice

3. **Agent harnesses** (`pi`, `opencode`, `aider`):
   - Accept qualified form or full triple
   - Negotiate their own provider/model resolution

---

## Summary Table

| Scenario | Slug Form | Context | Harness | Notes |
|----------|-----------|---------|---------|-------|
| Direct provider explicit | `anthropic/claude-opus-4-6` | implicit | claude | bare form to harness |
| Direct provider implicit | `claude-opus-4-6` | from config | claude | bare form to harness |
| Gateway explicit | `openrouter/nvidia/nemotron-...` | explicit | pi / aider | full triple handled |
| Gateway implicit (plugin) | `nvidia/nemotron-...` | implicit | pi / aider | passed as-is |
| Gateway shortcut | `openrouter/free` or `free` | plugin implicit | pi only | llm-openrouter does NOT support |
| No context | `openrouter/nvidia/nemotron-...` | to-be-inferred | agent (pi) | agent parses triple |

---

## ⚠️ The Cursed Combo: llm + openrouter + free

**Do not use `llm` harness with OpenRouter, especially the free router.**

### Why it's cursed:

1. **llm-openrouter has no capability filtering**: When you use `openrouter/free`,
   the OpenRouter API automatically filters for models matching your request
   capabilities (tool use, reasoning, structured output, etc.). But llm-openrouter
   doesn't expose these capabilities, so the free router returns *any* free model —
   potentially without the features you need.

2. **llm-openrouter lacks parameter control**: Missing support for:
   - `response_format` (JSON schema enforcement)
   - Sampling parameters (`temperature`, `top_p`, etc.)
   - Tool control (`tool_choice`, `parallel_tool_calls`)
   - These are essential for production tasks requiring precise output.

3. **Free tier is overloaded across all harnesses**: OpenRouter's free tier has
   restrictive rate limits (50-1000 req/day depending on credits). Any harness
   on the free tier will hit limits quickly. This is not a llm-specific problem,
   but llm's limited API control makes it worse—you can't tune sampling or request
   specificity to lower token usage.

### What to use instead:

| Use Case | Harness | Provider | Why |
|----------|---------|----------|-----|
| Task automation (primary) | **pi** | Gemini direct or Groq gateway | Full agent, full API control, proven free-tier performance |
| Task automation (secondary) | **pi** | Explicit OpenRouter model (e.g., `qwen/qwen3-coder:free`) | When you need a specific model, specify it directly; avoid the free router |
| Quick model testing | **llm** | Gemini direct or Groq gateway | Lightweight smoke testing; don't use OpenRouter |
| Ad-hoc OpenRouter access | **aider** or **pi** | `openrouter/provider/model` | Full harness support, not lightweight, but correct |

### Recommendation for Rincon:

1. **Primary task harness**: pi with Gemini direct or Groq gateway
2. **Secondary testing**: pi with explicit OpenRouter models when needed
3. **Quick exploration**: llm with Gemini direct or Groq gateway, never OpenRouter
4. **Harness compatibility testing**: Use llm for basic gateway/provider/model validation, not for real tasks
