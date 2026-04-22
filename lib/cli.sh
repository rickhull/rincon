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
number=${RINCON_NUMBER:-}
dry_run=${RINCON_DRY_RUN:-0}
label=${RINCON_LABEL:-rincon}
marker=${RINCON_MARKER:-}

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
  verify auth                      check_auth
  verify git                       check_git
  verify repo                      check_repo
  verify label                     check_label
  verify all                       check_all
  run ...                          delegate to rincon-run

flat actions (still supported):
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
    list_open                       # required args: route selector + repo=...
    create                          # required args: route selector + repo=... + title=... + body=...
                                    # pull_request also requires: head_branch=...
    comment                         # required args: route selector + repo=... + number=... + comment_body=...

  deeper checks:
    check_auth                      # required args: route selector
    check_git                       # required args: route selector
    check_repo                      # required args: route selector (+ repo=... for meaningful result)
    check_label                     # required args: route selector (+ repo=... for meaningful result)
    check_all                       # required args: route selector (+ repo=... for full checks)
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
      number=*) number=${1#number=} ;;
      dry_run=*) dry_run=${1#dry_run=} ;;
      label=*) label=${1#label=} ;;
      marker=*) marker=${1#marker=} ;;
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
