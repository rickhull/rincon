set shell := ["bash", "-cu"]
set export

bin_dir := justfile_directory() + "/bin"
user_bin_dir := env_var("HOME") + "/.local/bin"
install_dir := env_var("HOME") + "/.local/lib/rincon"

export PATH := bin_dir + ":" + env_var_or_default("PATH", "")

# Build bin/rincon: default, release, debug
mod build

# Test: default, smoke, integration, ci
mod test

# Codex invokes
mod codex

# Claude Code invokes
mod claude

# Gemini CLI invokes
mod gemini

mod pi

[private]
default: build::default test::default

# Remove build artifacts.
clean: build::clean

# Format all Go source directories to standard Go tabs.
fmt:
  gofmt -w cmd internal

# Convert Go tabs to two spaces for agent edit compatibility.
fmt-space: fmt
  find cmd internal -name '*.go' -exec sh -c 'for f do awk '"'"'BEGIN { tab = sprintf("%c", 9) } { gsub(tab, "  "); print }'"'"' "$f" > "$f.tmp" && mv "$f.tmp" "$f"; done' sh '{}' +

# Run one bounded agent task against a repository.
run: build::default
  rincon run repo=rickhull/envfile task=task_cwd_list.txt mode=dev

# Install Rincon under ~/.local/lib and create a ~/.local/bin wrapper.
install: build::release
  @printf 'Installing to %s\n' '{{install_dir}}'
  rsync -a --exclude='.git' '{{justfile_directory()}}/' '{{install_dir}}/'
  @mkdir -p '{{user_bin_dir}}'
  @printf '#!/bin/sh\nexec "%s/bin/rincon" "$$@"\n' '{{install_dir}}' > '{{user_bin_dir}}/rincon'
  @chmod +x '{{user_bin_dir}}/rincon'
  @printf 'Done. Wrapper at %s/rincon\n' '{{user_bin_dir}}'

# Remove the local Rincon install and wrapper.
uninstall:
  rm -f '{{user_bin_dir}}/rincon'
  rm -rf '{{install_dir}}'
  @printf 'Uninstalled.\n'
