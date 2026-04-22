# lib/auth/cache.sh — token cache read/write

token_cache_file() {
  printf '%s\n' "${RINCON_TOKEN_FILE:-${rincon_config_dir}/token}"
}

# Read cached token if present and not expiring within 60s.
# Prints token on stdout and returns 0; else returns 1.
read_cached_token() {
  f=$(token_cache_file)
  [ -f "$f" ] || return 1
  now=$(date -u +%s)
  awk -v now="$now" '
    NR==1 { tok=$0 }
    NR==2 { ex=$0 }
    END {
      if (tok == "" || ex !~ /^[0-9]+$/ || ex <= now + 60) exit 1
      print tok
    }
  ' "$f"
}

write_cached_token() {
  tok=$1
  exp_epoch=$2
  f=$(token_cache_file)
  dir=$(dirname "$f")
  [ -d "$dir" ] || mkdir -p "$dir"
  tmp="$f.tmp.$$"
  ( umask 077; printf '%s\n%s\n' "$tok" "$exp_epoch" >"$tmp" )
  chmod 600 "$tmp" 2>/dev/null || true
  mv "$tmp" "$f"
}
