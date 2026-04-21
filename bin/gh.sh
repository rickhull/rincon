#!/bin/sh
# GitHub adapter via gh CLI

set -eu

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT INT TERM
home_dir=${HOME:-}
xdg_config_home=${XDG_CONFIG_HOME:-${home_dir}/.config}
rincon_config_dir=${xdg_config_home}/rincon
appenv_file=${RINCON_ENV_FILE:-${rincon_config_dir}/rincon.config}
pem_file_default=${rincon_config_dir}/rincon.pem

fatal_error() {
  code=$1
  shift
  printf '%s: %s: %s\n' "$0" "$code" "$*" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fatal_error FATAL_ERROR_UNAVAILABLE "tool=$1"
}

cmd_path() {
  command -v "$1" 2>/dev/null || true
}

require_repo() {
  [ -n "${RINCON_REPO:-}" ] || fatal_error FATAL_ERROR_MISSING "repo"
}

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

repo_selector() {
  case ${RINCON_HOST:-} in
    ''|github.com) printf '%s\n' "$RINCON_REPO" ;;
    *) printf '%s/%s\n' "$RINCON_HOST" "$RINCON_REPO" ;;
  esac
}

api_base() {
  case ${RINCON_HOST:-} in
    ''|github.com) printf '%s\n' "https://api.github.com" ;;
    *) printf '%s\n' "https://${RINCON_HOST}/api/v3" ;;
  esac
}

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

# ---- Install-time actions (GitHub App bootstrap) ----

load_rincon_config() {
  [ -f "$appenv_file" ] || return 0
  # shellcheck disable=SC1090
  . "$appenv_file"
}

# prompt VARNAME "label" ["default"]
# Prints: label [default] >  (or label > ) and reads a line.
# Sets VARNAME to the input, or to default if input is empty and default given.
prompt() {
  _p_var="$1"
  _p_label="$2"
  _p_default="${3:-}"
  printf '\n'
  if [ -n "$_p_default" ]; then
    printf '%s [%s] > ' "$_p_label" "$_p_default"
  else
    printf '%s > ' "$_p_label"
  fi
  read -r _p_input
  if [ -z "$_p_input" ] && [ -n "$_p_default" ]; then
    _p_input="$_p_default"
  fi
  eval "$_p_var=\"\$_p_input\""
}

confirm() {
  _c_label="$1"
  printf '\n%s [Y/n] > ' "$_c_label"
  read -r _c_answer
  case "${_c_answer:-Y}" in
    [yY]|[yY][eE][sS]) ;;
    *) printf 'Sorry, you are a very bad wizard!\n'
       if [ -f "$appenv_file" ]; then
         printf '\nPartial config:\n'
         cat "$appenv_file"
         printf '\nTo clean: rm %s\n' "$appenv_file"
       fi
       exit 1 ;;
  esac
}

pause() {
  printf '\n%s -- press enter to continue > ' "$1"
  read -r _pause_discard
}

accum() {
  # Persist to config file immediately for resume on failure
  mkdir -p "$rincon_config_dir"
  _accum_tmp="$tmp_dir/accum.merge"
  if [ -f "$appenv_file" ]; then
    grep -v "^${1}=" "$appenv_file" > "$_accum_tmp" 2>/dev/null || true
    printf '%s=%s\n' "$1" "$2" >> "$_accum_tmp"
    mv "$_accum_tmp" "$appenv_file"
  else
    printf '%s=%s\n' "$1" "$2" > "$appenv_file"
  fi
}

config_val() {
  [ -f "$appenv_file" ] || return 0
  awk -F= -v k="$1" '$1==k { sub(/^[^=]*=/, ""); print; exit }' "$appenv_file"
}

