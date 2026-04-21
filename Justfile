set shell := ["bash", "-cu"]
set export

bin_dir := justfile_directory() + "/bin"
user_bin_dir := env_var("HOME") + "/.local/bin"
tea_path := user_bin_dir + "/tea"

export PATH := bin_dir + ":" + env_var_or_default("PATH", "")

_ensure_tea:
  @if command -v tea >/dev/null 2>&1; then \
    command -v tea; \
  elif [ -x '{{tea_path}}' ]; then \
    '{{tea_path}}' --version >/dev/null 2>&1 || just install-tea; \
    printf '%s\n' '{{tea_path}}'; \
  else \
    just install-tea; \
  fi

test:
  just verify

doctor:
  @rincon action=doctor

verify:
  rincon action=verify forge=github cli=gh artifact=pull_request
  rincon action=verify forge=github cli=gh artifact=issue

install-tea:
  GOBIN='{{user_bin_dir}}' go install code.gitea.io/tea@latest
  @'{{tea_path}}' --version >/dev/null
  @printf '%s\n' '{{tea_path}}'

status:
  rincon action=status

status-tools:
  rincon action=status

status-auth:
  rincon action=status_auth forge=github cli=gh artifact=issue

kitchen-sink repo="OWNER/REPO":
  rincon action=kitchen_sink forge=github cli=gh artifact=issue repo='{{repo}}'

dry-run-pr repo title body base_branch="main" head_branch="rincon/test":
  rincon action=create forge=github cli=gh artifact=pull_request dry_run=1 repo='{{repo}}' base_branch='{{base_branch}}' head_branch='{{head_branch}}' title='{{title}}' body='{{body}}'

dry-run-issue repo title body:
  rincon action=create forge=github cli=gh artifact=issue dry_run=1 repo='{{repo}}' title='{{title}}' body='{{body}}'

list-open-prs *args:
  rincon action=list_open forge=github cli=gh artifact=pull_request {{args}}

list-open-issues *args:
  rincon action=list_open forge=github cli=gh artifact=issue {{args}}

[private]
default:
  @just --list
