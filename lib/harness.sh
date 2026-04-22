# lib/harness.sh — bounded agent execution

prompts_dir="$RINCON_ROOT/share/prompts"

run_check() {
  case $harness in
    codex)
      need_cmd codex
      need_cmd timeout
      need_cmd jq

      probe_out=$(mktemp)
      trap 'rm -f "$probe_out"' EXIT INT TERM
      probe_exit=0
      timeout 30 codex exec "respond with: ok" \
        -s read-only \
        -c 'ask_for_approval="never"' \
        --ephemeral \
        >"$probe_out" 2>&1 \
        || probe_exit=$?

      if [ "$probe_exit" -eq 0 ] && [ -s "$probe_out" ]; then
        printf 'codex: ready\n'
        exit 0
      fi

      printf 'codex: not ready (exit=%d)\n' "$probe_exit" >&2
      printf -- '---\n' >&2
      cat "$probe_out" >&2
      exit 1
      ;;
    *) fatal_error FATAL_ERROR_UNSUPPORTED "harness=$harness" ;;
  esac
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

  case $mode in
    dev)
      sandbox=danger-full-access
      capture_json=1
      ;;
    run)
      sandbox=workspace-write
      capture_json=0
      ;;
    research)
      sandbox=workspace-write
      capture_json=0
      ;;
    *) fatal_error FATAL_ERROR_UNSUPPORTED "mode=$mode" ;;
  esac

  GH_TOKEN=$(mint_token) || fatal_error FATAL_ERROR_BAD_RESPONSE "mint_token failed for repo=$repo"
  export GH_TOKEN

  tmp_out=$(mktemp)
  tmp_json=$(mktemp)
  trap 'rm -f "$tmp_out" "$tmp_json"' EXIT INT TERM

  exit_code=0
  timed_out=0

  case $harness in
    codex)
      need_cmd codex
      need_cmd timeout
      if [ "$capture_json" -eq 1 ]; then
        timeout "$timeout_sec" \
          codex exec "$full_prompt" \
            -C "$repo_path" \
            -m "$model" \
            -c 'ask_for_approval="never"' \
            -s "$sandbox" \
            --ephemeral \
            --json \
            -o "$tmp_out" \
            >"$tmp_json" 2>&1 \
          || {
            exit_code=$?
            [ "$exit_code" -eq 124 ] && timed_out=1
          }
      else
        timeout "$timeout_sec" \
          codex exec "$full_prompt" \
            -C "$repo_path" \
            -m "$model" \
            -c 'ask_for_approval="never"' \
            -s "$sandbox" \
            --ephemeral \
            -o "$tmp_out" \
          || {
            exit_code=$?
            [ "$exit_code" -eq 124 ] && timed_out=1
          }
      fi
      ;;
    *) fatal_error FATAL_ERROR_UNSUPPORTED "harness=$harness" ;;
  esac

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
    }'
}
