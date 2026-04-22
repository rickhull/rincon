# lib/forge_meta.sh — static forge metadata, wraps bin/forge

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
