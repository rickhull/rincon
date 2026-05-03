# Gemini CLI as a Rincon Harness

## Authentication

Gemini CLI supports two auth methods, configured in `~/.gemini/settings.json`:

```json
{
  "security": {
    "auth": {
      "selectedType": "oauth-personal"
    }
  }
}
```

### `oauth-personal` (default for interactive use)

Free-tier users who set up Gemini CLI interactively get OAuth-personal. This
triggers a browser-based login flow and works well for interactive sessions.
**It does not work in headless mode** (`--prompt`): the CLI blocks waiting for
an interactive auth flow that never completes, then hangs or errors.

### `api-key`

Set `"selectedType": "gemini-api-key"` and export `GEMINI_API_KEY` in the environment.
This works in headless mode. Free-tier API keys have rate limits but no per-token
charge for the standard models.

## The problem for Rincon

Rincon runs harnesses headlessly in worktrees. If `~/.gemini/settings.json`
says `oauth-personal`, Gemini CLI will hang indefinitely or crash with an auth
error. **Rincon must override this** — but Gemini CLI has no `--config` or
`--settings` flag to point at an alternate config file.

Gemini CLI reads settings from two locations:

1. `~/.gemini/settings.json` — user-global
2. `.gemini/settings.json` — project-local (cwd-relative)

## The fix: `rincon enable_gemini`

Run once in the repo:

```sh
rincon enable_gemini
```

This checks `.gemini/settings.json` in the current directory:

- If `security.auth.selectedType` is already `"gemini-api-key"`: prints confirmation, exits.
- Otherwise: writes (or updates) `.gemini/settings.json` to set `"gemini-api-key"`, preserving other fields.
- If `.gemini/settings.json` exists but is invalid JSON, Rincon fails
  instead of overwriting it.

The result is a committed file in the repo that ensures Gemini uses the API key
in any checkout or worktree.

### Why not change the global settings?

The user may prefer `oauth-personal` for interactive sessions (broader free
quota, no key management). Changing `~/.gemini/settings.json` globally would
break their interactive workflow. The project-local override preserves both:
OAuth for interactive use, API key for Rincon headless runs.

## Hang prevention

If `.gemini/settings.json` is missing or specifies `oauth-personal`, Gemini CLI
will block on the auth flow indefinitely. `rincon enable_gemini` prevents this
by ensuring the project-local file is correct before any harness invocation.

Rincon's pre-flight check (part of `run check`) can verify the setting is
correct and fail fast rather than invoking a harness that will hang.

## Requirements summary

When Gemini is the configured harness, Rincon requires:

- `GEMINI_API_KEY` exported in the environment
- `.gemini/settings.json` in the repo with `"selectedType": "gemini-api-key"`
- Run `rincon enable_gemini` to set this up
