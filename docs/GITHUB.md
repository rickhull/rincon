# GitHub

## What Is a GitHub App?

A GitHub App is a first-class identity on GitHub. Unlike a personal access token (PAT),
an app has its own permissions, its own rate limits, and can be scoped to specific
repositories. Apps are the recommended way to automate interactions with GitHub.

Key properties:

- Registered under a personal account or organization
- Installed on accounts, granting access to selected repositories
- Authenticates via a private key (RSA), not a password or PAT
- Tokens are short-lived (1 hour), minted on demand

## Rincon Is a GitHub App

Rincon registers a single GitHub App per forge account. The app acts as Rincon's
identity for all operations: creating PRs, issues, comments, and listing artifacts.

The app is private by default — only the registering account can install it.

### Identifiers

When you register a GitHub App, GitHub assigns two identifiers:

| Identifier | Example | Used by Rincon |
|---|---|---|
| App ID | `12345678` | Not used |
| Client ID | `Iv1.abc123def456` | JWT `iss` claim |

Rincon uses the Client ID exclusively, per GitHub's recommendation. Both are displayed
on the app's settings page.

### Navigation

From GitHub Settings (profile picture → Settings):

| Destination | Sidebar path |
|---|---|
| Register / manage apps | Developer Settings (bottom of left sidebar) |
| Manage installed apps | Integrations > Applications (mid-sidebar) |

### URL patterns

| Purpose | URL |
|---|---|
| Register new app | `settings/apps/new` |
| App settings | `settings/apps/<slug>` |
| Installation | `settings/installations/<ID>` |

GitHub slugifies the app name: "Rincon-agent" becomes `settings/apps/rincon-agent`.

## Scoping and Permissions

### Installation scoping

An app is installed at the account level. During installation, you choose repository
access: all repositories, or a selected subset. This controls which repos the app can
act on.

### Permissions

Permissions are set during app registration (and can be changed later on the app
settings page). Rincon requires these repository permissions:

| Scope | Level | Used for |
|---|---|---|
| Metadata | Read-only | Required by GitHub always |
| Issues | Read & Write | Create, comment, list |
| Pull requests | Read & Write | Create, comment, list |
| Contents | Read & Write | Branch/commit operations |

No account-level or organization-level permissions are needed.

The setup wizard generates a registration URL with permissions pre-filled. Verify the
Permissions section manually after creating the app, as GitHub does not honor all query
params.

## Setup Wizard

Run `rincon auth setup` (or `rincon auth start_over` to clear existing state first).
The wizard is resume-safe: each value is written to `rincon.config` immediately via
`accum()`, so an interrupted run can be continued.

The wizard steps:

1. **App name** — default `Rincon-agent` (from `example.config`)
2. **Homepage URL** — default from `example.config`
3. **Load registration URL** — wizard prints a pre-filled URL with name, homepage, and
   permissions already encoded; you open it in a browser
4. **Verify form fields** — wizard prints expected values to confirm before submitting
5. **Client ID** — paste from the registration success page (required)
6. **Generate private key** — wizard prompts you to click "Generate a private key"; a
   `.pem` file downloads; paste the SHA256 fingerprint shown (validated for format)
7. **Install the app** — wizard shows the install URL and walks through the steps
8. **Installation ID** — wizard explains how to find it from the browser URL
   (`Settings > Integrations > Applications > Configure`); paste it (required)
9. **Place the `.pem`** — wizard prints the exact `mv` command for your Downloads folder
10. **Finalize** — config and `.pem` are chmod 600

### Validation

`rincon auth ensure` validates the setup without re-running the wizard:

- Config file exists and is readable
- `RINCON_GH_CLIENT_ID` is non-empty
- `RINCON_GH_INSTALLATION_ID` is non-empty
- `rincon.pem` exists and is readable
- Both files are chmod 600

If the config file is missing, `auth ensure` launches the wizard automatically.

## Credentials

After setup, you have:

| Item | Stored as | Location |
|---|---|---|
| Client ID | `RINCON_GH_CLIENT_ID` | `~/.config/rincon/rincon.config` |
| Installation ID | `RINCON_GH_INSTALLATION_ID` | `~/.config/rincon/rincon.config` |
| App name (display) | `RINCON_GH_APP_NAME` | `~/.config/rincon/rincon.config` |
| Homepage (display) | `RINCON_GH_APP_HOMEPAGE` | `~/.config/rincon/rincon.config` |
| PEM fingerprint | `RINCON_GH_PEM_FINGERPRINT` | `~/.config/rincon/rincon.config` |
| Private key | PEM file | `~/.config/rincon/rincon.pem` |

Config files are mode 600 (owner read/write only). No Client secrets are stored.

The PEM path defaults to `${rincon_config_dir}/rincon.pem`. Set `RINCON_GH_APP_PEM_FILE`
to override.

### Installation ID

The installation ID is stored in `rincon.config` as the primary source. At mint time,
if `RINCON_GH_INSTALLATION_ID` is empty, Rincon resolves it dynamically by querying
`/repos/OWNER/REPO/installation` with the JWT — but this requires `repo=` to be
provided and adds a network round-trip. The stored value is preferred.

