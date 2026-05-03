# Codex harness test recipes.
# Call with: just codex::<recipe>
# These exercise the generic runner invocation pattern.

# List the current working directory and its contents, then quit.
list_dir:
  codex exec --ephemeral \
    --config 'ask_for_approval="never"' \
    --cd . \
    "List the current directory and its contents, then stop."

# List open issues for a git repo via gh.
# Usage: just codex::list_issues repo=OWNER/REPO
repo := "rickhull/rincon"

list_issues:
  codex exec --ephemeral \
    --config 'ask_for_approval="never"' \
    "Use gh to list open issues for {{repo}}. Print each issue number and title on one line, then stop."

# --- Capability stubs ---
# Tier A and B capabilities. Stubs only; not validated for execution.

file    := "README.md"
base    := "main"
pattern := "TODO comments older than 6 months"
id      := "1"
concern := "missing error handling"
since   := "yesterday"

review_file:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Review {{file}} for bugs, clarity, and consistency. Output a markdown report."

review_diff:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Run: git diff {{base}}...HEAD. Review the diff for correctness and risky changes."

commit_message:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Read the staged diff (git diff --staged) and suggest a concise commit message."

pr_description:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Read the diff for the current branch vs {{base}} and suggest a PR title and body."

scan_repo:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Scan this repo for: {{pattern}}. List matching files with line refs."

triage_issue:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Read issue #{{id}} on {{repo}} via gh. Grep the repo for related context. Output a triage analysis."

propose_fix:
  codex exec --ephemeral --config 'ask_for_approval="never"' --sandbox workspace-write \
    "Modify {{file}} to address: {{concern}}. Make the smallest correct change. Do not commit."

daily_digest:
  codex exec --ephemeral --config 'ask_for_approval="never"' \
    "Summarize commits since {{since}} on this repo. Output a markdown digest grouped by area."
