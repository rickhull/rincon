# Capabilities

Rincon ships a fixed catalog of capabilities — named, tier-classified
units of work the user can dispatch with `rincon do name=<capability>`.
The catalog is data: each entry declares what input it needs, what
output it produces, what tools it uses, and which harnesses can satisfy
it.

The catalog is the source of truth for what `rincon do` will accept. It
is loaded from `internal/capabilities/catalog.go` and intersected at
runtime with the harnesses installed on PATH.

Companion docs: `docs/AGENT_HARNESS.md` for the runner contract;
`docs/HARNESS_TOML.md` for the harness invocation catalog.

## Tiers

Capabilities are organized into three tiers by the harness power they
need.

| Tier | Shape | Examples |
|---|---|---|
| **A** | Pipe-shaped, llm-friendly. Rincon prepares the input outside the harness; the harness reads its prompt and emits text. | `review_file`, `summarize_file`, `commit_message` |
| **B** | Tool-using, repo-navigating. Harness reads multiple files, follows imports, sometimes edits files. | `scan_repo`, `propose_fix`, `triage_issue` |
| **C** | Meta / coordination. Recurring summaries built from forge state plus repo log; mostly Tier A in disguise. | `daily_digest`, `morning_briefing` |

Tier A is the workhorse and the only tier with execution wiring as of
the MVP-2 slate. Tier B and C entries exist in the catalog but their
execution path is post-MVP.

## Catalog v1

21 entries. Each row carries a `Tier`, an `Input` shape, an `Output`
channel, an optional `Tools` set, a harness `Priority` list, and a
one-line `Summary`. The Go schema (`internal/capabilities/catalog.go`):

```go
type Entry struct {
    Name     string
    Tier     Tier
    Input    string   // none | file | files | diff | artifact
    Output   string   // report | issue | pull_request | comment | none
    Tools    []string // minimum tool set; nil for pipe-shaped Tier A
    Priority []string // harness names, highest priority first
    Summary  string
}
```

### Tier A — pipe-shaped (9)

| Capability | Input | Output | Summary |
|---|---|---|---|
| `review_file` | one file | report | Review a single file for bugs and clarity. |
| `review_diff` | git diff | comment | Review a git diff for correctness and risk. |
| `summarize_file` | one file | report | Summarize a single file in markdown. |
| `commit_message` | git diff | report | Suggest a commit message for the staged diff. |
| `pr_description` | git diff | report | Suggest a PR title and body for the current branch. |
| `release_notes` | git diff | report | Generate release notes between two refs. |
| `explain_test_failure` | files | report | Explain a test failure given the test file and log. |
| `spelling_grammar` | one file | issue | List spelling and grammar issues in a doc. |
| `doc_vs_code` | files | report | Find drift between a doc and a referenced code file. |

Tier A capabilities have prompt templates embedded under
`internal/capabilities/prompts/<name>.txt`. Rincon prepares the
declared input (reads the file, runs `git diff`, etc.) before invoking
the harness.

### Tier B — tool-using (9)

| Capability | Input | Output | Tool set |
|---|---|---|---|
| `scan_repo` | none | issue | read, grep, find, ls |
| `trace_config` | file | report | read, grep, find, ls |
| `find_dead_code` | none | issue | read, grep, find, ls |
| `triage_issue` | artifact | comment | read, grep, find, ls |
| `docs_drift` | none | issue | read, grep, find, ls |
| `dependency_audit` | none | report | read, grep, find, ls |
| `test_coverage_gaps` | none | issue | read, grep, find, ls |
| `propose_fix` | file | pull_request | read, grep, find, ls, edit, write |
| `housekeeping_pr` | none | pull_request | read, grep, find, ls, edit, write |

### Tier C — meta / coordination (3)

| Capability | Input | Output | Summary |
|---|---|---|---|
| `daily_digest` | git diff | comment | Summarize commits since the last digest cutoff. |
| `stale_issue_check` | artifact | comment | Flag issues with no activity in N days. |
| `morning_briefing` | artifact | comment | List open issues and PRs assigned to the user. |

## Cross-cutting dimensions

### Input shape

A capability declares how Rincon prepares its input. Five shapes:

