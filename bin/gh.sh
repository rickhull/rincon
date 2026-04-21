#!/bin/sh
# GitHub adapter via gh CLI

set -eu

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT INT TERM
home_dir=${HOME:-}
xdg_config_home=${XDG_CONFIG_HOME:-${home_dir}/.config}
rincon_config_dir=${xdg_config_home}/rincon
appenv_file=${RINCON_ENV_FILE:-${rincon_config_dir}/rincon.config}
pem_file_default=${rincon_config_dir}/github-app.pem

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
  [ -n "${RINCON_GH_APP_ID:-}" ] || fatal_error FATAL_ERROR_MISSING "RINCON_GH_APP_ID"
  pem_file=${RINCON_GH_APP_PEM_FILE:-$pem_file_default}
  [ -r "$pem_file" ] || fatal_error FATAL_ERROR_MISSING "readable pem file ($pem_file)"

  now=$(date +%s)
  iat=$((now - 60))
  exp=$((now + 540))
  header=$(printf '%s' '{"alg":"RS256","typ":"JWT"}' | b64url)
  payload=$(printf '{"iat":%s,"exp":%s,"iss":"%s"}' "$iat" "$exp" "$RINCON_GH_APP_ID" | b64url)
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

setup() {
  host_display=${RINCON_HOST:-github.com}

  # Load defaults from example.config if present (never writes it, never uses REQUIRED)
  repo_root=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
  example_cfg="${repo_root}/example.config"
  _default_app_name="Rincon-agent"
  _default_app_homepage="https://github.com/rickhull/rincon"
  if [ -f "$example_cfg" ]; then
    _v=$(grep "^RINCON_GH_APP_NAME=" "$example_cfg" | cut -d= -f2-)
    [ -n "$_v" ] && _default_app_name="$_v"
    _v=$(grep "^RINCON_GH_APP_HOMEPAGE=" "$example_cfg" | cut -d= -f2-)
    [ -n "$_v" ] && _default_app_homepage="$_v"
  fi

  printf '\n=== Rincon GitHub App Setup ===\n\n'
  printf 'This wizard will guide you through three steps:\n'
  printf '  1. Register a GitHub App (produces an App ID and a .pem key)\n'
  printf '  2. Install that app on your account (produces an Installation ID)\n'
  printf '  3. Save credentials to %s\n' "$rincon_config_dir"
  printf '\n'

  # --- Step 1: App name ---
  prompt setup_app_name "App name" "$_default_app_name"

  # --- Step 2: Homepage URL ---
  prompt setup_app_homepage "Homepage URL" "$_default_app_homepage"

  # --- Step 3: Load registration URL ---
  _encoded_name=$(printf '%s' "$setup_app_name" | sed 's/ /+/g')
  _encoded_url=$(printf '%s' "$setup_app_homepage" | sed 's|:|%3A|g; s|/|%2F|g')
  reg_url="https://${host_display}/settings/apps/new?name=${_encoded_name}&url=${_encoded_url}&public=false&webhook_active=false&contents=write&issues=write&pull_requests=write&metadata=read"
  printf '\nLoad this URL in your web browser (name, homepage, permissions are pre-filled):\n\n'
  printf '  %s\n\n' "$reg_url"
  prompt _pause "press enter once the page has loaded"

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
  printf 'On success you will land on a page showing: App ID, Client ID, Client secrets.\n'
  prompt _pause "press enter when the app is created"

  # --- Step 5: App ID ---
  printf '\nThe App ID is shown near the top of the registration success page (a small integer).\n\n'
  prompt setup_app_id "App ID"
  while [ -z "$setup_app_id" ]; do
    printf 'App ID is required.\n'
    prompt setup_app_id "App ID"
  done

  printf '\n'
  printf '  App name:    %s\n' "$setup_app_name"
  printf '  Homepage:    %s\n' "$setup_app_homepage"
  printf '  App ID:      %s\n' "$setup_app_id"
  printf '\n'

  # --- Step 6: Generate private key ---
  printf 'Scroll to "Private keys" -> "Generate a private key".\n'
  printf 'A .pem file will download -- guard it like an SSH private key.\n'
  prompt _pause "press enter when the .pem file is downloaded"

  # --- Step 7: Install the app ---
  printf '\nNow install the app on your account:\n\n'
  printf '  https://%s/settings/apps\n\n' "$host_display"
  printf 'Click your app -> "Install App" in the left sidebar.\n'
  printf 'Click "Install" next to your account or target org.\n'
  printf 'Choose "All repositories" or select specific repos.\n'
  prompt _pause "press enter when the app is installed"

  # --- Step 8: Installation ID ---
  printf '\nThe installation ID is in the URL after installing:\n'
  printf '  .../installations/<ID>\n\n'
  prompt setup_installation_id "Installation ID"
  while [ -z "$setup_installation_id" ]; do
    printf 'Installation ID is required.\n'
    prompt setup_installation_id "Installation ID"
  done

  printf '\n'
  printf '  App name:         %s\n' "$setup_app_name"
  printf '  Homepage:         %s\n' "$setup_app_homepage"
  printf '  App ID:           %s\n' "$setup_app_id"
  printf '  Installation ID:  %s\n' "$setup_installation_id"
  printf '\n'

  # --- Step 9: Place the .pem ---
  printf 'Move the downloaded .pem file to:\n\n'
  printf '  %s\n\n' "$pem_file_default"
  printf '  mv ~/Downloads/*.pem %s\n' "$pem_file_default"
  prompt _pause "press enter when the .pem is in place"

  # --- Step 10: Write config ---
  printf '\nWriting %s ...\n' "$appenv_file"
  mkdir -p "$rincon_config_dir"
  cat > "$appenv_file" <<EOF
# rincon.config — written by bin/rincon setup
# format: envfile format=shell
RINCON_GH_APP_NAME=${setup_app_name}
RINCON_GH_APP_HOMEPAGE=${setup_app_homepage}
RINCON_GH_APP_ID=${setup_app_id}
RINCON_GH_INSTALLATION_ID=${setup_installation_id}
EOF
  chmod 600 "$appenv_file"
  printf 'done\n\n'

  printf 'Running ensure_setup to validate...\n\n'
  ensure_setup
}

