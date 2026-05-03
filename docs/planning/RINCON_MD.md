# RINCON.md — backlog and task-queue format

**Post-MVP.** The RINCON.md task queue is a future feature. See
`docs/planning/MVP.md` for current work.

## Purpose

`RINCON.md` is the user's backlog of work for Rincon to pick up on a
schedule. It is:

- **Authored by humans, read by humans.** The format is conventional
  Markdown; no Rincon-specific DSL.
- **The control plane for what Rincon does.** Rincon never invents tasks;
  it picks unchecked items from this file.
- **Small.** A user who runs Rincon against a repo needs `.rincon.toml`
  for wiring plus a few lines in `RINCON.md` for intent. That's it.

`RINCON.md` is paired with `.rincon.toml`. Together they are Rincon's only
control-glue:

- `.rincon.toml` — *how* Rincon runs (repo, forge, harnesses, timers).
- `RINCON.md` — *what* Rincon runs (the backlog).

Rincon manages nothing else. Scheduling, harness invocation, forge push,
and state updates to `RINCON.md` itself are the full extent of Rincon's
responsibilities.

## Where it lives

Default: `~/.config/rincon/repos/<pair>/RINCON.md`.

The user-config location is the default because Rincon must work against
repos the user does not own (e.g. a contributor running Rincon against
`alpine/aports`). The file is private to the user.

Users who own their target repo may opt in to repo-local placement
(`.rincon/RINCON.md` in the repo), declared in `.rincon.toml`. Rincon
stages the file into the worktree at run time and writes back after.

## Format

`RINCON.md` is a Markdown file with H2 sections and GitHub-flavored task
list items.

```markdown
# Rincon backlog for myorg/myrepo

## Active

- [ ] General, free-form tasks. The primary harness handles these.
- [ ] Identify unused exports in `internal/` and recommend removals.

## Pi

- [ ] Review `lib/foo.rb` for thread safety, memory leaks, error handling.
- [ ] Check `internal/harness/harness.go` for error handling in Run().

## Someday

- [ ] Parked. Not processed.
```

### Rules

1. **Sections are H2 headings.** `## Active`, `## Pi`, `## Codex`,
   `## Someday`.
2. **Items are GitHub task list items.** `- [ ]` for open, `- [x]` for
   done.
3. **Paragraph continuations** (indented lines following a `- [ ]` line)
   are part of the same item. The full paragraph is the task text.
4. **Section name routes the item.** Case-insensitive match against
   configured harness names in `.rincon.toml`, plus the reserved
   names `Active` (→ primary harness) and `Someday` (→ ignored).
5. **Headings with no matching harness are ignored** with a warning at
   parse time. Users can add `## Notes`, `## Ideas`, etc. without
   affecting runs.

### Minimal example

A user who runs Rincon with only the primary harness needs just:

```markdown
## Active

- [ ] Look for duplicated validation logic and propose consolidation.
- [ ] Audit the error-handling conventions across the codebase.
```

A user who runs multiple harnesses has multiple sections.

## Backticks as file signal

Backtick-quoted tokens are a **strong signal** that the token is a file
path.

```markdown
- [ ] Review `lib/foo.rb` for thread safety.
```

`lib/foo.rb` is interpreted as a repo-relative file path if it resolves
to a real file in the worktree.

### Posture: strong suggestion, pragmatic enforcement

Rincon treats backticked file tokens as the canonical way to name files,
but does not rigidly require them:

- **Primary signal.** Backticked tokens resolving to worktree files.
- **Secondary signal.** Unquoted tokens that look like paths and resolve
  (`lib/foo.rb`, `src/util.c`). Accepted, but the user is encouraged to
  backtick.
- **No signal.** Free prose with no path-shaped tokens. For file-scoped
  harness sections, this fails the item with a clear message. For general
  sections, the autonomous harness is trusted to figure out scope.

### File-scoped section reference rules

Items under a section mapped to a file-scoped harness (one that operates
on a single file):

1. Must contain **exactly one** file reference that resolves in the
   worktree.