| Shape | How Rincon supplies it |
|---|---|
| `none` | Empty input; the agent walks the repo (Tier B) or runs from forge state alone (Tier C). |
| `file` | Read the path from `cfg.File` and pipe contents into the prompt. |
| `files` | Split `cfg.Files` on commas, read and concatenate with `--- file: <path> ---` markers. |
| `diff` | Run `git diff <DiffBase>...<DiffHead>` (default `main...HEAD`) and pipe the result. |
| `artifact` | Forge adapter fetch. Not yet implemented (Tier B+ post-MVP). |

The input is supplied by Rincon *before* the harness runs. This is what
keeps Tier A pipe-shaped.

### Output channel

| Channel | Behavior | Status |
|---|---|---|
| `report` | Print to stdout, write `outcome.json`. | implemented |
| `issue` | Create or update a forge issue. | post-MVP (MVP-3) |
| `pull_request` | Push branch, open or update PR. | post-MVP (MVP-3) |
| `comment` | Post on a named artifact. | post-MVP (MVP-3) |
| `none` | Record outcome, no forge call. | implemented |

For MVP-2, capabilities that declare a non-`report` output channel
still run with implicit `report` — output goes to stdout and
`outcome.json`. The forge-write path lands in MVP-3.

### Tool requirements

A capability declares the minimum tool set it needs. The harness's
priority list is filtered to those that can supply at least that set.

| Tool | Meaning | Harnesses |
|---|---|---|
| `read` | Open files in cwd | all |
| `grep`, `find`, `ls` | Navigate worktree | all except `llm` |
| `edit`, `write` | Modify files in cwd | all except `llm` |
| `subprocess` | Exec arbitrary commands | `codex` (sandbox), `claude` (settings), `opencode` |

Tool requirements drive two capability-derived tokens at exec time:

- `{pi_tools}` — comma-join of `Entry.Tools`, fed to `pi --tools`.
- `{codex_sandbox}` — `workspace-write` if `Tools` ⊇ `{edit, write}`,
  else `workspace-read`.

See `docs/HARNESS_TOML.md` for the full token table.

### Permission posture

The catalog and the runner together yield a tractable security
posture: the v1 catalog has only **two** capabilities that need to
write files (`propose_fix`, `housekeeping_pr`), and **zero** that
need network or arbitrary subprocess access by default.

## Capability dispatch: `rincon do`

```sh
rincon do name=<capability> [key=value ...]
```

Resolves the named capability, picks the highest-priority installed
harness, prepares the declared input, composes the prompt, execs the
harness, and writes `outcome.json`.

### Examples

```sh
rincon do name=review_file file=internal/adapter/gh.go
rincon do name=summarize_file file=README.md
rincon do name=commit_message diff_base=HEAD~1
rincon do name=pr_description diff_base=master
rincon do name=release_notes diff_base=v0.1.0
rincon do name=explain_test_failure files=test/foo_test.go,/tmp/fail.log
rincon do name=spelling_grammar file=docs/CAPABILITIES.md
rincon do name=doc_vs_code files=docs/CLI.md,internal/cli/cli.go
rincon do name=review_diff diff_base=master
```

### Resolution flow

1. **Catalog lookup.** `capabilities.FindEntry(name)` returns the
   `Entry`. Missing → `FATAL_ERROR_NOT_FOUND`.
2. **Harness selection.** `cfg.Harness` overrides; otherwise
   `capabilities.Probe()` walks `HarnessNames` resolving each binary on
   PATH, and `capabilities.ResolveEntry(entry, status)` intersects with
   `entry.Priority`. No harness available → `FATAL_ERROR_UNAVAILABLE`.
3. **Prompt load.** `capabilities.LoadPrompt(name)` reads the embedded
   template at `internal/capabilities/prompts/<name>.txt`.
4. **Input preparation.** Dispatched on `entry.Input`. Missing required
   arg → `FATAL_ERROR_MISSING`; bad path → `FATAL_ERROR_NOT_FOUND`.
5. **Composition.** `composed = prompt + input`. No preamble for `do`
   (preamble is reserved for the legacy `rincon run` task path).
6. **Harness invocation.** Looked up from the merged invocation catalog
   (see `docs/HARNESS_TOML.md`). `stdin_from = "prompt"` pipes the
   composed prompt; otherwise it goes to a temp file referenced via
   `{prompt_file}`.
7. **Exec.** Capability-derived tokens are computed and substituted in
   args. Hard timeout enforced.