setup_wizard() {
  host_display=${RINCON_HOST:-github.com}

  # Pre-fill defaults from existing config (partial resume), then example.config
  _default_app_name=$(config_val RINCON_GH_APP_NAME)
  _default_app_homepage=$(config_val RINCON_GH_APP_HOMEPAGE)
  _default_client_id=$(config_val RINCON_GH_CLIENT_ID)
  _default_installation_id=$(config_val RINCON_GH_INSTALLATION_ID)
  _default_pem_fingerprint=$(config_val RINCON_GH_PEM_FINGERPRINT)

  repo_root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
  example_cfg="${repo_root}/example.config"
  if [ -f "$example_cfg" ]; then
    read_example() {
      awk -F= -v k="$1" '$1==k { sub(/^[^=]*=/, ""); print; exit }' "$example_cfg"
    }
    [ -n "$_default_app_name" ] || _default_app_name=$(read_example RINCON_GH_APP_NAME)
    [ -n "$_default_app_homepage" ] || _default_app_homepage=$(read_example RINCON_GH_APP_HOMEPAGE)
  fi
  [ -n "$_default_app_name" ] || _default_app_name="Rincon-agent"
  [ -n "$_default_app_homepage" ] || _default_app_homepage="https://github.com/rickhull/rincon"

  printf '\n=== Rincon GitHub App Resume Setup ===\n\n'
  printf 'This wizard will guide you through three steps:\n'
  printf '  1. Register a GitHub App (produces a Client ID and a .pem key)\n'
  printf '  2. Install that app on your account (produces an Installation ID)\n'
  printf '  3. Save credentials to %s\n' "$rincon_config_dir"
  printf '\n'

  # --- Step 1: App name ---
  prompt setup_app_name "App name" "$_default_app_name"
  accum RINCON_GH_APP_NAME "$setup_app_name"

  # --- Step 2: Homepage URL ---
  prompt setup_app_homepage "Homepage URL" "$_default_app_homepage"
  accum RINCON_GH_APP_HOMEPAGE "$setup_app_homepage"

  # --- Step 3: Load registration URL ---
  # Note: to reach this page from Settings, click "Developer settings" at the bottom of the left sidebar
  # GitHub slugifies the app name for the URL, e.g. "Rincon-agent" -> settings/apps/rincon-agent
  _encoded_name=$(printf '%s' "$setup_app_name" | sed 's/ /+/g')
  _encoded_url=$(printf '%s' "$setup_app_homepage" | sed 's|:|%3A|g; s|/|%2F|g')
  reg_url="https://${host_display}/settings/apps/new?name=${_encoded_name}&url=${_encoded_url}&public=false&webhook_active=false&contents=write&issues=write&pull_requests=write&metadata=read"
  printf '\nLoad this URL in your web browser (name, homepage, permissions are pre-filled):\n\n'
  printf '  %s\n' "$reg_url"
  confirm "Loaded?"

  # --- Step 4: Submit the form ---
  printf '\nVerify these pre-filled values on the form:\n\n'
  printf '  App name:         %s\n' "$setup_app_name"
  printf '  Homepage URL:     %s\n' "$setup_app_homepage"
  printf '  Webhook Active:   false\n'
  printf '  Public:           false\n'
  printf '\n'
  printf '  Permissions (Repository):\n'
  printf '    Contents:       Read & Write\n'
  printf '    Issues:         Read & Write\n'
  printf '    Pull requests:  Read & Write\n'
  printf '    Metadata:       Read-only\n'
  printf '\n'
  printf 'Click "Create GitHub App".\n'
  printf 'If successful, you will land on a page showing: Client ID, App ID, Client secrets.\n'
  confirm "Success?"

  # --- Step 5: Client ID ---
  printf 'The Client ID is shown near the top of the registration success page (e.g. Iv1.abc123def456).\n'
  prompt setup_client_id "Client ID" "$_default_client_id"
  while [ -z "$setup_client_id" ]; do
    printf 'Client ID is required.\n'
    prompt setup_client_id "Client ID"
  done
  accum RINCON_GH_CLIENT_ID "$setup_client_id"

  # --- Step 6: Generate private key ---
  printf 'Scroll past "Client secrets" (not needed) to "Private keys" at the bottom.\n'
  printf 'Click "Generate a private key". A .pem file will download.\n'
  confirm "Downloaded?"
  printf 'Copy the SHA256 fingerprint shown for the new private key.\n'
  printf 'The entire line, starting with "SHA256:" and ending with "=".\n'
  prompt setup_pem_fingerprint "SHA256 fingerprint" "$_default_pem_fingerprint"
  # Strip leading/trailing whitespace
  setup_pem_fingerprint=$(printf '%s' "$setup_pem_fingerprint" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
  case "$setup_pem_fingerprint" in
    SHA256:*=) ;;
    *) printf 'ERROR: fingerprint must start with "SHA256:" and end with "="\n'; exit 1 ;;
  esac
  accum RINCON_GH_PEM_FINGERPRINT "$setup_pem_fingerprint"

  # --- Step 7: Install the app ---
  # Note: to manage installed apps from Settings, click "Integrations" > "Applications" in the left sidebar
  _slug=$(printf '%s' "$setup_app_name" | tr '[:upper:]' '[:lower:]' | tr ' ' '-')
  printf '\nInstall the app on your account:\n\n'
  printf '  https://%s/settings/apps/%s\n\n' "$host_display" "$_slug"
  printf 'Click "Install App" in the left sidebar.\n'
  printf 'Click "Install" next to your account.\n'
  printf 'Choose repository access (all or select repos).\n'
  confirm "Installed?"

  # --- Step 8: Installation ID ---
  printf 'The installation ID is not displayed in the UI.\n'
  printf 'Find it from the URL:\n'
  printf '  Settings > Integrations > Applications > click "Configure"\n'
  printf '  The browser URL will be: .../settings/installations/<ID>\n'
  printf '  That <ID> number is the installation ID.\n'
  prompt setup_installation_id "Installation ID" "$_default_installation_id"
  while [ -z "$setup_installation_id" ]; do
    printf 'Installation ID is required.\n'
    prompt setup_installation_id "Installation ID"
  done
  accum RINCON_GH_INSTALLATION_ID "$setup_installation_id"

  # --- Step 9: Place the .pem ---
  printf 'Move the downloaded .pem file to:\n\n'
  printf '  %s\n\n' "$pem_file_default"
  printf '  mv ~/Downloads/*.pem %s\n' "$pem_file_default"
  confirm "In place?"
  chmod 600 "$pem_file_default"

  # --- Step 10: Finalize ---
  chmod 600 "$appenv_file" "$pem_file_default"
  printf 'Config written to %s\n' "$appenv_file"
  printf 'done\n'
}

