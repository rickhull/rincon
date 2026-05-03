# Dirac as a Rincon Harness

Local reference source and docs are at `~/git/dirac`. The installed CLI
observed during integration is:

```sh
$ which dirac
/home/rwh/.local/bin/dirac

$ dirac --version
0.2.97
```

## Rincon Invocation

Rincon treats Dirac as a community agentic harness, similar to `pi` and
`opencode`, but with one important difference: Dirac's CLI takes provider
and model as separate flags.

Built-in harness default:

```toml
[harness.dirac]
command = "dirac"
args = ["-y", "--provider", "{provider_slug}", "--model", "{provider_model}"]
provider = "openrouter"
stdin_from = "prompt"
timeout_seconds = 1800
```

The prompt is piped on stdin. Dirac's plain-text mode accepts piped input
and uses it as the task prompt when no positional prompt is supplied.

`-y` enables yolo mode: Dirac auto-approves actions, runs in plain text,
and exits when the task completes. That is the right shape for Rincon's
single-shot harness contract.

## Model Resolution

Rincon's general `{model}` token is provider-qualified so `pi`,
`opencode`, and `llm` can receive strings like:

```text
openrouter/qwen/qwen3-coder:free
openrouter/openrouter/free
groq/llama-3.3-70b-versatile
```

Dirac should not receive that token. Dirac stores/uses provider-native
model IDs, so Rincon passes:

```text
--provider openrouter --model openrouter/free
```

not:

```text
--model openrouter/openrouter/free
```

If a CLI or config override supplies a qualified Rincon model, Rincon
strips the matching provider prefix for Dirac before invocation. For
example, `openrouter/qwen/qwen3-coder:free` becomes
`qwen/qwen3-coder:free`, while OpenRouter's native router model
`openrouter/free` stays `openrouter/free`.

The source path is `cli/src/index.ts`: `--provider` is validated only when
`--model` is also present, then the model string is written to the
provider-specific setting key for the selected provider. For `openrouter`,
the API handler ultimately uses `actModeOpenRouterModelId` or
`planModeOpenRouterModelId` as the OpenRouter model ID.

Practical result:

- `provider` controls routing.
- `provider_model` is the native upstream model ID from Rincon's provider
  catalog or CLI override.
- Rincon reachability still reports the qualified model because that is
  the cross-harness catalog identity.

## Provider Routing

Dirac supports many providers, including `openrouter`, `anthropic`,
`openai`, `gemini`, `groq`, `mistral`, `xai`, and `dirac`.

Provider slug mapping for dirac (canonical pi name → dirac slug):

| Canonical (pi) | Dirac `--provider` value |
|---|---|
| `anthropic` | `anthropic` |
| `openrouter` | `openrouter` |
| `groq` | `groq` |
| `mistral` | `mistral` |
| `deepseek` | `deepseek` |
| `xai` | `xai` |
| `zai` | `zai` |
| `openai` | `openai-native` |
| `google` | — (not observed in dirac provider list) |

The `openai` → `openai-native` alias is configured in
`internal/provider/providers.config` as `openai.aliases.dirac=openai-native`.
This is the only dirac-specific alias; all other providers use their canonical
names.

For Rincon, the built-in route is OpenRouter:

```text
harness=dirac -> provider=openrouter -> OPENROUTER_API_KEY -> model
```

Dirac also has a first-party `dirac` provider in source. That path uses
Dirac account/API credentials and a Dirac model catalog endpoint, not the
same auth shape as OpenRouter. Rincon should keep the default on
`openrouter` until first-party Dirac auth is deliberately modeled.

Environment-derived auth is supported by Dirac. At inspection time, the
process environment had provider API key names present, including
`OPENROUTER_API_KEY`; values are intentionally not recorded here.

## Local Environment Notes

`dirac --help` confirms the flags Rincon depends on:

```text
-y, --yolo
--provider <provider>   API provider to use (requires --model)
-m, --model <model>     Model to use for the task
--config <path>         Configuration directory
--json                  Output messages as JSON instead of styled text
```

`dirac config --config /tmp/rincon-dirac-config` rendered the config UI
and showed:

```text
Data directory: /tmp/rincon-dirac-config/data
actModeApiProvider: openrouter
```

In the sandboxed command environment, the packaged CLI still attempted to
write logs under `~/.dirac/data/logs` and failed with a read-only
filesystem error. The missing `~/.dirac`, `~/.dirac/data`, and
`~/.dirac/data/logs` directories were created with escalation, but
non-escalated commands still cannot write there. This is a local sandbox
artifact for inspection, not a Rincon config requirement.

## Reachability And Blockers

`rincon capabilities` can detect `dirac` on PATH, and `rincon
reachability` includes the `dirac`/OpenRouter route.

Non-escalated sandbox runs can fail before model execution because Dirac
writes logs under `~/.dirac/data/logs`. That is a local sandbox artifact,
not a Rincon config requirement.

Live smoke tests on 2026-04-28:

- `dirac` + `deepseek/deepseek-chat` completed `summarize_file` cleanly,
  with a plain stdout summary and truthful route metadata. This used a
  direct paid provider route and therefore spent real API tokens.
  Historical: `deepseek-chat` is now EOL on the direct API; future smoke
  runs should target `deepseek/deepseek-v4-flash` (the heavy default for
  the DeepSeek provider in `providers.config`).
- `dirac` + `deepseek/deepseek-chat` failed on `review_file` after a
  malformed tool call: `search_files` without `path`.
- `dirac` + `openrouter/free` failed on `summarize_file` after a
  malformed tool call: `list_files` without `paths`.
- `dirac` + `groq/llama-3.3-70b-versatile` reached Groq but failed with
  a TPM/request-size error: requested roughly 42k tokens against a 12k
  on-demand TPM limit. Dirac's own prompt/context is large enough to make
  this route a poor cheap smoke test.

Known follow-ups:

- Prefer cheap/free smoke routes for future tests. Do not use direct paid
  providers such as DeepSeek unless the cost is intentional.
- `gemini/gemini-2.5-flash` currently fails under Dirac with
  `Tool call context circulation is not enabled`. That is a model/runtime
  compatibility issue, not a provider-name issue.
- Decide whether `dirac --json` is useful for structured capture. Plain
  text is currently simpler and matches Rincon's outcome summary path.
- Model first-party `provider=dirac` separately if Rincon should support
  Dirac account auth in addition to BYO OpenRouter.

## When to prefer dirac

**Current recommendation: do not use dirac for any Rincon capability.**

Phase 3b empirical sweep (2026-04-28) confirmed dirac fails on both
Tier A and Tier B routes:

- **Tier A**: DB-001 (malformed tool schema) causes failures on
  openrouter/free and mistral. The only known working route is
  deepseek direct, which is paid and produced a clean result only for
  `summarize_file`.
- **Tier B**: Same DB-001 failure on openrouter/free and mistral.
  DeepSeek hung silently for 7+ minutes (DB-007). No Tier B route
  produced usable output.
- **Structural blockers**: DB-001 (tool schema malformed at protocol
  level), DB-006 (model substitution), DB-007 (silent hang), DB-002
  (context too large for cheap routes), DB-003 (Gemini incompatible).

Dirac may become viable if DB-001 and DB-006 are fixed upstream. Until
then, pi-ask (Tier A) and pi-nav (Tier B) are the recommended defaults.
