# lib/artifact/create.sh — dry-run artifact generation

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
    --arg repo "$RINCON_REPO" --arg id "$RINCON_ID" \
    --arg body "$RINCON_COMMENT_BODY" \
    '{forge:$forge, host:$host, cli:$cli, artifact:$artifact,
      action:"comment", dry_run:true,
      repo:$repo, id:$id, body:$body}'
}
