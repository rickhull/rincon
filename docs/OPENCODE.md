# OpenCode as a Rincon Harness

## Installation

```sh
npm install -g opencode-ai@latest
# or: brew install anomalyco/tap/opencode
# or: sudo pacman -S opencode
# or: curl -fsSL https://opencode.ai/install | bash
```

Authenticate by exporting an API key or running `opencode providers`:

```sh
export ANTHROPIC_API_KEY=sk-ant-...
# or configure via: opencode providers
```

## Execution Modes

### Interactive (TUI)

```sh
opencode
```

Full terminal UI with editor, chat history, agents, and built-in commands.

### Run (headless, single-shot)

```sh
opencode run "List the current directory and its contents, then stop."
```

Outputs formatted text to stdout. Piped stdin is appended to the message:

```sh
cat task.md | opencode run "Complete this task"
```

### JSON mode

```sh
opencode run --format json "List files"
```

Emits JSONL events to stdout with `type`, `timestamp`, `sessionID`, and event
data. Event types: `text`, `tool_use`, `step_start`, `step_finish`,
`reasoning`, `error`.

### Serve (headless server)

```sh
opencode serve
```

Starts a headless HTTP server. Connect with `opencode run --attach
http://localhost:4096` or the SDK. Secured with `OPENCODE_SERVER_PASSWORD`.

### ACP (Agent Client Protocol)

```sh
opencode acp
```

Starts an ACP server for tool integration.

## Key CLI Flags for Bounded Execution

### `opencode run` flags

| Flag | Description |
|------|-------------|
| `--format json` | JSON streaming output |
| `--dangerously-skip-permissions` | Auto-approve all permissions (like `--yolo`) |
| `--model <provider/model>` | Model selection (e.g. `anthropic/claude-sonnet-4-20250514`) |
| `--agent <name>` | Agent to use (`build`, `plan`, etc.) |
| `--variant <level>` | Reasoning effort (provider-specific: `high`, `max`, `minimal`) |
| `--command <name>` | Run a named command instead of free-form prompt |
| `--file <path>` | Attach file(s) to the message |
| `--title <text>` | Session title |
| `--continue` | Continue last session |
| `--session <id>` | Resume specific session |
| `--fork` | Fork session before continuing |
| `--attach <url>` | Attach to running server |
| `--dir <path>` | Working directory |
| `--thinking` | Show thinking blocks in output |
| `--share` | Share session publicly |

### Global flags

| Flag | Description |
|------|-------------|
| `--pure` | Run without external plugins |
| `--print-logs` | Print logs to stderr |
| `--log-level <level>` | `DEBUG`, `INFO`, `WARN`, `ERROR` |

## Permission Control

OpenCode has a permission system that prompts for approval of tool calls. For
headless execution:

- **`--dangerously-skip-permissions`**: Auto-approves any permission not
  explicitly denied. Required for unattended harness runs.
- Without this flag, permissions that would normally prompt are **auto-rejected**
  in `run` mode (questions, plan mode entry/exit are denied by default).

## Built-in Agents

| Agent | Description |
|-------|-------------|
| `build` | Default full-access agent for development |
| `plan` | Read-only agent for analysis and exploration |
| `general` | Subagent for complex searches and multistep tasks |

```sh
opencode run --agent plan --format json "Analyze the codebase structure"
opencode run --agent build "Fix the failing tests"
```

## Model and Provider Selection

Provider slug mapping for opencode (canonical pi name → opencode display name):

| Canonical (pi) | OpenCode display | Env var |
|---|---|---|
| `anthropic` | `Anthropic` | `ANTHROPIC_API_KEY` |
| `google` | `Google` | `GEMINI_API_KEY` |
| `groq` | `Groq` | `GROQ_API_KEY` |
| `openrouter` | `OpenRouter` | `OPENROUTER_API_KEY` |
| `mistral` | `Mistral` | `MISTRAL_API_KEY` |
| `deepseek` | `DeepSeek` | `DEEPSEEK_API_KEY` |
| `xai` | `xAI` | `XAI_API_KEY` |
| `vercel-ai-gateway` | `Vercel AI Gateway` | `AI_GATEWAY_API_KEY` |

OpenCode uses `--model` in `provider/model` form where the provider prefix
matches the canonical pi name. No slug aliases are needed for opencode — the
model prefix aligns with Rincon's canonical naming.

```sh
# Specify provider/model
opencode run --model anthropic/claude-sonnet-4-20250514 "Hello"
opencode run --model openai/gpt-4o "Hello"

# Reasoning effort via variant
opencode run --variant high "Debug this complex issue"
```

OpenCode expects `--model` in `provider/model` form. For OpenRouter this
means the provider prefix is part of the CLI model ID:

```sh
opencode run --model openrouter/qwen/qwen3-coder:free "Hello"
opencode run --model openrouter/openrouter/free "Hello"
```

Rincon therefore passes the qualified `{model}` token to `opencode`, not
the Dirac-style split `{provider_slug}` / `{provider_model}` pair.

## Configuration

Config files in order of precedence (later overrides earlier):

1. `~/.config/opencode/opencode.json` — global
2. `./opencode.json` or `./opencode.jsonc` — project-local

Example `opencode.json`:

```json
{
  "provider": {
    "anthropic": {
      "apiKey": "$ANTHROPIC_API_KEY"
    }
  },
  "agent": {
    "build": {
      "model": "anthropic/claude-sonnet-4-20250514"
    },
    "plan": {
      "model": "anthropic/claude-sonnet-4-20250514"
    }
  },
  "permission": {
    "ruleset": [
      { "permission": "bash", "pattern": "*", "action": "allow" },
      { "permission": "edit", "pattern": "*", "action": "allow" },
      { "permission": "write", "pattern": "*", "action": "allow" }
    ]
  }
}
```

## Differences from Gemini CLI

- **No auth hang risk.** API keys via environment variables or `opencode
  providers` setup. No browser-based OAuth required for headless mode.
- **Permission system.** `--dangerously-skip-permissions` for unattended runs;
  without it, tool permissions are auto-rejected (never hangs).
- **JSON streaming.** `--format json` provides structured JSONL output for
  programmatic consumption.
- **Agent selection.** Built-in `build` and `plan` agents with different tool
  access levels.
- **Client/server architecture.** Can run as a persistent server (`opencode
  serve`) and attach from remote clients.
- **Plugin system.** Extensible via `--pure` to disable, or `opencode plugin`
  to manage.

## Rincon Integration Notes

For Rincon's bounded harness execution, the recommended invocation pattern is:

```sh
opencode run --dangerously-skip-permissions "List the current directory and its contents, then stop."
```

For structured result capture:

```sh
opencode run --dangerously-skip-permissions --format json "Complete this task"
```

With task prompt from stdin:

```sh
cat task_prompt.txt | opencode run --dangerously-skip-permissions "Complete this task"
```
