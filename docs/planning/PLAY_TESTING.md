# Rincon Play-Testing

Status: forward-looking. This is the field-trial protocol for MVP-2 — using
`rincon do` against real targets to learn what the prompts and outputs are
actually like, where the harness contract leaks, and which planning
assumptions survive contact.

The output of play-testing is not a passing test suite. It is a running log
of sessions plus an append-only findings list that feeds back into
`MVP.md`, `planning/CAPABILITIES.md`, and the prompt templates under
`internal/capabilities/prompts/`.

Companion: `docs/RINCON_WALKTHRU.md` (the menu); this doc is how to eat the
meal and report back.

## Why play-test before MVP-3

MVP-3 wires forge output (`issue`, `comment`, `pull_request`) for the Tier A
capabilities that declare those outputs. That work is only worth doing if
the underlying capabilities produce useful content. If `review_file`
produces noise, landing noise on the forge is a regression, not progress.

Play-testing answers, in order:

1. Do the 9 Tier A prompts produce useful output on real inputs?
2. Which harness × capability pairs are production-ready?
3. Does `outcome.json` carry the right fields for downstream consumption?
4. Where does the harness contract leak (timeouts, exit codes, stdout
   shape)?

A "yes" on (1) and a clear answer on (2) is the green light for MVP-3.
Anything else reorders the roadmap.

## Scope of a session

- One repo, one harness, one capability per invocation.
- Tier A only. The 9 entries with prompt files under
  `internal/capabilities/prompts/`.
- Report-only output. Forge channels are not wired yet; ignore the
  declared `Output` field on each capability.
- Do not fix issues mid-session. Note them and move on. Mid-session
  fixes contaminate the signal.

## The Tier A matrix

| Capability             | Input shape | CLI key                   |
|------------------------|-------------|---------------------------|
| `review_file`          | file        | `file=PATH`               |
| `summarize_file`       | file        | `file=PATH`               |
| `spelling_grammar`     | file        | `file=PATH`               |
| `doc_vs_code`          | files       | `files=DOC,SRC`           |
| `explain_test_failure` | files       | `files=TEST,LOG`          |
| `review_diff`          | diff        | `diff_base=` `diff_head=` |
| `commit_message`       | diff        | `diff_base=` `diff_head=` |
| `pr_description`       | diff        | `diff_base=` `diff_head=` |
| `release_notes`        | diff        | `diff_base=TAG diff_head=TAG` |

Diff defaults are `<repo-default-branch>...HEAD` when keys are omitted.

## Harness coverage

Embedded harnesses: `llm`, `pi`, `opencode`, `dirac`, `gemini`, `codex`,
`claude`.
For Tier A, `llm` is the cheapest and most reproducible — use it as the
baseline. Add a second harness (whichever the operator has installed) for
side-by-side comparison on at least one capability per session.

`rincon run check harness=llm` should exit 0 before starting. This is a
PATH-level probe, not a guarantee that the harness will successfully
execute in the current environment.

## Per-run record

Capture as a row per invocation. Plain text, in this doc's findings log
or a session-scoped file under `.rincon/playtests/<date>/`:

```
capability     : review_file
input          : internal/adapter/gh.go
harness/model  : llm / qwen/qwen3-coder:free
wall_time_s    : 18
exit_code      : 0
outcome.status : success
rating         : 2  # 1=noise, 2=mixed, 3=useful
surprise       : agreed file is too long; missed that NewAdapter is a
                 dispatch table — would have been the obvious comment.
```

`rating` is the load-bearing field. It is subjective on purpose: a useful
review is one a human would file as an issue. A noisy review is one a
human would silently delete.

## First session: 90-minute breadth pass

The goal is one rated row for each of the 9 Tier A capabilities, against
inputs from this repo.

### Setup (10 min)

1. `rincon run check harness=llm` — confirm `llm` is on PATH. If not,
   fix wiring; that is finding #1 and the session pivots.
2. `rincon do name=review_file file=docs/README.md` — smoke test. Should
   produce non-empty stdout and `.rincon/outcomes/<...>/outcome.json`.
3. Note the `outcome.json` fields. If anything is missing for downstream
   forge-output consumption (capability name, harness used, timing,
   output size, eventual input hash), that is a finding for MVP-3 design.