file_mode() {
  stat -c "%a" "$1" 2>/dev/null || stat -f "%Lp" "$1" 2>/dev/null || printf "unknown"
}

ensure_setup() {
  need_cmd chmod
  pem="$rincon_config_dir/rincon.pem"
  cfg="$appenv_file"
  hard_fail=0

  printf "ensure_setup forge=github\n\n"

  printf "config: %s\n" "$cfg"
  if [ ! -f "$cfg" ]; then
    printf "  not found -- launching setup_wizard\n\n"
    setup_wizard
    return
  fi
  printf "  found (mode=%s)\n\n" "$(file_mode "$cfg")"

  # Load config values for validation
  # shellcheck disable=SC1090
  . "$cfg"

  for key in RINCON_GH_CLIENT_ID RINCON_GH_INSTALLATION_ID; do
    eval "val=\${${key}:-}"
    if [ -z "$val" ]; then
      printf "ERROR: %s is empty\n" "$key"
      hard_fail=1
    else
      printf "ok:   %s\n" "$key"
    fi
  done

  if [ "$hard_fail" -ne 0 ]; then
    printf "\nEdit %s and rerun: bin/rincon ensure_setup\n" "$cfg"
    exit 1
  fi

  printf "\npem:    %s\n" "$pem"
  if [ -f "$pem" ]; then
    printf "  found (mode=%s)\n" "$(file_mode "$pem")"
  else
    printf "  ERROR: not found -- place it at %s\n" "$pem"
    exit 1
  fi

  chmod 600 "$cfg" "$pem"
  printf "\nok: forge=github ready\n"
}

