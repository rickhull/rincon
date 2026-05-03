# Pi Coding Agent as a Rincon Harness

## Role

Pi is Rincon's **default agentic harness** as of the Stair 3 Phase 3a
verdict (2026-04-28). The decision is structural, not performance-based:
pi exposes the right knobs to slim itself for whatever shape a Rincon
capability needs, while dirac and Cline (its upstream) cannot. See
`docs/HARNESS_COMPARISON.md` for the side-by-side.

What earned pi the role:

- `--no-tools` for Tier A read-only capabilities when you do not want a
  tool layer at all.
- `--tools <allowlist>` for Tier B navigation (e.g. `read,grep,find,ls`).
- `--system-prompt <text>` and `--append-system-prompt` for full prompt
  control when capability prompts move to that mode.
- `--no-skills`, `--no-extensions`, `--no-context-files` to drop the
  ambient bloat that auto-loads otherwise.
- A genuinely small default system prompt (~1KB; see "Default system
  prompt" below).

### Correction to prior staircase notes

Earlier `docs/planning/STAIRCASE.md` text referred to pi having a
"~32K system prompt" that broke free-tier and small-model routes.
That framing was **wrong as a property of pi itself**. The 32K
figure was pi-with-skills-and-extensions-and-project-context loaded
ambiently. Pi's bare default prompt is ~1KB, controlled by the
flags above. Sideways Stair S1 ("pi prompt slimming or demotion")
is therefore resolved without further work — the slimming is a
flag flip, and demotion is reversed: pi is now promoted.

## Default system prompt

Source: `dist/core/system-prompt.js` in the installed pi package
(`buildSystemPrompt`). The default prompt — with no `--system-prompt`
override, no skills, no extensions, no project context files — is
roughly:

```
You are an expert coding assistant operating inside pi, a coding
agent harness. You help users by reading files, executing commands,
editing code, and writing new files.

Available tools:
- <tool>: <one-line snippet>
  ...

In addition to the tools above, you may have access to other custom
tools depending on the project.

Guidelines:
- Prefer grep/find/ls tools over bash for file exploration (faster,
  respects .gitignore)
- Be concise in your responses
- Show file paths clearly when working with files

Pi documentation (read only when the user asks about pi itself, ...):
- Main documentation: <readme path>
- Additional docs: <docs path>
- Examples: <examples path>
- ... [pi self-help pointers]

Current date: YYYY-MM-DD
Current working directory: /path
```

Sources of growth (each is opt-in or auto-attached unless suppressed):

- `--system-prompt <text>` — replaces the default entirely.
- `--append-system-prompt <text>` — adds (text or file).
- Project context files (e.g. `AGENTS.md`, `CLAUDE.md`) — auto-loaded
  unless `--no-context-files`.
- Skills — auto-discovered unless `--no-skills`.
- Extensions — auto-discovered unless `--no-extensions`.

For Rincon's bounded, single-shot capabilities the right starting
posture is everything-off: `--no-skills --no-extensions
--no-context-files`. Layer back in only what a specific capability
needs.

## Rincon harness variants

Three pi-based harness entries are registered in
`internal/harness/harness.go`:

| Harness | Flags | Shape |
|---|---|---|
| `pi` | `--no-session --print --tools {pi_tools} --model {model} {prompt_file}` | Original; `pi_tools` resolves from capability tool list |
| `pi-ask` | `--no-session --print --no-skills --no-extensions --no-tools --model {model} {prompt_file}` | Tier A read-only; no tool layer |
| `pi-nav` | `--no-session --print --no-skills --no-extensions --tools {pi_tools} --model {model} {prompt_file}` | Tier B navigation; minimal tool set |

`pi-ask` parallels `aider-ask`: input is supplied by Rincon, output is
text, no tools needed. `pi-nav` parallels `aider-nav`: read-only repo
walk, structured output, tool layer is the value-add.

## Installation

```sh
npm install -g @mariozechner/pi-coding-agent
```

Authenticate by exporting an API key:

```sh
export ANTHROPIC_API_KEY=sk-ant-...
# or: export OPENAI_API_KEY=..., GEMINI_API_KEY=..., etc.
```

## Execution Modes

Pi has four execution modes. The relevant ones for Rincon:

### Print mode (headless, single-shot)

```sh
pi --print --no-session "List the current directory and its contents, then stop."
```

Outputs the assistant's final text to stdout, then exits. Piped stdin is merged
into the prompt:

```sh
cat task.md | pi --print --no-session "Complete this task"
```

### JSON mode (structured streaming)

```sh
pi --mode json --no-session "List files"
```

Emits JSONL events to stdout: session header, then agent lifecycle events
(`agent_start`, `turn_start`, `message_update`, `turn_end`, `agent_end`, etc.).
Useful for structured result capture.

### RPC mode (subprocess protocol)

```sh
pi --mode rpc --no-session
```

JSONL-over-stdin/stdout protocol. Send commands (`prompt`, `steer`, `abort`,
`get_state`, etc.), receive responses and streaming events. Designed for
integration from other languages or process-isolated workflows.

See `docs/rpc.md` in the pi-mono repo for the full protocol spec.

### SDK (embedded)

```typescript
import { createAgentSession, SessionManager } from "@mariozechner/pi-coding-agent";

const { session } = await createAgentSession({
  sessionManager: SessionManager.inMemory(),
});
await session.prompt("List files");
```

TypeScript SDK — full programmatic control over agent lifecycle, tools,
settings, and events.

## Key CLI Flags for Bounded Execution

| Flag | Description |
|------|-------------|
| `--print` | Headless mode: print response and exit |
| `--no-session` | Ephemeral: don't persist session to disk |
| `--no-tools` | Disable all tools (read-only, no tool calls) |
| `--no-builtin-tools` | Disable built-in tools, keep extension/custom tools |
| `--tools <list>` | Allowlist specific tools (e.g. `read,bash,grep,find,ls`) |
| `--no-extensions` | Disable extension discovery |
| `--no-skills` | Disable skill discovery |
| `--no-context-files` | Skip AGENTS.md/CLAUDE.md context file loading |
| `--system-prompt <text>` | Replace default system prompt |
| `--append-system-prompt <text>` | Append to system prompt |
| `--provider <name>` | LLM provider (anthropic, openai, gemini, etc.) |
| `--model <pattern>` | Model ID or pattern (supports `provider/id`) |
| `--thinking <level>` | Reasoning level: `off`, `minimal`, `low`, `medium`, `high`, `xhigh` |
| `--mode json` | JSON streaming output |
| `--mode rpc` | RPC subprocess protocol |
| `--session-dir <dir>` | Custom session storage directory |
| `--no-session` | Ephemeral mode (don't save) |

## Tool Control

Built-in tools: `read`, `bash`, `edit`, `write`, `grep`, `find`, `ls`.

```sh
# Read-only (no edits, no writes, no shell)
pi --print --no-session --tools read,grep,find,ls "Review the code"

# Full capabilities (default)
pi --print --no-session "Fix the bug"

# No tools at all (pure Q&A)
pi --print --no-session --no-tools "Explain this concept"
```

## Thinking Levels

Control reasoning depth for models that support it:

| Level | Behavior |
|-------|----------|
| `off` | No thinking, direct response |
| `minimal` | Brief reasoning |
| `low` | Light reasoning |
| `medium` | Balanced (good default) |
| `high` | Deep reasoning for complex tasks |
| `xhigh` | Maximum reasoning (OpenAI codex-max only) |

```sh
pi --print --no-session --thinking high "Debug this complex issue"
```

## Model And Provider Routing

Pi's provider names are Rincon's canonical provider names. The embedded model
catalog harvested by `snorkel inhale` uses pi's names directly (e.g. `google`,
not `gemini`). Where other harnesses use different names, Rincon applies
per-harness slug aliases. The full cross-reference is in
`docs/HARNESS_TUNING.md` §"Provider slug cross-reference".

Pi supports two equivalent CLI shapes:

```sh
pi --provider openrouter --model qwen/qwen3-coder:free
pi --model openrouter/qwen/qwen3-coder:free
```

Rincon uses the second form and passes the qualified `{model}` token. Pi's
task model resolver recognizes the provider prefix, routes to that provider,
and resolves the remaining native model ID under it.

Do not infer task model parsing from `pi --list-models` search behavior.
`--list-models qwen/qwen3-coder:free` matches the native OpenRouter ID,
while `--list-models openrouter/qwen/qwen3-coder:free` may not; that search
path is not the same as task `--model` parsing.

## Settings

Two locations, project overrides global:

| Location | Scope |
|----------|-------|
| `~/.pi/agent/settings.json` | Global |
| `.pi/settings.json` | Project |

Relevant settings for bounded execution:

```json
{
  "compaction": {
    "enabled": true,
    "reserveTokens": 16384,
    "keepRecentTokens": 20000
  },
  "retry": {
    "enabled": true,
    "maxRetries": 3,
    "baseDelayMs": 2000,
    "maxDelayMs": 60000
  }
}
```

Compaction auto-triggers on context overflow. Retry handles transient errors
(503, rate limits) with exponential backoff.

## RPC Protocol Summary

Start with `pi --mode rpc --no-session`. Send JSON commands on stdin, receive
JSON events on stdout.

### Commands

| Command | Purpose |
|---------|---------|
| `prompt` | Send a user message |
| `steer` | Queue mid-stream instruction |
| `follow_up` | Queue post-completion message |
| `abort` | Cancel current operation |
| `get_state` | Query session state |
| `get_messages` | Get conversation history |
| `set_model` | Switch model |
| `set_thinking_level` | Change reasoning level |
| `compact` | Manual context compaction |
| `set_auto_compaction` | Enable/disable auto-compaction |
| `set_auto_retry` | Enable/disable auto-retry |
| `bash` | Execute shell command directly |
| `get_session_stats` | Token usage, cost, context window |

### Events

| Event | When |
|-------|------|
| `agent_start` / `agent_end` | Agent lifecycle |
| `turn_start` / `turn_end` | Per-LLM-call lifecycle |
| `message_start` / `message_update` / `message_end` | Streaming text |
| `tool_execution_start` / `tool_execution_end` | Tool invocations |
| `compaction_start` / `compaction_end` | Context compaction |
| `auto_retry_start` / `auto_retry_end` | Transient error retry |
| `queue_update` | Steering/follow-up queue changes |

### Example: Python client

```python
import subprocess, json

proc = subprocess.Popen(
    ["pi", "--mode", "rpc", "--no-session"],
    stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True
)

proc.stdin.write(json.dumps({"type": "prompt", "message": "List files"}) + "\n")
proc.stdin.flush()

for line in proc.stdout:
    event = json.loads(line)
    if event.get("type") == "message_update":
        delta = event.get("assistantMessageEvent", {})
        if delta.get("type") == "text_delta":
            print(delta["delta"], end="", flush=True)
    if event.get("type") == "agent_end":
        break
```

## Differences from Gemini CLI

- **No auth hang risk.** Pi reads API keys from environment variables. No
  browser-based OAuth flow that could block in headless mode.
- **No `--yolo` needed.** Pi has no permission popups by default. Run in a
  container or sandbox if isolation is required.
- **Richer programmatic control.** RPC mode and SDK provide fine-grained
  control over agent lifecycle, tool allowlisting, streaming events, and
  mid-execution steering.
- **Built-in compaction.** Automatically summarizes context on overflow,
  preventing hard context-window failures.
- **Built-in retry.** Exponential backoff on transient errors (503, rate
  limits), configurable via settings.

## System Prompt Size And Context Pressure

Pi's bare default prompt is ~1KB (see "Default system prompt" above). The
actual prompt sent to the provider is larger because pi injects tool
definitions, date/cwd metadata, and provider-specific framing around the
user message.

### Observed token counts

A trivial prompt (`"Say hello"`) through pi with maximum suppression flags:

```sh
pi --mode json --no-session --no-skills --no-extensions --no-context-files --no-tools \
  --provider groq --model llama-3.3-70b-versatile "Say hello"
```

was rejected by groq free tier with:

> 413 Request too large for model `llama-3.3-70b-versatile` in organization
> `org_...` service tier `on_demand` on tokens per minute (TPM): Limit 12000,
> **Requested 32380**

That is ~32K tokens for a two-word prompt with every suppression flag active.
The same invocation against mistral-small-latest succeeds with reported usage
of ~378 input tokens — suggesting mistral's larger context window absorbs the
prompt without hitting a per-request token limit that groq enforces.

### Possible causes

- Pi's tool definitions (even `--no-tools` may inject a base tool schema or
  reply-format instructions) are larger than documented.
