# Harness Tuning

Different capabilities run differently across harnesses and models. A
`review_file` against a Go file may be excellent under `gemini` and
mediocre under `pi` + OpenRouter + qwen3-coder. A `commit_message`
under `llm` may be perfect at zero cost. Tuning is the per-repo,
per-capability process of choosing the harness and model that produce
the best output for the work *this* repo actually wants done.

Rincon supports tuning through layered configuration: built-in
defaults, optional per-repo `[harness.<name>]` overrides in
`.rincon.toml`, and (forthcoming) per-capability overlays. This doc
describes the schema and the surfaces a user touches when they tune.

Companion docs: `docs/CAPABILITIES.md` for the capability catalog;
`docs/AGENT_HARNESS.md` for the runner contract;
`docs/planning/HARNESS_SPECIFICS.md` for the upcoming adapter layer
that formalizes provider/model resolution.

## Built-in defaults

The defaults are Go struct literals in `LoadDefaultHarnesses()` inside
`internal/harness/harness.go`. Six entries are provided:

| Name | Command | Key args | Timeout |
|------|---------|----------|---------|
| `claude` | `claude` | `--print --dangerously-skip-permissions {prompt_file}` | 1800s |
| `codex` | `codex` | `exec --ephemeral --sandbox {codex_sandbox} {prompt_file}` | 1800s |
| `dirac` | `dirac` | `-y --provider {provider_slug} --model {provider_model}` (stdin_from=prompt) | 1800s |
| `gemini` | `gemini` | `--yolo --prompt-file {prompt_file}` | 1800s |
| `opencode` | `opencode` | `run --dangerously-skip-permissions --model {model} {prompt_file}` | 1800s |
| `pi` | `pi` | `--no-session --print --tools {pi_tools} --model {model} {prompt_file}` | 600s |
| `llm` | `llm` | `--model {model}` (stdin_from=prompt) | 300s |

## Provider model

The built-in harnesses split into two groups by how a model gets selected.

Rincon's broader taxonomy is slightly larger:

- frontier commercial harnesses: `claude`, `codex`, `gemini`
- community agentic harnesses: `pi`, `opencode`, `dirac`
- task harnesses: `llm`, `aider`

`dirac` is built in as a community agentic harness. `aider` is built in
as shape-specific variants (`aider-ask`, `aider-nav`, `aider-edit`).

**Frontier commercial harnesses — harness-owned auth.** `claude`,
`codex`, and `gemini` each speak primarily to one provider family, but
their auth story is not identical to the provider API-key story.

| Harness | Primary auth path | API-key note | Default model selection |
|---|---|---|
| `claude` | Claude web/subscription credentials | `ANTHROPIC_API_KEY` is separate paid API billing, not the Claude Pro subscription | claude's own default |
| `codex` | OpenAI web/subscription credentials | `OPENAI_API_KEY` is separate API billing and may be absent even when Codex works | codex's own default |
| `gemini` | API-key mode for headless Rincon | `GEMINI_API_KEY` has a free API tier; OAuth-personal is interactive and not reliable for headless runs | gemini's own default |

Rincon does not pass `--model` to these harnesses. To pin a specific
model, override the full `[harness.<name>]` block in `.rincon.toml`.

This distinction matters for readiness and cost: a subscription-backed
CLI can be runnable even when the corresponding provider API key is
missing, and an exported API key can spend money outside the subscription
plan.

**Community harnesses — provider routing via catalog.** `dirac`, `pi`,
`opencode`, and `llm` are provider-agnostic. Each harness entry declares a
`provider` field (e.g., `"openrouter"`) resolved through the embedded
provider catalog (`internal/provider/providers.config`). The
`{model}` token resolves to the qualified provider/model string:

| Harness | Provider | Key | Model arg in embedded args |
|---|---|---|---|
| `dirac` | openrouter | `OPENROUTER_API_KEY` | `--provider {provider_slug} --model {provider_model}` |
| `pi` | openrouter | `OPENROUTER_API_KEY` | `--model {model}` |
| `opencode` | openrouter | `OPENROUTER_API_KEY` | `--model {model}` |
| `llm` | openrouter | `OPENROUTER_API_KEY` (+ provider plugin when needed) | `--model {model}` |

