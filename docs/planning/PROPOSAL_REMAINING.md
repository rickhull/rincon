# PROPOSAL_REMAINING — gaps between current state and FINAL_PROPOSAL

Current state after Phases 1–5. Items grouped by category.

## Structural

### Harness absorption: eliminate `bin/rincon-run`

FINAL_PROPOSAL: "There is no separate `rincon-run`."

Current: `bin/rincon-run` (222 lines) is exec'd by `bin/rincon` for the `run`
action. All harness logic (codex invocation, prompt composition, outcome JSON)
lives there.

Needed: extract into `lib/harness.sh`, delete `bin/rincon-run`, handle `run`
dispatch in-process like all other actions. Update Justfile.

### `lib/forge_meta.sh`

FINAL_PROPOSAL lists `lib/forge_meta.sh` as a distinct module wrapping `bin/forge`.

Current: `resolve_defaults()` in `lib/dispatch.sh` calls `bin/forge` directly.
Functionally identical, but the proposal wanted the separation for clarity.
Low priority — can extract if the dispatch module grows.

## Artifact vocabulary: `lib/artifact/`

FINAL_PROPOSAL prescribes a `lib/artifact/` subtree with per-action modules:

```
lib/artifact/
  create.sh
  update.sh
  read.sh
  list.sh
  comment.sh
  label.sh
  close.sh
  reopen.sh
```

Current: all artifact operations are inlined in `lib/adapter/github.sh`. The
adapter module mixes portable artifact logic (dry-run JSON, arg validation) with
GitHub-specific wire behavior (repo selectors, API base, `gh` subcommands).

Needed: extract portable artifact vocabulary into `lib/artifact/*.sh`. The
adapter module should call these for validation/normalization and only contain
forge-specific wire code. This also enables future forge adapters to reuse the
same artifact layer.

## Artifact actions not yet implemented

FINAL_PROPOSAL command surface includes actions that don't exist yet:

| Command | Status |
|---------|--------|
| `rincon create` | implemented |
| `rincon list` | implemented (as `list_open`) |
| `rincon comment` | implemented |
| `rincon read` | not implemented |
| `rincon update` | not implemented |
| `rincon label` | not implemented |
| `rincon close` | not implemented |
| `rincon reopen` | not implemented |
| `rincon run` | works via `bin/rincon-run`, not absorbed |

## Command surface alignment

Current flat action names differ from the proposal's verb-noun model:

| Current | Proposal |
|---------|----------|
| `list_open` | `list` |
| `create` | `create` |
| `comment` | `comment` |

The proposal uses `list` (not `list_open`), and the command examples show
`artifact=issue id=123` style. Current code uses `number=` and `list_open`.
Aligning these is a surface-level change but affects the dispatch table,
usage text, and any consumers.

## Installation and deployment

FINAL_PROPOSAL prescribes:

- Package root at `~/.local/lib/rincon/`
- Thin PATH wrappers at `~/.local/bin/rincon` and `~/.local/bin/forge`
- `RINCON_ROOT` set by wrappers, not by self-location

Current: no install story. Scripts use `RINCON_ROOT` with a fallback to
`dirname "$0"` self-location. No wrapper generation, no `make install` target.

Needed: install target in Justfile, wrapper generation, README section.

## Open questions (from FINAL_PROPOSAL)

These remain unresolved:

1. **Outcome file schemas** — exact schemas for `.rincon/outcome.{branch,issue,comment}`
2. **Token scope from policy** — how scope derives from `.rincon.toml`
3. **Work item selection** — agent chooses vs. Rincon selects
4. **Follow-on runs** — automatic or human-gated
5. **Prompt library layering** — defaults, mode chunks, user overrides without DSL creep

## Not needed (already done)

- `RINCON_ROOT` adopted everywhere
- `bin/` + `lib/` + `etc/` + `share/` layout
- `lib/auth/` extraction (cache, github, setup)
- `lib/adapter/github.sh` extraction
- `lib/cli.sh` extraction
- In-process adapter dispatch (no exec)
- Subcommand namespacing (`auth`, `verify`, `run`)
- `lib/output.sh`, `lib/validate.sh`, `lib/diagnostics.sh`, `lib/dispatch.sh`
- `bin/gh.sh` reduced to thin wrapper
- `forge` remains standalone and pure