- Provider-specific API framing (OpenAI-style chat template, message envelope)
  adds overhead that varies by provider.
- Groq free tier enforces a strict per-request TPM cap (12K on free,
  measured in tokens-per-minute not context-window size) that is lower than
  the model's actual context window (128K for llama-3.3-70b-versatile). The
  413 error is a rate-limiting error, not a context-window error — but the
  effect is the same: the request is rejected.

### Mitigations to investigate

- `--system-prompt "You are a helpful coding assistant."` — replaces the
  default entirely, potentially reducing the ~32K overhead. Need to measure
  whether this actually changes the token count or whether the overhead is
  elsewhere.
- RPC mode `get_session_stats` or `get_state` — could reveal the actual
  prompt token count before sending, allowing Rincon to reject or slim the
  route before hitting the provider.
- Compare token counts across providers for the same prompt+flags to
  determine whether the 32K is pi's system prompt or provider-side framing.
- Check whether `--thinking off` reduces the system prompt (thinking mode
  may inject additional instructions).

This may be groq-specific (free-tier TPM caps) or it may reflect a general
problem with pi's system prompt size on small-context or rate-limited routes.

## Rincon Integration Notes

For Rincon's bounded harness execution, the recommended invocation pattern is:

```sh
pi --print --no-session --tools read,bash,write,edit < task_prompt.txt
```

For structured result capture and tighter control, RPC mode allows Rincon to
monitor tool calls, enforce timeouts via `abort`, and extract session stats:

```sh
pi --mode rpc --no-session --tools read,bash,write,edit
```
