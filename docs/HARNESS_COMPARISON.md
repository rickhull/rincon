# Harness Structural Comparison

A side-by-side map of `dirac`, `pi`, and `opencode` on the structural axes
that determine whether a harness can serve free-tier and small-model
routes without choking on its own context. Compiled as Phase 3a of
`docs/planning/STAIRCASE.md` Stair 3.

This doc is *structural*. It describes what each CLI can and cannot do
based on its source and `--help` surface, not how each performs on a
given task. Empirical results live in per-harness field notes
(`docs/DIRAC.md`, `docs/PI.md`, `docs/OPENCODE.md`) and bug entries
(`docs/DIRAC_BUGS.md`).

Surveyed 2026-04-28.

## At a glance

| Axis | dirac | pi | opencode |
|---|---|---|---|
| No-tools mode | **No** | **Yes** (`--no-tools`) | Indirect (custom `--agent`) |
| Selective-tools allowlist | No | **Yes** (`--tools list`) | Per-agent definition |
| System-prompt override | No | **Yes** (`--system-prompt`) | Per-agent definition |
| System-prompt append | No | **Yes** (`--append-system-prompt`) | Per-agent definition |
| Default toolset size | ~25 tools, baked in | configurable | configurable per agent |
| Structured output mode | `--json` | `--mode json` / `--mode rpc` | `--format json` |
| Single-shot non-interactive | `-y` (yolo) | `--print` / `--no-session` | `run` subcommand |
| Provider/model split | `--provider` + `--model` | `--provider` + `--model` | `--model provider/model` |
| Stdin prompt accepted | Yes (yolo) | Yes (`--print` reads stdin) | Yes (positional or stdin) |

## Per-axis detail

### No-tools mode

**dirac:** Source survey of `~/git/dirac/src/core/prompts/system-prompt/`
shows tool inclusion is gated by per-tool `contextRequirements`
predicates (see `registry/DiracToolSet.ts:34`). Only optional tools —
`browser_action`, `web_search`, `web_fetch`, `subagent`, `use_skill`,
`list_skills`, `summarize_task`, `generate_explanation` — have
`contextRequirements`. The core read/write/edit/exec tools have no
gate and are *always* enabled. The CLI exposes no flag to bypass this.
The only `disableToolUse` setting in the codebase is browser-specific.

**pi:** First-class `--no-tools` (alias `-nt`) disables built-in and
extension tools. `--no-builtin-tools` (`-nbt`) keeps extension/custom
tools but drops the built-in set. `--tools <list>` is an allowlist.

**opencode:** No direct flag. `--agent <name>` selects an agent
definition (created with `opencode agent create`) which can define
its own toolset; effectively the same outcome but requires an
upfront agent config.

### System-prompt control

**dirac:** No CLI override. Prompt is built from the registry plus
`environment_details` injected per call. Source: `getSystemPrompt`
in `src/core/prompts/system-prompt/index.ts`. Tool source totals
~44KB across the 25 tool files plus template — at ~4 chars/token,
roughly 10K tokens of pure tool content, before environment details.

**pi:** `--system-prompt <text>` replaces the default coding-assistant
prompt. `--append-system-prompt <text>` adds (file or text); repeatable.

**opencode:** Per-agent. Define an agent with the desired prompt and
select via `--agent`.

### Structured output

All three offer JSON output. Dirac's `--json` emits message events;
pi's `--mode json` and opencode's `--format json` are similar.
Pi additionally has `--mode rpc` for a stream-RPC shape. Whether the
JSON exposes pre-dispatch tool-call payloads (relevant to DB-001
investigation) is **not yet confirmed** — needs a transcript
inspection.

### Exit-code fidelity

Tested 2026-04-28 via fault injection (invalid API key, invalid model):

| Harness | Auth 401 | Bad model 400 | Verdict |
|---|---|---|---|
| pi | exit 1 | (not tested) | Correct |
| opencode | exit 0 | exit 0 | Bug — same class as DB-005 |
| dirac | exit 1 | exit 1 | Correct for pre-request; DB-005 scope is mid-execution |
| aider | (aider has its own auth path, not reliably testable via env var override) | | |

Opencode shares dirac's DB-05 class bug. Pi is clean.

