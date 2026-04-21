#!/bin/sh
# install.github.gh — bootstrap/install helpers for GitHub via gh

set -eu

xdg_config_home=${XDG_CONFIG_HOME:-${HOME}/.config}
rincon_config_dir=${xdg_config_home}/rincon
host=${RINCON_HOST:-github.com}
appenv=${rincon_config_dir}/github-app.env
repo=${RINCON_REPO:-}
installation_id_override=${RINCON_GH_INSTALLATION_ID:-}

fatal_error() {
  code=$1
  shift
  printf '%s: %s: %s\n' "$0" "$code" "$*" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fatal_error FATAL_ERROR_UNAVAILABLE "tool=$1"
}

api_base() {
  case "$host" in
    github.com) printf '%s\n' "https://api.github.com" ;;
    *) printf '%s\n' "https://${host}/api/v3" ;;
  esac
}

load_app_env() {
  [ -f "$appenv" ] || fatal_error FATAL_ERROR_MISSING "appenv=$appenv"
  # github-app.env is declared as envfile format=shell.
  set -a
  # shellcheck disable=SC1090
  . "$appenv"
  set +a
}

b64url() {
  openssl base64 -A | tr '+/' '-_' | tr -d '='
}

build_jwt() {
  now=$(date +%s)
  iat=$((now - 60))
  exp=$((now + 540))
  header=$(printf '%s' '{"alg":"RS256","typ":"JWT"}' | b64url)
  payload=$(printf '{"iat":%s,"exp":%s,"iss":"%s"}' "$iat" "$exp" "$RINCON_GH_APP_ID" | b64url)
  sig=$(printf '%s' "${header}.${payload}" | openssl dgst -sha256 -sign "$RINCON_GH_APP_PEM_FILE" | b64url)
  printf '%s\n' "${header}.${payload}.${sig}"
}

resolve_installation_id() {
  [ -n "$repo" ] || fatal_error FATAL_ERROR_MISSING "repo=OWNER/REPO (or set RINCON_REPO)"
  jwt=$1
  base=$(api_base)
  resp=$(curl -fsS \
    -H "Authorization: Bearer $jwt" \
    -H "Accept: application/vnd.github+json" \
    "$base/repos/$repo/installation")
  iid=$(printf '%s' "$resp" | jq -r '.id // empty')
  [ -n "$iid" ] || fatal_error FATAL_ERROR_BAD_RESPONSE "installation id missing for repo=$repo"
  printf '%s\n' "$iid"
}

mint_token() {
  need_cmd openssl
  need_cmd curl
  need_cmd jq
  load_app_env

  [ -n "${RINCON_GH_APP_ID:-}" ] || fatal_error FATAL_ERROR_MISSING "RINCON_GH_APP_ID"
  [ -n "${RINCON_GH_APP_PEM_FILE:-}" ] || fatal_error FATAL_ERROR_MISSING "RINCON_GH_APP_PEM_FILE"
  [ -r "${RINCON_GH_APP_PEM_FILE:-}" ] || fatal_error FATAL_ERROR_MISSING "readable pem file ($RINCON_GH_APP_PEM_FILE)"

  jwt=$(build_jwt)
  installation_id=${installation_id_override:-}
  if [ -z "$installation_id" ]; then
    installation_id=$(resolve_installation_id "$jwt")
  fi

  base=$(api_base)
  resp=$(curl -fsS -X POST \
    -H "Authorization: Bearer $jwt" \
    -H "Accept: application/vnd.github+json" \
    "$base/app/installations/$installation_id/access_tokens")
  token=$(printf '%s' "$resp" | jq -r '.token // empty')
  [ -n "$token" ] || fatal_error FATAL_ERROR_BAD_RESPONSE "token missing from GitHub response"
  printf '%s\n' "$token"
}

