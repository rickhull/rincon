# lib/adapter/github.sh — GitHub adapter via gh CLI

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

dry_run_pr() {
  jq -n \
    --arg forge "$RINCON_FORGE" --arg host "${RINCON_HOST:-}" \
    --arg cli "${RINCON_CLI:-}" --arg repo "$RINCON_REPO" \
    --arg base "$RINCON_BASE_BRANCH" --arg head "$RINCON_HEAD_BRANCH" \
    --arg title "$RINCON_TITLE" --arg body "$1" \
    --arg label "${RINCON_LABEL:-}" \
    '{forge:$forge, host:$host, cli:$cli, artifact:"pull_request",
      action:"create", dry_run:true,
      repo:$repo, base_branch:$base, head_branch:$head,
      title:$title, body:$body, label:$label}'
}

dry_run_issue() {
  jq -n \
    --arg forge "$RINCON_FORGE" --arg host "${RINCON_HOST:-}" \
    --arg cli "${RINCON_CLI:-}" --arg repo "$RINCON_REPO" \
    --arg title "$RINCON_TITLE" --arg body "$1" \
    --arg label "${RINCON_LABEL:-}" \
    '{forge:$forge, host:$host, cli:$cli, artifact:"issue",
      action:"create", dry_run:true,
      repo:$repo, title:$title, body:$body, label:$label}'
}

dry_run_comment() {
  jq -n \
    --arg forge "$RINCON_FORGE" --arg host "${RINCON_HOST:-}" \
    --arg cli "${RINCON_CLI:-}" --arg artifact "$RINCON_ARTIFACT" \
    --arg repo "$RINCON_REPO" --arg number "$RINCON_NUMBER" \
    --arg body "$RINCON_COMMENT_BODY" \
    '{forge:$forge, host:$host, cli:$cli, artifact:$artifact,
      action:"comment", dry_run:true,
      repo:$repo, number:$number, body:$body}'
}

do_create_pull_request() {
  require_repo
  [ -n "${RINCON_TITLE:-}" ] || fatal_error FATAL_ERROR_MISSING "title"
  [ -n "${RINCON_BODY:-}" ] || fatal_error FATAL_ERROR_MISSING "body"
  [ -n "${RINCON_HEAD_BRANCH:-}" ] || fatal_error FATAL_ERROR_MISSING "head_branch"
  effective_body=$(body_with_marker)
  repo_arg=$(repo_selector)
  [ "${RINCON_DRY_RUN:-0}" = 1 ] && { dry_run_pr "$effective_body"; return 0; }

  gh pr create \
    --repo "$repo_arg" \
    --base "$RINCON_BASE_BRANCH" \
    --head "$RINCON_HEAD_BRANCH" \
    --title "$RINCON_TITLE" \
    --body "$effective_body" \
    ${RINCON_LABEL:+--label "$RINCON_LABEL"}
}

do_create_issue() {
  require_repo
  [ -n "${RINCON_TITLE:-}" ] || fatal_error FATAL_ERROR_MISSING "title"
  [ -n "${RINCON_BODY:-}" ] || fatal_error FATAL_ERROR_MISSING "body"
  effective_body=$(body_with_marker)
  repo_arg=$(repo_selector)
  [ "${RINCON_DRY_RUN:-0}" = 1 ] && { dry_run_issue "$effective_body"; return 0; }

  gh issue create \
    --repo "$repo_arg" \
    --title "$RINCON_TITLE" \
    --body "$effective_body" \
    ${RINCON_LABEL:+--label "$RINCON_LABEL"}
}

do_comment() {
  require_repo
  [ -n "${RINCON_NUMBER:-}" ] || fatal_error FATAL_ERROR_MISSING "number"
  [ -n "${RINCON_COMMENT_BODY:-}" ] || fatal_error FATAL_ERROR_MISSING "comment_body"
  subcmd=$(artifact_subcommand)
  repo_arg=$(repo_selector)
  [ "${RINCON_DRY_RUN:-0}" = 1 ] && { dry_run_comment; return 0; }

  gh "$subcmd" comment "$RINCON_NUMBER" \
    --repo "$repo_arg" \
    --body "$RINCON_COMMENT_BODY"
}

adapter_dispatch() {
  _action="${1:-${RINCON_ACTION:-}}"
  case "$_action" in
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
      fatal_error FATAL_ERROR_UNSUPPORTED "action=$_action"
      ;;
  esac
}
