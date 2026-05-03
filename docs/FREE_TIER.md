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

## Free tier providers

### Google Gemini (GOOGLE_API_KEY)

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

| Model | Context | Max Output | Thinking | Notes |
|-------|---------|------------|----------|-------|
| NVIDIA Nemotron 3 Super | 262K | 262K | Yes | #4 Programming |
| Qwen3 Coder 480B | 262K | 262K | No | Coding-specialized |
| OpenAI gpt-oss-120b | 131K | 131K | Yes | Tool use |
| Z.ai GLM 4.5 Air | 131K | 96K | Yes | |
| Meta Llama 3.3 70B | 65K | 4K | No | |
| MiniMax M2.5 | 197K | 8K | Yes | |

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

Not free, but effectively free for Rincon's workload:

| Model | Input $/M | Output $/M | Context | Max Output | Thinking |
|-------|-----------|------------|---------|------------|----------|
| DeepSeek V4 Flash | $0.14 | $0.28 | 1M | 384K | Yes |
| DeepSeek V4 Pro | $0.435 | $0.87 | 1M | 384K | Yes |

Cache hits are $0.028/M input tokens. A typical harness task (a few hundred
tokens in, a few hundred out) costs well under $0.01.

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

- **Google direct**: `gemini-2.5-flash`, `gemini-2.0-flash`, `gemini-2.0-flash-lite`
- **OpenRouter**: `nvidia/nemotron-3-super-120b-a12b:free`, `openai/gpt-oss-120b:free`,
  `qwen/qwen3-coder:free`, `z-ai/glm-4.5-air:free`, `minimax/minimax-m2.5:free`,
  `meta-llama/llama-3.3-70b-instruct:free`, `openrouter/free`
- **Groq**: `groq/compound`, `groq/compound-mini`
- **DeepSeek** (cheap): `deepseek-ai/DeepSeek-V3.2` via HuggingFace, direct API
  `deepseek-chat`/`deepseek-reasoner`

### OpenCode (`opencode run --dangerously-skip-permissions`)

OpenCode supports provider/model selection via `--model` flag or config:

```json
{
  "provider": {
    "google": { "apiKey": "$GOOGLE_API_KEY" },
    "openrouter": { "apiKey": "$OPENROUTER_API_KEY" }
  },
  "agent": {
    "build": { "model": "google/gemini-2.5-flash" }
  }
}
```

Available free: same models as pi when configured with matching providers.

### Gemini CLI (`gemini --yolo --prompt`)

Only supports Google models. Free with `GEMINI_API_KEY` (same as
`GOOGLE_API_KEY`). Requires `api-key` auth type — see [GEMINI.md](GEMINI.md) for
the `rincon enable_gemini` fix.

Available free: `gemini-2.5-flash`, `gemini-2.0-flash`, `gemini-2.0-flash-lite`.

### Claude Code (`claude --print --dangerously-skip-permissions`)

Requires Anthropic API key (paid). No free tier. Works with subscription
credentials but not viable for unattended free-tier usage.

### Codex (`codex exec --ephemeral`)

Requires OpenAI API key (paid). No free tier.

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
| `llm-gemini` | Google | All Gemini free tier models |
| `llm-openrouter` | OpenRouter | All `:free` models |
| `llm-groq` | Groq | Compound, Compound Mini |
| `llm-deepseek` | DeepSeek | Paid but cheap ($0.14/$0.28 per 1M) |

Keys are stored via `llm keys set <provider>` or read from environment variables
(`GOOGLE_API_KEY`, `OPENROUTER_API_KEY`, etc.).

For Rincon, llm is the right choice when a task is text-only and doesn't need
tool execution or file system access: code review, misspelling checks, pattern
matching, classification, summarization. It's lighter and faster than spinning
up a full agent session.

## Recommended setup

The goal: maximize free usage, with cheap fallbacks when free tiers are
exhausted.

### API keys needed

| Key | Cost | Where |
|-----|------|-------|
| `GOOGLE_API_KEY` | Free | [aistudio.google.com](https://aistudio.google.com) |
| `OPENROUTER_API_KEY` | Free | [openrouter.ai](https://openrouter.ai) |
| `GROQ_API_KEY` | Free | [console.groq.com](https://console.groq.com) |
| `DEEPSEEK_API_KEY` | Pay-per-use | [platform.deepseek.com](https://platform.deepseek.com) |

All four are independent. Register for all of them; Rincon uses fallback chains.

### Harness priority

| Priority | Harness | Model | Cost | Best for |
|----------|---------|-------|------|----------|
| 1 | pi or opencode | Gemini 2.5 Flash | Free | General tasks, large context |
| 2 | pi or opencode | Nemotron 3 Super (`:free`) | Free | Coding, reasoning |
| 3 | pi or opencode | groq/compound | Free | Fast short responses |
| 4 | pi or opencode | DeepSeek V4 Flash | ~$0.01/task | Overflow, heavy reasoning |
| 5 | llm | Gemini 2.0 Flash Lite | Free | Simple text analysis |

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
opencode run --dangerously-skip-permissions --model google/gemini-2.5-flash \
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
| Google-only, no setup | **gemini** CLI | Native Google support |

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
