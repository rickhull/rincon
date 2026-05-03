# Harness Invocation Catalog — Open Questions

Status: schema, embedded defaults, override semantics, and brace-token
substitution shipped 2026-04-25 as part of MVP-2. Reference is in
`docs/HARNESS_TOML.md`.

This doc tracks the open decisions and stretch work that did not land
with the initial implementation.

Companion docs: `docs/HARNESS_TOML.md` (working reference);
`docs/CAPABILITIES.md` (capability dispatch).

## Open Decisions

### 1. Wholesale vs field-merge override

`.rincon.toml` per-harness overrides currently replace the embedded
entry wholesale — copy the whole block to tweak one field. If users
commonly want to adjust just `args` while keeping `command` and
`timeout_seconds`, field-level merge would reduce friction.

**Lean:** wholesale for now, revisit if real friction surfaces. The
current friction is undocumented (no users yet); waiting for a
concrete report avoids over-designing the merge semantics.

### 2. Per-capability timeout override

Mirrors `CAPABILITIES.md` planning §"Open Questions" item 5. Today
the timeout comes from `[harness.<name>].timeout_seconds`. Tier B
`propose_fix` may need ≥10 minutes while Tier A `commit_message`
should be capped much lower.

**Lean:** add an optional `Entry.TimeoutSeconds` post-MVP. Resolution
order would be capability override → harness default → 900s fallback.

### 3. `{llm_model}` resolution layering

Currently resolved as: `[harness.llm].model` → `cli.Config.Model` →
`"claude-sonnet"`. Two more sources have been suggested:

- Per-capability `Model` field on `Entry`
- `RINCON_LLM_MODEL` env

**Lean:** add per-capability `Model` only when a concrete need
appears. The env-var path is implicit through `cli.Config.Model`
(already overridden by `RINCON_RUN_MODEL`).

### 4. `stdin_from` other values

`"prompt"` is the only legal value today. Plausible extensions:

- `"file:<path>"` — pipe a named file
- `"stdin"` — explicit pass-through from Rincon's stdin

**Lean:** YAGNI until a second case appears. The current shape covers
`llm` and any future pipe-shaped harness.

## Stretch

### `rincon harnesses` action

Print the merged invocation table — embedded defaults overlaid with
`.rincon.toml` overrides — mirroring what `rincon capabilities` does
for the catalog. Useful for debugging "why did it run that?" and a
natural place to show the override behavior.

Implementation sketch:

- Add `cli.ActionHarnesses ActionName = "harnesses"`
- `runHarnesses` calls `harness.MergedHarnesses(repoPath)` and prints
  one row per name with `command`, `args`, `timeout_seconds`,
  `stdin_from`, and a column flagging whether the entry is the
  embedded default or an override.
- Optional: `rincon harnesses name=<name>` for the full args dump.

Cost is small (~50 lines). Lands well alongside MVP-3 forge work as a
companion debugging aid.
