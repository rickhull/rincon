# Pi coding agent test recipes.
# Call with: just pi::<recipe>
# These exercise the headless invocation pattern using `pi -p`.

# List the current working directory and its contents, then quit.
list_dir:
  pi --no-session --print \
    "List the current directory and its contents, then stop."

# List open issues for a git repo via gh.
# Usage: just pi::list_issues repo=OWNER/REPO
repo := "rickhull/rincon"

list_issues:
  pi --no-session --print \
    "Use gh to list open issues for {{repo}}. Print each issue number and title on one line, then stop."

# --- Capability stubs ---
# Tier A and B capabilities. Stubs only; not validated for execution.
# Reference: ~/git/pi-mono/
# Read-only recipes use --tools read,grep,find,ls; write recipes add edit,write.

file    := "README.md"
base    := "main"
pattern := "TODO comments older than 6 months"
id      := "1"
concern := "missing error handling"
since   := "yesterday"

review_file:
  pi --no-session --print --tools read,grep,find,ls \
    "Review {{file}} for bugs, clarity, and consistency. Output a markdown report."

review_diff:
  pi --no-session --print \
    "Run: git diff {{base}}...HEAD. Review the diff for correctness and risky changes."

commit_message:
  pi --no-session --print \
    "Read the staged diff (git diff --staged) and suggest a concise commit message."

pr_description:
  pi --no-session --print \
    "Read the diff for the current branch vs {{base}} and suggest a PR title and body."

scan_repo:
  pi --no-session --print --tools read,grep,find,ls \
    "Scan this repo for: {{pattern}}. List matching files with line refs."

triage_issue:
  pi --no-session --print --tools read,grep,find,ls \
    "Read issue #{{id}} on {{repo}} via gh. Grep the repo for related context. Output a triage analysis."

propose_fix:
  pi --no-session --print --tools read,grep,find,ls,edit,write \
    "Modify {{file}} to address: {{concern}}. Make the smallest correct change. Do not commit."

daily_digest:
  pi --no-session --print \
    "Summarize commits since {{since}} on this repo. Output a markdown digest grouped by area."

# --- Model catalog ---
# Fetch model metadata and generate the embedded catalog.
# Usage: just pi::inhale, just pi::exhale

# Fetch models.generated.ts, convert to JSON, write internal/provider/models.json.
inhale:
  go run ./cmd/snorkel inhale

# Generate internal/provider/catalog_generated.go from models.json.
exhale:
  go run ./cmd/snorkel exhale
