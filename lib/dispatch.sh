# lib/dispatch.sh — action normalization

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
        auth) printf '%s\n' "verify_auth" ;;
        git) printf '%s\n' "verify_git" ;;
        repo) printf '%s\n' "verify_repo" ;;
        label) printf '%s\n' "verify_label" ;;
        all) printf '%s\n' "verify_all" ;;
        *) fatal_error FATAL_ERROR_UNSUPPORTED "command=verify $_sub" ;;
      esac
      ;;
    *)
      fatal_error FATAL_ERROR_UNSUPPORTED "domain=$_domain"
      ;;
  esac
}
