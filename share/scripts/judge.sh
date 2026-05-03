#!/usr/bin/env bash
# judge.sh — score an LLM response against a prompt using a small judge model.
#
# Usage:
#   judge.sh <prompt-file> <response-file> [judge-model]
#
# Default judge model: gemini-2.0-flash-lite (free tier, cheap, distinct from
# typical sweep targets). Override with the third arg or JUDGE_MODEL env var.
#
# Constraints (per docs/planning/STAIRCASE.md Stair 3):
#   - Judge must NOT be the same model being judged (avoid self-grading bias).
#   - Judge supplements deterministic structural checks; it does not replace
#     them. Run capability-contract validation first; only score transcripts
#     that pass structural validation.
#
# Output: a JSON object with integer scores (0-5) and a notes string.

set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "usage: judge.sh <prompt-file> <response-file> [judge-model]" >&2
  exit 64
fi

prompt_file=$1
response_file=$2
judge_model=${3:-${JUDGE_MODEL:-openrouter/nvidia/nemotron-3-super-120b-a12b:free}}

if [[ ! -r $prompt_file ]]; then
  echo "judge.sh: cannot read prompt file: $prompt_file" >&2
  exit 66
fi
if [[ ! -r $response_file ]]; then
  echo "judge.sh: cannot read response file: $response_file" >&2
  exit 66
fi

system_prompt='You are a strict evaluator scoring an LLM response against the
prompt it was given. Score on a 0-5 integer scale (0 worst, 5 best):
  - clarity: is the response readable and unambiguous?
  - contract_adherence: does it follow the format the prompt asked for?
  - on_task: does it address what the prompt asked, without drift?
  - noise_ratio: how clean is the response of banner text, model chatter,
    tool-call noise, retries, or filler? (5 = clean, 0 = mostly noise)
Use the notes field for one short sentence on the dominant strength or weakness.
Do not score domain correctness — you cannot verify it.'

payload=$(printf '=== PROMPT ===\n%s\n\n=== RESPONSE ===\n%s\n' \
  "$(cat -- "$prompt_file")" "$(cat -- "$response_file")")

# Bridge standard provider key vars to the names the matching `llm` plugin expects.
# llm-gemini wants LLM_GEMINI_KEY; llm-groq wants LLM_GROQ_KEY; etc.
# Mirror only when the plugin var is unset and the standard one is present.
: "${LLM_GEMINI_KEY:=${GEMINI_API_KEY:-}}"
: "${LLM_GROQ_KEY:=${GROQ_API_KEY:-}}"
: "${LLM_MISTRAL_KEY:=${MISTRAL_API_KEY:-}}"
: "${LLM_DEEPSEEK_KEY:=${DEEPSEEK_API_KEY:-}}"
export LLM_GEMINI_KEY LLM_GROQ_KEY LLM_MISTRAL_KEY LLM_DEEPSEEK_KEY

printf '%s' "$payload" | llm \
  --model "$judge_model" \
  --system "$system_prompt" \
  --schema 'clarity int, contract_adherence int, on_task int, noise_ratio int, notes'