To look up the installation ID without running the wizard:

```sh
gh api /repos/OWNER/REPO/installation | jq .id
```

## Token Scheme

### Flow

```
PEM file + Client ID
       |
       v
   RSA-signed JWT (valid 9 min)
       |
       v
 POST /app/installations/<ID>/access_tokens
       |
       v
 Installation token (valid 1 hour)
       |
       v
 Cached to ~/.config/rincon/token
       |
       v
 GH_TOKEN for gh CLI
```

### JWT details

- Algorithm: RS256
- `iss` claim: Client ID (not App ID)
- `iat`: 60 seconds in the past (clock drift tolerance)
- `exp`: 9 minutes from now (10 minute max)
- Signed with the private key via `openssl dgst -sha256 -sign`

### Token caching

Minted tokens are cached to `~/.config/rincon/token` (mode 600). The cache file stores
the token and its expiry epoch on two lines. On subsequent calls to `mint_token`, the
cached token is returned if it has more than 60 seconds of validity remaining.

To force a fresh token regardless of the cache, set `RINCON_TOKEN_REFRESH=1`.

The cache file path can be overridden with `RINCON_TOKEN_FILE`.

### Token properties

- Valid for 1 hour
- Scoped to the installation's repository access
- Scoped to the app's registered permissions
- No refresh mechanism — just mint a new one

## Security Posture

### What's stored

- **Config file** (`rincon.config`): Client ID (public identifier), Installation ID
  (not secret but not public), display values, key fingerprint. Mode 600.
- **Private key** (`rincon.pem`): The RSA private key used to sign JWTs. Mode 600.
  This is the most sensitive credential. Guard it like an SSH key.
- **Token cache** (`token`): Short-lived installation token, expiry epoch. Mode 600.
  Valid for at most 1 hour.

### What's NOT stored

- No Client secrets (OAuth flow not used)
- No PATs

### Attack surface

- Compromised PEM file → attacker can mint tokens for any 1-hour window
- Compromised token cache → valid for at most 1 hour, scoped to permitted repos/operations
- Compromised config (without PEM) → Client ID and Installation ID alone are insufficient

### Recommendations

- Use repository-scoped installations (not "all repos") when possible
- Revoke and regenerate the private key if you suspect compromise
- Use `RINCON_GH_APP_PEM_FILE` to override the PEM path if needed

## gh CLI and Artifacts

Rincon drives the `gh` CLI for all GitHub operations. Authentication is via `GH_TOKEN`,
set from the minted (or cached) installation token. Rincon does not use `gh auth login`.

`ensure_token()` in the adapter checks for an existing `GH_TOKEN` or `GITHUB_TOKEN`
in the environment before minting — if either is set, it is used as-is.

### Supported artifacts

| Artifact | gh subcommand | Operations |
|---|---|---|
| Pull request | `gh pr` | create, comment, list |
| Issue | `gh issue` | create, comment, list |

### Artifact tagging

Every created artifact receives:

1. **Label** (`RINCON_LABEL`, default `rincon`): a GitHub label, visible in the UI and
   queryable via `--label`
2. **Marker**: an HTML comment appended to the body:
   `<!-- rincon: forge=... host=... cli=... artifact=... -->`

### Dry run

All create and comment operations support `dry_run=1`. When set, the operation prints
a JSON description of what would happen with no side effects.

### Commands

```sh
# Setup
rincon auth setup                     # guided interactive setup
rincon auth start_over                # clear config/pem/token cache, rerun wizard
rincon auth ensure                    # validate config, run wizard if incomplete

# Auth
rincon auth token forge=github        # mint (or return cached) token; prints to stdout
rincon verify forge=github            # verify gh auth works
rincon shell forge=github             # spawn subshell with GH_TOKEN set

# Operations
rincon list_repos forge=github
rincon list forge=github repo=OWNER/REPO
rincon create forge=github repo=OWNER/REPO artifact=issue title="..." body="..."
rincon create forge=github repo=OWNER/REPO artifact=pull_request \
    title="..." body="..." head_branch=my-branch
rincon comment forge=github repo=OWNER/REPO artifact=issue id=42 \
    comment_body="..."

# Verification
rincon verify auth forge=github
rincon verify repo forge=github repo=OWNER/REPO
rincon verify all forge=github repo=OWNER/REPO

# Diagnostics
rincon diagnostics                    # local path/tool checks, no auth required
rincon tools                          # check for required CLI tools

# Harness
rincon run check                      # probe agent harness availability
rincon run repo=OWNER/REPO task=task_cwd_list.txt
```

## References

### gh CLI

- [gh manual](https://cli.github.com/manual/) — top-level entry point
- [gh help environment](https://cli.github.com/manual/gh_help_environment) — `GH_TOKEN`, `GH_HOST`, `GH_REPO` and related env vars
- [gh api](https://cli.github.com/manual/gh_api) — raw API access when subcommands are insufficient

### GitHub App

- [Generating a JWT for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)
- [Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- [Managing private keys](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
