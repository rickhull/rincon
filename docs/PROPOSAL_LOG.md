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
