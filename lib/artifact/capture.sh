# lib/artifact/capture.sh — subprocess capture helpers

run_capture() {
  name=$1
  shift
  out="$tmp_dir/$name.out"
  err="$tmp_dir/$name.err"
  if "$@" >"$out" 2>"$err"; then
    printf '0\n'
  else
    printf '%s\n' "$?"
  fi
}

read_capture_out() {
  name=$1
  cat "$tmp_dir/$name.out" 2>/dev/null || true
}

read_capture_err() {
  name=$1
  cat "$tmp_dir/$name.err" 2>/dev/null || true
}
