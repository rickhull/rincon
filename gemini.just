# Gemini CLI harness test recipes.
# Call with: just gemini::<recipe>
# These exercise the generic runner invocation pattern using `gemini --prompt`.

# List the current working directory and its contents, then quit.
list_dir:
  gemini --yolo --prompt \
    "List the current directory and its contents, then stop."

# List open issues for a git repo via gh.
# Usage: just gemini::list_issues repo=OWNER/REPO
repo := "rickhull/rincon"

list_issues:
  gemini --yolo --prompt \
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
  gemini --yolo --prompt \
    "Review {{file}} for bugs, clarity, and consistency. Output a markdown report."

review_diff:
  gemini --yolo --prompt \
    "Run: git diff {{base}}...HEAD. Review the diff for correctness and risky changes."

commit_message:
  gemini --yolo --prompt \
    "Read the staged diff (git diff --staged) and suggest a concise commit message."

pr_description:
  gemini --yolo --prompt \
    "Read the diff for the current branch vs {{base}} and suggest a PR title and body."

scan_repo:
  gemini --yolo --prompt \
    "Scan this repo for: {{pattern}}. List matching files with line refs."

triage_issue:
  gemini --yolo --prompt \
    "Read issue #{{id}} on {{repo}} via gh. Grep the repo for related context. Output a triage analysis."

propose_fix:
  gemini --yolo --prompt \
    "Modify {{file}} to address: {{concern}}. Make the smallest correct change. Do not commit."

daily_digest:
  gemini --yolo --prompt \
    "Summarize commits since {{since}} on this repo. Output a markdown digest grouped by area."