print_install_rincon() {
  printf '%s\n' \
    "Rincon GitHub App Install (manual bootstrap)" \
    "" \
    "1. Register app (skip if you already have one)" \
    "- GitHub -> Settings -> Developer settings -> GitHub Apps -> New GitHub App" \
    "- Record the App ID" \
    "- Generate and download a private key (.pem)" \
    "" \
    "2. Install app on account/org" \
    "- Install onto your target personal account or organization (host: ${host})" \
    "- Choose repo scope: all repos or selected repos" \
    "- Record installation ID if shown (or resolve later from repo)" \
    "" \
    "3. Write local install files under XDG config" \
    "- github-app.pem -> ${rincon_config_dir}/github-app.pem" \
    "- github-app.env -> ${rincon_config_dir}/github-app.env" \
    "-   format: envfile format=shell" \
    "-   keys: RINCON_GH_APP_ID, RINCON_GH_INSTALLATION_ID (optional), RINCON_GH_APP_PEM_FILE" \
    "- Run: just gh::ensure_install" \
    "" \
    "Notes" \
    "- App registration gives App ID." \
    "- App installation gives installation ID and repo access scope."
}

mode() {
  stat -c "%a" "$1" 2>/dev/null || stat -f "%Lp" "$1" 2>/dev/null || printf "unknown"
}

ensure_install() {
  pem="$rincon_config_dir/github-app.pem"
  appenv="$rincon_config_dir/github-app.env"
  missing=0
  hard_fail=0
  warn=0

  if ! matcher_cmd=$(command -v rg 2>/dev/null || command -v grep 2>/dev/null); then
    fatal_error FATAL_ERROR_UNAVAILABLE "neither rg nor grep is available for metadata checks"
  fi

  has_key() {
    key=$1
    "$matcher_cmd" -q "^[[:space:]]*${key}=" "$appenv"
  }

  printf "Rincon install files\n\n"
  for f in "$pem" "$appenv"; do
    if [ -f "$f" ]; then
      printf "found: %s (mode=%s)\n" "$f" "$(mode "$f")"
    else
      printf "missing: %s\n" "$f"
      missing=1
    fi
  done

  if [ "$missing" -ne 0 ]; then
    printf "\nERROR: required install files are missing.\n"
    printf "Expected files:\n- %s\n- %s\n" "$pem" "$appenv"
    printf "Expected metadata format: envfile format=shell (%s)\n" "$appenv"
    printf "Create both files, then rerun: just gh::ensure_install\n"
    exit 1
  fi

  chmod 600 "$pem" "$appenv"

  printf "\nmetadata keys (%s):\n" "$appenv"
  if has_key RINCON_GH_APP_ID; then
    printf "ok:   RINCON_GH_APP_ID\n"
  else
    printf "ERROR: missing required key RINCON_GH_APP_ID\n"
    hard_fail=1
  fi
  if has_key RINCON_GH_APP_PEM_FILE; then
    printf "ok:   RINCON_GH_APP_PEM_FILE\n"
  else
    printf "ERROR: missing required key RINCON_GH_APP_PEM_FILE\n"
    hard_fail=1
  fi
  if has_key RINCON_GH_INSTALLATION_ID; then
    printf "ok:   RINCON_GH_INSTALLATION_ID (preferred)\n"
  else
    printf "WARN: missing preferred key RINCON_GH_INSTALLATION_ID\n"
    printf "      fallback is repo-based installation lookup during minting.\n"
    warn=1
  fi

  printf "\npermissions fixed:\n"
  printf "%s (mode=%s)\n" "$pem" "$(mode "$pem")"
  printf "%s (mode=%s)\n" "$appenv" "$(mode "$appenv")"

  if [ "$hard_fail" -ne 0 ]; then
    printf "\nERROR: github-app.env is missing required keys.\n"
    exit 1
  fi
  if [ "$warn" -ne 0 ]; then
    printf "\nNOTE: install is usable, but not in preferred state.\n"
  fi
}

case ${RINCON_INSTALL_ACTION:-} in
  install_rincon) print_install_rincon ;;
  ensure_install) ensure_install ;;
  mint_token) mint_token ;;
  *) fatal_error FATAL_ERROR_UNSUPPORTED "action=${RINCON_INSTALL_ACTION:-}" ;;
esac