start_over() {
  cfg="$appenv_file"
  pem="$rincon_config_dir/rincon.pem"

  if [ -f "$cfg" ] || [ -f "$pem" ]; then
    printf 'Existing state found:\n'
    [ -f "$cfg" ] && printf '  %s\n' "$cfg"
    [ -f "$pem" ] && printf '  %s\n' "$pem"
    confirm "Clear and start over?"
  fi

  tok="$rincon_config_dir/token"
  for f in "$cfg" "$pem" "$tok"; do
    if [ -f "$f" ]; then
      printf "rm %s\n" "$f"
      rm "$f"
    fi
  done
  setup_wizard
}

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
  if [ "${RINCON_DRY_RUN:-0}" = 1 ]; then
    return 0
  fi
  ensure_token
  gh auth status >/dev/null 2>&1 || fatal_error FATAL_ERROR_UNAVAILABLE "gh_auth"
}

status_base() {
  adapter_path=$0
  repo_present=false
  [ -n "${RINCON_REPO:-}" ] && repo_present=true
  jq -n \
    --arg forge "${RINCON_FORGE:-}" \
    --arg host "${RINCON_HOST:-}" \
    --arg cli "${RINCON_CLI:-}" \
    --arg artifact "${RINCON_ARTIFACT:-}" \
    --arg action "${RINCON_ACTION:-}" \
    --arg repo "${RINCON_REPO:-}" \
    --arg repo_selector "$(repo_selector 2>/dev/null || true)" \
    --arg adapter "$adapter_path" \
    --arg label "${RINCON_LABEL:-}" \
    --arg marker "$(marker_text)" \
    --argjson repo_present "$repo_present" \
    '{forge:$forge, host:$host, cli:$cli, artifact:$artifact, action:$action, repo:$repo, repo_selector:$repo_selector, adapter:$adapter, label:$label, marker:$marker, repo_present:$repo_present}'
}

status_tools() {
  gh_path=$(cmd_path gh)
  jq_path=$(cmd_path jq)
  git_path=$(cmd_path git)

  gh_status=$(run_capture gh_version gh --version)
  jq_status=$(run_capture jq_version jq --version)
  if [ -n "$git_path" ]; then
    git_status=$(run_capture git_version git --version)
  else
    git_status=127
  fi

  jq -n \
    --arg gh_path "$gh_path" \
    --arg jq_path "$jq_path" \
    --arg git_path "$git_path" \
    --arg gh_version "$(read_capture_out gh_version | head -n1)" \
    --arg jq_version "$(read_capture_out jq_version | head -n1)" \
    --arg git_version "$(read_capture_out git_version | head -n1)" \
    --arg gh_err "$(read_capture_err gh_version)" \
    --arg jq_err "$(read_capture_err jq_version)" \
    --arg git_err "$(read_capture_err git_version)" \
    --argjson gh_found "$( [ -n "$gh_path" ] && printf true || printf false )" \
    --argjson jq_found "$( [ -n "$jq_path" ] && printf true || printf false )" \
    --argjson git_found "$( [ -n "$git_path" ] && printf true || printf false )" \
    --argjson gh_status "$gh_status" \
    --argjson jq_status "$jq_status" \
    --argjson git_status "$git_status" \
    '{
      gh:{found:$gh_found, path:$gh_path, status:$gh_status, version:$gh_version, stderr:$gh_err},
      jq:{found:$jq_found, path:$jq_path, status:$jq_status, version:$jq_version, stderr:$jq_err},
      git:{found:$git_found, path:$git_path, status:$git_status, version:$git_version, stderr:$git_err}
    }'
}