The default model is provider-derived when the catalog has a
default. `pi`, `opencode`, and `llm` receive the qualified `{model}`
token. `dirac` receives explicit `{provider_slug}` plus native
`{provider_model}` because its CLI validates provider and model as
separate fields. Override per harness with
`[harness.<name>].model = "..."`, or globally with `model=...` on the CLI.

The distinction is harness-specific, not aesthetic:

- `opencode` documents `--model` as `provider/model` and lists OpenRouter
  models as `openrouter/<native-model>`, so it should receive `{model}`.
- `pi` accepts both `--provider <name> --model <native-model>` and
  `--model <provider>/<native-model>`. Rincon uses the latter to keep the
  invocation shape aligned with `opencode` and `llm`.
- `llm` provider plugins use provider-qualified model IDs, so it should
  receive `{model}`.
- `dirac` requires `--provider` when routing explicitly and stores the model
  under the selected provider's native model key, so it should receive
  `{provider_slug}` plus `{provider_model}`.
- `gemini` is the direct Gemini provider. Rincon treats it like the other
  commercial single-provider harnesses, so it keeps its own provider key
  and default model rather than going through `{model}`.

For `llm`, Rincon formats the final `--model` argument via
`provider.LLMModelID`. If the model string is already prefixed with a
known provider slug (e.g. `groq/llama-3.3-70b-versatile`), it is passed
through as-is. Otherwise, a prefix is added per provider:

- OpenRouter: `openrouter/<model>`
- Groq: `groq/<model>`
- Mistral: `mistral/<model>`
- Anthropic / Google / DeepSeek / xAI: bare model id

This means `model=groq/llama-3.3-70b-versatile` routes correctly through
the groq plugin regardless of which provider the harness was configured
with.

## The Full Validity Chain

For harness execution, "reachability" is only one piece of the real
chain Rincon depends on. The full chain is:

```text
harness -> provider -> auth material -> model spec -> provider endpoint
```

More concretely:

1. **Harness** — the local CLI exists and can start in headless mode.
   Example: `pi`, `llm`, `codex`, `claude`, `gemini`, `opencode`.
2. **Provider** — the harness is pointed at a concrete upstream.
   Example: `anthropic`, `openai`, `gemini`, `openrouter`.
3. **Auth material** — the provider can actually be used from this
   environment.
   Example: `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`,
   `GEMINI_API_KEY`, `OPENROUTER_API_KEY`, or
   a subscription credential file for `claude` / `codex`.
4. **Model spec** — the selected model name is valid for that provider.
   Example: `claude-sonnet-4-20250514`,
   `qwen/qwen3-coder:free`, `gemini-2.5-flash`.
5. **Provider endpoint** — the process can resolve and reach the
   provider's API host.

Only when the whole chain is valid can Rincon actually reach a model.

### What `rincon reachability` means

`rincon reachability` should not be read as "the harness is runnable"
or "the model is valid." It only speaks to the network side of the
chain: whether the relevant HTTP endpoint can be resolved and reached
from this process environment.

That means:

- A `reachability` success does **not** prove the API key is present for most
  harnesses.
- A `reachability` success does **not** prove the selected model name is
  accepted by the provider.
- A `reachability` success does **not** prove the harness can start
  headlessly on this machine.

Conversely:

- A `reachability` failure may be a sandbox artifact, DNS issue, proxy
  issue, or genuine upstream outage, even when auth and model selection
  are otherwise correct.

### Current practical split

For now, the useful split is:

- **Capabilities / diagnostics** answer:
  - is the harness installed?
  - is the relevant provider key present?
  - what model string will Rincon pass?
- For `llm`, diagnostics may also report whether the expected provider plugin is
  installed. This is an optional probe, not a core Rincon dependency.
- **Reachability** answers:
  - can this process resolve and reach the provider or forge endpoint?
