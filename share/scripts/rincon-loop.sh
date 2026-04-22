#!/bin/sh
# rincon-loop — select a work item, run an agent, report results
set -eu

RINCON_ROOT="${RINCON_ROOT:-$(CDPATH='' cd "$(dirname "$0")/../.." && pwd)}"
export RINCON_ROOT

REPO="${RINCON_REPO:?RINCON_REPO required}"
TASK="${RINCON_RUN_TASK:-task_cwd_list.txt}"

item=$(rincon select forge=github repo="$REPO" artifact=issue label=rincon)
[ -n "$item" ] || exit 0

id=$(printf '%s' "$item" | jq -r '.id')
rincon run repo="$REPO" task="$TASK" work_item_id="$id"