8. **Outcome.** Stdout printed to the user; `outcome.json` written
   under `cfg.OutcomeDir` (default `.rincon/outcomes`) with
   `capability=<name>`.

### CLI inputs

The `do` action accepts these keys on top of the standard set:

| Key | Use |
|---|---|
| `name=` | Capability name. Required. |
| `file=` | Single-file input (input shape `file`). |
| `files=` | Comma-separated paths (input shape `files`). |
| `diff_base=` | Base ref for diff input. Default `main`. |
| `diff_head=` | Head ref for diff input. Default `HEAD`. |
| `harness=` | Override the chosen harness by name. Optional. |

## Prompt templates

Tier A capability prompts live under `internal/capabilities/prompts/`
and ship embedded in the binary via `//go:embed prompts/*.txt`. Each
prompt is self-contained: it includes its own instruction header and
ends with a clearly marked input slot ("The file follows.", "The diff
follows.", etc.) below which Rincon appends the prepared input.

Loader: `capabilities.LoadPrompt(name)`. Missing prompt returns
`FATAL_ERROR_NOT_FOUND` with `prompt=<name>`.

Tier B and Tier C prompts are not yet authored.

## Probing and `rincon capabilities`

```sh
rincon capabilities
```

Prints the full catalog with per-capability availability. Each row
shows the tier, the count of installed harnesses that can satisfy the
capability, the highest-priority installed one, and the full priority
list filtered to installed harnesses.

`internal/capabilities/probe.go` walks `HarnessNames` (`claude`,
`codex`, `gemini`, `llm`, `opencode`, `pi`) and resolves each binary
on PATH using `diagnostics.CmdPath`. The resolution is purely
PATH-based; provider-key probing is post-MVP.

## Permission matrix

For each capability, what does Rincon let the agent process do?

| Capability | worktree | edit | network | subprocess | forge-read | forge-write |
|---|---|---|---|---|---|---|
| `review_file` | read | no | no | no | no | (Rincon) |
| `review_diff` | read | no | no | no | no | (Rincon) |
| `summarize_file` | read | no | no | no | no | (Rincon) |
| `commit_message` | read | no | no | no | no | none |
| `pr_description` | read | no | no | no | no | none |
| `release_notes` | read | no | no | no | no | none |
| `explain_test_failure` | read | no | no | no | no | none |
| `spelling_grammar` | read | no | no | no | no | (Rincon) |
| `doc_vs_code` | read | no | no | no | no | (Rincon) |
| `scan_repo` | read | no | no | no | no | (Rincon) |
| `trace_config` | read | no | no | no | no | (Rincon) |
| `find_dead_code` | read | no | no | no | no | (Rincon) |
| `triage_issue` | read | no | no | no | (prefetch) | (Rincon) |
| `docs_drift` | read | no | no | no | no | (Rincon) |
| `dependency_audit` | read | no | maybe | no | no | (Rincon) |
| `test_coverage_gaps` | read | no | no | no | no | (Rincon) |
| `propose_fix` | read | yes | no | no | no | (Rincon) |
| `housekeeping_pr` | read | yes | no | no | no | (Rincon) |
| `daily_digest` | read | no | no | no | (prefetch) | (Rincon) |
| `stale_issue_check` | (none) | no | no | no | (prefetch) | (Rincon) |
| `morning_briefing` | (none) | no | no | no | (prefetch) | (Rincon) |

`(Rincon)` in `forge-write` means Rincon performs the write on the
agent's behalf — the agent never receives the token. `(prefetch)` in
`forge-read` means Rincon runs the forge query *outside* the harness
and pipes the result in.

The matrix is design intent. MVP-2 enforces the read-only worktree
posture by default (the agent never gets a forge token); the
edit/write distinction lands when Tier B execution ships in MVP-4.

## See also

- `internal/capabilities/catalog.go` — the catalog data
- `internal/capabilities/prompts/` — Tier A prompt templates
- `internal/capabilities/probe.go` — harness probing and entry resolution
- `internal/capabilities/lookup.go` — by-name catalog lookup
- `internal/capabilities/prompt.go` — embedded prompt loader
- `internal/capabilities/report.go` — `rincon capabilities` table
- `internal/harness/do.go` — `RunDo` execution path
- `docs/HARNESS_TOML.md` — harness invocation catalog
- `docs/planning/CAPABILITIES.md` — open questions and post-MVP schema