2. If zero references resolve, the item is skipped with a clear log
   message.
3. If more than one reference resolves, the first one wins and a warning
   is logged. Users can eliminate ambiguity by backticking only the
   intended file.

These rules are pragmatic, not doctrinal. Rincon prefers "do something
reasonable and tell the user" over "refuse to run."

### General-section file references (optional hints)

Items under `## Active` or other autonomous-harness sections may
reference files, directories, or nothing:

```markdown
- [ ] Audit `internal/forge/` for adapter consistency.
- [ ] Check `go.mod` and `go.sum` for freshness; recommend bumps.
- [ ] Look for TODOs older than six months.
```

These references are *hints* passed through to the agent, not routing
constraints. The autonomous agent decides how to use them.

## Section → harness mapping

Declared in `.rincon.toml`:

```toml
[harness.primary]
name = "pi"               # the default for unmatched / general sections

[harness.pi]
# Matches `## Pi` section in RINCON.md.

[harness.codex]
# Matches `## Codex` section in RINCON.md.
```

Resolution:

1. For each RINCON.md section heading, lowercase it.
2. If it matches a `[harness.<name>]` key → that harness handles the
   section.
3. If it's `active` or unnamed → primary harness.
4. If it's `someday` → skip.
5. Otherwise → ignore with a startup warning.

Users thereby control routing by section placement. Rincon does not
classify item contents.

## Item-to-invocation mapping

### File-scoped section

- Extract the item paragraph (first line + indented continuations).
- Identify the single file reference.
- Compose the harness prompt by wrapping the paragraph in the recipe's
  scaffolding (see `RECIPES.md`, `file_review` recipe).
- Invoke the harness with the composed prompt via the generic runner.

### Autonomous section

- Extract the item paragraph.
- Pass the paragraph verbatim as the agent's task prompt, plus a small
   preamble identifying the artifact conventions
   (`.rincon/out/recommendation.md`, skip sentinel).
- Let the agent decide scope, tools, and approach.

## Item lifecycle

### Selection

Within each section: top-to-bottom, first unchecked item wins.

Across sections: configurable in `.rincon.toml`, default is
`[harness.primary]` first, then others in the order they appear in the
config. The intent is predictable — the user can skim RINCON.md and know
what will run next.

```toml
[schedule]
section_order = ["primary", "codex"]   # optional override
```

### Execution

The picked item's paragraph becomes the task. Rincon runs the
appropriate harness in a fresh worktree. See `HARNESS_PROPOSAL.md` §1.1
for the generic runner.

### Completion marking

On success, Rincon rewrites the matching item in `RINCON.md`:

```markdown
- [x] Review `lib/foo.rb` for thread safety, memory leaks, error handling.
      <!-- rincon: 2026-04-23 → issue #142 https://github.com/.../issues/142 -->
```

Variants of the trailing comment:

- `<!-- rincon: 2026-04-23 → issue #142 <url> -->` — issue filed.
- `<!-- rincon: 2026-04-23 → PR #88 <url> -->` — PR opened.
- `<!-- rincon: 2026-04-23 → skipped, nothing actionable -->` — sentinel.
- `<!-- rincon: 2026-04-23 → failed: timeout -->` — failure. Item stays
  `[ ]` so it's retried.

### Re-opening

User flips `[x]` back to `[ ]` to re-queue. The trailing rincon-comment
is preserved (history), but Rincon ignores it when the box is unchecked.

### Item identity

Items have no explicit ID. Rincon matches on *item text* (the paragraph,
sans checkbox and trailing comment). If the user edits an item's text,
Rincon treats it as a new item — the `[x]` doesn't carry over
semantically, and the next run may pick it up again. This is intentional:
editing an item is the user's way of saying "this is different now."

## Concurrency

`RINCON.md` may be edited by the user while Rincon is mid-run. Rincon:

1. Takes a file lock on `RINCON.md` during read.
2. Captures the target paragraph's exact byte range.
3. Releases the lock; runs the harness (minutes).
4. Reacquires the lock for the rewrite.
5. Rewrites *only* the matching paragraph, by re-parsing and locating
   the paragraph by content hash — not by byte range.