- **A real harness run** answers the rest:
  - does the harness accept its auth mode here?
  - does the provider accept the chosen model?
  - does the end-to-end invocation actually work?

**Rincon owns the invoke and the repo; users own their user-global
config.** Rincon does not read or write user-global state under
`~/.pi/`, `~/.config/opencode/`, or `llm` defaults — those affect the
user's interactive sessions and stay theirs. Inside the repo, Rincon
freely writes `.rincon.toml`, `.rincon/`, and (for harnesses with no
other headless path) repo-local config files like `.gemini/settings.json`.
Repo-local harness config is part of Rincon's repo footprint, the
same way `.rincon.toml` is.

The only current example of this exception is `rincon enable_gemini`,
which writes a project-local `.gemini/settings.json` because gemini
CLI has no flag to point at an alternate settings file and its
`oauth-personal` default hangs headless. See
`docs/planning/HARNESS_SPECIFICS.md` §"Headless gemini is API-key-only"
for the full rationale.

**API-key values are never read by Rincon** except at the one audited
boundary: `internal/secrets.ReadForProbe`, called only by
`internal/probe.KeyProbe` when making outbound key-validation HTTP probes
(`rincon reachability level=key`). The value is sent to the provider and
immediately discarded — never logged or stored. All other key checks use
presence-only probes (`EnvProbe`, `secrets.IsNonEmpty`).

Child harness processes inherit keys through `os.Environ()` with one
exception: when the harness is `llm`, `applyLLMKeyEnv` adds the
plugin-specific env vars that `llm` plugins actually read. The mapping is
defined in `provider.LLMKeyEnvMapping()` and covers every provider where
the plugin var differs from the standard API key var:

| Standard var | llm plugin var |
|---|---|
| `GROQ_API_KEY` | `LLM_GROQ_KEY` |
| `OPENROUTER_API_KEY` | `OPENROUTER_KEY` |
| `MISTRAL_API_KEY` | `LLM_MISTRAL_KEY` |
| `DEEPSEEK_API_KEY` | `LLM_DEEPSEEK_KEY` |
| `GEMINI_API_KEY` | `LLM_GEMINI_KEY` |

`ANTHROPIC_API_KEY` and `XAI_API_KEY` match the llm plugin vars and need
no mapping. If the llm var is already set in the environment, the mapping
does not override it.

## Schema

| Field | Required | Use |
|---|---|---|
| `command` | yes | argv[0]. The binary name; resolved on PATH. |
| `args` | yes | argv[1..]. Brace-token substitution applied at exec time. |
| `provider` | no | Provider key (e.g. `"openrouter"`, `"anthropic"`). Resolved through the embedded provider catalog. Used by reachability diagnostics and the provider-scoped capability tokens. |
| `timeout_seconds` | yes | Hard upper bound on the child process unless a capability-level timeout overrides it. |
| `stdin_from` | no | Currently the only legal value is `"prompt"` — pipe the composed prompt to stdin instead of writing to a temp file. |
| `model` | no | Per-harness model name. Consumed by the community harnesses (`dirac`, `pi`, `opencode`, `llm`) to fill `{model}`. Ignored by the commercial harnesses, which select model via their own provider key. |

Same struct (`config.HarnessConfig`) is used for both the built-in
defaults and the per-repo override blocks.

For `rincon do`, timeout resolution is:

1. capability catalog `TimeoutSeconds`, when set
2. selected harness `timeout_seconds`, when set
3. run-level `timeout=` / default fallback

## Per-repo overrides

`.rincon.toml` may carry `[harness.<name>]` blocks. If a name appears
in `.rincon.toml`, it **replaces the built-in entry wholesale** —
there is no field-level merge. To tweak one field, copy the full block
from the built-in default and adjust.

```toml
# .rincon.toml — pin claude to a specific model and shorter timeout
[harness.claude]
command         = "claude"
args            = ["--print", "--model", "claude-haiku-4-5", "{prompt_file}"]
timeout_seconds = 600
```

