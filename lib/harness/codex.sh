# shellcheck shell=sh
# lib/harness/codex.sh — codex agent backend

backend_check_codex() {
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
}

backend_run_codex() {
  need_cmd codex
  need_cmd timeout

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
        # shellcheck disable=SC2034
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
        # shellcheck disable=SC2034
        [ "$exit_code" -eq 124 ] && timed_out=1
      }
  fi
}
