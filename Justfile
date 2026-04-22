set shell := ["bash", "-cu"]
set export

bin_dir := justfile_directory() + "/bin"
user_bin_dir := env_var("HOME") + "/.local/bin"
tea_path := user_bin_dir + "/tea"

export RINCON_ROOT := justfile_directory()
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
  just shellcheck
  just verify

shellcheck:
  @if command -v shellcheck >/dev/null 2>&1; then \
    shellcheck --severity=warning --exclude=SC2154 bin/rincon bin/forge bin/*.sh; \
  else \
    printf 'shellcheck: not installed, skipping\n'; \
  fi

diagnostics:
  @rincon diagnostics

verify:
  rincon verify forge=github cli=gh artifact=pull_request
  rincon verify forge=github cli=gh artifact=issue

install-tea:
  GOBIN='{{user_bin_dir}}' go install code.gitea.io/tea@latest
  @'{{tea_path}}' --version >/dev/null
  @printf '%s\n' '{{tea_path}}'

check-auth:
  rincon check_auth forge=github cli=gh artifact=issue

check-all repo="OWNER/REPO":
  rincon check_all forge=github cli=gh artifact=issue repo='{{repo}}'

dry-run-pr repo title body base_branch="main" head_branch="rincon/test":
  rincon create forge=github cli=gh artifact=pull_request dry_run=1 repo='{{repo}}' base_branch='{{base_branch}}' head_branch='{{head_branch}}' title='{{title}}' body='{{body}}'

dry-run-issue repo title body:
  rincon create forge=github cli=gh artifact=issue dry_run=1 repo='{{repo}}' title='{{title}}' body='{{body}}'

list-open-prs *args:
  rincon list_open forge=github cli=gh artifact=pull_request {{args}}

list-open-issues *args:
  rincon list_open forge=github cli=gh artifact=issue {{args}}

setup-github-app:
  rincon setup forge=github cli=gh

ensure-setup:
  rincon ensure_setup forge=github cli=gh

gh-app-token repo="rickhull/envfile":
  rincon mint_token repo='{{repo}}'

check-all-app repo="rickhull/envfile":
  GH_TOKEN=$(rincon mint_token repo='{{repo}}') rincon check_all forge=github cli=gh artifact=issue repo='{{repo}}'

create-issue-app repo title body:
  GH_TOKEN=$(rincon mint_token repo='{{repo}}') rincon create forge=github cli=gh artifact=issue repo='{{repo}}' title='{{title}}' body='{{body}}'

harness-check:
  @command -v codex >/dev/null 2>&1 && printf 'codex: %s\n' "$(command -v codex)" || printf 'codex: not found\n'
  @command -v timeout >/dev/null 2>&1 && printf 'timeout: %s\n' "$(command -v timeout)" || printf 'timeout: not found\n'
  rincon verify forge=github

harness-run repo="rickhull/envfile" task="task_cwd_list.txt" mode="dev":
  rincon-run run \
    repo={{repo}} \
    task={{task}} \
    mode={{mode}}

[private]
default:
  @just --list
