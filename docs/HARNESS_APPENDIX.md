# Harness Appendix

Detailed architecture, flows, and scenarios supporting `docs/HARNESS_PROPOSAL.md`.
This document is reference material, not a decision record.

---

## A. Branch model detail

### Naming

Deterministic, informative, collision-proof:

```
rincon/<recipe>/<item-hash>-<timestamp>
```

- `<recipe>` tags runs by class (useful when listing branches).
- `<item-hash>` = first 6-8 chars of the RINCON.md paragraph's content
  hash. Same item re-run is correlatable; different timestamps keep
  uniqueness.
- `<timestamp>` guarantees uniqueness across retries.

### Base ref

Cut from the configured default ref at the tip at run start. Recorded in
`outcome.json`:

```json
{
  "base_ref": "main",
  "base_commit": "e4f9b21...",
  "run_branch": "rincon/file_review/a7b3c2-20260423T141203Z"
}
```

### Who commits

Rincon. Always. Once. The agent's job is to leave the worktree in the
state Rincon should push:

- Configure the harness not to commit (pi: omit `bash` from `--tools`;
  codex: system-prompt instruction or tool restriction).
- If the agent commits anyway (HEAD != base_commit): `git reset --soft
  <base_commit>` — agent's commits collapse into staged changes. Commit
  messages are preserved in `outcome.json` but do not appear in git history.
- Strict mode (`on_unexpected_commit = "reject"`): discard worktree, fail
  run, quarantine item.

### Structured commit message

```
rincon: <recipe> — <first-line of RINCON.md item>

<item body>

---
recipe: <name>
harness: <name>
item-hash: <hash>
```

Read-only/analysis flows use the same mechanism but never push the branch.

---

## B. Write flow (patch → PR)

1. **Setup.** Create fresh worktree; `git checkout -b <run_branch>` from
   `<base_ref>`.
2. **Run harness.** Agent reads item + referenced files, edits files. No
   commits made by the agent under normal config.
3. **Inspect.** `git status --porcelain` + (if HEAD moved)
   `git log <base_commit>..HEAD`.
4. **Decide.** No changes, no skip-sentinel → failure; reset worktree, log,
   leave item `[ ]`. Changes present → proceed.
