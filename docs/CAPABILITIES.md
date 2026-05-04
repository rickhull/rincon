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
`docs/HARNESS_TUNING.md` for the harness invocation catalog.

## Tiers

Capabilities are organized into three tiers by the harness power they
need.

| Tier | Shape | Examples |
|---|---|---|
| **A** | Agentic, path-based, read-only. Rincon gives the harness file paths and prompt context; the harness opens what it needs. | `review_file`, `summarize_file`, `commit_message` |
| **B** | Tool-using, repo-navigating. Harness reads file paths, follows imports, sometimes edits files. | `scan_repo`, `propose_fix`, `triage_issue` |
| **C** | Meta / coordination. Recurring summaries built from forge state plus repo log; mostly Tier A in disguise. | `daily_digest`, `morning_briefing` |

Tier A is the workhorse. Tier B is executable (promoted via scan_repo
as the first proof). Tier C entries exist in the catalog but their
execution path is post-MVP.

## Catalog v1

21 entries. Each row carries a `Tier`, an `Input` shape, an `Output`
channel, an optional `Tools` set, a harness `Priority` list, and a
one-line `Summary`. The Go schema (`internal/capabilities/catalog.go`):

```go
type Entry struct {
    Name           string
    Tier           Tier
    Input          string   // none | file | files | diff | artifact
    Output         string   // report | issue | pull_request | comment | none
    Tools          []string // minimum tool set; nil for read-only Tier A
    Priority       []string // harness names, highest priority first
    TimeoutSeconds int      // optional per-capability hard timeout override
    Summary        string
}
```

`TimeoutSeconds` is optional. When set, it is the hard timeout for that
capability and takes precedence over the selected harness timeout. If it
is unset, Rincon uses the harness timeout, then the CLI/default timeout.

### Tier A — agentic, path-based (9)

| Capability | Input | Output | Summary |
|---|---|---|---|
| `review_file` | one file | issue | Review a single file for bugs and clarity. |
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
declared input (captures file paths, runs `git diff`, etc.) before
invoking the harness.

### Tier B — tool-using (9)

| Capability | Input | Output | Tool set |
|---|---|---|---|
| `scan_repo` | none | report | read, grep, find, ls |
| `trace_config` | file | report | read, grep, find, ls |
| `find_dead_code` | none | issue | read, grep, find, ls |
| `triage_issue` | artifact | comment | read, grep, find, ls |
| `docs_drift` | none | issue | read, grep, find, ls |
| `dependency_audit` | none | report | read, grep, find, ls |
| `test_coverage_gaps` | none | issue | read, grep, find, ls |
| `propose_fix` | file | pull_request | read, grep, find, ls, edit, write |
| `housekeeping_pr` | none | pull_request | read, grep, find, ls, edit, write |

`scan_repo` is the first promoted Tier B capability. Auto-resolution
picks `pi-nav` (sweep-proven 5/5/5/5 on mistral-large-latest). Its
prompt uses the same structured recommendation contract as
`spelling_grammar`: `Recommendation: create_issue|no_issue`,
`Finding count: N`, then a bounded findings table when `N > 0`. Rincon
validates this contract before accepting the run as success.

```sh
rincon do name=scan_repo
rincon do name=scan_repo model=mistral/mistral-large-latest
```

Other Tier B entries are executable but lack prompts; they surface as
`STATE=broken` in `rincon capabilities` until their prompts are authored.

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
| `file` | Read the path from `cfg.File` and pass the path into the prompt. Rincon still hashes the file contents for dedupe and outcome bookkeeping. |
| `files` | Split `cfg.Files` on commas, verify each path, and pass the paths into the prompt as file markers. Rincon still hashes the file contents for dedupe and outcome bookkeeping. |
| `diff` | Run `git diff <DiffBase>...<DiffHead>` (default `<repo-default-branch>...HEAD`) and pipe the result. |
| `artifact` | Forge adapter fetch (`Read()`). Reference supplied via `id=NUMBER`; forge coordinates resolved from `.rincon.toml`. Title, state, labels, URL, and body are formatted as the input. |

