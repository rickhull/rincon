# Harness Invocation Catalog

Rincon ships an embedded TOML file that maps each harness name to the
argv it should be exec'd with. The capability dispatcher
(`rincon do`) consults this catalog to figure out *how* to actually
shell out to `claude` / `codex` / `pi` / `llm` / etc. once the
capability catalog has chosen a harness name.

This doc describes the file format. Users do not edit the embedded
file — they ship per-repo overrides in `.rincon.toml`.

Companion docs: `docs/CAPABILITIES.md` for the capability catalog;
`docs/AGENT_HARNESS.md` for the runner contract.

## File layout

The embedded default lives at `internal/harness/harness.toml` and is
loaded via `//go:embed harness.toml`. One table per harness, keyed by
harness name:

```toml
[harness.claude]
command         = "claude"
args            = ["--print", "--dangerously-skip-permissions", "{prompt_file}"]
timeout_seconds = 1800

[harness.codex]
command         = "codex"
args            = [
  "exec", "--ephemeral",
  "--config", 'ask_for_approval="never"',
  "--sandbox", "{codex_sandbox}",
  "{prompt_file}",
]
timeout_seconds = 1800

[harness.gemini]
command         = "gemini"
args            = ["--yolo", "--prompt-file", "{prompt_file}"]
timeout_seconds = 1800

[harness.opencode]
command         = "opencode"
args            = ["run", "--dangerously-skip-permissions", "{prompt_file}"]
timeout_seconds = 1800

[harness.pi]
command         = "pi"
args            = ["--no-session", "--print", "--tools", "{pi_tools}", "{prompt_file}"]
timeout_seconds = 600

[harness.llm]
command         = "llm"
args            = ["--model", "{llm_model}"]
stdin_from      = "prompt"
timeout_seconds = 300
```

## Schema

| Field | Required | Use |
|---|---|---|
| `command` | yes | argv[0]. The binary name; resolved on PATH. |
| `args` | yes | argv[1..]. Brace-token substitution applied at exec time. |
| `timeout_seconds` | yes | Hard upper bound on the child process. |
| `stdin_from` | no | Currently the only legal value is `"prompt"` — pipe the composed prompt to stdin instead of writing to a temp file. |
| `model` | no | Per-harness model name. Currently consumed by `[harness.llm]` to fill `{llm_model}`. |

Same struct (`config.HarnessConfig`) is used to unmarshal both the
embedded defaults and the per-repo override blocks.

## Per-repo overrides

`.rincon.toml` may carry `[harness.<name>]` blocks. If a name appears
in `.rincon.toml`, it **replaces the embedded entry wholesale** —
there is no field-level merge. To tweak one field, copy the full block
from the embedded default and adjust.

```toml
# .rincon.toml — pin claude to a specific model and shorter timeout
[harness.claude]
command         = "claude"
args            = ["--print", "--model", "claude-haiku-4-5", "{prompt_file}"]
timeout_seconds = 600
```

Names not mentioned in `.rincon.toml` keep their embedded default. New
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
| `{codex_sandbox}` | `"workspace-write"` if `Entry.Tools` ⊇ `{edit, write}`, else `"workspace-read"`. |
| `{pi_tools}` | Comma-join of `Entry.Tools` (e.g. `"read,grep,find,ls,edit,write"`). Defaults to `"read"` when empty. |
| `{llm_model}` | `[harness.llm].model` if set; else `cli.Config.Model`; else `"claude-sonnet"`. |

Resolvers live in `internal/harness/tokens.go` (`CapabilityTokens`).
Adding a new derived token is a code change; this is deliberate — the
table stays small and obvious.

## Loading order

```
1. Parse embedded internal/harness/harness.toml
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
| `LoadDefaultHarnesses() (map[string]*HarnessConfig, error)` | Parse the embedded TOML. |
| `MergedHarnesses(repoPath) (map[string]*HarnessConfig, error)` | Embedded defaults overlaid with `.rincon.toml` overrides. |
| `ResolveHarness(name, repoPath) (*HarnessConfig, error)` | Look up by name in the merged map. Empty `name` returns the unique entry, errors if zero or more than one. |

## Error paths

| Condition | Error |
|---|---|
| Embedded TOML fails to parse | wrapped, returned from `LoadDefaultHarnesses` |
| `.rincon.toml` fails to read | `FATAL_ERROR_BAD_ARG` |
| Named harness not found in merged map | `FATAL_ERROR_NOT_FOUND` |
| Empty name with multiple entries | `FATAL_ERROR_BAD_ARG` listing the available names |

## See also

- `internal/harness/harness.toml` — the embedded default catalog
- `internal/harness/harness.go` — loader and exec runner
- `internal/harness/tokens.go` — capability-derived token resolvers
- `internal/harness/do.go` — `RunDo` execution path
- `docs/CAPABILITIES.md` — capability catalog and dispatch
- `docs/AGENT_HARNESS.md` — runner contract and outcome shape
- `docs/planning/HARNESS_TOML.md` — open questions and stretch (`rincon harnesses` action)