Names not mentioned in `.rincon.toml` keep their built-in default. New
names (custom harnesses) work too — just declare a fresh block.

## Substitution convention

Brace-delimited tokens, substituted in `args` (and `command`) at exec
time. There are two classes.

### Run-time tokens

Set per invocation, not per capability.

| Token | Value |
|---|---|
| `{prompt_file}` | Path to a temp file holding the composed prompt. |
| `{repo_path}` | Working directory of the repo. |
| `{task_file}` | Legacy alias for `{prompt_file}`. Retained so older `.rincon.toml` overrides keep working. |

For `stdin_from = "prompt"`, Rincon pipes the prompt directly to the
child's stdin and **no `{prompt_file}` token appears** — the args list
should not reference it.

### Capability-derived tokens

Computed from the resolved capability `Entry`. Each token is scoped to
a single harness; presence in another harness's args is a no-op.

| Token | Resolver |
|---|---|
| `{codex_sandbox}` | `"workspace-write"` if `Entry.Tools` ⊇ `{edit, write}`, else `"read-only"`. |
| `{pi_tools}` | Comma-join of `Entry.Tools` (e.g. `"read,grep,find,ls,edit,write"`). Defaults to `"read"` when empty. |
| `{model}` | Qualified provider/model string. Uses `[harness.<name>].model` if set; else `cli.Config.Model`; else provider catalog default. Used by `dirac`, `pi`, `opencode`, and `llm`. |
| `{provider_slug}` | Harness provider key, as set in `[harness.<name>].provider`. Used by `dirac` when the CLI wants a separate provider flag. |
| `{provider_model}` | Provider-native model ID after stripping any qualifying provider prefix. Used by `dirac` when the CLI wants a separate provider flag. |

Resolvers live in `internal/harness/tokens.go` (`CapabilityTokens`).
Adding a new derived token is a code change; this is deliberate — the
table stays small and obvious.

## Loading order

```
1. Load built-in defaults from Go map literal
       → map[string]*HarnessConfig
2. Parse .rincon.toml's [harness.<name>] blocks
3. For each name in (2), replace (1)[name] wholesale
4. Per `rincon do <capability>`:
   a. capabilities.FindEntry(name)               → Entry
   b. capabilities.Probe()                       → harness status
   c. capabilities.ResolveEntry(entry, status)   → preferred name
   d. ResolveHarness(name, repoPath)             → invocation
   e. CapabilityTokens(entry, hc, cfg)           → derived tokens
   f. Compose prompt (template + input)
   g. Substitute tokens in args
   h. Exec, with stdin pipe if stdin_from="prompt"
```

The merged map is rebuilt per invocation; there is no in-process
cache. `.rincon.toml` is re-read each run so edits take effect
immediately.

## Resolver functions

`internal/harness/harness.go` exposes the loader/resolver surface:

| Function | Use |
|---|---|
| `LoadDefaultHarnesses() (map[string]*HarnessConfig, error)` | Return the built-in harness defaults. |
| `MergedHarnesses(repoPath) (map[string]*HarnessConfig, error)` | Built-in defaults overlaid with `.rincon.toml` overrides. |
| `ResolveHarness(name, repoPath) (*HarnessConfig, error)` | Look up by name in the merged map. Empty `name` returns the unique entry, errors if zero or more than one. |

## Error paths

| Condition | Error |
|---|---|
| `.rincon.toml` fails to read | `FATAL_ERROR_BAD_ARG` |
| Named harness not found in merged map | `FATAL_ERROR_NOT_FOUND` |
| Empty name with multiple entries | `FATAL_ERROR_BAD_ARG` listing the available names |

## See also

- `internal/harness/harness.go` — built-in defaults, loader, and exec runner
- `internal/harness/tokens.go` — capability-derived token resolvers
- `internal/harness/do.go` — `RunDo` execution path
- `docs/CAPABILITIES.md` — capability catalog and dispatch
- `docs/AGENT_HARNESS.md` — runner contract and outcome shape
- `docs/planning/HARNESS_TUNING.md` — open questions and stretch work (planning)
