# Harness Specifics — Parked Design

Status: parked. This document captures a larger per-harness adapter design
that may become relevant later, but it is not on the immediate staircase.
The current core continues to use the generic runner plus truthful
capability reporting.

Companion docs:

- `docs/HARNESS_TUNING.md` — current invocation catalog (wholesale override)
- `docs/CAPABILITIES.md` — capability dispatch
- `docs/AGENT_HARNESS.md` — generic runner contract
- `docs/FREE_TIER.md` — provider/key landscape

## Why This Is Parked

The design below solves real problems, but it is too broad for the
current staircase. The immediate priority is to prove the repo control
plane and autonomous tick loop, not to introduce a large harness-specific
architecture.

Keep this doc as a reference for later if the generic runner and simple
probes stop being enough.

## Problem

Today Rincon drives every harness through the same generic runner with
a `[harness.<name>]` config block. That works for "exec the binary with
these args and a timeout," but it silently fails the moment a question
needs harness-specific knowledge:

- *Is `claude` actually authenticated?* (subscription auth in
  `~/.claude/.credentials.json`, opaque to the env-var probe.)
- *Does this `pi` invocation know which model to talk to?*
  (Embedded args set `--model {community_model}` from
  `OPENROUTER_API_KEY`, but the user might prefer Groq + GROQ_API_KEY.)
- *Does `gemini` have its `oauth-personal` workaround applied?*
  (`rincon enable_gemini` patches `.gemini/settings.json` — that's
  per-harness logic that doesn't fit `[harness.<name>]`.)
- *Why did `rincon capabilities` say claude is degraded when it's
  fine?* (Because the readiness signal collapses to "binary on PATH
  AND `ANTHROPIC_API_KEY` set," which is wrong for the subscription
  case.)

These are not generic-runner concerns. They are the *adapter* layer —
the same architectural slot that `internal/adapter/` occupies for
forge CLIs (gh, glab, fj, tea).

## Conceptual model

The full execution-validity chain for a harness is:

```text
harness -> provider -> auth material -> model spec -> provider endpoint
```

This document is mostly about the middle of that chain: provider,
auth, and model resolution. A pure network probe only answers the last
step (`provider endpoint`), not whether the whole chain is valid.

### The triple

Every harness invocation reduces to one of:

```
(model, provider, key_env)        — provider needs an API key
(model, provider, subscription)   — provider's auth is a credentials file
```

Where:

- **model** — the string passed to the harness. Bare for pi
  (`qwen/qwen3-coder:free`); prefixed for opencode and llm
  (`openrouter/qwen/qwen3-coder:free`); harness-default for claude /
  codex when subscription auth is in use.
- **provider** — a finite enum: `anthropic`, `openai`, `google`,
  `openrouter`, `groq`, `deepseek`, `xai`, `zai`. (Or implicit when
  subscription auth covers it.)
- **key_env** — env var name(s) that satisfy this provider. Most
  providers map to one key; `google` accepts `GEMINI_API_KEY`.
- **subscription** — sentinel. Two exist: claude, codex. Detection is
  file-existence at a known path. Contents are never read.

### Three layers of resolution

1. **Defaults** — Rincon's embedded knowledge. Per-harness happy paths
   in code (today: `harness.go`'s `LoadDefaultHarnesses`; tomorrow: a
   per-harness adapter).
2. **User auth + harness config** — splits in two:
   - *Subscription auth*: `~/.claude/.credentials.json`,
     `~/.codex/auth.json`. Opaque; presence-only check.
   - *Harness config files*: `~/.gemini/settings.json`,
     `~/.pi/agent/settings.json`,
     `~/.config/opencode/opencode.json`, `llm` defaults. Rincon does
     not write to these. May be read for non-secret fields (e.g.
     model name) when useful, but the simpler stance is "presence is
     the signal, contents stay the user's."
3. **`.rincon.toml` `[harness.<name>]` override** — explicit pin.
   Today: wholesale block replacement. Proposed addition: typed
   `provider` / `model` / `key_env` fields so the report can reason
   about the override without parsing args.

## Provider taxonomy

Provider is the right axis to formalize because **the model decides
the provider, and the provider decides the key**. Hardcoding key
names per harness gets the topology wrong: the same harness can talk
to many providers.

### Codified mapping

```go
package providers

type Provider string

const (
    Anthropic  Provider = "anthropic"
    OpenAI     Provider = "openai"
    Google     Provider = "google"
    OpenRouter Provider = "openrouter"
    Groq       Provider = "groq"
    DeepSeek   Provider = "deepseek"
    XAI        Provider = "xai"
    ZAI        Provider = "zai"
)

func (p Provider) KeyEnvs() []string {
    switch p {
    case Anthropic:  return []string{"ANTHROPIC_API_KEY"}
    case OpenAI:     return []string{"OPENAI_API_KEY"}
    case Google:     return []string{"GEMINI_API_KEY"}
    case OpenRouter: return []string{"OPENROUTER_API_KEY"}
    case Groq:       return []string{"GROQ_API_KEY"}
    case DeepSeek:   return []string{"DEEPSEEK_API_KEY"}
    case XAI:        return []string{"XAI_API_KEY"}
    case ZAI:        return []string{"ZAI_API_KEY"}
    }
    return nil
}
```

`internal/capabilities/keys.go`'s `ProviderKeys` slice becomes the
union of `KeyEnvs()` across `AllProviders()`. Hand-maintenance of two
parallel lists ends.

## Subscription as a special case

Two harnesses use web-auth subscriptions; one (gemini) explicitly does
not when running headlessly.

```go
type Subscription struct {
    Name string  // "claude", "codex"
    Path string  // file whose existence indicates logged-in state
}

var Subscriptions = map[string]Subscription{
    "claude": {Name: "claude", Path: "~/.claude/.credentials.json"},
    "codex":  {Name: "codex",  Path: "~/.codex/auth.json"},
}
```

### Detection discipline

Subscription credentials files are secret-bearing. The same
"presence-only, never read contents" rule that governs
`internal/secrets` applies:

- `IsLoggedIn(name) bool` — file exists at the known path.
- No public function returns the path's contents or a derived secret.
- Path expansion (`~/`) happens in a tiny helper that does not read
  the file.

The two functions live in a sibling package — likely
`internal/subscriptions` — so the audit boundary for credentials
files is as narrow and obvious as the env-var boundary.

### Headless gemini is API-key-only

`oauth-personal` mode is a deliberate non-option: it blocks waiting
for a browser flow that never completes. Rincon's `enable_gemini`
action patches `.gemini/settings.json` to api-key mode.

**This is the one exception to "Rincon owns the invoke, not user
config."** Gemini CLI has no `--config` or `--settings` flag to point
at an alternate file, so the only headless path is to write the
settings file directly. The exception is bounded by writing only into
the repo's project-local `.gemini/settings.json` (same scope as
`.rincon.toml`), never user-global `~/.gemini/`. Repo-local harness
config files are part of Rincon's repo footprint; user-global config
is not.