The input is supplied by Rincon *before* the harness runs. For file
shapes, Rincon now supplies paths rather than inlining file contents so
the agentic harness can open the files itself.

### Output channel

| Channel | Behavior | Status |
|---|---|---|
| `report` | Print to stdout, write `outcome.json`. | implemented |
| `issue` | Create or update a forge issue for successful Tier A runs. | implemented (minimum MVP-3 path) |
| `pull_request` | Push branch, open or update PR. | post-MVP (MVP-3) |
| `comment` | Post on the artifact identified by `cfg.ID`. | implemented (no dedup; appends per run) |
| `none` | Record outcome, no forge call. | implemented |

Today the shipped forge-write path is intentionally narrow:

- Tier A `issue` output is live
- `comment` output is live (no dedup — every successful run appends a
  new comment; the body carries a marker so a future stair can land
  update-in-place once adapters grow `ListComments` / `UpdateComment`)
- `pull_request` remains post-MVP
- Tier C output writes remain planned

### Tool requirements

A capability declares the minimum tool set it needs. The harness's
priority list is filtered to those that can supply at least that set.

| Tool | Meaning | Harnesses |
|---|---|---|
| `read` | Open files in cwd | all |
| `grep`, `find`, `ls` | Navigate worktree | all |
| `edit`, `write` | Modify files in cwd | `codex`, `claude`, `gemini`, `pi` |
| `subprocess` | Exec arbitrary commands | `codex` (sandbox), `claude` (settings) |

Tool requirements drive two capability-derived tokens at exec time:

- `{pi_tools}` — comma-join of `Entry.Tools`, fed to `pi --tools`.
- `{codex_sandbox}` — `workspace-write` if `Tools` ⊇ `{edit, write}`,
  else `read-only`.

See `docs/HARNESS_TUNING.md` for the full token table.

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
rincon do name=scan_repo
rincon do name=scan_repo model=mistral/mistral-large-latest
rincon do name=triage_issue id=17
```

### Resolution flow

1. **Catalog lookup.** `capabilities.FindEntry(name)` returns the
   `Entry`. Missing → `FATAL_ERROR_NOT_FOUND`.
2. **Harness selection.** `cfg.Harness` overrides; otherwise
   `capabilities.Probe()` walks `HarnessNames` resolving each binary on
   PATH, and `capabilities.ResolveEntry(entry, status)` intersects with
   `entry.Priority`. No harness available → `FATAL_ERROR_UNAVAILABLE`.
3. **Tier gate.** Tier A and Tier B entries are executable. Tier B
   entries without authored prompts surface as `FATAL_ERROR_NOT_FOUND`.
   Tier C invocation returns `FATAL_ERROR_UNSUPPORTED`.
4. **Prompt load.** `capabilities.LoadPrompt(name)` reads the embedded
   template at `internal/capabilities/prompts/<name>.txt`.
5. **Input preparation.** Dispatched on `entry.Input`. Missing required
   arg → `FATAL_ERROR_MISSING`; bad path → `FATAL_ERROR_NOT_FOUND`.
6. **Composition.** `composed = prompt + input`. No preamble for `do`
   (preamble is reserved for the legacy `rincon run` task path).
7. **Harness invocation.** Looked up from the merged invocation catalog
   (see `docs/HARNESS_TUNING.md`). `stdin_from = "prompt"` pipes the
   composed prompt; otherwise it goes to a temp file referenced via
   `{prompt_file}`.
8. **Exec.** Capability-derived tokens are computed and substituted in
   args. Hard timeout enforced.
9. **Outcome.** Stdout printed to the user; `outcome.json` written
   under `cfg.OutcomeDir` (default
   `${XDG_DATA_HOME:-$HOME/.local/share}/rincon/projects/<hash>/outcomes`) with
   capability metadata plus `input_kind`, `input_ref`, and `input_hash`.
10. **Forge write (issue-only, when declared).** Successful Tier A
   capabilities that declare `output=issue` resolve forge config from
   `.rincon.toml`, then create or update an issue using deterministic
   title/body wrapping plus a hidden dedup marker. If the configured
   label is missing, Rincon creates it first. See "Forge output:
   issue-first" below for the contract.

## Forge output: issue-first

The shipped forge-write path is intentionally narrow: Tier A
capabilities whose declared `Output` is `issue` produce one forge
artifact per `(capability, input_hash, output)` tuple, idempotent on
re-run.

### Title

Generated deterministically from capability + input reference:

```text
rincon: <capability> on <input_ref>
```

Example: `rincon: spelling_grammar on docs/CLI.md`. Long titles are
normalized so file-shaped inputs use repo-relative paths and stay
bounded.

### Body

The model summary is wrapped in a small Rincon-owned envelope, with a
hidden HTML-comment dedup marker at the footer:

```md
Capability: <capability>
Input: <input_ref>
Harness: <harness>

