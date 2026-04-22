# lib/dispatch.sh — forge resolution and action normalization

resolve_defaults() {
  forge_tool="$RINCON_ROOT/bin/forge"
  if [ -n "$forge" ] && [ -x "$forge_tool" ]; then
    [ -n "$host" ] || host=$("$forge_tool" "$forge.hostname" 2>/dev/null || true)
    [ -n "$cli" ] || cli=$("$forge_tool" "$forge.cli" 2>/dev/null || true)
  fi
  [ -n "$cli" ] || fatal_error FATAL_ERROR_MISSING "cli (set cli=... or forge=... or host=...)"
  [ -n "$forge" ] || fatal_error FATAL_ERROR_MISSING "forge (set forge=... or host=...)"
  if [ -n "$forge" ] && [ -n "$host" ] && [ -x "$forge_tool" ]; then
    mapped_host=$("$forge_tool" "$forge.hostname" 2>/dev/null || true)
    if [ -n "$mapped_host" ] && [ "$mapped_host" != "$host" ]; then
      fatal_error FATAL_ERROR_BAD_ARG "forge=$forge maps to host=$mapped_host, got host=$host"
    fi
  fi
}

# Map two-level domain/subcommand to a flat action name.
# Usage: action=$(normalize_action "domain" "sub")
normalize_action() {
  _domain=$1
  _sub="${2:-}"
  case "$_domain" in
    auth)
      case "$_sub" in
        token) printf '%s\n' "mint_token" ;;
        setup) printf '%s\n' "setup_wizard" ;;
        ensure) printf '%s\n' "ensure_setup" ;;
        verify) printf '%s\n' "verify" ;;
        start_over) printf '%s\n' "start_over" ;;
        *) fatal_error FATAL_ERROR_UNSUPPORTED "command=auth $_sub" ;;
      esac
      ;;
    verify)
      case "$_sub" in
        adapter) printf '%s\n' "verify" ;;
        auth) printf '%s\n' "check_auth" ;;
        git) printf '%s\n' "check_git" ;;
        repo) printf '%s\n' "check_repo" ;;
        label) printf '%s\n' "check_label" ;;
        all) printf '%s\n' "check_all" ;;
        *) fatal_error FATAL_ERROR_UNSUPPORTED "command=verify $_sub" ;;
      esac
      ;;
    *)
      fatal_error FATAL_ERROR_UNSUPPORTED "domain=$_domain"
      ;;
  esac
}