5. **Commit.** If HEAD moved, `git reset --soft <base_commit>`. Then
   `git add -A` (within recipe's `allowed_writes`) and `git commit` with the
   structured message.
6. **Push.** `git push origin <run_branch>`.
7. **Open PR.** Via `gh`/`glab`/`fj`/`tea`. Title and body from recipe
   template + RINCON.md item + diff summary.
8. **Record.** Write `outcome.json`. Rewrite RINCON.md item to `[x]` with
   trailing HTML comment.
9. **Teardown.** Remove the worktree. Local branch stays (for inspection) or
   GC'd per user preference.

---

## C. Analysis flow (read-only → issue)

Identical to the write flow, differing only at steps 4, 6, 7:

**Step 4.** A "clean run" means *only files under the recipe's artifact paths
changed*. Any material code change is a policy violation. Default response:
`git checkout -- <violating-paths>` to restore them, then proceed with only
the artifact. Strict recipes fail instead.

**Step 5.** Rincon commits the artifact to the branch. The branch stays local
and is never pushed — but it's the run's audit trail.

**Step 6.** No push.

**Step 7.** File issue. Read the artifact; extract title (first `#` heading),
body (rest). Sentinel `RINCON: SKIP` → skip, log clean.

The local branch is disposable but useful: `git show rincon/file_review/a7b3c2-...`
shows exactly what the agent produced weeks later.

---

## D. Outcome states

| State              | Harness | `git status` on branch              | Forge     | Backlog  |
|--------------------|---------|-------------------------------------|-----------|----------|
| `push_branch`      | 0 (or partial) | changes within `allowed_writes` | PR    | `[x]`    |
| `publish_analysis` | 0       | changes only under artifact path    | Issue     | `[x]`    |
| `skip_sentinel`    | 0       | artifact present, sentinel line     | nothing   | `[x]` skip note |
| `idle`             | 0       | clean                               | nothing   | `[ ]`    |
| `violation`        | 0       | changes outside `allowed_writes`    | policy-dep| quarantine|
| `failure`          | ≠0, clean | nothing useful                    | nothing   | `[ ]`    |
| `timeout`          | kill    | any                                 | nothing   | `[ ]`    |

---

## E. Scary pathways

### E.1 Divergence between forge and backlog

`forge.Push` succeeds (issue #142 filed). `backlog.Mark` fails (disk,
permission, file locked). Next wake: item still `[ ]`, filed again as #143.

Mitigations: write `outcome.json` (which records the filed URL) *before*
attempting the backlog rewrite; startup reconciliation replays
`state.pending_completions`; `forge.Push` searches existing open issues for
a matching title before filing.

### E.2 Config looks fine but produces bad instructions

Parses cleanly but: referenced file doesn't exist; recipe prompt has a
template error; required flag is missing.

Mitigations: `rincon lint` dry-runs the full resolution without touching the
forge; on each wake, Rincon runs a cheap subset of lint (recipe resolves,
harness binary exists, referenced files resolve) before the LLM call.

### E.3 Agent produces semantically bad output that passes checks

All checks are structural. The agent wrote a parseable artifact. It's wrong
or harmful nonsense. Rincon files it.

Mitigations: daily rate limit on `forge.Push` per repo; dry-push mode
(`dry_run=1`) writes would-push artifacts to local disk first; a second-agent
filter step is the strongest defense.

### E.4 Silent side effects

Network exfiltration, `$HOME` writes, background processes left running.

Mitigations: process-group kill at timeout catches background processes;
`$HOME` and network remain the user's responsibility — document clearly,
recommend containerization for sensitive repos.

---

## F. Per-seam robustness principles

- **`config`:** fail closed, validate early, emit machine-parseable errors.
- **`backlog`:** parse independently from config; partial acceptance (bad
  section → skip, good items → run); real Markdown AST, not regex.
- **`scheduler`:** the only place that decides "run now or not."
- **`recipes.Resolve`:** pure transform. Any failure is a config bug.
- **`worktree`:** teardown guaranteed via `defer`; stale worktree cleanup on
  startup.
- **`harness.Run`:** process groups; separate stderr; no forge tokens in env
  by default; output-size cap.
- **`observe`:** pre-snapshot + post-snapshot + discovery logic; emits one
  structured `HarnessedResult`.
- **`outcome.Classify`:** one function, one policy table. Testable with
  fixture transcripts.
- **`forge.Push`:** typed errors (Transient / Permanent / Conflict);
  idempotency best-effort; network timeout < harness timeout.
- **`backlog.Mark`:** atomic paragraph-hash splice; log and leave `[ ]` if
  hash mismatch (user edited during run).
- **`state.Update`:** atomic rename-over-rename; advisory, not authoritative.

---

## G. Clean test seam

Everything below `harness.Run` must be testable against a recorded-transcript
fake harness. `harness.Run` takes a config and returns
`(HarnessResult, worktree_final_state)`. Replace with a fixture replayer and
the entire `observe → outcome → forge → backlog → state` path exercises
without any LLM call.

If this seam stays clean, every failure state (success, skip, timeout,
garbage artifact, forge failure, concurrent edit, unexpected commit, duplicate
filing attempt) becomes a unit test.

---

## H. Full loop diagram

```
wrapper (systemd) → rincon run
                       │
     ┌─────────────────┴──────────────────┐
     │                                     │
     ▼                                     ▼
  load config                          load state
  (.rincon.toml)                       (state.json)
     │                                     │
     └─────────────────┬──────────────────┘
                       │
                       ▼
                scheduler gate
                (proceed? nap? quarantine?)
                       │
                 proceed │ nap
                       ▼
                load backlog
                (RINCON.md)
                       │
                       ▼
                  pick item
                 (section × order × quarantine)
                       │
                       ▼
                resolve recipe
                 (section → harness → invocation)
                       │
                       ▼
                setup worktree ────────────────┐
                       │                        │ (teardown always)
                       ▼                        │
                harness.Run                     │
                (exec + timeout + process group) │
                       │                        │
                       ▼                        │
             ── HARNESS RESULT ──                │
                (exit, stdout, stderr,           │
                 timed_out)                      │
                       │                        │
                       ▼                        │
             observe.WorktreeState               │
                (git status --porcelain,         │
                 HEAD before/after)              │
                       │                        │
                       ▼                        │
             ── HARNESSED RESULT ──              │
                (StatusPorcelain,                │
                 HeadMoved, AgentCommits)        │
                       │                        │
                       ▼                        │
                outcome.Classify                 │
                (combine both results)           │
                       │                        │
        ┌──────────────┼──────────────┐         │
        ▼              ▼              ▼         │
     success         skip          failure      │
        │              │              │         │
        ▼              │              ▼         │
     forge.Push        │         state.Update   │
        │              │         (retry/quarantine)
        ▼              │              │         │
     backlog.Mark ◄────┴──────────────┘         │
        │                                       │
        ▼                                       │
     outcome.Write  ─────► state.Update ────────┘
        │
        ▼
     exit
```

---

## I. Harness-specific notes

### I.1 Codex

Real sandbox (`-s workspace-write`). Prompt is positional argv, not a file
flag — `stdin_from_file` is the planned solution. Best structured output via
`--json`. `--ephemeral` for clean sessions.

### I.2 Claude Code

Supports non-interactive runs (`claude -p`) but user-global defaults are
broad. Requires a curated `.claude/settings.json` disallowing `Bash(git:*)`,
`Bash(gh:*)`, etc. The canonical version has not been written.

### I.3 Gemini (deferred)

Non-interactive prompt mode exists but the CLI is in flux and lacks knobs
comparable to pi/codex. Analysis-only recipes first; defer patch mode until
the CLI stabilizes.

Open questions: `--message-file` equivalent? Commit-by-default behavior?
Declarative context file injection?

### I.4 Opencode

Bring-your-own `[harness]` config. Expected to satisfy the five-point
contract when configured with appropriate flags. Recommended config ships
once a stable distribution is pinned.

---

## J. Specific harness difficulties

1. **Prompt delivery varies.** Pi: `@file` positional. Codex: argv-only.
   Needs `stdin_from_file` schema option.

2. **No uniform structured output.** Pi: `--mode json`. Codex: `--json`.
   Rincon must not depend on stdout parsing. Worktree-derived outcome is the
   only portable signal.

3. **Agents commit when you don't ask.** Pi: depends on `--tools`. Codex:
   may commit inside `workspace-write`. Claude Code: will unless disallowed.
   Mitigation: detect HEAD movement, squash or reject per
   `[task].on_unexpected_commit`.

4. **Agents run forge CLIs when they shouldn't.** Default: Rincon does not
   export `GH_TOKEN` or `GITHUB_TOKEN`. If a push happened from inside the
   worktree, refuse subsequent actions and log.

5. **Agents phone home / scrape URLs.** No uniform kill-switch. Recommended
   configs suppress per-harness. Beyond that, egress-restricted environments
   are the real defense.

6. **Reproducibility vs ergonomics.** Default: hermetic for Rincon runs;
   users relax recommended configs for their interactive sessions.

7. **Timeout semantics differ.** Some agents spawn subprocesses that outlive
   SIGTERM. Use process groups (`setpgid`) and send SIGTERM then SIGKILL.

8. **Analysis-mode artifact convention.** Agent writes to
   `.rincon/out/report.md` only if the prompt tells it to. Models
   occasionally write elsewhere. Fall back to "any new file under
   `.rincon/out/`" before declaring the task failed.

9. **Partial-credit outcomes.** Agent made changes, hit an error, exited
   non-zero, but the diff is useful. `success_when = "git_dirty"` makes this
   explicit: accept dirty worktree regardless of exit code.

10. **RINCON.md is a contract the agent must actually read.** If the agent
    ignores it (common with smaller models), the run produces garbage. Keep
    RINCON.md short and direct — one page.

---

## K. Example: Alice reviews Alpine Linux

Canonical integration test scenario. Primary design pressure behind the
pipeline and analysis-flow architecture.

### Cast and context

- **Alice** — a maintainer-adjacent contributor to Alpine Linux. She runs
  Rincon on her workstation on a systemd timer.
- **Target forge** — `gitlab.alpinelinux.org`, repo `alpine/aports`
  (the APKBUILD tree). Rincon speaks to it via `glab`.
- **Harness** — pi (primary). Model set in pi config.

### Goal

On each scheduled run:

1. Pick a single APKBUILD file from `alpine/aports` (random).
2. Agent A ("reviewer") performs a thorough code review, producing raw
   observations.
3. Agent B ("filter") reads Agent A's output and produces a polished
   recommendation — only issues that are real, actionable, and worth a
   maintainer's attention — formatted as a GitLab issue body.
4. If the filter deems it worth filing, Rincon opens an issue on
   `alpine/aports`. Otherwise, Rincon logs and drops the run.

Alice never touches agent output by hand. She reviews filed issues in GitLab
and closes noise without reading transcripts.

### Directory layout

```
~/work/
├── aports/                  # clean checkout of alpine/aports
└── aports-rincon/
    ├── .rincon.toml
    ├── RINCON.md            # copied into the worktree at run time
    ├── prompts/
    │   ├── review.md
    │   └── filter.md
    └── scripts/
        ├── pick-file.sh
        └── alpine-review-loop.sh
```

### `.rincon.toml`

```toml
schema = 1

[repo]
pair       = "alpine/aports"
forge      = "gitlab"
host       = "gitlab.alpinelinux.org"
cli        = "glab"
clone_url  = "https://gitlab.alpinelinux.org/alpine/aports.git"
local_clone = "~/work/aports"

[harness]
command = "pi"
args = [
  "-p",
  "--no-session",
  "--no-extensions", "--no-skills",
  "--no-prompt-templates", "--no-themes",
  "--tools", "read,grep,find,ls,edit,write",
  "--append-system-prompt",
    "Read RINCON.md. Do not run git or any forge CLI.",
  "@{task_file}",
]
timeout_seconds = 900

[pre]
command = "scripts/pick-file.sh"
args    = ["{worktree}"]

[task.review]
prompt_file  = "prompts/review.md"
artifact     = ".rincon/out/review.md"
allowed_writes = [".rincon/out/", ".rincon/"]
success_when = "artifact_present"
forge_action = "none"

[task.filter]
prompt_file   = "prompts/filter.md"
artifact      = ".rincon/out/recommendation.md"
allowed_writes = [".rincon/out/", ".rincon/"]
success_when  = "artifact_present"
forge_action  = "issue"
skip_sentinel = "RINCON: SKIP"

[pipeline.alpine_review]
pre   = "pre"
steps = ["review", "filter"]
```

### `RINCON.md` (injected into the worktree)

```markdown
# Rincon run conventions for Alice's Alpine reviewer

You are operating inside a disposable git worktree. Your job is scoped to a
single file. Rincon has already selected the target file and written its path
to `.rincon/in/target.txt`.

## What you MUST do

- Read `.rincon/in/target.txt` to learn the target file path.
- For the `review` task: read the target file and write your observations to
  `.rincon/out/review.md`.
- For the `filter` task: read `.rincon/out/review.md` and write a final
  recommendation to `.rincon/out/recommendation.md`. The first line must be
  a GitLab-ready issue title of the form `pkg/NAME: SHORT DESCRIPTION`.
  Everything after line 1 is the issue body in Markdown.
- If after filtering there is nothing worth filing, write exactly the single
  line `RINCON: SKIP` to `.rincon/out/recommendation.md`.

## What you MUST NOT do

- Do not run `git`, `glab`, `gh`, or any forge CLI.
- Do not edit files outside `.rincon/out/`.
- Do not modify the target file. This is read-only analysis.
- Do not invent bugs. If in doubt, say so; the filter step will decide.
```

### `prompts/review.md`

```markdown
Read `.rincon/in/target.txt` to find the target file path, then read that
file.

Perform a thorough code review. Consider at minimum:

- Correctness bugs
- Shell-quoting and argument-handling issues (for APKBUILDs)
- Missing error checks around `fetch`, `unpack`, `prepare`, `build`
- Hardcoded paths or versions that should be variables
- Security posture: fetched URLs, checksum presence, privilege use
- Portability across musl/glibc quirks if relevant
- Style drift from Alpine APKBUILD conventions

Write every observation as a numbered item to `.rincon/out/review.md`. One
item per finding. For each item include:

1. A one-line summary
2. The relevant line range from the target file
3. Why it matters
4. Suggested fix (brief)

Be exhaustive. The next step will filter for relevance.
```

### `prompts/filter.md`

```markdown
Read `.rincon/out/review.md`. Each numbered item is a candidate finding from
a preceding review pass. Your job is to decide whether any of them, taken
together, are worth a maintainer's time.

Drop items that are:
- Stylistic nitpicks with no functional consequence
- Speculative ("this could theoretically fail if...")
- Already addressed by Alpine conventions you recognize
- Duplicates of earlier items

Keep items that are:
- Concrete bugs with reproducible impact
- Security-relevant findings with real attack surface
- Clear inconsistencies with surrounding files in the repo

Write the result to `.rincon/out/recommendation.md`.

Format:
- Line 1: issue title. Form: `pkg/NAME: SHORT DESCRIPTION`
- Blank line.
- Body in Markdown. One section per kept finding, with line references.
- End with a short `## Notes` section describing what you dropped and why.

If after filtering NOTHING remains worth filing, write exactly:

    RINCON: SKIP

as the entire file contents.
```

### `scripts/pick-file.sh`

```sh
#!/bin/sh
set -eu
worktree="$1"
mkdir -p "$worktree/.rincon/in"

target=$(cd "$worktree" && \
  git ls-files 'main/*/APKBUILD' 'community/*/APKBUILD' | shuf -n 1)

if [ -z "$target" ]; then
  echo "pick-file: no candidates found" >&2
  exit 2
fi

printf '%s\n' "$target" > "$worktree/.rincon/in/target.txt"
printf '%s\n' "$target"
```

### `scripts/alpine-review-loop.sh` (what systemd invokes)

```sh
#!/bin/sh
set -eu
export RINCON_CONFIG="$HOME/work/aports-rincon/.rincon.toml"
rincon run pipeline=alpine_review
```

### What happens on one run

1. **Timer fires.** systemd starts the loop script.
2. **Rincon reads `.rincon.toml`.** Resolves `{worktree}`, mints no forge
   token yet.
3. **Worktree created** from `~/work/aports` at a fresh ref. `RINCON.md`
   copied in.
4. **Pre-step:** `scripts/pick-file.sh` runs. Writes
   `.rincon/in/target.txt`, echoes `community/hello/APKBUILD` (say).
5. **Task `review`:** Rincon execs pi with the composed prompt. Pi reads
   `RINCON.md` and the target file, writes `.rincon/out/review.md`. Rincon
   checks `artifact_present` — pass. `forge_action = "none"` — no push.
6. **Task `filter`:** same flow, different prompt. Pi reads
   `.rincon/out/review.md`, writes `.rincon/out/recommendation.md`.
7. **Forge action for `filter`:** Rincon reads the artifact.
   - First line `RINCON: SKIP` → log "nothing to file," exit 0.
   - Else → extract line 1 as title, rest as body; call
     `glab issue create --repo alpine/aports -t "<title>" -F <body>`.
8. **Outcome JSON written.** Both steps' exit codes, artifact paths, whether
   the issue was filed, returned issue URL.
9. **Worktree removed.**
