# Token Usage And Cost Reporting

What's available from each harness and provider for capturing real token
counts and dollar cost, and where Rincon currently stops short.

Companion to `planning/TOKEN_PREDICTION.md` and
`planning/CONTEXT_BUDGET.md`. Those describe the calibration flywheel;
this file describes which inputs the flywheel can rely on today.

## Status

Rincon currently estimates `outcome_summary.observed` from
`(prompt_bytes + stdout_bytes) / 4` and marks `measurement: estimated`.
Every harness in the catalog has a real-usage path; none of them are
wired in yet. Replacing the estimate is one harness at a time.

## Providers

All major providers return `usage` in chat-completion responses, so the
moment a harness passes the upstream usage object through, Rincon can
record reported numbers.

| Provider | Token fields | Cost in response | Notes |
|---|---|---|---|
| OpenAI / Groq / xAI / DeepSeek / Mistral | `prompt_tokens`, `completion_tokens`, `total_tokens` | no | Groq also returns tokens-per-second |
| Anthropic | `input_tokens`, `output_tokens` | no | different field names; harnesses normalize |
| Gemini | `usageMetadata.promptTokenCount`, `candidatesTokenCount` | no | distinct envelope shape |
| OpenRouter (gateway) | passthrough from upstream | yes (`prompt_cost`, `completion_cost`) | free routes return real token counts with cost = 0 |
| Vercel (gateway) | passthrough | unverified | |

Streaming responses on OpenAI-style APIs require
`stream_options: {include_usage: true}` to get a final usage frame; pi
tracks this per-provider via a `supportsStreamUsage` flag. Free-tier
routes are not a special case for token counts — only for cost, which is
correctly zero.

Pricing metadata: only OpenRouter publishes per-model `pricing.prompt` /
`pricing.completion` in its `/models` response. Rincon already captures
this in `provider.ModelInfo.PromptUSDPerMTok` /
`OutputUSDPerMTok`. Other providers require static catalog data if cost
estimation is wanted before a run.

## Harnesses

Priority order is roughly the inverse of implementation cost — pi is
both primary and cheapest to wire.

### pi (primary)

- Best path: invoke with `--mode json`. Every `AssistantMessage` event
  on stdout carries `usage{input, output, cacheRead, cacheWrite,
  totalTokens, cost{input, output, cacheRead, cacheWrite, total}}`.
- Sidecar fallback: `~/.pi/agent/sessions/<encoded-cwd>/<ts>_<uuid>.jsonl`
  contains the same events even outside JSON mode.
- Cost is computed client-side by pi from its own model registry, not
  from the provider response. On free-tier routes cost is 0 — correct
  but not derived from upstream.
- Implementation cost: **low**. One harness-config change plus a JSONL
  scanner that sums usage across all assistant messages.

### llm

- Best path: pass `--usage`. Prints `Token usage: N sent, N received` to
  **stderr** after the response.
- Persistent log: every prompt is recorded to
  `~/.config/io.datasette.llm/logs.db` (SQLite). Columns include
  `input_tokens`, `output_tokens`, `token_details`. Retrievable via
  `llm logs list --usage --json`.
- Numbers come from the underlying plugin's `response.set_usage()`, so
  they reflect real API values when the provider returns usage.
- No cost field in the schema.
- Implementation cost: **low**. One arg change plus a stderr regex.

### aider

- Best path: scan stdout for `Tokens: N sent[, N cache write][, N cache hit], N received. Cost: $X message, $Y session.`
- This line is also appended to `.aider.chat.history.md` in the working
  directory — usable as a sidecar fallback.
- Source: `completion.usage` from the provider response when available,
  with a tiktoken fallback for providers that don't return usage.
- No `--json` output mode.
- Implementation cost: **medium**. Stdout regex, fragile to future
  format changes.

### opencode

- Token data lives in SQLite at
  `$XDG_DATA_HOME/opencode/opencode.db` (typically
  `~/.local/share/opencode/opencode.db`). The `message` table carries
  `tokens{input, output, reasoning, cache{read, write}}` and `cost`.
- The `run` subcommand emits no usage to stdout/stderr — the database
  is the only path.
- Reading the DB after the subprocess exits requires knowing the
  session ID, which Rincon does not currently capture.
- Implementation cost: **medium**.

### dirac

- Sidelined. Has token fields internally but no clean CLI surface for
  Rincon to consume. Not worth wiring.

### claude / codex / gemini CLIs

- Sources not cloned locally; reporting capabilities not yet verified.
- claude `--print` mode appears to emit text only — no obvious usage
  surface in normal invocation.
- All three are deferred until pi, llm, and aider are wired.

## Implementation Order

1. **pi `--mode json` + JSONL scanner.** Replaces the byte-estimate
   path for the primary harness. Highest leverage. Sets
   `outcome_summary.measurement = reported` and populates `observed`
   directly from upstream usage.
2. **llm `--usage` + stderr regex.** One-line config change, one
   regex.
3. **aider stdout regex.** Tag observations with a source field
   (`aider_stdout_parse`) so future format breaks are diagnosable.
4. **opencode SQLite reader.** Useful but requires session-id
   plumbing.
5. claude/codex/gemini CLIs — once their reporting surfaces are
   verified.

## Source Of Truth Conventions

When wiring a harness, populate:

- `outcome_summary.observed` — observed total tokens
- `outcome_summary.measurement` — `reported` when the harness surfaces
  upstream usage, `estimated` for byte-derived counts, `partial` when
  only prompt or only output was captured, `missing` when nothing was
  available
- `outcome_summary.observed_usd` — only when the source provides cost,
  either as a passthrough (OpenRouter pricing) or client-side (pi)

Cost from a Rincon-side calculation (token count × cached
`PromptUSDPerMTok` / `OutputUSDPerMTok`) belongs in
`prediction.estimated_usd`, not in the observation slot.
