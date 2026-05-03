#!/usr/bin/env bash
# harness-sweep.sh — run one (harness x capability x route) cell of the
# Stair 3 Phase 3b empirical sweep and emit a transcript + judge score.
#
# Usage:
#   harness-sweep.sh <harness> <capability> <provider> <model> [target-file]
#
# Examples:
#   harness-sweep.sh pi-ask summarize_file gemini gemini-2.0-flash-lite README.md
#   harness-sweep.sh pi-ask summarize_file mistral mistral-large-latest README.md
#   harness-sweep.sh pi-nav scan_repo openrouter openrouter/free
#   harness-sweep.sh dirac summarize_file deepseek deepseek-v4-flash README.md
#   harness-sweep.sh aider-ask review_file groq llama-3.3-70b-versatile docs/AIDER.md
#
# Output layout (under SWEEP_DIR, default ./sweep-out):
#   <harness>__<capability>__<provider>__<model-slug>/
#     stdout.txt   raw harness output
#     stderr.txt
#     exit         numeric exit status
#     judge.json   judge.sh score (only if stdout non-empty)
#
# Cost rule (per STAIRCASE.md Stair 3): prefer free/cheap routes. Direct paid
# routes (deepseek, anthropic) are acceptable when the cost is intentional and
# the route is the one being measured.

set -euo pipefail

if [[ $# -lt 4 ]]; then
  echo "usage: harness-sweep.sh <harness> <capability> <provider> <model> [target-file]" >&2
  exit 64
fi

harness=$1
capability=$2
prov=$3
model=$4
target=${5:-README.md}

repo_root=$(git rev-parse --show-toplevel)
sweep_dir=${SWEEP_DIR:-$repo_root/sweep-out}
slug=${model//\//-}
cell_dir=$sweep_dir/${harness}__${capability}__${prov}__${slug}

mkdir -p "$cell_dir"

qualified_model="$prov/$model"
cli_args=(do "name=$capability" "harness=$harness" "model=$qualified_model")
case "$capability" in
  summarize_file|review_file|spelling_grammar|trace_config|propose_fix)
    cli_args+=("file=$target") ;;
esac

set +e
"$repo_root/bin/rincon" "${cli_args[@]}" \
  >"$cell_dir/stdout.txt" 2>"$cell_dir/stderr.txt"
exit_code=$?
set -e
echo "$exit_code" >"$cell_dir/exit"

echo "[sweep] $harness / $capability / $prov/$model -> exit=$exit_code, dir=$cell_dir"

if [[ -s $cell_dir/stdout.txt ]]; then
  prompt_path=$repo_root/internal/capabilities/prompts/${capability}.txt
  if [[ -r $prompt_path ]]; then
    "$repo_root/share/scripts/judge.sh" \
      "$prompt_path" "$cell_dir/stdout.txt" \
      >"$cell_dir/judge.json" 2>"$cell_dir/judge.err" || \
      echo "[sweep] judge failed; see $cell_dir/judge.err" >&2
  fi
fi
