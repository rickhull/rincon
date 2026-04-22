# lib/validate.sh — input validation utilities

is_word() {
  case $1 in
    [A-Za-z_]*)
      rest=${1#?}
      case $rest in
        *[!A-Za-z0-9_-]*) return 1 ;;
      esac
      return 0
      ;;
  esac
  return 1
}