If the paragraph text has changed while Rincon was away, the rewrite is
skipped with a log warning: "item text changed during run; leaving as-is."
The user's edit wins.

Rincon also takes a per-repo-pair run lock so overlapping wakeups don't
double-process the same item.

## Parsing

Use a real Markdown parser (e.g. `goldmark` in Go). Regex-parsing task
lists is a trap — nested lists, fenced code blocks containing `- [ ]`,
and indented continuations all need proper AST handling.

The parser's job:

1. Emit a list of sections, each with H2 heading + item list.
2. For each item, emit `{ checkbox_state, raw_text, backticked_tokens,
   inferred_paths, content_hash }`.
3. Preserve byte offsets so the rewrite step can splice cleanly.

## `rincon lint`

A `rincon lint` command checks RINCON.md against the rules:

- Warn on file-scoped section items with 0 or >1 resolving file refs.
- Warn on unrecognized section headings.
- Warn on items mentioning paths that do not resolve.
- Info: count open vs. done per section.

Lint is advisory; runs proceed even if lint reports warnings, unless the
user sets `strict = true` in `.rincon.toml`.

## Examples

### Full example: myorg/myrepo

```markdown
# Rincon backlog

## Active

- [ ] Audit `internal/forge/` for consistency; flag any adapter that
      deviates from the `fj` baseline in its verify logic.
- [ ] Look across the repo for logging calls that print secrets.

## Codex

- [ ] Review `internal/harness/harness.go` for resource-leak patterns.
- [ ] Review `cmd/rincon/main.go` for error handling in the dispatch
      table.
- [ ] Check `share/scripts/rincon-loop.sh` for POSIX portability.

## Someday

- [ ] Design doc for a metrics endpoint.
```

### Mid-run state after Rincon has processed two items

```markdown
## Active

- [x] Audit `internal/forge/` for consistency; flag any adapter that
      deviates from the `fj` baseline in its verify logic.
      <!-- rincon: 2026-04-23 → issue #12 https://github.com/.../12 -->
- [ ] Look across the repo for logging calls that print secrets.

## Codex

- [x] Review `internal/harness/harness.go` for resource-leak patterns.
      <!-- rincon: 2026-04-23 → skipped, nothing actionable -->
- [ ] Review `cmd/rincon/main.go` for error handling in the dispatch
      table.
- [ ] Check `share/scripts/rincon-loop.sh` for POSIX portability.
```

## Non-goals

The format deliberately does not support:

- **Per-item scheduling.** Timing is `.rincon.toml` + systemd, not
  per-item.
- **Per-item harness override.** Sections determine harness; an item's
  harness is fixed by where it lives.
- **Tagged metadata.** No `@scope`, `@priority`, `@recipe` tags. If this
  turns out to be load-bearing for real users, revisit; until then, keep
  items plain.
- **Structured output specs.** The recipe determines the artifact
  convention. The user's item body describes the work, not the format.
- **Chaining / dependencies.** Items are independent. Pipelines within an
  item belong in the recipe, not the backlog.

Each non-goal preserves the "minimal surface" commitment. Adding any of
them should require a user story that demonstrably cannot be solved
without it.

## Open questions

1. **Completion ambiguity.** If the agent produced no artifact and did
   not skip-sentinel (i.e. it just failed silently), is that a failure
   or a skip? Currently: failure. Item stays `[ ]`. Consider whether
   this causes thrashing on flaky tasks. See HARNESS_PROPOSAL §5.20.
2. **Order of section processing.** Round-robin across sections, or
   empty one section before moving to the next? Proposed default:
   strict section order, but configurable. Watch for starvation.
   See HARNESS_PROPOSAL §5.11.
3. **Multi-file items.** Rincon's posture is "one file per item."
   Future relaxation where sections accept >1 backticked file?
   Plausibly yes; deferred. See HARNESS_PROPOSAL §5.17.