If a future harness needs the same kind of repo-local fix, it gets the
same treatment: write to the repo, never to `$HOME`. See
`docs/HARNESS_TUNING.md` for the principle as stated to users.

The gemini "happy path" is therefore:

- Provider: `google`
- Key: `GEMINI_API_KEY`
- Settings: `~/.gemini/settings.json` (or repo-local `.gemini/`)
  has `selectedType = "gemini-api-key"`

If the settings file is in `oauth-personal` mode, gemini reports as
`needs-setup` even if the API key is present, and the hint is
"`rincon enable_gemini`."

## Per-harness happy paths

| Harness | Auth default | Auth fallback(s) | Default model | Notes |
|---|---|---|---|---|
| `claude` | subscription | `Anthropic` (API key) | (harness picks) | No model arg in embedded invocation. |
| `codex` | subscription | `OpenAI` (API key) | (harness picks) | Same. |
| `gemini` | `Google` (API key) | — | `gemini-2.5-flash` (informative; harness picks if not passed) | Headless requires api-key mode in settings. |
| `pi` | `OpenRouter` | any other provider | `qwen/qwen3-coder:free` | Bare model id; pi auto-detects OpenRouter. |
| `opencode` | `OpenRouter` | any other provider | `qwen/qwen3-coder:free` | Embedded args wrap with `openrouter/`. |
| `llm` | `OpenRouter` | any other provider | `qwen/qwen3-coder:free` | Requires `llm install llm-openrouter`. |

For the community harnesses, "any other provider" means the harness
itself supports the model the user wants; if `[harness.<name>].provider`
is overridden in `.rincon.toml`, the embedded args may need different
prefix wrapping. This is the reason a typed Layer-3 schema is worth
adding rather than relying on wholesale args replacement.

### Why OpenRouter as the community default

- One key (`OPENROUTER_API_KEY`) gives access to many models including
  free-tier (`:free` suffix).
- Same key works for all three community harnesses; user setup is one
  step, not three.
- `openrouter/free` (the meta-router) handles model availability and
  rate limits automatically.
- See `docs/FREE_TIER.md` for the cost/capacity picture.

## The harness adapter shape

The architectural slot mirrors `internal/adapter/` for forges. The
generic runner in `internal/harness/harness.go` keeps doing what it
already does well (exec, timeout, stdout capture, outcome shape); the
adapter handles per-harness concerns:

