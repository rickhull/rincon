# Aider

Aider is wired as a Rincon harness alongside `llm`, `dirac`, `pi`, and
`opencode`. Unlike `llm` (a thin chat pipe) and `dirac` (a community
agentic runner), aider is *edit-first by default*: its default coder
expects to modify files in a git repo and will refuse or stall when no
file is in scope. That bias is wrong for most Rincon capabilities,
which are read-only or pipe-shaped.

This doc maps aider's control surface to Rincon's capability tiers and
records which knobs are critical for which capability shapes.

Companion docs: `docs/CAPABILITIES.md` (catalog), `docs/HARNESS_TUNING.md`
(invocation catalog and tokens).

## Current invocation

`internal/harness/harness.go` ships three shape-specific aider variants,
plus the bare `aider` name retained as the edit-shaped back-compat entry:

| Harness | Shape | Key flags |
|---|---|---|
| `aider-ask` | Tier A / Tier C pipe-shaped | `--edit-format ask --map-tokens 0 --no-git --yes-always --no-stream --no-pretty --model {model} --message-file {prompt_file}` |
| `aider-nav` | Tier B read-only navigation | `--edit-format ask --yes-always --no-stream --no-pretty --model {model} --message-file {prompt_file}` |
| `aider-edit` / `aider` | Tier B edit | `--yes-always --no-auto-commits --model {model} --message-file {prompt_file}` |

The split matters because bare aider uses the default edit coder. That
is useful for edit-shaped work, but mis-fits pipe-shaped capabilities:
it asks for a target file, builds a repomap Rincon does not need, and
frames analyst tasks as edit tasks.

## Aider's control surface

Source: `~/git/aider/aider/args.py`, `~/git/aider/aider/coders/`.

### Edit format / coder selection

`--edit-format` (alias `--chat-mode`) chooses the coder. Choices come
from registered classes in `aider/coders/`. The Rincon-relevant ones:

| Format | System prompt summary | Edits files? | Demands a target file? |
|---|---|---|---|
| `ask` | "Act as an expert code analyst. Answer questions about the supplied code." | no | no |
| `context` | "Determine ALL the existing source files which will need to be modified." Returns a structured file list with relevant symbols. | no | no |
| `help` | Help/docs Q&A coder. | no | no |
| `diff`, `udiff`, `whole`, `patch`, `editblock`, etc. | Edit coders, model-dependent default. | yes | yes |
| `architect` | Two-model edit flow (planner + editor). | yes | yes |

`ask` is the right default for any Rincon capability where the input is
already supplied (Tier A pipe-shaped) or the output is a report/issue
with no file mutation. `context` is interesting for `scan_repo` /
`docs_drift` shape work where the answer is a list of files.

### File scope

| Flag | Meaning |
|---|---|
| `--file FILE` (repeatable) | File in the editable set. |
| `--read FILE` (repeatable) | Read-only context file. Provides content without inviting edits. |

### Repo map

| Flag | Meaning |
|---|---|
| `--map-tokens N` | Token budget for repomap. `0` disables it. |
| `--map-refresh auto\|always\|files\|manual` | Refresh policy. |
| `--map-multiplier-no-files` | Multiplier when no `--file` is given. |

The repomap costs tokens and time. Tier A pipe-shaped capabilities
should disable it; Tier B repo-navigation capabilities want it on.

### Run shape

| Flag | Meaning |
|---|---|
| `--message-file FILE` / `-f` | One-shot: read prompt, run, exit. |
| `--message TEXT` / `-m` | One-shot inline. |
| `--yes-always` | Auto-confirm. Required for non-interactive runs. |
| `--no-auto-commits` | Don't commit after edits. |
| `--no-git` | Skip git entirely. Useful when input is supplied and we don't want aider touching the repo. |
| `--no-stream` | Disable streaming output. Cleaner for stdout capture. |
| `--no-pretty` | Disable colorization. Cleaner for stdout capture. |
| `--no-show-model-warnings` | Suppress model-metadata warnings. |
| `--cache-prompts` | Enable provider-side prompt caching. |

### Debug

| Flag | Meaning |
|---|---|
| `--show-prompts` | Print system prompts and exit. Use to inspect what aider sends per coder before wiring routes. |
| `--show-repo-map` | Print the repomap and exit. |
| `--exit` | Run startup, exit before input. |

### Config layering

Aider supports `.aider.conf.yml` (searched in git root, cwd, home) and
`AIDER_*` environment variables (auto-prefix). Per-capability tuning
can live in config rather than only on the CLI, but Rincon's harness
catalog already centralizes invocations — keep tuning in
`internal/harness/harness.go` and `.rincon.toml` overrides.

