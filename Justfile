set shell := ["bash", "-cu"]
set export

bin_dir := justfile_directory() + "/bin"
user_bin_dir := env_var("HOME") + "/.local/bin"

export RINCON_ROOT := justfile_directory()
export PATH := bin_dir + ":" + env_var_or_default("PATH", "")

# Run the local Go test suite.
test:
  go test ./... -v -count=1

# Verify the default GitHub issue and pull-request routes.
verify: build
  rincon verify forge=github cli=gh artifact=pull_request
  rincon verify forge=github cli=gh artifact=issue

# Build, verify the default GitHub route, then run tests.
check:
  just verify
  just test

# Check harness prerequisites and default GitHub route availability.
harness-check: build
  @command -v codex >/dev/null 2>&1 && printf 'codex: %s\n' "$(command -v codex)" || printf 'codex: not found\n'
  @command -v timeout >/dev/null 2>&1 && printf 'timeout: %s\n' "$(command -v timeout)" || printf 'timeout: not found\n'
  rincon verify forge=github

# Run one bounded agent task against a repository.
harness-run repo="rickhull/envfile" task="task_cwd_list.txt" mode="dev": build
  rincon run \
    repo={{repo}} \
    task={{task}} \
    mode={{mode}}

# Print Rincon environment and tool diagnostics.
diagnostics: build
  @rincon diagnostics

# Build the Rincon binary.
build:
  go build -o bin/rincon ./cmd/rincon/

# Format all Go source directories.
fmt:
  gofmt -w adapter cmd internal

# Run integration-tagged tests for the rincon subprocess client.
go-test-integration:
  go test ./internal/rincon/ -v -count=1 -tags=integration

install_dir := env_var("HOME") + "/.local/lib/rincon"

# Install Rincon under ~/.local/lib and create a ~/.local/bin wrapper.
install:
  @printf 'Installing to %s\n' '{{install_dir}}'
  rsync -a --exclude='.git' '{{justfile_directory()}}/' '{{install_dir}}/'
  @mkdir -p '{{user_bin_dir}}'
  @printf '#!/bin/sh\nRINCON_ROOT="${RINCON_ROOT:-$HOME/.local/lib/rincon}"\nexport RINCON_ROOT\nexec "$$RINCON_ROOT/bin/rincon" "$$@"\n' > '{{user_bin_dir}}/rincon'
  @chmod +x '{{user_bin_dir}}/rincon'
  @printf 'Done. Wrapper at %s/rincon\n' '{{user_bin_dir}}'

# Remove the local Rincon install and wrapper.
uninstall:
  rm -f '{{user_bin_dir}}/rincon'
  rm -rf '{{install_dir}}'
  @printf 'Uninstalled.\n'

[private]
default:
  @just --list
