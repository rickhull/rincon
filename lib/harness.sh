# lib/harness.sh — bounded agent execution

prompts_dir="$RINCON_ROOT/share/prompts"

run_check() {
  backend_file="$RINCON_ROOT/lib/harness/$harness.sh"
  [ -f "$backend_file" ] || fatal_error FATAL_ERROR_UNAVAILABLE "harness=$harness"
  # shellcheck source=/dev/null
  . "$backend_file"
  "backend_check_$harness"
}

run_task() {
  [ -n "$repo" ] || fatal_error FATAL_ERROR_MISSING "repo=OWNER/REPO"

  task_file="$prompts_dir/$task"
  [ -f "$task_file" ] || fatal_error FATAL_ERROR_NOT_FOUND "task=$task_file"

  preamble_file="$prompts_dir/preamble.txt"
  [ -f "$preamble_file" ] || fatal_error FATAL_ERROR_NOT_FOUND "preamble=$preamble_file"
  full_prompt=$(cat "$preamble_file" "$task_file")

  [ -n "$repo_path" ] || repo_path=$(pwd)
  [ -d "$repo_path" ] || fatal_error FATAL_ERROR_NOT_FOUND "repo_path=$repo_path"

  GH_TOKEN=$(mint_token) || fatal_error FATAL_ERROR_BAD_RESPONSE "mint_token failed for repo=$repo"
  export GH_TOKEN

  backend_file="$RINCON_ROOT/lib/harness/$harness.sh"
  [ -f "$backend_file" ] || fatal_error FATAL_ERROR_UNAVAILABLE "harness=$harness"

  tmp_out=$(mktemp)
  tmp_json=$(mktemp)
  outcome_json=$(mktemp)
  trap 'rm -f "$tmp_out" "$tmp_json" "$outcome_json"' EXIT INT TERM

  exit_code=0
  timed_out=0

  # shellcheck source=/dev/null
  . "$backend_file"
  "backend_run_$harness"

  summary=
  [ -f "$tmp_out" ] && summary=$(cat "$tmp_out") || true

  if [ "$timed_out" -eq 1 ]; then
    status=timeout
  elif [ "$exit_code" -eq 0 ]; then
    status=success
  else
    status=retryable_failure
  fi

  jq -n \
    --arg status "$status" \
    --arg work_item_id "${work_item_id:-}" \
    --arg harness "$harness" \
    --arg model "$model" \
    --arg mode "$mode" \
    --arg repo "$repo" \
    --arg task "$task" \
    --arg summary "$summary" \
    --argjson exit_code "$exit_code" \
    '{
      status: $status,
      work_item_id: $work_item_id,
      harness: $harness,
      model: $model,
      mode: $mode,
      repo: $repo,
      task: $task,
      summary: $summary,
      exit_code: $exit_code
    }' >"$outcome_json"

  outcome_dir="${RINCON_OUTCOME_DIR:-.rincon/outcomes}"
  mkdir -p "$outcome_dir"
  outcome_file="$outcome_dir/outcome-$(date +%Y%m%d-%H%M%S).json"
  cp "$outcome_json" "$outcome_file"
}