## Mapping capabilities to aider knobs

The capability catalog (`internal/capabilities/catalog.go`) declares a
shape per entry. Aider needs a different invocation per shape.

### Shape 1: Tier A pipe-shaped (input supplied by Rincon)

Capabilities: `review_file`, `review_diff`, `summarize_file`,
`commit_message`, `pr_description`, `release_notes`,
`explain_test_failure`, `spelling_grammar`, `doc_vs_code`.

Rincon prepares the input and composes it with the embedded prompt
template. Aider only needs to read the message and reply — no file
discovery, no repomap, no git involvement.

Critical:

- `--edit-format ask` — switches off the edit-first system prompt.
- `--map-tokens 0` — Rincon supplied the content; the repomap is noise.
- `--no-git` — input is in the prompt; aider should not touch the repo.

Useful:

- `--no-stream`, `--no-pretty` — clean stdout for outcome capture.
- `--no-show-model-warnings` — quieter logs.
- `--cache-prompts` — these prompts are stable templates; caching pays.

Not needed: `--file`, `--read`, `--no-auto-commits` (no edits to commit).

### Shape 2: Tier B read-only (repo navigation, report/issue/comment)

Capabilities: `scan_repo`, `trace_config`, `find_dead_code`,
`triage_issue`, `docs_drift`, `dependency_audit`, `test_coverage_gaps`.

These require aider to walk the repo. The repomap is the value-add.
Output is a report, issue, or comment — not file edits.

Critical:

- `--edit-format ask` (default) or `--edit-format context` for
  capabilities whose output is a structured file list (`scan_repo`,
  `docs_drift`).
- `--map-tokens` left at default (or tuned up for large repos).
- Keep git enabled so Aider can build a repomap. Ask mode is read-only;
  disabling git makes Aider report `Git repo: none` and defeats this
  shape.

Useful:

- `--read <input-file>` for `trace_config` (the config file is
  read-only context, not an edit target).
- For `triage_issue` (Input=artifact): once forge prefetch lands, the
  fetched artifact text goes into the prompt; no `--file` needed.

Not needed: `--file`, `--no-auto-commits`.

### Shape 3: Tier B edit (propose_fix, housekeeping_pr)

Capabilities: `propose_fix` (Input=file), `housekeeping_pr` (Input=none).

The default edit coder is correct here. End-to-end proof of this shape
is deferred until the PR-output channel lands (see `STAIRCASE.md`
Stair 6). Two wiring items carry forward:

- `propose_fix` has `Input=file` but the file is piped through the
  prompt, not declared editable. Aider needs `--file <path>` to know
  which file to edit. The cleanest implementation is an `input_file`
  capability token (resolves to `cfg.File` when `Input=file`, empty
  otherwise) plus a post-substitution drop of empty `--flag VALUE`
  pairs in `execHarness`, so `aider-edit` Args can declare
  `"--file", "{input_file}"` without breaking `housekeeping_pr`.
- `--no-auto-commits` is essential (current invocation has it) so
  Rincon, not aider, controls the commit + PR step.

Critical:

- Default edit format (omit `--edit-format`).
- `--file <path>` for `propose_fix`.
- `--no-auto-commits`, `--yes-always`.
- `--map-tokens` default (repomap helps the editor pick context).

Useful:

- `--read` for any pinned reference files Rincon wants the editor to
  consult without modifying.

### Shape 4: Tier C meta/coordination

Capabilities: `daily_digest`, `stale_issue_check`, `morning_briefing`.

Tier C is "Tier A in disguise" — Rincon prefetches forge state and
pipes it. Same knobs as Shape 1.

## Shipped variant strategy

Rincon registers named variants in the harness catalog and lets the
capability priority list pick the right one:

| Variant | Flags |
|---|---|
| `aider-ask` | `--edit-format ask --map-tokens 0 --no-git --yes-always --no-stream --no-pretty --model {model} --message-file {prompt_file}` |
| `aider-nav` | `--edit-format ask --yes-always --no-stream --no-pretty --model {model} --message-file {prompt_file}` (repomap on) |
| `aider-edit` | current invocation, plus `--file` wiring for `propose_fix` |

Capability priority lists reference the variant that matches the shape:
`aider-ask` for Shape 1/4, `aider-nav` for Shape 2, and `aider-edit` for
Shape 3. The single entry name `aider` aliases the edit variant for
back-compat.

This keeps the harness catalog declarative — no per-capability
post-processing of argv — and makes the priority lists honest about
which aider mode they actually want.

## Field notes

Live smoke tests on 2026-04-28:

