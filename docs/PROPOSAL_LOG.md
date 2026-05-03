# Proposal Log

Rincon restructures from a flat `bin/` + project-root layout to a package tree
(`bin/`, `lib/`, `etc/`, `share/`) with `RINCON_ROOT` as the runtime contract.
Two public commands: `forge` (pure config lookup) and `rincon` (all operations).
Namespaced subcommands (`rincon auth token`, `rincon verify adapter`) layered
alongside the original flat actions for backward compatibility.

Full proposal: [FINAL_PROPOSAL.md](planning/FINAL_PROPOSAL.md)

---

## Phase 1: Directory reorg + RINCON_ROOT

Moved `forges.config` → `etc/`, `example.config` → `etc/`, `prompts/` → `share/prompts/`.
Replaced `dirname "$0"` self-location in all scripts with `RINCON_ROOT` (with
fallback for development). Justfile exports `RINCON_ROOT`. No behavior change.

Outcome: `just test` passes. `forge list`, `diagnostics`, `tools` all work.

## Phase 2: lib/ modules + subcommand dispatch

Created four `lib/` modules sourced by `bin/rincon`:

- `lib/output.sh` — `fatal_error()` (deduplicated across scripts)
- `lib/validate.sh` — `is_word()`
- `lib/diagnostics.sh` — `cmd_path()`, `print_tools()`, `print_diagnostics()`
- `lib/dispatch.sh` — `resolve_defaults()`, `normalize_action()`

Added two-level action parsing: `rincon auth {token,setup,ensure,verify}`,
`rincon verify {adapter,auth,git,repo,label,all}`, `rincon run`. `verify`
serves as both flat action and domain (disambiguated by next arg type).

Outcome: `just test` passes. Both old and new command surfaces work.

## Phase 4: Auth extraction

Extracted auth lifecycle from monolithic `bin/gh.sh` (830 lines) into three
`lib/auth/` modules:

- `lib/auth/cache.sh` — `token_cache_file()`, `read_cached_token()`, `write_cached_token()`
- `lib/auth/github.sh` — `build_app_jwt()`, `mint_token()`, `ensure_token()`, `verify()`
- `lib/auth/setup.sh` — `setup_wizard()`, `ensure_setup()`, `start_over()`

Added `need_cmd()` to `lib/output.sh` (was duplicated in `bin/gh.sh` and
`bin/rincon-run`). `bin/gh.sh` sources auth modules; exec model unchanged.

Outcome: `just test` passes. Auth commands work unchanged.

## Phase 5: Adapter internalization

Replaced the exec subprocess model with in-process sourcing. Extracted remaining
adapter logic from `bin/gh.sh` into:

- `lib/adapter/github.sh` — wire functions, capture helpers, status/diagnostics,
  artifact operations, `adapter_dispatch()`
- `lib/cli.sh` — argv parsing, variable defaults, `print_usage()`

`bin/rincon` now sources `lib/adapter/$forge.sh` and calls
`adapter_dispatch()` directly. `bin/gh.sh` reduced to a 31-line thin wrapper.

Outcome: `just test` passes. All commands work through in-process dispatch.

## Phase 6: Harness absorption

Absorbed `bin/rincon-run` (222 lines) into `lib/harness.sh`. Removed duplicated
`fatal_error()` and `need_cmd()`. Wrapped harness logic in `run_check()` and
`run_task()` functions. `run_task` calls `mint_token()` directly instead of
spawning a `rincon` subprocess.

Added harness parameters (`task=`, `model=`, `mode=`, `harness=`, `timeout=`,
`work_item_id=`, `repo_path=`) to `lib/cli.sh` defaults and `parse_args`.
`run check` handled as early-exit before forge resolution; `run` dispatched
after auth/adapter sourcing (needs `mint_token`). Harness defaults forge to
github when not specified.

Deleted `bin/rincon-run`. Updated Justfile `harness-run` target.

Outcome: `just test` passes. `rincon run check` probes codex. `rincon run`
composes prompt and executes bounded agent task.

## Phase 7: Final surface + full extraction

