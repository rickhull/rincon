# llm harness recipes (pipe-only; no tool use, no repo navigation).
# Call with: just llm::<recipe>
# Reference docs: ~/git/llm/docs/ (Simon Willison's `llm` CLI)
#
# Tier A capabilities only. Output is text/markdown to stdout.
# Override the model with: just llm::review_file model=gpt-4o-mini

model := "gemini-2.0-flash"
file  := "README.md"
base  := "main"

# Review a single file for bugs, clarity, and consistency.
review_file:
  cat {{file}} | llm --model {{model}} \
    "Review this file for bugs, clarity, and consistency. Output a short markdown report."

# Review the diff between {{base}} and HEAD.
review_diff:
  git diff {{base}}...HEAD | llm --model {{model}} \
    "Review this diff. Note correctness issues and risky changes in markdown."

# Summarize a single file in markdown.
summarize_file:
  cat {{file}} | llm --model {{model}} \
    "Summarize this file in markdown. Cover purpose, structure, and notable behaviors."

# Suggest a commit message for the currently staged diff.
commit_message:
  git diff --staged | llm --model {{model}} \
    "Suggest a concise conventional-style commit message for this diff."

# Suggest a PR title and body for the current branch vs. {{base}}.
pr_description:
  git diff {{base}}...HEAD | llm --model {{model}} \
    "Suggest a PR title and body in markdown. Title under 70 chars; body has Summary + Test plan."

# Release notes between two refs.
# Usage: just llm::release_notes from_ref=v0.1 to_ref=v0.2
from_ref := "HEAD~10"
to_ref   := "HEAD"

release_notes:
  git log --oneline {{from_ref}}..{{to_ref}} | llm --model {{model}} \
    "Generate release notes in markdown grouped by area. Use the commit subjects as source."

# Spelling and grammar pass over a single doc.
spelling_grammar:
  cat {{file}} | llm --model {{model}} \
    "List spelling and grammar issues in this document, with line context."

# Find drift between a doc file and a referenced code file.
# Usage: just llm::doc_vs_code doc=README.md code=internal/cli/cli.go
doc  := "README.md"
code := "cmd/rincon/main.go"

doc_vs_code:
  (echo "=== DOC: {{doc}} ==="; cat {{doc}}; echo; echo "=== CODE: {{code}} ==="; cat {{code}}) \
    | llm --model {{model}} \
    "Find drift between the doc and the code. List specific stale claims with line refs."

# Explain a test failure given the test file and the failure log.
# Usage: just llm::explain_test_failure test=path/to_test.go log=/tmp/run.log
test := "internal/harness/harness_test.go"
log  := "/tmp/test.log"

explain_test_failure:
  (echo "=== TEST: {{test}} ==="; cat {{test}}; echo; echo "=== LOG: {{log}} ==="; cat {{log}}) \
    | llm --model {{model}} \
    "Explain why this test failed. Identify the root cause and the smallest fix."
