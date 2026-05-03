# Pi Coding Agent as a Rincon Harness

## Installation

```sh
npm install -g @mariozechner/pi-coding-agent
```

Authenticate by exporting an API key:

```sh
export ANTHROPIC_API_KEY=sk-ant-...
# or: export OPENAI_API_KEY=..., GOOGLE_API_KEY=..., etc.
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
| `--provider <name>` | LLM provider (anthropic, openai, google, etc.) |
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