### Provider/model surface

**dirac:** `--provider <p> --model <model>` — provider gates which
model field gets written (`cli/src/index.ts`). Provider is required
when model is given.

**pi:** `--provider <name>` (default: `google`) + `--model <pattern>`.
Model accepts globs and `provider/id` qualified strings.

**opencode:** `--model provider/model` is a single qualified string.

## Implications for Stair 3 verdict

Phase 3a outcomes mapped to the predicted scenarios from
`STAIRCASE.md`:

- **Worst case partially confirmed for dirac.** Dirac has *no* way to
  shed its tool layer for pipe-shaped Tier A capabilities. The
  malformed-tool-call failures (DB-001) and the 42K Groq overflow
  (DB-002) are both downstream of this structural fact, not bugs
  Rincon can flag-around.
- **Best case confirmed for pi.** Pi's `--no-tools` + `--system-prompt`
  combination is *better* equipped than dirac for free-tier Tier A.
  The "pi has a 32K system prompt that breaks free-tier" framing in
  prior staircase notes is only true with default settings; pi can be
  invoked in a slim-prompt mode that dirac cannot match.
- **Mixed for opencode.** No first-class flag, but the agent
  abstraction lets a custom narrow-toolset agent fill the same role
  as `pi --no-tools`. Higher setup cost.

### Confirmed verdict (Phase 3b empirical, 2026-04-28)

**IMPORTANT UPDATE (2026-04-30):** llm's limitations with OpenRouter and
capability filtering make it unsuitable for production task use. See
`docs/planning/GATEWAY_TRIPLE.md` for details.

For Tier A pipe-shaped capabilities (input pre-supplied, no file
discovery needed):

1. **Use `pi` or `pi-ask`** — validated empirically. Provides full
   API control, gateway/provider/model compatibility, and works reliably
   with free tiers (Gemini direct, Groq gateway). `pi-ask` produces clean
   structured output on free-tier routes (gemini-2.5-flash, groq/llama-3.3)
   and paid routes (mistral-large-latest scored 5/5/5/5).
2. **`llm` as accessory only** — useful for quick testing, but llm-openrouter
   lacks capability filtering, does not support openrouter/free properly,
   and is overloaded on free tiers. Avoid for production tasks.
3. **Dirac is not viable** for Tier A. DB-001 (malformed tool schema)
   fails before the model is invoked.

For Tier B navigation (repo walk, file discovery):

1. **Pi-nav**: validated empirically. `pi-nav` on `scan_repo` with
   `mistral-large-latest` scored 5/5/5/5 with 4 actionable findings.
   Pi's selective tool allowlist (`--tools read,grep,find,ls`) is the
   right Tier B shape.
2. **Dirac is not viable for Tier B either.** The Phase 3a hypothesis
   that "dirac may shine on Tier B where tools are the value-add" is
   contradicted by Phase 3b: DB-001 fails at the protocol level
   (malformed tool schema in the *request*), so even when tools should
   be used, the request never reaches the model. Additional failures:
   silent hang on deepseek (DB-007), model substitution (DB-006).
3. **Opencode**: structurally viable but shares DB-005 exit-code bug.
   Not empirically tested on Tier B yet.

## What remains for Phase 3b

Phase 3b is substantively complete for the dirac-vs-pi question:
- Pi-ask Tier A: validated.
- Pi-nav Tier B: validated.
- Dirac: failed on all tested routes (Tier A and Tier B).
- Exit-code fidelity: pi correct, opencode buggy, dirac nuanced.

Remaining open items (do not block the dirac verdict):
- Opencode empirical Tier B cell (scan_repo on opencode).
- Pi-nav Tier B on free-tier routes (openrouter/free, gemini).
- Aider-nav Tier B comparison cell.

## See also

- `docs/DIRAC.md`, `docs/PI.md`, `docs/OPENCODE.md` — per-harness
  field notes and Rincon invocation defaults.
- `docs/DIRAC_BUGS.md` — open dirac bug compilation (DB-001 through
  DB-007); includes opencode exit-code finding.
- `docs/planning/STAIRCASE.md` Stair 3 — the suitability sweep this
  comparison feeds into.