```
internal/harness/
├── harness.go      generic runner — unchanged contract
├── do.go           RunDo orchestration — unchanged
├── tokens.go       brace-token resolvers — unchanged
└── adapter/
    ├── adapter.go  Adapter interface
    ├── claude.go   claude-specific
    ├── codex.go    codex-specific
    ├── gemini.go   gemini-specific (incl. settings-file patch)
    ├── pi.go       pi-specific
    ├── opencode.go opencode-specific
    └── llm.go      llm-specific (plugin probe)
```

### What goes in the adapter

- **Auth detection.** Returns the resolved `AuthOption` (subscription
  or provider+key_env) plus a status (ready / needs-setup, with hint).
- **Default model.** Either a fixed string or a deferral ("harness
  picks").
- **Special-case fixes.** Gemini's settings.json check; llm's plugin
  presence; codex's `--ephemeral` sandbox tier.
- **Args composition wrapper.** Given a resolved triple, return the
  args that actually get passed to the runner. This is where the
  `openrouter/` prefix logic lives for opencode and llm.
- **Error classification.** Provider-specific rate-limit codes,
  auth-failure shapes, etc. Maps to the existing `OutcomeStatus` enum.

### What stays in the generic runner

- exec / timeout / stdout-stderr capture
- prompt composition (template + input)
- temp-file vs stdin pipe handling
- outcome.json writing
- the `RunDo` end-to-end orchestration

The adapter is consulted before exec (for auth + args) and after exec
(for error classification). The runner does not know which harness it
is running.

### Adapter interface (sketch)

```go
package adapter

type Adapter interface {
    Name() string
    Probe() Status                 // binary on PATH + auth + config check
    Resolve(cfg *cli.Config) Plan  // pick provider/model from layers
    Args(plan Plan, prompt PromptShape) []string
    Classify(exit ExecResult) cli.OutcomeStatus
}

type Status struct {
    Binary   string  // path or ""
    Auth     AuthOption
    Model    string
    Ready    Readiness  // ready | ready_with_fallback | needs_setup | missing
    Hint     string     // one-line "set X" / "install Y"
}

type Plan struct {
    Auth  AuthOption
    Model string
}
```

The interface is small on purpose. Each adapter file is ~50-100 lines.

## `rincon capabilities` rollup

```
[harnesses]
NAME      BINARY  AUTH                              MODEL                  STATUS
claude    /…      subscription (~/.claude/.cred…)   (harness default)      ready
codex     /…      subscription (~/.codex/auth.json) (harness default)      ready
gemini    /…      google (GEMINI_API_KEY)           gemini-2.5-flash       ready
pi        /…      openrouter (OPENROUTER_API_KEY)   qwen/qwen3-coder:free  ready
opencode  /…      openrouter (OPENROUTER_API_KEY)   qwen/qwen3-coder:free  ready
llm       /…      openrouter (OPENROUTER_API_KEY)   qwen/qwen3-coder:free  needs llm-openrouter plugin
```

### Status values

| Status | Meaning |
|---|---|
| `ready` | Default auth + model resolves cleanly. |
| `ready (fallback)` | Default unavailable; a fallback satisfies. AUTH/MODEL show the chosen fallback. |
| `needs-setup` | Binary on PATH but no auth / config gap. HINT explains. |
| `missing` | Binary not on PATH. |

The current `[provider keys]` section stays — it's the raw view, useful
for debugging "why did pi fall back to Groq?"

## `.rincon.toml` Layer 3

### Today (still works)

```toml
[harness.pi]
command         = "pi"
args            = ["--no-session", "--print", "--tools", "{pi_tools}",
                   "--model", "groq/compound", "{prompt_file}"]
timeout_seconds = 600
```

Wholesale replacement. Verbose; bypasses the adapter's args composition.

### Proposed (typed)

```toml
[harness.pi]
provider = "groq"
model    = "groq/compound"
# key_env derived from provider; no need to specify
# command/args inherited from the adapter; no need to copy
```

The adapter is the single place that knows how to compose args from a
triple, so a typed override is enough. Wholesale replacement remains
available for genuine "I need a totally different invocation" cases.

## Build order

Each step is testable in isolation.

1. **`internal/providers`** — `Provider` enum + `KeyEnvs()` +
   `AllProviders()`. ~30 lines + tests.
2. **`internal/subscriptions`** — `Subscription` struct +
   `Subscriptions` map + `IsLoggedIn(name) bool`. Same presence-only
   discipline as `internal/secrets`. ~40 lines + tests.
3. **Refactor `internal/capabilities/keys.go`** — `ProviderKeys`
   becomes derived from `providers.AllProviders()`. Pure cleanup; no
   behavior change.
4. **`internal/harness/adapter/adapter.go`** — interface +
   `Readiness` enum + `Plan` / `Status` structs. No adapters yet.
5. **One adapter at a time.** Suggested order: `pi` (cleanest API-key
   case), `claude` (introduces subscription path), `gemini` (introduces
   settings-file fix), `codex`, `opencode`, `llm`. Each ships with
   table-driven tests against fixture env states.
6. **`runCapabilities`** — replace the current report's harness
   section with the adapter-driven rollup. Keep `[provider keys]`.
7. **Typed `[harness.<name>]` override** — extend `config.HarnessConfig`
   with `Provider`, `KeyEnv` fields; adapters read these and merge with
   their defaults. Wholesale args replacement still wins.

## Migration impact

- The current `[harness.<name>]` blocks in any user's `.rincon.toml`
  keep working — they're wholesale replacements and the adapter only
  consults Layer 3 when no full args block is present.
- `LoadDefaultHarnesses` shrinks. Most of what it returns moves into
  per-adapter `Args(plan, prompt)` functions.
- `tokens.go` survives but loses entries as adapters take over the
  cases (`{community_model}` becomes adapter-internal; `{pi_tools}`
  and `{codex_sandbox}` likewise).
- `rincon capabilities` output format changes. This is an unstable
  surface (no other tool consumes it); the change is documented in
  `RINCON_WALKTHRU.md`.

## Open questions

### 1. Per-package or table-driven adapter?

Two viable shapes:

- **Per-package** (sketched above): one Go file per harness,
  implementing a small interface. Mirrors `internal/adapter/`.
  Verbose but each adapter is self-contained.
- **Table-driven**: one struct literal per harness, with function
  values for the variable parts. Compact but the logic for, say,
  gemini's settings-file fix becomes an awkward closure.

**Lean:** per-package. The forge adapter precedent is good. Table-driven
breaks down once any adapter has nontrivial logic.

### 2. How aggressively does the adapter read user config files?

For pi/opencode, reading their JSON config to learn the user's
preferred provider+model is technically possible and would let
`rincon capabilities` say "user has groq configured for pi → ready
with groq." It also crosses a boundary: now Rincon depends on the
shape of upstream config files.

**Lean:** don't read. Existence as a signal is enough. If the user
wants Rincon to know about their groq preference, they declare it in
`.rincon.toml`. This keeps Rincon decoupled from upstream config
schemas.

### 3. Adapter ↔ capability priority interaction

`Capability.Priority` lists harnesses in order. Today
`ResolveEntry` picks the highest-priority *available* (binary on
PATH). With adapters, "available" becomes "ready" — the readiness
rollup is what feeds capability resolution.

**Lean:** straightforward. `ResolveEntry` consults each adapter's
`Probe().Ready != Missing && != NeedsSetup`. No new design needed.

### 4. Cost / model class

`docs/planning/CAPABILITIES.md` proposes a `model_class` (tiny / small
/ medium / large) per capability. With the adapter knowing the chosen
model, "is the chosen model ≥ this capability's minimum class?"
becomes a question the adapter can answer. Defer until cost
accounting becomes real.

### 5. RINCON.md context injection

Per-capability `inject_rincon_md` is parked. When it lands, it's an
adapter-level concern (the adapter composes the prompt), not a
runner-level one. Revisit during the repo control-plane and tick-loop
work if instruction injection becomes hard to explain or debug.

## Non-goals

- **No new harnesses in the first cut.** The 6 we have stay the 6 we
  have. Adding `aider` or `cursor` is a follow-up.
- **No reading or writing of upstream config-file contents** beyond
  what `rincon enable_gemini` already does. Existence checks only.
- **No new auth methods.** Subscription (file-presence) and API key
  (env-var-presence) are the two. Anything else (OAuth tokens stored
  in keychains, etc.) is out of scope.
- **No model-routing intelligence.** Rincon picks one (provider, model)
  from the triple at run time and exits if that fails. Multi-model
  fallback within a single capability run is deferred until the basic
  autonomous loop is proven.

## Acceptance for "adapter layer landed"

- `rincon capabilities` shows accurate per-harness status that
  correctly handles the claude/codex subscription case.
- `LoadDefaultHarnesses` is gone or reduced to a thin shim; harness
  invocation logic lives in adapter packages.
- Changing OpenRouter's default model is a one-line edit in
  `internal/harness/adapter/pi.go` (and opencode/llm); no docs need
  to change.
- A user can override pi's provider via three lines in `.rincon.toml`
  without touching args.
- `internal/secrets` and `internal/subscriptions` are the only places
  in the codebase that read secret-bearing material.