<model summary>

<!-- rincon: capability=<name> input_hash=sha256:... output=issue -->
```

On update, Rincon preserves human-authored text outside the managed
block and rewrites the Rincon-managed region in place.

### Dedup key

```text
capability + input_hash + output
```

If an open issue with the same marker exists, Rincon updates it.
Otherwise, it creates a new one. No close-and-replace behavior; no
external state file.

### No-findings suppression

When a capability emits `Recommendation: no_issue` (or its prompt
equivalent), Rincon suppresses issue creation entirely. See the
prompt contract under `internal/capabilities/prompts/`.

### Out of scope

`comment` and `pull_request` outputs are post-MVP. Tier B / Tier C
forge writes are post-MVP.

### CLI inputs

The `do` action accepts these keys on top of the standard set:

| Key | Use |
|---|---|
| `name=` | Capability name. Required. |
| `file=` | Single-file input. Rincon passes the file path (input shape `file`). |
| `files=` | Comma-separated paths. Rincon passes file paths (input shape `files`). |
| `diff_base=` | Base ref for diff input. Default repo default branch. |
| `diff_head=` | Head ref for diff input. Default `HEAD`. |
| `harness=` | Override the chosen harness by name. Optional. |
| `id=` | Forge artifact reference for `artifact` input shape (e.g. `id=42`). |

## Prompt templates

Tier A capability prompts live under `internal/capabilities/prompts/`
and ship embedded in the binary via `//go:embed prompts/*.txt`. Each
prompt is self-contained: it includes its own instruction header and
ends with a clearly marked input slot ("The file path follows.", "The
diff follows.", etc.) below which Rincon appends the prepared input.

Loader: `capabilities.LoadPrompt(name)`. Missing prompt returns
`FATAL_ERROR_NOT_FOUND` with `prompt=<name>`.

Tier B and Tier C prompts are authored incrementally. `scan_repo` is
the first Tier B prompt. Other Tier B entries are cataloged but lack
prompts; they surface as `STATE=broken` in `rincon capabilities`. Tier C
prompts are not yet authored.

## Probing and `rincon capabilities`

```sh
rincon capabilities
```

Prints the full catalog with per-capability execution state. Each row
shows:

- `STATE=runnable` for executable entries with an embedded prompt and at
  least one installed harness
- `STATE=no_harness` for executable entries whose prompt exists but no
  preferred harness is installed
- `STATE=planned` for entries that are cataloged but not yet executable
- `STATE=broken` if an executable entry somehow lacks its embedded prompt

`internal/capabilities/probe.go` walks `HarnessNames` (`claude`,
`codex`, `gemini`, `pi`, `pi-ask`, `pi-nav`) and resolves each binary
on PATH using `diagnostics.CmdPath`. The harness rollup is still
PATH-based; the `STATE` column is what distinguishes runnable work from
catalog-only entries.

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
| `scan_repo` | read | no | no | no | no | none |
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
- `docs/HARNESS_TUNING.md` — harness invocation catalog
- `docs/planning/CAPABILITIES.md` — open questions and post-MVP schema