- `aider-ask` + `groq/llama-3.3-70b-versatile` completed
  `summarize_file` and `review_file` Tier A routes. It was fast and
  consistent on both runs.
- `aider-ask` + `mistral/mistral-large-latest` completed
  `summarize_file` and `review_file` Tier A routes. Output was clean
  markdown and among the better free/experiment-tier results observed.
- `aider-ask` + `gemini/gemini-2.5-flash` completed `summarize_file`
  and eventually completed `review_file`, but the review route hit
  transient 503 high-demand errors before succeeding. Treat Gemini Flash
  as useful but less consistent than Groq/Mistral for this Aider path.
- `aider-ask` + `openrouter/openrouter/free` exited successfully on
  `summarize_file`, but returned mostly a provider/model reasoning
  wrapper and little usable answer. Treat OpenRouter/free as useful for
  smoke-testing invocation, not quality.
- In a network-restricted sandbox, `aider-ask` exited 0 while stdout
  contained DNS/retry errors rather than a useful answer. Rincon now
  classifies provider failures from combined stdout/stderr, so this
  shape becomes `retryable_failure` instead of `success`.
- Aider writes banner/model/token accounting to stdout. Outcome summaries
  are usable, but not as clean as `llm` or successful Dirac plain text.
- `scan_repo` is now the first executable Tier B slice. It is report-only
  for the initial proof, so `aider-nav` can be evaluated without Rincon
  opening a forge issue from a noisy exploratory scan.
- `aider-nav` must not pass `--no-git`; Aider otherwise reports
  `Git repo: none` and disables the repomap, which defeats the
  repo-navigation shape.
- Live `aider-nav` + `groq/llama-3.3-70b-versatile` saw the repo and
  built a 4096-token repomap, then produced a usable `scan_repo` report.
  Aider subsequently retried into Groq TPM failures and still exited 0;
  Rincon now classifies that transcript as provider capacity failure.
- `scan_repo` now has the same explicit recommendation/finding-count
  contract as `spelling_grammar`. Rincon tolerates Aider's banner before
  the structured headers, but marks missing or inconsistent headers as a
  harness invocation failure.
- Live `aider-nav` + `mistral/mistral-large-latest` produced a
  structured answer, then continued into a second recommendation block.
  Rincon now requires exactly one recommendation/count pair for
  structured capabilities.

Cost note: live model tests can spend real API credits. Prefer
free-tier or cheap smoke models such as `groq/llama-3.3-70b-versatile`,
`mistral/mistral-large-latest`, `gemini/gemini-2.5-flash`,
`openrouter/openrouter/free`, or another explicitly free route. Direct
provider models are fine when the cost is intentional and measured.

## Knob criticality summary

| Knob | Shape 1 (pipe A) | Shape 2 (nav B) | Shape 3 (edit B) | Shape 4 (meta C) |
|---|---|---|---|---|
| `--edit-format ask` | **critical** | critical (or `context`) | — | **critical** |
| default edit coder | — | — | **critical** | — |
| `--map-tokens 0` | **critical** | — | — | **critical** |
| repomap on | — | **critical** | useful | — |
| `--no-git` | **critical** | — | — | **critical** |
| `--no-auto-commits` | — | — | **critical** | — |
| `--yes-always` | **critical** | **critical** | **critical** | **critical** |
| `--message-file` | **critical** | **critical** | **critical** | **critical** |
| `--file <path>` | — | — | **critical** (`propose_fix`) | — |
| `--read <path>` | — | useful (`trace_config`) | useful | — |
| `--no-stream`, `--no-pretty` | useful | useful | useful | useful |
| `--cache-prompts` | useful | useful | useful | useful |

## Open questions

- Does `--edit-format context` produce stdout that survives Rincon's
  outcome capture cleanly, or does it need a custom prompt template?
  Verify with `--show-prompts` before promoting `context` for
  `scan_repo` / `docs_drift`.
- For Tier C with prefetched forge state, is `--no-git` safe even when
  Rincon writes the issue/PR afterward? (Yes — Rincon does the forge
  call; aider just produces text.)
- Should `aider-edit` gain a `--read`-list token so Rincon can pin
  reference files per capability without mutating them?

## See also

- `~/git/aider/aider/args.py` — full CLI surface.
- `~/git/aider/aider/coders/` — coder classes and their system prompts.
- `internal/harness/harness.go` — Rincon's invocation catalog.
- `internal/capabilities/catalog.go` — capability shapes and priority lists.
- `docs/CAPABILITIES.md`, `docs/HARNESS_TUNING.md`.
- `docs/planning/STAIRCASE.md` — Stair 2 tracks aider integration.
