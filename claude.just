# Claude Code harness test recipes.
# Call with: just claude::<recipe>
# These exercise the generic runner invocation pattern using `claude --print`.

# List the current working directory and its contents, then quit.
list_dir:
  claude --print --dangerously-skip-permissions \
    "List the current directory and its contents, then stop."

# List open issues for a git repo via gh.
# Usage: just claude::list_issues repo=OWNER/REPO
repo := "rickhull/rincon"

list_issues:
  claude --print --dangerously-skip-permissions \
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
  claude --print --dangerously-skip-permissions \
    "Review {{file}} for bugs, clarity, and consistency. Output a markdown report."

review_diff:
  claude --print --dangerously-skip-permissions \
    "Run: git diff {{base}}...HEAD. Review the diff for correctness and risky changes."

commit_message:
  claude --print --dangerously-skip-permissions \
    "Read the staged diff (git diff --staged) and suggest a concise commit message."

pr_description:
  claude --print --dangerously-skip-permissions \
    "Read the diff for the current branch vs {{base}} and suggest a PR title and body."

scan_repo:
  claude --print --dangerously-skip-permissions \
    "Scan this repo for: {{pattern}}. List matching files with line refs."

triage_issue:
  claude --print --dangerously-skip-permissions \
    "Read issue #{{id}} on {{repo}} via gh. Grep the repo for related context. Output a triage analysis."

propose_fix:
  claude --print --dangerously-skip-permissions \
    "Modify {{file}} to address: {{concern}}. Make the smallest correct change. Do not commit."

daily_digest:
  claude --print --dangerously-skip-permissions \
    "Summarize commits since {{since}} on this repo. Output a markdown digest grouped by area."