**Mid-plan pivot:** backward compatibility was dropped as a non-goal. Original
plan called for aliases (`check_*` alongside `verify_*`, `list_open` alongside
`list`, `number=` alongside `id=`). User directed a clean break: land directly
on the FINAL_PROPOSAL command surface. This consolidation collapsed phases 7-9
into a single pass.

### Command surface renames

- `list_open` → `list`
- `check_auth` → `verify_auth`, `check_git` → `verify_git`
- `check_repo` → `verify_repo`, `check_label` → `verify_label`
- `check_all` → `verify_all`
- `number=` → `id=` (including `RINCON_NUMBER` → `RINCON_ID` throughout)

All renames applied to: `lib/dispatch.sh` normalize_action, `bin/rincon`
whitelist, `lib/adapter/github.sh` function names and `adapter_dispatch`,
`lib/cli.sh` parse_args and usage text, `Justfile` targets.

### Artifact extraction

Extracted portable artifact functions from `lib/adapter/github.sh` into
`lib/artifact/`:

- `lib/artifact/common.sh` — `require_repo()`, `marker_text()`,
  `body_with_marker()`, `artifact_json_fields()`, `artifact_subcommand()`
- `lib/artifact/create.sh` — `dry_run_pr()`, `dry_run_issue()`,
  `dry_run_comment()`
- `lib/artifact/capture.sh` — `run_capture()`, `read_capture_out()`,
  `read_capture_err()`

### Forge meta extraction

Extracted `resolve_defaults()` from `lib/dispatch.sh` into
`lib/forge_meta.sh`. `lib/dispatch.sh` now contains only `normalize_action()`.

### Dedup

Removed duplicate `cmd_path()` from `lib/adapter/github.sh` (already in
`lib/diagnostics.sh`, sourced by `bin/rincon`).

Updated `bin/rincon` to source all new modules. Updated `bin/gh.sh` thin
wrapper to source `lib/diagnostics.sh` and `lib/artifact/` modules.

Outcome: `just test` passes. Old action names (`check_*`, `list_open`,
`number=`) are rejected. New names work. Adapter contains only GitHub-specific
logic.

## Phase 8: Install and deployment

Added Justfile `install` and `uninstall` targets. Install copies repo to
`~/.local/lib/rincon/` via rsync and generates thin PATH wrappers at
`~/.local/bin/rincon` and `~/.local/bin/forge` that set `RINCON_ROOT` and
exec the real binary.

Outcome: `just test` passes. `just install` + `~/.local/bin/rincon diagnostics`
works end-to-end.

---

### Backward compat question for future planning

The mid-plan pivot in Phase 7 eliminated backward-compat aliases entirely. For
future structural changes, decide upfront whether backward compat is needed:
if the tool is not yet in wide use, clean breaks are simpler and avoid alias
maintenance debt. If users depend on existing names, plan a deprecation cycle
with explicit removal milestone.

---

## Stair 0: route truthfulness gap (G-009) confirmed and narrowed

Climbed 2026-04-28. Ran `spelling_grammar` smoke tests against 6 of 8
Tier A harnesses on `docs/CLI.md`:

