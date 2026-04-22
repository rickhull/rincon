# lib/output.sh — shared output utilities

fatal_error() {
  code=$1
  shift
  printf '%s: %s: %s\n' "$0" "$code" "$*" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fatal_error FATAL_ERROR_UNAVAILABLE "tool=$1"
}
