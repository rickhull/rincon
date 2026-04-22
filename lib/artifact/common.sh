# lib/artifact/common.sh — portable artifact helpers

require_repo() {
  [ -n "${RINCON_REPO:-}" ] || fatal_error FATAL_ERROR_MISSING "repo"
}

marker_text() {
  if [ -n "${RINCON_MARKER:-}" ]; then
    printf '%s\n' "$RINCON_MARKER"
    return 0
  fi
  printf '<!-- rincon: forge=%s host=%s cli=%s artifact=%s -->\n' \
    "$RINCON_FORGE" "$RINCON_HOST" "$RINCON_CLI" "$RINCON_ARTIFACT"
}

body_with_marker() {
  marker=$(marker_text)
  if [ -n "${RINCON_BODY:-}" ]; then
    printf '%s\n\n%s\n' "$RINCON_BODY" "$marker"
  else
    printf '%s\n' "$marker"
  fi
}

artifact_json_fields() {
  case $RINCON_ARTIFACT in
    pull_request) printf '%s\n' number title state headRefName url ;;
    issue) printf '%s\n' number title state url ;;
    *) fatal_error FATAL_ERROR_UNSUPPORTED "artifact=$RINCON_ARTIFACT" ;;
  esac
}

artifact_subcommand() {
  case $RINCON_ARTIFACT in
    pull_request) printf '%s\n' pr ;;
    issue) printf '%s\n' issue ;;
    *) fatal_error FATAL_ERROR_UNSUPPORTED "artifact=$RINCON_ARTIFACT" ;;
  esac
}