- `llm` — PASS (OpenRouter plugin now installed)
- `gemini` — FAIL (transient 429; argv is correct)
- `pi` — PASS
- `aider` — PASS (2 findings, updated forge issue #13)
- `opencode` — PASS with noise (spurious issue #14; new gap G-012)
- `dirac` — TIMEOUT (no output after 3+ min; needs separate investigation)

G-009 status narrowed from `open/P1` to `narrowed/P2`. Gemini stale-argv
and llm plugin gaps are closed. Remaining issues are transient or tracked
separately (G-012 for opencode).

## Stair 0b: action surface proposal written

Climbed 2026-04-28. Evaluated five Phase-1 "see" actions by running each
against the current repo and comparing outputs side-by-side. Wrote
`docs/planning/ACTION_SURFACE.md` with inventory, overlaps, friction,
and reshape recommendation.

Recommendation: prototype `rincon status` aggregator first; per-capability
drill-down as follow-on; demote `tools` and `providers` to debug primitives.

## S2 (VISION part): three surgical edits landed

Climbed 2026-04-28. Fixed three known-stale spots in
`docs/planning/VISION.md`:

1. Harness probe list updated from 5 to 8 entries.
2. Stale `just <harness>::<capability>` recipe paragraph replaced with
   reference to embedded prompts in `internal/capabilities/prompts/`.
3. `review_file` output column corrected from `report or issue` to
   `report`.

The S2 readiness-rollup question is subsumed by the `rincon status`
proposal (Stair S4).

## G-012: opencode spurious forge issue — closed

Fixed two bugs in the issue-writer guard:

1. `Outcome.Summary` was populated from `ExecResult.Output` (combined
   stdout+stderr). Stderr content caused the parser to see extra
   non-empty lines, setting `HasBody=true` and bypassing the guard.
   Fix: added `ExecResult.Stdout` field; `Summary` now uses stdout-only.

2. `hasNonEmptyLinesAfter(lines, 2)` counted all non-empty lines, not
   just lines after the `Finding count:` header. Harnesses producing
   commentary before the structured header (e.g. aider ask mode)
   triggered the guard incorrectly. Fix: replaced with
   `hasBodyAfterHeader(lines)`.

## Stair 1: aider variants split — climbed

Split the single `aider` harness entry into three named variants in
`internal/harness/harness.go`:

- `aider-ask`: `--edit-format ask --map-tokens 0 --no-git` for Tier A/C
  pipe-shaped capabilities (no file demand, no repomap).
- `aider-nav`: `--edit-format ask --no-git` for Tier B read-only
  capabilities (repomap on, no edits).
- `aider-edit`: current invocation (default coder, `--no-auto-commits`)
  for Tier B edit capabilities.

Bare `aider` retained as `aider-edit` for back-compat. Capability
priority lists updated: Tier A/C → `aider-ask`, Tier B nav →
`aider-nav`, Tier B edit → `aider-edit`.

Added `binaryName()` in `probe.go` to resolve variant names to their
underlying binary (e.g. `aider-ask` → `aider`), using prefix-before-
hyphen convention to avoid import cycles with the harness package.

Smoke-tested `aider-ask` on `spelling_grammar`: confirmed working.

## Stair S5: per-capability timeout override — climbed

Added optional `Entry.TimeoutSeconds` to the capability catalog and a
single timeout resolver for `rincon do` / `rincon run`. Capability
timeouts now override harness timeouts, which override the CLI/default
timeout. Working docs updated in `docs/CAPABILITIES.md` and
`docs/HARNESS_TUNING.md`.

## Scan repo / harness contract hardening — climbed

Promoted `scan_repo` as the first narrow Tier B executable slice, using
report output while the route is proven. Added structured output
validation for recommendation/count capability contracts and classified
provider errors from combined stdout/stderr before accepting a harness
run as success. Fixed the first concrete `scan_repo` finding:
`WriteGeminiAuthType` now fails on invalid existing JSON instead of
silently overwriting it, and creates `.gemini/` with mode `0700`.

## Stair 3: dirac suitability sweep — climbed

Evaluated dirac as a candidate default agentic harness. Phase 3a
structural survey (`docs/HARNESS_COMPARISON.md`) showed pi has the
right knobs (`--no-tools`, `--tools <allowlist>`, slim default
prompt) while dirac cannot shed its tool layer. Phase 3b empirical
sweep confirmed: pi-ask scored 5/5/5/5 on Tier A, pi-nav scored
5/5/5/5 on Tier B (both on mistral-large-latest). Dirac failed on
all tested routes (DB-001 malformed tool schema, DB-006 model
substitution, DB-007 silent hang). Opencode shares DB-005 exit-code
bug. Pi promoted as default for both tiers. Dirac demoted; not
recommended for any Rincon capability until DB-001 and DB-006 are
resolved upstream.

Harness entries `pi-ask` and `pi-nav` added to
`internal/harness/harness.go`. Sweep tooling: `share/scripts/judge.sh`
and `share/scripts/harness-sweep.sh`.

## Stair 5: scan_repo Tier B promotion — climbed

Promoted `scan_repo` as the first documented Tier B capability.
Changes:

- Added `pi-ask` and `pi-nav` to `HarnessNames` in
  `internal/capabilities/probe.go` so `ResolveEntry` can discover them.
- Updated `scan_repo` priority list to prefer `pi-nav`, dropped `dirac`
  (not viable). `scan_repo` now auto-resolves to `pi-nav` without
  explicit `harness=` flag.
- Promoted all Tier B in `IsExecutable` (was: only `scan_repo`
  whitelisted). Other Tier B entries surface as `STATE=broken` in
  `rincon capabilities` until their prompts are authored.
- Updated `docs/CAPABILITIES.md` and `docs/AGENT_HARNESS.md` to
  reflect Tier B promotion and the expanded harness table.

## Stair 4: review_file issue-first promotion — climbed

Promoted `review_file` from `Output=report` to `Output=issue` and
adopted the `StructuredContract` recommendation/finding-count contract
shared with `spelling_grammar` and `scan_repo`. Changes:

- `internal/capabilities/catalog.go`: `review_file` flipped to
  `OutputIssue` + `StructuredContract: true`.
- `internal/capabilities/prompts/review_file.txt` rewritten to emit
  `Recommendation: …` / `Finding count: N` headers plus a
  `location | severity | finding | recommended fix` table. `severity`
  is closed to `bug | risk | smell`, ordered bug-first.
- `docs/CAPABILITIES.md` Tier A row updated (output `report` → `issue`).
- Test fixtures updated: `lookup_test.go` expects `OutputIssue`;
  `do_test.go` `TestRunDoStdinPipe` switched to `summarize_file` (no
  contract) so the `cat` echo path stays valid.

Route proven end-to-end via `pi-ask` + `mistral/mistral-large-latest`:
contract validated, dedup marker written, forge issue created on first
run. Second issue-emitting Tier A capability now documented; the
contract has three users (`spelling_grammar`, `scan_repo`,
`review_file`) which is enough to call the shape stable.

## Stair 7: artifact-input prefetch — climbed

Implemented the `artifact` input shape for `rincon do`. Changes:

- `internal/harness/do.go`: `prepareInput` `InputArtifact` branch now
  calls a new `prepareArtifactInput` helper that reuses
  `applyRepoForgeConfig` + `forge.ResolveDefaults` + `adapter.Read()`.
  The fetched artifact's title, state, labels, URL, and body are
  formatted as the prompt input. Reference key is `cfg.ID` (CLI
  `id=NUMBER`); kind defaults to `issue` and is overrideable via the
  existing `artifact=` setter.
- `internal/capabilities/prompts/triage_issue.txt`: first prompt for
  the artifact-input shape. Emits `## Triage` / `## Repo evidence` /
  `## Suggested next step` with a closed set of next-step labels.
- `docs/CAPABILITIES.md`: input-shape row for `artifact` no longer
  marked unimplemented; `id=` documented in the `do` CLI input table;
  example added.

Route proven end-to-end via `pi-nav` + `mistral/mistral-large-latest`
on a real forge issue: prefetch read the issue body, harness walked
the repo with tools, and produced a triage comment to stdout. Output
channel `comment` is still post-MVP — Rincon prints the comment but
does not post it; that lands in Stair 6.

## Stair 6: comment output channel — climbed

Wired the `comment` forge output. Changes:

- `internal/harness/do.go`: `maybeWriteForgeOutput` now dispatches on
  `entry.Output`. Issue path extracted to `writeForgeIssue`; new
  `writeForgeComment` path requires `cfg.ID`, reuses
  `applyRepoForgeConfig` + `forge.ResolveDefaults`, defaults artifact
  kind to `pull_request` (overrideable via `artifact=issue`), and posts
  via `adapter.Comment()`. Body is formatted by
  `managedForgeCommentBody` with the same hidden marker the issue path
  uses.
- `docs/CAPABILITIES.md`: forge-output section updated; output-channel
  table flips `comment` to "implemented (no dedup)".

Route proven: `triage_issue id=17` via `pi-nav` +
`mistral/mistral-large-latest` posted a triage comment to issue #17.
End-to-end now: artifact prefetch (Stair 7) → harness walk → Rincon
posts the comment.

Not done: dedup. Every successful run appends a new comment. The body
carries the rincon marker so a future stair (split out as 6c) can add
`ListComments` / `UpdateComment` to adapters and update in place. PR
output remains as Stair 6b on the main spine.

## Sideways S6: pi pivot — embedded model catalog

Shipped 2026-04-29. Added `bin/snorkel` as a separate dev-tool entry point
(kept out of `bin/rincon` because catalog generation is a dev-time concern,
not a runtime operation). `snorkel catalog` shells out to `pi --list-models`,
parses the tabular output in Go, and writes
`internal/provider/catalog_generated.go` — a flat slice of 545 models with
context windows, max output, reasoning, image support, and free-tier flags.

Changes:

- `cmd/snorkel/main.go`: new dev-tool binary with `catalog` subcommand
- `internal/provider/catalog.go`: `CatalogModel` type, `LookupModel`,
  `ModelContextWindow`, `ModelCapabilities` helpers
- `internal/provider/catalog_generated.go`: generated, checked in (545 models)
- `internal/calibration/store.go`: `ContextWindow` field on `Prediction`
- `cmd/rincon/main.go`: `buildTickPrediction` uses `LookupModel` for context
  window lookup alongside existing runtime cache pricing scan
- `pi.just`: simplified `generate-catalog` recipe to `go run ./cmd/snorkel catalog`
- `build.just`: all profiles build both `bin/rincon` and `bin/snorkel`

Pipeline: `snorkel catalog` → `pi --list-models` → parse → write Go source.
No JSON intermediate, no shell scripts, no `sweep-out` files.

See `docs/planning/PI_PIVOT.md` for full design and remaining work (pricing
fields, harness adapters, runtime retirement).

## Sideways S7: catalog-backed `rincon models`

Shipped. `rincon models` now lists the embedded generated model catalog
offline instead of requiring a populated `~/.cache/rincon/models/` runtime
cache. Provider filtering resolves catalog aliases, so `filter=gemini` maps to
the canonical `google` provider. Existing filters (`free=1`, `family=`,
`match=`, `omit=`) operate on generated `provider.Model` metadata.

`rincon models refresh` remains as the optional live `/models` fetch/cache path
for checking provider freshness.

## Sideways S8/S10: route-aware prediction and catalog keys

Shipped. `buildTickPrediction()` now resolves the selected harness route with
`harness.ResolveRoute()` before looking up model metadata. This lets defaulted
routes and qualified model strings populate prediction context window and cost
estimates from the embedded catalog, instead of only working when
`cfg.Provider` and `cfg.Model` were explicit native catalog keys.

Provider key presence reporting now derives its env-var list from
`provider.All()` / `Provider.KeyEnv`, keeping `rincon status` and
`rincon capabilities` aligned with `providers.overlay`.

## Sideways S7: catalog-first model reachability

Shipped. `reachability level=model` now checks the embedded generated model
catalog for the requested provider/native model pair before considering any
live provider validation. The model stage can therefore answer
`model_accepted` or `model_unknown` offline for all cataloged providers rather
than only live-probing OpenRouter and Groq.

## Sideways S8: provider action aliases and details

Shipped. `rincon providers filter=KEY` now resolves provider aliases, so
`filter=gemini` returns canonical `google` provider detail. Single-provider
detail output now includes route-relevant generated catalog fields such as
alias, key env, prefix, harnesses, per-harness aliases, LLM plugin hints,
models path, auth style, and free-tier classification.

## Sideways S9: outcome route/model reporting

Shipped. `RunDo` and legacy `RunTask` now populate the top-level outcome
`model` field from the resolved route model instead of raw `cfg.Model`. This
keeps defaulted provider-catalog models visible in outcome JSON while
`Outcome.Route` remains the structured source of truth for requested and
eventually resolved provider/model fields.

## Sideways S10: reachability from real harness defaults

Shipped. Reachability now derives provider rows from the real built-in harness
catalog instead of a diagnostics-local subset, normalizes provider aliases such
as `gemini` to canonical catalog keys, expands flexible harnesses from catalog
support, and uses the shared route resolver for provider/model selection. The
adapter package now probes tool paths directly through the lower-level binary
probe so diagnostics can depend on harness routing without an import cycle.
