# lib/cli.sh — argv parsing, variable defaults, usage text

forge=${RINCON_FORGE:-}
host=${RINCON_HOST:-}
cli=${RINCON_CLI:-}
artifact=${RINCON_ARTIFACT:-pull_request}
action=
repo=${RINCON_REPO:-}
title=${RINCON_TITLE:-}
body=${RINCON_BODY:-}
comment_body=${RINCON_COMMENT_BODY:-}
base_branch=${RINCON_BASE_BRANCH:-main}
head_branch=${RINCON_HEAD_BRANCH:-}
state=${RINCON_STATE:-open}
limit=${RINCON_LIMIT:-20}
id=${RINCON_ID:-}
dry_run=${RINCON_DRY_RUN:-0}
label=${RINCON_LABEL:-rincon}
marker=${RINCON_MARKER:-}
add=${RINCON_ADD:-}
remove=${RINCON_REMOVE:-}

# Harness parameters
task=${RINCON_RUN_TASK:-task_cwd_list.txt}
model=${RINCON_RUN_MODEL:-claude-sonnet}
mode=${RINCON_RUN_MODE:-dev}
harness=${RINCON_RUN_HARNESS:-aider}
timeout_sec=${RINCON_RUN_TIMEOUT:-900}
work_item_id=${RINCON_RUN_WORK_ITEM_ID:-}
repo_path=${RINCON_RUN_REPO_PATH:-}
outcome_dir=${RINCON_OUTCOME_DIR:-.rincon/outcomes}

print_usage() {
  cat <<EOF
usage: rincon <action> [key=value ...]
       rincon <domain> <subcommand> [key=value ...]

quick start:
  rincon tools
  rincon diagnostics
  rincon verify adapter host=github.com

namespaced commands:
  auth setup                       setup_wizard
  auth ensure                      ensure_setup
  auth token                       mint_token
  auth verify                      verify (route selector required)
  auth start_over                  start_over
  verify adapter                   verify (route selector required)
  verify auth                      verify_auth
  verify git                       verify_git
  verify repo                      verify_repo
  verify label                     verify_label
  verify all                       verify_all
  run ...                          run a bounded agent task
  run check                        probe the agent harness backend

flat actions:
  no-arg local checks:
    tools                           # required args: none
    diagnostics                     # required args: none

  app registration and installation:
    start_over                      # required args: none
    setup_wizard                    # required args: none
    ensure_setup                    # required args: none
    mint_token                      # required args: none (repo=... required if installation id is not configured)
    verify                          # required args: route selector (forge=... or host=... or cli=...)
    shell                           # required args: route selector (mints token, spawns subshell with GH_TOKEN)

  operations:
    list_repos                      # required args: route selector (repos accessible to this app installation)
    list                            # required args: route selector + repo=...
    create                          # required args: route selector + repo=... + title=... + body=...
                                    # pull_request also requires: head_branch=...
    comment                         # required args: route selector + repo=... + id=... + comment_body=...
    read                            # required args: route selector + repo=... + id=...
    update                          # required args: route selector + repo=... + id=... (+ title=... and/or body=...)
    label                           # required args: route selector + repo=... + id=... (+ add=... and/or remove=...)
    close                           # required args: route selector + repo=... + id=...
    reopen                          # required args: route selector + repo=... + id=...
    select                          # required args: route selector + repo=... (+ label=..., state=...)

  verification:
    verify_auth                     # required args: route selector
    verify_git                      # required args: route selector
    verify_repo                     # required args: route selector (+ repo=... for meaningful result)
    verify_label                    # required args: route selector (+ repo=... for meaningful result)
    verify_all                      # required args: route selector (+ repo=... for full checks)

  harness actions:
    run                             # run a bounded agent task
    run check                       # probe the agent harness backend

  harness key=value parameters (RINCON_RUN_* env vars set defaults):
    repo=OWNER/REPO     required for run
    task=FILE           task prompt file  (default: task_cwd_list.txt)
    model=NAME          model to use      (default: claude-sonnet)
    mode=NAME           execution mode    (default: dev)
                            dev      — no restrictions, edit freely
                            run      — workspace-write + forge domains only
                            research — workspace-write + forge + web domains
    harness=NAME        agent harness     (default: aider)
    timeout=SECONDS     hard timeout      (default: 900)
    work_item_id=ID     optional work item identifier
    repo_path=PATH      local repo path   (default: current directory)
EOF
}

parse_args() {
  while [ $# -gt 0 ]; do
    case $1 in
      forge=*) forge=${1#forge=} ;;
      host=*) host=${1#host=} ;;
      cli=*) cli=${1#cli=} ;;
      artifact=*) artifact=${1#artifact=} ;;
      repo=*) repo=${1#repo=} ;;
      title=*) title=${1#title=} ;;
      body=*) body=${1#body=} ;;
      comment_body=*) comment_body=${1#comment_body=} ;;
      base_branch=*) base_branch=${1#base_branch=} ;;
      head_branch=*) head_branch=${1#head_branch=} ;;
      state=*) state=${1#state=} ;;
      limit=*) limit=${1#limit=} ;;
      id=*) id=${1#id=} ;;
      dry_run=*) dry_run=${1#dry_run=} ;;
      label=*) label=${1#label=} ;;
      marker=*) marker=${1#marker=} ;;
      add=*) add=${1#add=} ;;
      remove=*) remove=${1#remove=} ;;
      task=*) task=${1#task=} ;;
      model=*) model=${1#model=} ;;
      mode=*) mode=${1#mode=} ;;
      harness=*) harness=${1#harness=} ;;
      timeout=*) timeout_sec=${1#timeout=} ;;
      work_item_id=*) work_item_id=${1#work_item_id=} ;;
      repo_path=*) repo_path=${1#repo_path=} ;;
      [A-Za-z_][A-Za-z0-9_]*=*)
        fatal_error FATAL_ERROR_BAD_ARG "setting=$1"
        ;;
      *)
        break
        ;;
    esac
    shift
  done
}
