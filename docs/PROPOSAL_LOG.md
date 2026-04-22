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
