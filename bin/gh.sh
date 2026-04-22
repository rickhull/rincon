#!/bin/sh
# gh.sh — backward-compatible wrapper (sources lib/ modules)
# Can still be invoked directly: RINCON_ACTION=mint_token bin/gh.sh

set -eu

RINCON_ROOT="${RINCON_ROOT:-$(CDPATH='' cd "$(dirname "$0")/.." && pwd)}"

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT INT TERM
home_dir=${HOME:-}
xdg_config_home=${XDG_CONFIG_HOME:-${home_dir}/.config}
rincon_config_dir=${xdg_config_home}/rincon
# shellcheck disable=SC2034
appenv_file=${RINCON_ENV_FILE:-${rincon_config_dir}/rincon.config}
# shellcheck disable=SC2034
pem_file_default=${rincon_config_dir}/rincon.pem

# Source shared utilities
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/output.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/diagnostics.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/artifact/common.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/artifact/create.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/artifact/capture.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/auth/cache.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/auth/github.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/auth/setup.sh"
# shellcheck source=/dev/null
. "$RINCON_ROOT/lib/adapter/github.sh"

adapter_dispatch "${RINCON_ACTION:-}"
