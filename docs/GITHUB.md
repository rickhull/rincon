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

The app is private by default -- only the registering account can install it.

### Identifiers

When you register a GitHub App, GitHub assigns two identifiers:

| Identifier | Example | Used by Rincon |
|---|---|---|
| App ID | `12345678` | Not used |
| Client ID | `Iv1.abc123def456` | JWT `iss` claim |

Rincon uses the Client ID exclusively, per GitHub's recommendation. Both are displayed
on the app's settings page.

### Navigation

From GitHub Settings (profile picture -> Settings):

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

The registration URL pre-fills name, homepage, and permissions, but GitHub does not
honor all query params for permissions. Verify the Permissions section manually after
creating the app.

## Registration and Installation

### Registration

Produces: Client ID, private key (.pem file).

1. Navigate to Settings > Developer Settings > GitHub Apps > New GitHub App
2. Fill in: name, homepage URL
3. Set permissions (see above)
4. Disable webhooks
5. Set visibility to private (only this account)
6. Click "Create GitHub App"
7. Note the Client ID from the success page
8. Scroll past "Client secrets" (not needed) to "Private keys"
9. Click "Generate a private key" -- a .pem file downloads immediately
10. Note the SHA256 fingerprint shown for the new key

### Installation

Produces: Installation ID.

1. From the app settings page, click "Install App" in the left sidebar
2. Click "Install" next to your account
3. Choose repository access (all or select repos)
4. Note the Installation ID from the URL: `settings/installations/<ID>`

### Credentials

After registration and installation, you have:

| Item | Stored as | Location |
|---|---|---|
| Client ID | `RINCON_GH_CLIENT_ID` | `~/.config/rincon/rincon.config` |
| Installation ID | `RINCON_GH_INSTALLATION_ID` | `~/.config/rincon/rincon.config` |
| Private key | PEM file | `~/.config/rincon/rincon.pem` |
| Key fingerprint | `RINCON_GH_PEM_FINGERPRINT` | `~/.config/rincon/rincon.config` |

Config files are mode 600 (owner read/write only). No Client secrets are stored.

## Token Scheme

Rincon does not use `gh auth login`. Instead, it mints short-lived tokens on demand.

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
 GH_TOKEN for gh CLI
```

### JWT details

- Algorithm: RS256
- `iss` claim: Client ID (not App ID)
- `iat`: 60 seconds in the past (clock drift tolerance)
- `exp`: 9 minutes from now (10 minute max)
- Signed with the private key via `openssl dgst -sha256 -sign`

### Token properties

- Valid for 1 hour
- Scoped to the installation's repository access
- Scoped to the app's registered permissions
- No refresh mechanism -- just mint a new one

## Security Posture

### What's stored

- **Config file** (`rincon.config`): Client ID (public identifier), Installation ID
  (not secret but not public), display values, key fingerprint. Mode 600.
- **Private key** (`rincon.pem`): The RSA private key used to sign JWTs. Mode 600.
  This is the most sensitive credential. Guard it like an SSH key.

### What's NOT stored

- No Client secrets (OAuth flow not used)
- No PATs
- No tokens on disk -- minted in memory, passed via environment variable

### Attack surface

- Compromised PEM file -> attacker can mint tokens for 1 hour windows
- Compromised config -> attacker knows the Client ID and Installation ID (insufficient
  alone without the PEM)
- Token exposure -> valid for at most 1 hour, scoped to permitted repos/operations

### Recommendations

- Use `RINCON_GH_APP_PEM_FILE` to override the PEM path if needed
- Revoke and regenerate the private key if you suspect compromise
- Use repository-scoped installations (not "all repos") when possible

## gh CLI and Artifacts

Rincon drives the `gh` CLI for all GitHub operations. Authentication is via `GH_TOKEN`,
set from the minted installation token. Rincon does not use `gh auth login`.

### Supported artifacts

| Artifact | gh subcommand | Operations |
|---|---|---|
| Pull request | `gh pr` | create, comment, list |
| Issue | `gh issue` | create, comment, list |

### Artifact tagging

Every created artifact receives:

1. **Label** (`RINCON_LABEL`, default `rincon`): a public GitHub label, visible in the
   UI and queryable via `--label`
2. **Marker**: an HTML comment in the body: `<!-- rincon: forge=... host=... -->`

### Dry run

All create and comment operations support `RINCON_DRY_RUN=1`. When set, the operation
outputs a JSON description of what would happen, with no side effects.

### Commands

```sh
bin/rincon start_over              # wipe config and PEM, run fresh wizard
bin/rincon setup_wizard            # resume from partial config
bin/rincon ensure_setup            # validate config, run wizard if incomplete
bin/rincon mint_token repo=OWNER/REPO  # mint installation token
bin/rincon verify forge=github     # check gh auth
bin/rincon list_open repo=OWNER/REPO   # list open PRs/issues
bin/rincon create repo=OWNER/REPO title="..." body="..."  # create artifact
```

## References

- [GH_AUTH.md](GH_AUTH.md) -- auth model and minting flow
- [GH_CLIENT_ID.md](GH_CLIENT_ID.md) -- Client ID vs App ID
- [GH_DOC_REFERENCE.md](GH_DOC_REFERENCE.md) -- GitHub docs links
- [TERMINOLOGY.md](TERMINOLOGY.md) -- Rincon terminology
