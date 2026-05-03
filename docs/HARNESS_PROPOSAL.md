# Harness Proposal

Accepted 2026-04-24. This proposal supersedes `HARNESS_PIVOT.md`,
`BIG_LOOP.md`, `BRANCH_FLOW.md`, and `STORY_ALICE_ALPINE.md` (all deleted).
`RINCON_MD.md` and `RECIPES.md` remain in planning as companion specs.

Companion working doc: `docs/AGENT_HARNESS.md` describes the implemented
generic runner and harness contract.

Detailed reference: `docs/HARNESS_APPENDIX.md` contains flows, outcome
states, scary pathways, robustness principles, and the Alice scenario.

---

## 1. Decisions

### 1.1 The pivot: no per-harness Go code

Rincon does not ship per-harness Go code. The harness is an invocation
template read from `.rincon.toml`, parameterized by Rincon-provided
substitutions (`{task_file}`, `{repo_path}`), executed by a generic runner.

`internal/harness/aider.go` and `internal/harness/codex.go` are deleted. The
`Backend` interface and `HarnessName` enum are deleted. A new `HarnessConfig`
struct in `internal/config` holds the `[harness]` TOML block.

### 1.2 Five-point harness contract

Any harness is compatible when it:

1. **Exits on its own.** One-shot, no TTY, no interactive confirmation.
   Rincon enforces wall-clock timeout and SIGKILL.
2. **Honors a working directory.** Either launched with cwd set, or accepts a
   path flag Rincon fills via `{repo_path}`.
3. **Leaves the outcome in the worktree.** `git status --porcelain` is
   authoritative. Stdout is advisory.
4. **Does not touch the forge.** No `gh`, no `glab`. Default: the agent
   inherits no forge token from Rincon's process.
5. **Fits the timeout.** Kill-safe. Nothing half-committed that `git reset
   --hard` + `git clean -fd` can't clean.

### 1.3 Observation = harness result + `git status`

The entire signal Rincon needs after a run is the subprocess exit result plus
`git status --porcelain`. Everything from the earlier "side-effect taxonomy"
(pre-snapshots of `$HOME`, `.git/*` diffing, hook detection) is redundant.

`Outcome` struct records exit code, stdout/stderr, `timed_out`, and
`git_status` lines. No pre-snapshot, no `$HOME` scanning, no hook detection.

### 1.4 No forge tokens in agent env

`GH_TOKEN`, `GITHUB_TOKEN`, forge PATs stay in Rincon's process. The generic
runner does not call `auth.MintToken`. Users who want the agent to touch the
forge opt in explicitly via `[harness.env]` (not yet implemented).

### 1.5 Network access is opt-in

The default sandbox blocks outbound network. For tasks needing web access,
grant network per-invocation via harness-specific flags in the TOML args:

```toml
args = [
  "exec", "--ephemeral",
  "-c", 'ask_for_approval="never"',
  "-c", 'sandbox_permissions=["network"]',
  "-s", "workspace-write",
]
```

### 1.6 Adding a new harness is TOML + docs

No Go code changes. A new harness is a `[harness]` block in `.rincon.toml`
plus documentation. Reference configs exist for pi, codex, and claude.

---

## 2. Architecture

### 2.1 The loop

```
rincon run
    │
    ▼
 load config (.rincon.toml)
 load state (state.json)          ← not yet implemented
    │
    ▼
 scheduler gate                   ← not yet implemented
    │
    ▼
 load backlog (RINCON.md)         ← not yet implemented
    │
    ▼
 resolve recipe                   ← not yet implemented
    │
    ▼
 setup worktree                   ← not yet implemented
    │
    ▼
 harness.Run (generic runner)     ✓ implemented
    │
    ▼
 observe worktree state           ← not yet implemented
    │
    ▼
 outcome.Classify                 ← not yet implemented
    │
    ├─ success ──► forge.Push     ← not yet implemented
    ├─ skip ────► backlog.Mark    ← not yet implemented
    └─ failure ──► state.Update   ← not yet implemented
    │
    ▼
 outcome.Write                    ✓ implemented
    │
    ▼
 teardown worktree                ← not yet implemented
```

### 2.2 Module map

| Module | Owns | Status |
|--------|------|--------|
| `cli` | argv, main dispatch | ✓ |
| `config` | parse `.rincon.toml`, validate | ✓ (includes `HarnessConfig`) |
| `backlog` | parse/rewrite RINCON.md | not yet |
| `state` | read/write `state.json` atomically | not yet |
| `scheduler` | gate + interval suggestion | not yet |
| `recipes` | load recipe dir, merge, substitute | not yet |
| `worktree` | setup / teardown | not yet |
| `harness` | generic exec with substitutions | ✓ |
| `observe` | post-run worktree inspection | not yet |
| `outcome` | classify both results, decide action | not yet |
| `forge` | push issue / PR / comment | ✓ (adapter layer) |
| `auth` | mint tokens | ✓ |

### 2.3 Two results: harness vs harnessed

**Harness result** — what the subprocess reports: exit code, captured
stdout/stderr, wall-clock duration, whether SIGKILL was delivered. Advisory.

**Harnessed result** — what the agent did to the worktree, reconstructed via
`git status --porcelain` and HEAD comparison. Authoritative.

| Harness result | Harnessed result | Situation |
|---|---|---|
| exit 0 | changes in allowed paths | Clean success |
| exit 0 | clean worktree | Agent refused / idle |
| exit 0 | changes outside allowed paths | Policy violation |
| exit ≠0 | clean worktree | Hard failure |
| timeout | any | Timeout |

