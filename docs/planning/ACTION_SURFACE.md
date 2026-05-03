# Action Surface Evaluation — Phase 1 "See" Actions

Status: proposal (Stair 0b). No code changes; this document evaluates the
current five Phase-1 actions and recommends a reshape path.

## Inventory

| Action | File | Entry fn | What it reports | Who it serves |
|---|---|---|---|---|
| `tools` | `cmd/rincon/main.go:145` | `runTools` | PATH locations of 11 CLIs (gh, glab, fj, tea, jq, git, just, go, openssl, curl, uv) | operator |
| `diagnostics` | `cmd/rincon/main.go:327` | `runDiagnostics` | User, forge config, paths, tools subset, systemd, git origin, adapter | operator |
| `capabilities` | `cmd/rincon/main.go:332` | `runCapabilities` | Catalog table: name, tier, state, availability count, preferred harness, harness list | operator |
| `reachability` | `cmd/rincon/main.go:550` | `runReachability` | Per-route (harness×provider) network/auth/key/model status | operator, debug |
| `providers` | `cmd/rincon/main.go:590` | `runProviders` | Provider name, kind (direct/gateway), API base, default model | operator, debug |

## Observed Overlaps

1. **PATH-resolved CLIs appear in three actions.**
   `tools` prints 11 CLIs. `diagnostics` prints a subset (gh, jq, just,
   openssl, curl, systemctl, loginctl). `capabilities` § [harnesses]
   prints the 8 harness binaries. An operator checking "is X installed?"
   must know which action to consult.

2. **Provider identity appears in three actions.**
   `providers` lists name, kind, API base, default model.
   `reachability` repeats all of those fields per route row.
   `capabilities` § [provider keys] reports key presence for a subset of
   the same providers.

3. **Git/forge config is split across two actions.**
   `diagnostics` shows origin, forge, adapter. `reachability` at
   `level=network` shows the forge row separately. Neither is a single
   place to answer "is my forge wired up?"

## Friction Points

1. **No single Phase-1 command answers the operator's first question.**
   A new operator wants to know: "can I run `spelling_grammar` right now?"
   They must run `capabilities` (see it's `runnable`), then know that
   `runnable` only means "harness on PATH" — not that the provider key is
   set, not that the model is reachable, not that the free-tier quota
   isn't exhausted. To check those, they must run `reachability` and
   correlate the harness×provider matrix back to the capability's priority
   list.

2. **`reachability` output is verbose and hard to scan.**
   At `level=model` it produces 30+ rows (8 harnesses × 4–9 providers each
   + forge). The additive level design (`network < auth < key < model`)
   means the only useful view (`level=model`) is the most verbose. There
   is no summary or roll-up.

3. **`tools` and `providers` are debug primitives exposed as top-level
   actions.**
   They are useful during development but don't answer a new operator's
   question directly. An operator who runs `rincon tools` sees `glab: not
   found` and `fj: not found`, which is noise unless they're specifically
   debugging GitLab or Forgejo support.

4. **`diagnostics` is a grab bag.**
   It mixes identity (user, host), filesystem paths, tool paths (subset of
   `tools`), systemd state, git origin, and adapter status. It is useful
   as a debug dump but not as a surface for a specific question.

## Reshape Options

### Option 1: `rincon status` aggregator

A new top-level action that produces a single summary:

```
Rincon Status

[harnesses]  8/8 on PATH
[providers]  7/9 keys set (openai: missing)
[forge]      github (origin: rickhull/rincon, adapter: available)
[capabilities]
  Tier A:  9 runnable
  Tier B:  8 planned
  Tier C:  3 planned

Run `rincon status --verbose` for per-route detail.
```

The `--verbose` flag dumps the full `reachability level=model` matrix
inline, so a single command goes from summary to full detail.

`tools`, `providers`, and `diagnostics` remain as debug primitives but
are not the first thing documented for new operators.

Tradeoffs:
- (+) One command answers "am I set up?"
- (+) Replaces the need to run 3–4 actions and correlate
- (-) New action to maintain; aggregation logic to keep honest
- (-) `reachability` is still needed for deep debugging; `status` is a
      summary, not a replacement

### Option 2: Per-capability drill-down

Extend `rincon capabilities` with a `cap=<name>` filter that shows full
route truth for one capability:

```
$ rincon capabilities cap=spelling_grammar

spelling_grammar  Tier A  runnable
  preferred: llm (openrouter/free)
  routes:
    llm       openrouter/free   key_valid  model_accepted  ✓
    pi        openrouter/free   key_valid  model_accepted  ✓
    opencode  openrouter/free   key_valid  model_accepted  ✓
    ...
    gemini    gemini/2.5-flash  key_valid  deferred        ⚠
```

Tradeoffs:
- (+) Directly answers "can I run X?"
- (+) Natural extension of existing action
- (-) Doesn't help with the general "am I set up?" question
- (-) Still requires running `capabilities` without `cap=` to see the
      full menu

### Option 3: Combine both

`rincon status` as the operator-facing summary (Option 1), plus
`rincon capabilities cap=X` for per-capability drill-down (Option 2).
Demote `tools`, `providers`, and `diagnostics` to debug status in docs.

Tradeoffs:
- (+) Both operator questions answered
- (-) Two new surfaces to maintain

## Recommendation

**Prototype Option 1 (`rincon status`) first.** It addresses the primary
friction — a new operator running one command to learn whether Rincon is
ready — without requiring changes to existing actions. The implementation
is a thin aggregator over existing probe functions.

Option 2 is a natural follow-on: once `status` exists, adding `cap=`
drill-down to `capabilities` is small and independent.

Defer Option 3 until both options have been play-tested. The combined
surface should emerge from evidence, not speculation.

`tools` and `providers` should be documented as debug primitives in
operator-facing docs. They remain available but are not the recommended
starting point.

## Relationship to G-008

G-008 asks whether Rincon should have a `doctor` or `run check --deep`
action. `rincon status` as proposed here is a lighter-weight version:
it reports current state without attempting remediation or deep
verification. If `status` proves useful, G-008 can be resolved as
"subsumed by `rincon status`" rather than implementing a separate
`doctor` action.

If deeper verification is needed later (e.g. actually sending a test
prompt through each route), that would be `rincon status --deep` or a
separate `rincon verify` action — but that is beyond the current
proposal's scope.