### Breadth pass (60 min, ~7 min per capability)

Suggested inputs from this repo:

| Capability             | Suggested input                                    |
|------------------------|----------------------------------------------------|
| `review_file`          | `internal/adapter/gh.go`                           |
| `summarize_file`       | `docs/planning/VISION.md`                          |
| `spelling_grammar`     | `docs/RINCON_WALKTHRU.md`                          |
| `doc_vs_code`          | `docs/CLI.md` + `internal/cli/kinds.go`            |
| `explain_test_failure` | a deliberately broken test + its `go test` output  |
| `review_diff`          | `diff_base=HEAD~5 diff_head=HEAD`                  |
| `commit_message`       | stage a trivial change, run with default diff      |
| `pr_description`       | branch diff vs `master`                            |
| `release_notes`        | between two tags, or skip if no tags exist         |

Record one row per invocation. Skip any that fail wiring; note as finding.

### Findings write-up (20 min)

Append a section to this doc under "Findings log" (below). Three buckets:

- **What worked.** Capabilities rated 3, with one-line justification.
- **What was noisy.** Capabilities rated 2, with the failure mode.
- **What was broken.** Capabilities rated 1 or that errored out.

Each finding ends with a tag indicating which doc/file should change:

- `→ MVP.md` — reorders or scopes a phase
- `→ planning/CAPABILITIES.md` — settles or adds an open question
- `→ planning/HARNESS_TUNING.md` — harness contract or invocation issue
- `→ prompts/<name>.txt` — prompt template needs revision
- `→ outcome.json` — schema gap

## Subsequent sessions

After the breadth pass, depth passes are cheaper and more informative.

### Depth pass: one capability, varied inputs

Pick the highest-rated Tier A capability. Run it against 5+ varied inputs
of different size, language, style. The goal is to find where the prompt
generalizes vs. got lucky on the breadth-pass example.

### Cross-harness pass: one capability, multiple harnesses

Pick a stable capability. Run it through `llm`, `pi`, and one tool-using
harness (`codex` or `opencode`). Same input, same prompt, different
harness. The goal is to learn whether harness fallback in
`Capability.Priority` is real or theoretical for Tier A.

### Pathological inputs

Deliberately bad inputs: binary files, generated code, empty files,
files with mixed encoding, multi-megabyte files. Record what fails
gracefully and what doesn't. These findings drive `prepareInput`
hardening and per-capability size limits.

## Stop conditions

A play-testing arc is complete when **either**:

- Each Tier A capability has at least 3 rated rows across distinct inputs
  *and* a clear "ship it / fix prompt / defer" call exists for each, **or**
- A finding emerges that is large enough to change MVP-3's shape (e.g.
  prompts need a redesign before forge output is meaningful) — in which
  case stop, update `MVP.md`, and resume after the redesign.

## What play-testing does *not* cover

- Tier B / Tier C capabilities. They have catalog entries but no
  execution wiring in the shipped `do` path. Do not invoke them;
  `do name=scan_repo` returns `FATAL_ERROR_UNSUPPORTED`, and the
  failure carries no play-test signal.
- `artifact` input shape. Returns `FATAL_ERROR_UNSUPPORTED`. MVP-4.
- Multi-repo orchestration. MVP-5.
- Forge writes. MVP-3.
- `.rincon.toml` `[capability.*]` overlays. Not parsed.
- RINCON.md injection. Punted.

If a session pulls toward any of these, that is itself a finding —
"capability X is unusable without Y" is exactly the kind of cross-cutting
signal play-testing exists to surface.

## Findings log

Append-only. Newest at the top. Each entry: date, session type, summary,
tagged action items.

### 2026-04-27 — `spelling_grammar` route probe

- Scope:
  - capability: `spelling_grammar`
  - input: `docs/CLI.md`
  - harnesses tried: `llm`, `gemini`, `pi`, `claude`

- What worked:
  - `claude` completed a full Tier A route and Rincon successfully
    created a forge issue artifact.
  - `pi` got past local harness startup and failed upstream with a
    provider 429. This is useful because it distinguishes a valid route
    shape from a transient provider limit.
  - `verify_repo` and `verify_label` both succeeded when rerun outside
    the sandbox, confirming the forge path was real.

