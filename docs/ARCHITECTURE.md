# Architecture

## Dispatch Flow

`bin/rincon` is a POSIX `sh` entry point that:
1. Sources `lib/` modules (output, validate, diagnostics, dispatch, cli, harness, forge_meta, artifact)
2. Loads `${XDG_CONFIG_HOME:-$HOME/.config}/rincon/rincon.config` if present
3. Parses `action [key=value ...]` arguments
4. Resolves forge/host/cli defaults via `lib/forge_meta.sh` (wraps `bin/forge`)
5. Sources auth and adapter modules, dispatches in-process via `adapter_dispatch()`

All resolved parameters are passed as `RINCON_*` environment variables.

## Module Layout

```
lib/
  output.sh          fatal_error, need_cmd
  validate.sh        is_word
  diagnostics.sh     cmd_path, print_tools, print_diagnostics
  dispatch.sh        normalize_action
  forge_meta.sh      resolve_defaults (wraps bin/forge)
  cli.sh             parse_args, print_usage
  harness.sh         run_check, run_task
  auth/
    cache.sh         token cache
    github.sh        JWT, mint, ensure, verify
    setup.sh         wizard, ensure_setup, start_over
  adapter/
    github.sh        gh-specific wire + adapter_dispatch
  artifact/
    common.sh        marker, body_with_marker, artifact helpers
    create.sh        dry_run_pr, dry_run_issue, dry_run_comment
    capture.sh       run_capture, read_capture_out/err
bin/
  rincon             sources lib/ modules, dispatches in-process
  forge              standalone, pure (no lib/, no network, no secrets)
  gh.sh              thin backward-compat wrapper
```

## Shell Style

- POSIX `sh` with `set -eu` throughout (no bash-isms in `bin/rincon` or `bin/forge`)
- `key=value` argv style for all runtime parameters
- Env vars named `RINCON_*` in uppercase
- Error reporting: `fatal_error CODE "context"` → stderr + exit 1
- Commit message style: `lowercase-prefix: short imperative subject`
