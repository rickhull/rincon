# lib/auth/github.sh — GitHub App JWT, token minting, auth verify

load_app_env() {
  [ -f "$appenv_file" ] || fatal_error FATAL_ERROR_MISSING "appenv=$appenv_file"
  # rincon.config (XDG) is envfile format=shell
  # shellcheck disable=SC1090
  . "$appenv_file"
}

b64url() {
  openssl base64 -A | tr '+/' '-_' | tr -d '='
}

build_app_jwt() {
  [ -n "${RINCON_GH_CLIENT_ID:-}" ] || fatal_error FATAL_ERROR_MISSING "RINCON_GH_CLIENT_ID"
  pem_file=${RINCON_GH_APP_PEM_FILE:-$pem_file_default}
  [ -r "$pem_file" ] || fatal_error FATAL_ERROR_MISSING "readable pem file ($pem_file)"

  now=$(date +%s)
  iat=$((now - 60))
  exp=$((now + 540))
  header=$(printf '%s' '{"alg":"RS256","typ":"JWT"}' | b64url)
  payload=$(printf '{"iat":%s,"exp":%s,"iss":"%s"}' "$iat" "$exp" "$RINCON_GH_CLIENT_ID" | b64url)
  sig=$(printf '%s' "${header}.${payload}" | openssl dgst -sha256 -sign "$pem_file" | b64url)
  printf '%s\n' "${header}.${payload}.${sig}"
}

resolve_installation_id() {
  jwt=$1
  [ -n "${RINCON_REPO:-}" ] || fatal_error FATAL_ERROR_MISSING "repo=OWNER/REPO (or set RINCON_REPO)"
  base=$(api_base)
  resp=$(curl -fsS \
    -H "Authorization: Bearer $jwt" \
    -H "Accept: application/vnd.github+json" \
    "$base/repos/${RINCON_REPO}/installation")
  iid=$(printf '%s' "$resp" | jq -r '.id // empty')
  [ -n "$iid" ] || fatal_error FATAL_ERROR_BAD_RESPONSE "installation id missing for repo=${RINCON_REPO}"
  printf '%s\n' "$iid"
}

mint_token() {
  need_cmd openssl
  need_cmd curl
  need_cmd jq

  if [ "${RINCON_TOKEN_REFRESH:-0}" != "1" ]; then
    if cached=$(read_cached_token); then
      printf '%s\n' "$cached"
      return 0
    fi
  fi

  load_app_env
  jwt=$(build_app_jwt)
  installation_id=${RINCON_GH_INSTALLATION_ID:-}
  [ -n "$installation_id" ] || installation_id=$(resolve_installation_id "$jwt")
  base=$(api_base)
  resp=$(curl -fsS -X POST \
    -H "Authorization: Bearer $jwt" \
    -H "Accept: application/vnd.github+json" \
    "$base/app/installations/$installation_id/access_tokens")
  token=$(printf '%s' "$resp" | jq -r '.token // empty')
  expires_at=$(printf '%s' "$resp" | jq -r '.expires_at // empty')
  [ -n "$token" ] || fatal_error FATAL_ERROR_BAD_RESPONSE "token missing from GitHub response"

  exp_epoch=
  if [ -n "$expires_at" ]; then
    exp_epoch=$(date -u -d "$expires_at" +%s 2>/dev/null || true)
  fi
  [ -n "$exp_epoch" ] || exp_epoch=$(( $(date -u +%s) + 3300 ))
  write_cached_token "$token" "$exp_epoch" || true

  printf '%s\n' "$token"
}

# ---- Operation-time actions ----

ensure_token() {
  [ -n "${GH_TOKEN:-}${GITHUB_TOKEN:-}" ] && return 0
  GH_TOKEN=$(mint_token)
  export GH_TOKEN
}

verify() {
  need_cmd gh
  need_cmd jq
  ensure_token
  gh auth status >/dev/null 2>&1 || fatal_error FATAL_ERROR_UNAVAILABLE "gh_auth"
}