ensure_setup() {
  need_cmd chmod
  pem="$rincon_config_dir/github-app.pem"
  cfg="$appenv_file"
  hard_fail=0

  matcher_cmd=$(cmd_path rg)
  [ -n "$matcher_cmd" ] || matcher_cmd=$(cmd_path grep)
  [ -n "$matcher_cmd" ] || fatal_error FATAL_ERROR_UNAVAILABLE "neither rg nor grep is available for key checks"

  mode() {
    stat -c "%a" "$1" 2>/dev/null || stat -f "%Lp" "$1" 2>/dev/null || printf "unknown"
  }
  has_sentinel() {
    "$matcher_cmd" -q "^[[:space:]]*${1}=REQUIRED" "$cfg"
  }
  has_key() {
    "$matcher_cmd" -q "^[[:space:]]*${1}=" "$cfg"
  }

  printf "ensure_setup forge=github\n\n"

  printf "config: %s\n" "$cfg"
  if [ ! -f "$cfg" ]; then
    printf "  not found\n\n"
    printf "To create it, either:\n"
    printf "  cp example.config %s\n" "$cfg"
    printf "  (then edit %s)\n" "$cfg"
    printf "or:\n"
    printf "  bin/rincon setup forge=github cli=gh  (guided prompts)\n"
    exit 1
  fi
  printf "  found (mode=%s)\n\n" "$(mode "$cfg")"

  for key in RINCON_GH_APP_ID RINCON_GH_INSTALLATION_ID; do
    if has_sentinel "$key"; then
      printf "ERROR: %s is still set to REQUIRED\n" "$key"
      hard_fail=1
    elif has_key "$key"; then
      printf "ok:   %s\n" "$key"
    else
      printf "ERROR: %s is missing\n" "$key"
      hard_fail=1
    fi
  done

  if [ "$hard_fail" -ne 0 ]; then
    printf "\nEdit %s and rerun: bin/rincon ensure_setup\n" "$cfg"
    exit 1
  fi

  printf "\npem:    %s\n" "$pem"
  if [ -f "$pem" ]; then
    printf "  found (mode=%s)\n" "$(mode "$pem")"
  else
    printf "  ERROR: not found -- place it at %s\n" "$pem"
    exit 1
  fi

  chmod 600 "$cfg" "$pem"
  printf "\nok: forge=github ready\n"
}

mint_token() {
  need_cmd openssl
  need_cmd curl
  need_cmd jq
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
  [ -n "$token" ] || fatal_error FATAL_ERROR_BAD_RESPONSE "token missing from GitHub response"
  printf '%s\n' "$token"
}

# ---- Operation-time actions ----

verify() {
  need_cmd gh
  need_cmd jq
  if [ "${RINCON_DRY_RUN:-0}" = 1 ]; then
    return 0
  fi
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

  status=$(run_capture gh_auth gh auth status --hostname "${RINCON_HOST:-github.com}")
  output=$(read_capture_out gh_auth)
  error=$(read_capture_err gh_auth)
  merged=$output
  [ -n "$error" ] && merged=$error
  account=$(printf '%s\n' "$merged" | sed -n 's/.*account \([^ ]*\).*/\1/p' | head -n1)
  active=false
  printf '%s\n' "$merged" | grep -Eq 'Active account: true' && active=true || true
  token_valid=true
  printf '%s\n' "$merged" | grep -Eiq 'token .* invalid|Failed to log in' && token_valid=false || true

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
  setup) setup ;;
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
