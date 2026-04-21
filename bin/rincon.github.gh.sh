#!/bin/sh
# GitHub adapter via gh CLI

set -eu

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT INT TERM
home_dir=${HOME:-}
xdg_config_home=${XDG_CONFIG_HOME:-${home_dir}/.config}
rincon_config_dir=${xdg_config_home}/rincon
appenv_file=${RINCON_ENV_FILE:-${rincon_config_dir}/github-app.env}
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
  # github-app.env is declared as envfile format=shell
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

github_app() {
  host_display=${RINCON_HOST:-github.com}
  reg_url="https://${host_display}/settings/apps/new"
  printf '%s\n' \
    "Rincon GitHub App Setup" \
    "" \
    "  1. Register:  Create a GitHub App under your account -- produces an App ID and a private key (.pem)." \
    "                ${reg_url}" \
    "  2. Install:   Install the registered app on your account -- grants per-repo access and produces an installation ID." \
    "                https://${host_display}/settings/apps" \
    "  3. Save:      Write the App ID, installation ID, and .pem path to local config files under ${rincon_config_dir}" \
    "" \
    "---" \
    "" \
    "Registering a GitHub App creates the app definition: a named identity" \
    "that belongs to your account and carries a set of permissions. GitHub" \
    "assigns it an App ID, a stable numeric identifier. You also generate a" \
    "private key (.pem) here -- this is the long-lived secret Rincon uses to" \
    "sign JWTs at runtime. Guard it like an SSH key. It never expires until" \
    "you rotate it." \
    "" \
    "Installing the app is a separate step. Installation is what actually" \
    "grants the app access to resources: you pick an account (personal or org)" \
    "and choose which repos are in scope. GitHub assigns an installation ID to" \
    "each install. Rincon uses the installation ID to mint short-lived tokens" \
    "(valid 1 hour) at runtime. You can install on multiple accounts" \
    "independently; each gets its own installation ID." \
    "" \
    "Saving local config means placing two files under ${rincon_config_dir}:" \
    "the .pem file and an env file with the App ID, .pem path, and" \
    "installation ID. Run bin/rincon ensure_github_app to validate both files." \
    "After that, bin/rincon mint_token exchanges the .pem for a live token" \
    "and everything else follows." \
    "" \
    "---" \
    "" \
    "Step 1: Register" \
    "  - Navigate to: ${reg_url}" \
    "  - Name the app (e.g. rincon-<yourusername>). Homepage URL can be anything." \
    "  - Uncheck 'Active' under Webhooks -- Rincon does not use them." \
    "  - Set permissions:" \
    "      Issues:        Read & Write" \
    "      Pull requests: Read & Write" \
    "      Metadata:      Read-only  (required by GitHub)" \
    "  - 'Where can this GitHub App be installed?' -> 'Only on this account' is fine for personal use." \
    "  - Click 'Create GitHub App'. Record the App ID shown at the top of the settings page." \
    "  - Scroll to 'Private keys', click 'Generate a private key'. A .pem file will download." \
    "  - Skip this step if you already have a suitable registered Rincon app." \
    "" \
    "Step 2: Install" \
    "  - On the app settings page, click 'Install App' in the left sidebar." \
    "  - Click 'Install' next to your personal account or target organization." \
    "  - Choose 'All repositories' or select specific repos (e.g. just the target repo)." \
    "  - After install, note the installation ID from the URL: .../installations/<ID>." \
    "  - Or resolve it later: gh api /repos/OWNER/REPO/installation | jq .id" \
    "" \
    "Step 3: Save" \
    "  - Move the downloaded .pem to: ${rincon_config_dir}/github-app.pem" \
    "  - Set permissions: chmod 600 ${rincon_config_dir}/github-app.pem" \
    "  - Write ${appenv_file} (mode 600):" \
    "      RINCON_GH_APP_ID=<your App ID>" \
    "      RINCON_GH_APP_PEM_FILE=${rincon_config_dir}/github-app.pem" \
    "      RINCON_GH_INSTALLATION_ID=<your installation ID>  # optional but preferred" \
    "  - Validate: bin/rincon ensure_github_app" \
    "" \
    "After setup:" \
    "  bin/rincon mint_token repo=OWNER/REPO              # print a fresh installation token" \
    "  bin/rincon check_all forge=github artifact=issue repo=OWNER/REPO  # full preflight"
}

ensure_github_app() {
  need_cmd chmod
  pem="$rincon_config_dir/github-app.pem"
  appenv="$appenv_file"
  missing=0
  hard_fail=0
  warn=0

  matcher_cmd=$(cmd_path rg)
  [ -n "$matcher_cmd" ] || matcher_cmd=$(cmd_path grep)
  [ -n "$matcher_cmd" ] || fatal_error FATAL_ERROR_UNAVAILABLE "neither rg nor grep is available for metadata checks"

  mode() {
    stat -c "%a" "$1" 2>/dev/null || stat -f "%Lp" "$1" 2>/dev/null || printf "unknown"
  }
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
    printf "Create both files, then rerun: bin/rincon ensure_github_app\n"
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
  github_app) github_app ;;
  ensure_github_app) ensure_github_app ;;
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
