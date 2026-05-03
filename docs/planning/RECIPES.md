# Rincon Recipes

Status: parked.

Recipes are a possible future packaging layer for proven capability +
harness + prompt + pre/post combinations. They are not part of the new
autonomous-loop MVP. See `MVP.md` and `STAIRCASE.md` for current work.

## Concept

A **recipe** is a named, tested bundle of configuration that Rincon knows how
to run end-to-end. It packages:

- A workflow shape (`[task.*]`, `[pipeline.*]`, `[pre]`)
- One or more harness-specific config variants (`[harness]`, sidecar files)
- Stock prompts under `prompts/`
- Any pre/post shell scripts under `scripts/`
- A statement of intent: what it does, what it produces, what it pushes

Recipes are **known-good defaults, not guarantees.** Rincon ships a curated
set; users select one in their `.rincon.toml` and override anything they
need. Rincon runs the timer, the harness call, and the forge push. The
recipe provides everything between.

## Not part of a recipe

- Timer schedule (that's user-level systemd)
- The target repo (`[repo]` in `.rincon.toml`)
- API keys / provider auth (harness-level, user-owned)
- Forge credentials (`rincon auth`)

A recipe is purely the *inside* of a run. Scheduling and identity are the
user's.

## Where recipes live

Search order, first match wins:

| Path                              | Scope        | Editable? |
|-----------------------------------|--------------|-----------|
| `.rincon/recipes/<name>/`         | repo-local   | yes       |
| `~/.config/rincon/recipes/<name>/`| user-local   | yes       |
| `<RINCON_ROOT>/share/recipes/<name>/` | shipped  | no (read-only) |

A recipe directory layout:

```
<name>/
├── recipe.toml             # the recipe's config fragments
├── README.md               # what it does, requirements, variants
├── prompts/
│   ├── review.md
│   └── filter.md
├── pi/
│   └── system-prompt.md
├── codex/
│   └── system-prompt.md
└── scripts/
    └── pick-file.sh
```

## How users select and override a recipe

User's `.rincon.toml`:

```toml
schema = 1

[repo]
clone_from = "https://gitlab.alpinelinux.org/alpine/aports.git"
push_to    = "alpine/aports"
forge      = "gitlab"
host       = "gitlab.alpinelinux.org"
cli        = "glab"
local_clone = "~/work/aports"

[recipe]
name    = "single_file_review"
harness = "pi"

# ----- Overrides below. Any recipe block can be overridden here. -----

[harness]
# recipe defaults timeout_seconds=900; bump for slow files
timeout_seconds = 1800

[task.review]
# replace the stock prompt with a custom one
prompt_file = "prompts/alpine-review.md"

# recipe's [pre] section is fine as-is — no override needed
```

### Merge rules

1. Load recipe's `recipe.toml` and resolve the selected harness variant
   (`recipe.harness`).
2. Deep-merge the user's `.rincon.toml` on top. Tables merge key-by-key;
   arrays replace (not append — predictable).
3. Resolve file paths: recipe-relative paths (`prompts/review.md`) first
   resolve inside the recipe directory, then fall back to the user's
   working directory. User overrides always resolve relative to the user's
   repo or config.
4. If the selected harness has no variant in the recipe, error out listing
   supported harnesses.

### `rincon run` with recipes

```sh
rincon run recipe=single_file_review           # uses [recipe] from .rincon.toml
rincon run recipe=lint_fix harness=codex       # override harness at CLI
rincon run pipeline=review                      # bypass recipe, direct pipeline
```

`recipe=`, `pipeline=`, and `task=` are mutually exclusive at invocation.

## Recipe catalog (target 5-10)

Recipes ship with pi and codex as the primary harness variants. The first
four are patch-producing (PR); the next four produce analysis (issue or
comment); the last two are maintenance helpers.

### Patch recipes (open PR on success)

1. **`lint_fix`** — Run the user's configured linter, have the agent fix
   every reported error, open PR. Requires the harness to support shell
   execution. Stop if test suite regresses.

2. **`test_fix`** — Find failing tests in the user-configured test command,
   have the agent fix them. Requires the harness to support shell execution
   and test re-runs.

3. **`docstring_pass`** — Walk a directory glob. For each function missing a
   docstring, add one in the project's documented style. Patch-mode with
   file restriction to one directory per run.

4. **`readme_refresh`** — Read current README and a diffed snapshot of the
   public API surface. If README drifted, produce corrections. Two-step:
   `[pre]` computes API surface; agent produces updated README.

### Analysis recipes (file issue on findings)

5. **`single_file_review`** — Pick one file (configurable glob), two agent
   passes (review → filter), file issue or skip.

6. **`dependency_audit`** — Read `go.mod` / `package.json` /
   `requirements.txt` (auto-detected). For outdated or known-vulnerable
   deps, produce an issue body. Skip-sentinel if nothing is actionable.

7. **`dead_code_hunt`** — Pick a package/directory. Identify probable dead
   code (unreferenced exports, unreachable branches). Two-pass (review +
   filter) to cut false positives. Issue.

8. **`security_review_file`** — Targeted security-only pass over one file,
   chosen by glob (e.g. auth-related code paths). Issue on findings,
   skip otherwise.

### Maintenance recipes

9. **`changelog_draft`** — From commits since last tag, draft CHANGELOG
   entries. Opens a PR touching `CHANGELOG.md` only.

10. **`issue_triage`** — Read N oldest open issues without a priority
    label. For each, post a comment with a suggested label and
    next-action recommendation. No PR, only comments. Opt-in per repo.

## Recipe anatomy: `single_file_review` in full

### `<RINCON_ROOT>/share/recipes/single_file_review/recipe.toml`

```toml
# Rincon recipe: single_file_review
# Pick one file, review it, filter the review, file an issue.

[recipe]
name = "single_file_review"
version = 1
description = "Two-agent code review of a randomly chosen source file."
supported_harnesses = ["pi", "codex"]

# -----------------------------------------------------------------
# Pre-step: common to all harnesses
# -----------------------------------------------------------------

[pre]
command = "{recipe_dir}/scripts/pick-file.sh"
args    = ["{worktree}"]

# -----------------------------------------------------------------
# Pipeline: common to all harnesses
# -----------------------------------------------------------------

[pipeline.default]
steps = ["review", "filter"]
# forge_action inherited from final step

[task.review]
prompt_file = "{recipe_dir}/prompts/review.md"
artifact = ".rincon/out/review.md"
allowed_writes = [".rincon/out/"]
success_when = "artifact_present"
forge_action = "none"

[task.filter]
prompt_file = "{recipe_dir}/prompts/filter.md"
artifact = ".rincon/out/recommendation.md"
allowed_writes = [".rincon/out/"]
success_when = "artifact_present"
forge_action = "issue"
title_from  = "artifact:first_heading"
body_from   = "artifact:rest"
skip_sentinel = "RINCON: SKIP"

# -----------------------------------------------------------------
# Harness variant: pi
# -----------------------------------------------------------------

[harness.pi]
command = "pi"
args = [
  "-p",
  "--no-session",
  "--no-extensions", "--no-skills",
  "--no-prompt-templates", "--no-themes",
  "--tools", "read,grep,find,ls,edit,write",
  "--append-system-prompt", "Read RINCON.md. Do not run git or any forge CLI.",
  "@{task_file}",
]
timeout_seconds = 900

# -----------------------------------------------------------------
# Harness variant: codex
# -----------------------------------------------------------------

[harness.codex]
command = "codex"
args = [
  "exec",
  "-C", "{repo_path}",
  "-c", "ask_for_approval=\"never\"",
  "-s", "workspace-write",
  "--ephemeral",
]
stdin_from_file = "{task_file}"
timeout_seconds = 900
```

### `<RINCON_ROOT>/share/recipes/single_file_review/README.md` (abbreviated)

```markdown
# single_file_review

Selects one source file at random from a configurable glob, runs two agent
passes, and files an issue if anything actionable remains.

## Requirements

- A git remote the user can file issues against.
- A pi or codex install responsive to `rincon run check`.
- Repo-root `RINCON.md` (Rincon writes one if absent).

## User overrides you'll usually want

- `[pre].args` — glob of candidate files (default picks any tracked file).
- `[task.review].prompt_file` — domain-specific review checklist.
- `[task.filter].prompt_file` — what counts as "worth filing."
- `[harness.<name>].timeout_seconds` — bump for large files.

## Variants

| Harness | Status   | Notes                                      |
|---------|----------|--------------------------------------------|
| pi      | primary  | Tightest reproducibility; tool allowlist   |
| codex   | supported| Best structured output; real sandbox       |
```

## Per-harness overrides: how they compose

The precedence when Rincon composes the actual `[harness]` block Rincon
will exec:

1. Recipe's `[harness.<name>]` for the selected harness
2. Merged with (and overridden by) the user's top-level `[harness]` in
   `.rincon.toml`
3. Merged with (and overridden by) CLI `key=val` args where applicable
   (e.g. `harness=pi`, `timeout_seconds=1200`)

**Arrays replace.** If a user writes `[harness].args = [...]` they replace
the recipe's args entirely. This is deliberate: partial-array merge
semantics are a footgun. If you want to add one flag, copy the recipe's
array and modify.

## Recipe validation

`rincon run check recipe=<name>` should:

1. Resolve the recipe directory.
2. Check selected harness is in `supported_harnesses`.
3. Verify all `[recipe.vars]` required by the recipe are supplied.
4. Verify referenced files exist (`prompt_file`, script paths).
5. Run the harness's own `check` (verify `[harness].command` is on PATH).
6. Print the composed config the way a dry-run would exec it.

## Discovery / listing

```sh
rincon recipes list                  # all recipes (shipped + user + repo)
rincon recipes show single_file_review
rincon recipes init lint_fix         # copy shipped recipe into .rincon/recipes/
                                     # so user can edit freely
```

`rincon recipes init` is the path for users who want to modify a shipped
recipe without writing overrides piecemeal — they get a vendored copy they
own.

## Tradeoffs and difficulties

### What recipes give us

- **Users onboard in minutes.** Pick a recipe, fill in the repo, done.
- **Rincon ships with a testable surface.** Each recipe is a thing we can
  CI against (with a fake forge and a fake harness, at least).
- **Failure modes become describable.** "`single_file_review` works well
  with files under 800 lines; it saturates context above that." Hard to
  say about bespoke configs.
- **Per-harness divergence is contained.** When pi changes its CLI, we fix
  pi variants; codex variants keep working.

### What they cost

- **Recipe loader becomes a real module.** File search, merge semantics,
  variable substitution, variant selection. Not huge, but not nothing.
  ~300-500 Go LoC plus tests.
- **Recipe versioning.** Recipe schema will evolve. Each recipe declares
  `version = N`; Rincon refuses recipes with a version it doesn't
  understand.
- **Curation discipline.** 10 recipes maintained across 2-3 harnesses is
  20-30 variants. Each drift point (codex flag rename, pi breaking change)
  hits all recipes. Either we accept that some variants go stale, or we CI
  them. Start by accepting drift and labeling variants with a
  `last_verified = "2026-04-23"` field.
- **Tempting dumping ground.** "Can we add a recipe for X?" is endless.
  Need a bar: a recipe exists when (a) two users want it, (b) a
  maintainer has run it in production for a week.
- **User confusion about what overrides what.** Deep merge is not a
  user's mental model. Document `rincon recipes show <name>` with
  `--resolved` to print the composed config *after* user overrides —
  so they can see what will actually execute.

### Harness-specific difficulty

| Harness  | Recipe maturity potential | Why                                   |
|----------|---------------------------|---------------------------------------|
| pi       | 8-9 feasible              | Explicit tool allowlist; stable CLI   |
| codex    | 6-7 feasible              | Sandbox is a feature; positional arg tricky |
| claude   | 4-5 feasible              | Defaults too broad; curated settings required |
| gemini   | 2-3 feasible              | Analysis-only recipes; CLI in flux    |
| opencode | 0 (generic only)          | No stable target                      |

Recipes will grow pi variants first and extend outward. A recipe ships
as soon as **one** harness variant is production-ready; other variants get
added as they're tested.

## Migration into the pivot

Slot after `[harness]` / `[task.*]` schema lands. The recipe system is
additive:

1. Finish harness-agnostic runner (see HARNESS_PROPOSAL §1.1, §3).
2. Add `[pipeline.*]`, `[pre]`, `allowed_writes`, `skip_sentinel` (see
   HARNESS_PROPOSAL §5.7, §5.18, §5.21).
3. Add recipe loader, search path, merge logic.
4. Port Alice's story (HARNESS_PROPOSAL §7) into the shipped
   `single_file_review` recipe as the reference.
5. Add `lint_fix` and `test_fix` as the first patch-mode recipes.
6. Grow catalog as stories land.

Recipes are the third layer. Layer 1 is "exec a harness in a worktree."
Layer 2 is "pipeline it with pre/post and artifacts." Layer 3 is "ship
proven combinations." Don't invert the order.
