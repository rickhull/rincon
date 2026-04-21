# GitHub Auth

Rincon authenticates `gh` by supplying `GH_TOKEN` at runtime. The token
is a short-lived GitHub App installation token minted by `bin/rincon
mint_token` using a private key and installation ID stored under XDG.

## Model

- A GitHub App is registered under a personal account or organization.
- The app is installed on that account, granting access to selected repos.
- Installation tokens are minted per installation ID, valid for 1 hour.
- `bin/rincon` passes `GH_TOKEN` to `gh` for all forge operations.

## Required Inputs

Long-lived (stored in XDG config):

- `RINCON_GH_CLIENT_ID` — Client ID from the app settings page (e.g. `Iv1.abc123def456`)
- `RINCON_GH_INSTALLATION_ID` — installation ID (required; see below)

Runtime:

- `GH_TOKEN` — minted by `bin/rincon mint_token`, consumed by `gh`
- `host=` — defaults to `github.com`

## Why Installation ID Is Required

The installation ID identifies one specific install of the app on one
account. Rincon requires it explicitly rather than resolving it from a
repo at runtime because:

- resolution requires an extra API round-trip on every mint
- the installation ID is stable and known after the one-time setup step
- storing it avoids a network dependency before the token even exists

Obtain it from the install URL (`/settings/installations/<ID>`) or:

```sh
gh api /repos/OWNER/REPO/installation | jq .id
```

## Core Sequence

1. `register` — create the GitHub App; produces Client ID and .pem
2. `install` — install the app on the target account; produces installation ID
3. `save` — write Client ID, .pem, and installation ID to XDG config
4. `mint` — `bin/rincon mint_token` exchanges .pem for a 1-hour GH_TOKEN
5. `run` — `bin/rincon <action>` drives `gh` with that token

Run `bin/rincon setup forge=github cli=gh` for the guided walkthrough.
Run `bin/rincon ensure_setup forge=github cli=gh` to validate config files.

## Config Files

Default paths under `${XDG_CONFIG_HOME:-$HOME/.config}/rincon/`:

- `rincon.pem` — private key (mode 600)
- `rincon.config` — written by `ensure_setup` or guided prompts (mode 600)

`example.config` in the repo root is the reference template. Copy it to
`~/.config/rincon/rincon.config`, fill in the two required values, then run
`bin/rincon ensure_setup` to validate. Or run `bin/rincon setup forge=github cli=gh`
for the guided prompt flow. The `.pem` path defaults to
`${rincon_config_dir}/rincon.pem`; set `RINCON_GH_APP_PEM_FILE` only
to override.

`bin/rincon` loads this file automatically on startup if it exists.

## Minting Flow

`bin/rincon mint_token` (implemented in `bin/gh.sh`):

1. Load `rincon.config` from XDG
2. Read `RINCON_GH_CLIENT_ID` and `RINCON_GH_APP_PEM_FILE`
3. Sign a JWT with `openssl` (backdated 60s, expires in 9 min, RS256)
4. POST to `/app/installations/$RINCON_GH_INSTALLATION_ID/access_tokens`
5. Extract `.token` from the response and print to stdout

Tools required: `openssl`, `curl`, `jq`.

Usage:

```sh
bin/rincon mint_token repo=OWNER/REPO    # prints token to stdout
GH_TOKEN=$(bin/rincon mint_token repo=OWNER/REPO) bin/rincon list_open ...
```

## Permissions

Minimum required permissions for the GitHub App:

| Scope         | Level          | Required for                  |
|---------------|----------------|-------------------------------|
| Metadata      | Read-only      | required by GitHub always     |
| Issues        | Read & Write   | issue create, comment, list   |
| Pull requests | Read & Write   | PR create, comment, list      |
| Contents      | Read & Write   | future branch/commit ops      |

Contents Read-only is sufficient for the current issue/PR scope; Read &
Write is the recommended default to avoid re-registering when branch
operations are added.

## References

- [TERMINOLOGY.md](TERMINOLOGY.md)
- [GH_DOC_REFERENCE.md](GH_DOC_REFERENCE.md)