- What was noisy:
  - the successful `claude` run returned `No issues found.` but Rincon
    still created an issue. That exposed a forge-writer bug rather than
    a harness problem.

- What was broken:
  - `llm` route failed with `Unknown model: openrouter/qwen/qwen3-coder:free`
    because the local install did not have the expected OpenRouter plugin
    surface.
  - `gemini` route failed because the embedded invocation still used the
    old `--prompt-file` shape while the installed CLI expects
    `-p/--prompt`.

- Actions:
  - `→ STAIRCASE.md` — add route-truthfulness gaps for `llm`,
    `gemini`, and the prompt/issue-writer contract
  - `→ prompts/spelling_grammar.txt` — tighten output contract with
    explicit recommendation and finding count
  - `→ internal/harness/do.go` — suppress forge issue creation on
    explicit no-findings results
  - `→ HARNESS_TUNING.md` / readiness work — stop implying all
    PATH-available Tier A harnesses are equally runnable

- Follow-up result:
  - reran `spelling_grammar` with `claude` after tightening the prompt
    contract
  - model output:
    - `Recommendation: no_issue`
    - `Finding count: 0`
  - Rincon behavior:
    - `[rincon] no issue created: no findings`
  - Interpretation:
    - the explicit recommendation/findings contract is a better shape
      than the earlier prose-only path, at least for `claude`

### 2026-04-27 (session 2) — `spelling_grammar` end-to-end with llm/openrouter

- Scope:
  - capability: `spelling_grammar`
  - input: `docs/planning/CAPABILITIES.md`
  - harness: `llm`
  - models tried: `qwen/qwen3-coder:free`, `llama-3.3-70b-instruct:free`,
    `gemma-3-27b-it:free`, `gemma-4-31b-it:free`,
    `nemotron-3-super-120b-a12b:free`, `minimax-m2.5:free`,
    `hermes-3-llama-3.1-405b:free`, `qwen3-next-80b-a3b-instruct:free`,
    `gpt-oss-120b:free`

- What worked:
  - `minimax/minimax-m2.5:free` produced findings and Rincon created
    forge issue #3 (then #5, #6, #7 after re-runs).
  - `openai/gpt-oss-120b:free` produced findings and Rincon created
    forge issue #4.
  - The full route is functional: `llm` harness → openrouter provider →
    model → structured output → forge issue creation.
  - The `Recommendation: create_issue` / `no_issue` prompt contract works
    — `no_issue` runs correctly suppress issue creation.
  - Cold-start requirement documented: `llm install llm-openrouter` and
    `llm keys set openrouter` are both required before models appear.

- What was noisy:
  - Free-tier capacity is unreliable. 6 of 8 models returned 429 on
    first attempt. The failures are correctly classified as
    `retryable_failure` but Rincon does not distinguish capacity vs
    quota in the outcome. → `→ outcome.json` / `→ DATA_MODEL.md`
  - Model output quality varies significantly between free models.
    `minimax-m2.5` found 1-3 findings; `gpt-oss-120b` found 3. Neither
    was obviously noise, but the inconsistency across models is notable.

- What was broken:
  - **Dedup bug**: new issues were created without the HTML comment
    marker in the body, so `Select()` could never find them on re-run.
    Fixed: `forgeIssueBody(*outcome, false)` → `forgeIssueBody(*outcome, true)`
    in `do.go`. `→ internal/harness/do.go`
  - **`gh issue list --label` inconsistency**: after creating issues #3-#7
    with the `rincon` label, `gh issue list --label rincon` only returned
    #1. `gh issue view N` works for each individually. Likely GitHub API
    eventual consistency, but the dedup path is fragile if list results
    are incomplete. `→ internal/adapter/gh.go`
  - `llm models list` showed no openrouter models until `llm keys set
    openrouter` was run — even with `OPENROUTER_API_KEY` in env. The
    plugin requires the key in llm's keychain. `→ FREE_TIER.md`

- Rating: **2** (mixed) — the route works, but free-tier capacity and
  the dedup bug mean it's not repeatable enough to call proven.

<!-- entries appended after each session -->
