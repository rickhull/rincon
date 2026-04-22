# shellcheck shell=sh
# lib/harness/aider.sh — aider agent backend

backend_check_aider() {
  need_cmd aider
  aider --version >/dev/null 2>&1 || fatal_error FATAL_ERROR_UNAVAILABLE "aider not responsive"
  printf 'aider: ready\n'
}

backend_run_aider() {
  need_cmd aider
  need_cmd timeout

  timeout "$timeout_sec" \
    aider --message "$full_prompt" \
      --yes-always \
      --no-auto-commits \
      --model "$model" \
      >"$tmp_out" 2>&1 \
    || {
      exit_code=$?
      # shellcheck disable=SC2034
      [ "$exit_code" -eq 124 ] && timed_out=1
    }
}