check_auth() {
  gh_path=$(cmd_path gh)
  if [ -z "$gh_path" ]; then
    jq -n --arg host "${RINCON_HOST:-}" '{host:$host, ok:false, status:127, error:"gh not found"}'
    return 0
  fi

  ensure_token 2>/dev/null || true
  status=$(run_capture gh_auth gh auth status --hostname "${RINCON_HOST:-github.com}")
  output=$(read_capture_out gh_auth)
  error=$(read_capture_err gh_auth)
  merged=$output
  [ -n "$error" ] && merged=$error

  # Single awk pass extracts account + active/token_valid flags from gh auth status.
  # Output format: account<TAB>active<TAB>token_valid
  parsed=$(printf '%s\n' "$merged" | awk '
    BEGIN { active="false"; valid="true" }
    !account && match($0, /account [^ ]+/) {
      account=substr($0, RSTART+8, RLENGTH-8)
    }
    /Active account: true/             { active="true" }
    tolower($0) ~ /token .* invalid|failed to log in/ { valid="false" }
    END { printf "%s\t%s\t%s\n", account, active, valid }
  ')
  account=${parsed%%	*}
  rest=${parsed#*	}
  active=${rest%%	*}
  token_valid=${rest#*	}

  jq -n \
    --arg host "${RINCON_HOST:-}" \
    --arg account "$account" \
    --arg output "$output" \
    --arg error "$error" \
    --argjson status "$status" \
    --argjson ok "$( [ "$status" -eq 0 ] && printf true || printf false )" \
    --argjson active "$active" \
    --argjson token_valid "$token_valid" \
    '{host:$host, ok:$ok, status:$status, active:$active, token_valid:$token_valid, account:$account, stdout:$output, stderr:$error}'
}

check_git() {
  git_path=$(cmd_path git)
  if [ -z "$git_path" ]; then
    jq -n '{found:false, status:127, error:"git not found"}'
    return 0
  fi

  inside_status=$(run_capture git_inside git rev-parse --is-inside-work-tree)
  inside=$(read_capture_out git_inside | head -n1)
  branch_status=$(run_capture git_branch git branch --show-current)
  origin_status=$(run_capture git_origin git remote get-url origin)

  jq -n \
    --arg inside "$inside" \
    --arg branch "$(read_capture_out git_branch | head -n1)" \
    --arg origin "$(read_capture_out git_origin | head -n1)" \
    --arg inside_err "$(read_capture_err git_inside)" \
    --arg branch_err "$(read_capture_err git_branch)" \
    --arg origin_err "$(read_capture_err git_origin)" \
    --argjson found true \
    --argjson inside_status "$inside_status" \
    --argjson branch_status "$branch_status" \
    --argjson origin_status "$origin_status" \
    --argjson inside_work_tree "$( [ "$inside_status" -eq 0 ] && [ "$inside" = true ] && printf true || printf false )" \
    '{found:$found, inside_work_tree:$inside_work_tree, inside_status:$inside_status, branch_status:$branch_status, origin_status:$origin_status, branch:$branch, origin:$origin, stderr:{inside:$inside_err, branch:$branch_err, origin:$origin_err}}'
}

check_repo() {
  repo_present=false
  [ -n "${RINCON_REPO:-}" ] && repo_present=true
  if [ "$repo_present" != true ]; then
    jq -n '{repo_present:false, ok:false, error:"repo not provided"}'
    return 0
  fi

  if [ -z "$(cmd_path gh)" ]; then
    jq -n --arg repo "$RINCON_REPO" '{repo_present:true, repo:$repo, ok:false, status:127, error:"gh not found"}'
    return 0
  fi

  repo_arg=$(repo_selector)
  status=$(run_capture gh_repo gh repo view "$repo_arg" --json nameWithOwner,viewerPermission,isPrivate,defaultBranchRef,url)
  raw=$(read_capture_out gh_repo)
  err=$(read_capture_err gh_repo)
  if [ "$status" -eq 0 ]; then
    jq -n \
      --argjson repo_json "$raw" \
      --arg repo_selector "$repo_arg" \
      '{repo_present:true, ok:true, repo_selector:$repo_selector, repo:$repo_json}'
  else
    jq -n \
      --arg repo_selector "$repo_arg" \
      --arg error "$err" \
      --arg output "$raw" \
      --argjson status "$status" \
      '{repo_present:true, ok:false, status:$status, repo_selector:$repo_selector, stdout:$output, stderr:$error}'
  fi
}

check_label() {
  repo_present=false
  [ -n "${RINCON_REPO:-}" ] && repo_present=true
  if [ "$repo_present" != true ]; then
    jq -n --arg label "${RINCON_LABEL:-}" '{repo_present:false, label:$label, ok:false, error:"repo not provided"}'
    return 0
  fi

  if [ -z "${RINCON_LABEL:-}" ]; then
    jq -n '{repo_present:true, configured:false, ok:false, error:"label not configured"}'
    return 0
  fi

  repo_arg=$(repo_selector)
  status=$(run_capture gh_label gh label list --repo "$repo_arg" --search "${RINCON_LABEL}" --json name,color,description,url)
  raw=$(read_capture_out gh_label)
  [ -n "$raw" ] || raw='[]'
  err=$(read_capture_err gh_label)
  if [ "$status" -eq 0 ]; then
    jq -n \
      --arg label "${RINCON_LABEL:-}" \
      --argjson labels "$raw" \
      '{repo_present:true, configured:true, ok:true, label:$label, exists:(($labels | map(.name) | index($label)) != null), labels:$labels}'
  else
    jq -n \
      --arg label "${RINCON_LABEL:-}" \
      --arg error "$err" \
      --arg output "$raw" \
      --argjson status "$status" \
      '{repo_present:true, configured:true, ok:false, label:$label, status:$status, stdout:$output, stderr:$error}'
  fi
}

check_all() {
  jq -n \
    --argjson base "$(status_base)" \
    --argjson tools "$(status_tools)" \
    --argjson auth "$(check_auth)" \
    --argjson git "$(check_git)" \
    --argjson repo "$(check_repo)" \
    --argjson label "$(check_label)" \
    '{
      base:$base,
      tools:$tools,
      auth:$auth,
      git:$git,
      repo:$repo,
      label:$label
    }'
}

do_list_repos() {
  # Repos accessible to this installation, per the repo selection chosen during app install
  gh api /installation/repositories --jq '.repositories[] | .full_name'
}

do_list_open() {
  require_repo
  subcmd=$(artifact_subcommand)
  fields=$(artifact_json_fields | paste -sd, -)
  repo_arg=$(repo_selector)
  if [ -n "${RINCON_LABEL:-}" ]; then
    gh "$subcmd" list \
      --repo "$repo_arg" \
      --state "$RINCON_STATE" \
      --limit "$RINCON_LIMIT" \
      --label "$RINCON_LABEL" \
      --json "$fields"
  else
    gh "$subcmd" list \
      --repo "$repo_arg" \
      --state "$RINCON_STATE" \
      --limit "$RINCON_LIMIT" \
      --json "$fields"
  fi
}

do_create_pull_request() {
  require_repo
  [ -n "${RINCON_TITLE:-}" ] || fatal_error FATAL_ERROR_MISSING "title"
  [ -n "${RINCON_BODY:-}" ] || fatal_error FATAL_ERROR_MISSING "body"
  [ -n "${RINCON_HEAD_BRANCH:-}" ] || fatal_error FATAL_ERROR_MISSING "head_branch"
  effective_body=$(body_with_marker)
  repo_arg=$(repo_selector)

  if [ "${RINCON_DRY_RUN:-0}" = 1 ]; then
    jq -n \
      --arg repo "$RINCON_REPO" \
      --arg host "${RINCON_HOST:-}" \
      --arg cli "${RINCON_CLI:-}" \
      --arg base "$RINCON_BASE_BRANCH" \
      --arg head "$RINCON_HEAD_BRANCH" \
      --arg title "$RINCON_TITLE" \
      --arg body "$effective_body" \
      --arg label "${RINCON_LABEL:-}" \
      '{forge:"github", host:$host, cli:$cli, artifact:"pull_request", action:"create", dry_run:true, repo:$repo, base_branch:$base, head_branch:$head, title:$title, body:$body, label:$label}'
    return 0
  fi

  if [ -n "${RINCON_LABEL:-}" ]; then
    gh pr create \
      --repo "$repo_arg" \
      --base "$RINCON_BASE_BRANCH" \
      --head "$RINCON_HEAD_BRANCH" \
      --title "$RINCON_TITLE" \
      --body "$effective_body" \
      --label "$RINCON_LABEL"
  else
    gh pr create \
      --repo "$repo_arg" \
      --base "$RINCON_BASE_BRANCH" \
      --head "$RINCON_HEAD_BRANCH" \
      --title "$RINCON_TITLE" \
      --body "$effective_body"
  fi
}

do_create_issue() {
  require_repo
  [ -n "${RINCON_TITLE:-}" ] || fatal_error FATAL_ERROR_MISSING "title"
  [ -n "${RINCON_BODY:-}" ] || fatal_error FATAL_ERROR_MISSING "body"
  effective_body=$(body_with_marker)
  repo_arg=$(repo_selector)

  if [ "${RINCON_DRY_RUN:-0}" = 1 ]; then
    jq -n \
      --arg repo "$RINCON_REPO" \
      --arg host "${RINCON_HOST:-}" \
      --arg cli "${RINCON_CLI:-}" \
      --arg title "$RINCON_TITLE" \
      --arg body "$effective_body" \
      --arg label "${RINCON_LABEL:-}" \
      '{forge:"github", host:$host, cli:$cli, artifact:"issue", action:"create", dry_run:true, repo:$repo, title:$title, body:$body, label:$label}'
    return 0
  fi

  if [ -n "${RINCON_LABEL:-}" ]; then
    gh issue create \
      --repo "$repo_arg" \
      --title "$RINCON_TITLE" \
      --body "$effective_body" \
      --label "$RINCON_LABEL"
  else
    gh issue create \
      --repo "$repo_arg" \
      --title "$RINCON_TITLE" \
      --body "$effective_body"
  fi
}

do_comment() {
  require_repo
  [ -n "${RINCON_NUMBER:-}" ] || fatal_error FATAL_ERROR_MISSING "number"
  [ -n "${RINCON_COMMENT_BODY:-}" ] || fatal_error FATAL_ERROR_MISSING "comment_body"
  subcmd=$(artifact_subcommand)
  repo_arg=$(repo_selector)

  if [ "${RINCON_DRY_RUN:-0}" = 1 ]; then
    jq -n \
      --arg repo "$RINCON_REPO" \
      --arg host "${RINCON_HOST:-}" \
      --arg cli "${RINCON_CLI:-}" \
      --arg artifact "$RINCON_ARTIFACT" \
      --arg number "$RINCON_NUMBER" \
      --arg body "$RINCON_COMMENT_BODY" \
      '{forge:"github", host:$host, cli:$cli, artifact:$artifact, action:"comment", dry_run:true, repo:$repo, number:$number, body:$body}'
    return 0
  fi

  gh "$subcmd" comment "$RINCON_NUMBER" \
    --repo "$repo_arg" \
    --body "$RINCON_COMMENT_BODY"
}

case ${RINCON_ACTION:-} in
  start_over) start_over ;;
  setup_wizard) setup_wizard ;;
  ensure_setup) ensure_setup ;;
  mint_token) mint_token ;;
  verify) verify ;;
  status) status_base ;;
  status_tools) status_tools ;;
  check_auth) check_auth ;;
  check_git) check_git ;;
  check_repo) check_repo ;;
  check_label) check_label ;;
  check_all) check_all ;;
  list_repos) verify; do_list_repos ;;
  list_open) verify; do_list_open ;;
  create)
    verify
    case ${RINCON_ARTIFACT:-} in
      pull_request) do_create_pull_request ;;
      issue) do_create_issue ;;
      *) fatal_error FATAL_ERROR_UNSUPPORTED "artifact=$RINCON_ARTIFACT" ;;
    esac
    ;;
  comment)
    verify
    do_comment
    ;;
  *)
    fatal_error FATAL_ERROR_UNSUPPORTED "action=${RINCON_ACTION:-}"
    ;;
esac