`outcome.Classify` takes both results and returns one outcome state. One
function, one policy table, testable against fixture transcripts.

### 2.4 Branch per run, Rincon commits

Every run creates a Rincon-owned branch from the repo's default ref:

```
rincon/<recipe>/<item-hash>-<timestamp>
```

Rincon records base commit in `outcome.json`. Rincon commits once. If the
agent commits anyway, `git reset --soft <base_commit>` collapses agent commits
into staged changes, then Rincon produces its one structured commit.

### 2.5 RINCON.md is the backlog

`.rincon.toml` is *how* Rincon runs. `RINCON.md` is *what* Rincon runs.
RINCON.md lists tasks as GFM task items under H2 sections; section name routes
to the configured harness. `## Someday` is parked. See `RINCON_MD.md` for
format spec.

### 2.6 Adaptive timer

`state.json` tracks run history and idle/failure counters. The scheduler gate
decides proceed vs. nap. The systemd wrapper fires on a fixed cadence; Rincon
owns the proceed/nap decision.

---

## 3. Harness support

### 3.1 Priority: pi, codex, claude, gemini, opencode

| Rank | Harness | Why |
|------|---------|-----|
| 1 | pi | Broadest model matrix; explicit tool allowlist; `--mode rpc` |
| 2 | codex | Real sandbox (`workspace-write`); best structured output |
| 3 | claude | Powerful but needs curated settings; reproducibility risk |
| 4 | gemini | CLI in flux; analysis-only first |
| 5 | opencode | Open-source path; generic contract sufficient |

### 3.2 Reference config: codex

```toml
[harness]
command = "codex"
args = [
  "exec",
  "-C", "{repo_path}",
  "-c", "ask_for_approval=\"never\"",
  "-s", "workspace-write",
  "--ephemeral",
]
timeout_seconds = 1800
```

### 3.3 Reference config: pi

```toml
[harness]
command = "pi"
args = [
  "-p",
  "--no-session",
  "--no-extensions", "--no-skills",
  "--no-prompt-templates", "--no-themes",
  "--tools", "read,grep,find,ls,edit,write",
  "--append-system-prompt",
    "You are operating inside a Rincon worktree. Do not run git or any forge CLI.",
  "@{task_file}",
]
timeout_seconds = 1800
```

### 3.4 Tradeoffs

**Gained:** no backend churn; user freedom on model and tools; clearer blame
between Rincon and harness; cross-version harness support.

**Lost:** type-checked backend knobs (string-in-TOML instead); uniform `rincon
run` semantics depend on user's harness config; hard-to-tame harnesses become
user problems.

---

## 4. Minimum coherent v1

Ships first, before open decisions resolve:

- `.rincon.toml` with `[forge]` and `[harness]` ✓
- Generic runner (reads invocation, execs, waits, inspects worktree) ✓
- `outcome.json` per run ✓
- Issue filing and PR opening via existing forge adapters ✓ (adapter layer)

Still needed for v1:

- Branch per run; one commit per run
- Backlog rewrite: `[ ]` → `[x]` with trailing HTML comment
- Run lock per repo pair

Explicitly **out of v1**:

- Pipelines / multi-step recipes
- Publish gates
- Recipe system
- Adaptive scheduler / `state.json`
- `rincon lint`
- `stdin_from_file` schema extension

---

## 5. Open decisions

### 5.1 Recipe organization: intent-first vs. harness-first

Lean: hybrid. Intent-first for the headline catalog (~10 recipes), harness-first
for niche workflows.

### 5.2 Where RINCON.md lives

Lean: user-local default. Works when user doesn't own the target repo.

### 5.3 Completion marking style

Lean: inline HTML comment after `[x]`. History lives in `outcome.json`.

### 5.4 Unexpected-commit policy default

Lean: `reject`. Safer; catches misconfiguration.

### 5.5 Artifact discovery aggressiveness

Lean: strict by default; opt-in to glob via recipe.

### 5.6 `cli.RunMode` fate

The `dev/run/research` enum encoded semantics now living in harness config.
Lean: delete entirely; retain only a `dry_run` flag.

### 5.7 `observe` as its own module vs. fused into `outcome`

Lean: separate. Both testable; easy to capture fixtures.

### 5.8 Forge-action payload format

Lean: Markdown first heading → title, rest → body.

### 5.9 Per-step `allowed_writes`

Lean: post-hoc check. Dirty paths outside `allowed_writes` trigger restore.
Default permissive for patch tasks; analysis tasks declare restrictive list.

---

## 6. Undeveloped topics

### 6.1 Cost accounting

No notion of "this run cost $X." A `[limits].daily_usd` cap is plausible but
unscoped.

### 6.2 Lint / test as first-class gates

How Rincon discovers the lint/test command, runs it, handles failures — all
open.

### 6.3 Claude Code project-local curation

A curated `.claude/settings.json` is required for safe use under Rincon. The
canonical version has not been written.

### 6.4 Self-refilling queues

Agent adds new `- [ ]` lines to RINCON.md. Who bounds the queue? Idempotency
model undefined.

### 6.5 Metrics and reporting

`rincon status` is the obvious answer for aggregate run stats; scope undefined.

### 6.6 Packaging and install

`go install` + user-systemd works today. Distro packages and Homebrew not
addressed.

### 6.7 Fork workflow

`push_to` needs to accept a fork repo. Branch model unchanged.

### 6.8 RINCON.md linting

Specific checks, failure modes, whether it gates `rincon run` — all undefined.
