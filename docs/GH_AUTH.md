# GitHub Auth Implementation Plan

Rincon’s GitHub path should authenticate `gh` by supplying `GH_TOKEN` at
runtime. The token may come from any trusted source, but the concrete planned
implementation is a helper that mints a GitHub App installation token and then
executes Rincon or prints the token for a caller.

Rincon itself remains a `gh` consumer, not the primary owner of long-lived
secret-handling logic.

Default runtime posture for this repository:

- user-level `systemd` (`systemctl --user`)
- credentials under `${XDG_CONFIG_HOME:-$HOME/.config}/rincon/`

## Scope

This plan applies to:

- `forge=github`
- `cli=gh`

GitHub model:

- a GitHub App is registered under a personal account or organization
- the app is installed on an account
- that account may be a personal account or organization
- repo access is then granted to all repos or selected repos
- installation tokens are minted per installation, not per repo in isolation

## Core Sequence

The operator sequence for GitHub App auth in Rincon is:

1. `clone`
  - clone Rincon
  - no GitHub App credentials are created here

2. `register app`
  - register a Rincon GitHub App under your personal account or organization
  - skip this step if you already have a suitable registered Rincon app
  - output: App ID
  - output: ability to generate/download private key `.pem`

3. `install app`
  - install that registered app on the target GitHub account
  - this grants access to resources per the installation permission and repo scope
  - output: installation ID

4. `mint installation token`
  - mint a short-lived installation token for that installation ID
  - output: token used as `GH_TOKEN`
  - this step is an API operation against GitHub

5. `run Rincon`
  - run Rincon with `GH_TOKEN` in environment
  - Rincon drives `gh` using that token

Skip conditions:

- if App ID and private key already exist, skip `register app`
- if installation already exists and installation ID is known, skip reinstall and resolve directly
- if a still-valid token is already in hand, skip minting for that run

## First-Time App Setup

After cloning Rincon, the first GitHub-specific setup step is to create a
GitHub App for your account or organization.

Yes: this is the step that causes GitHub to assign the App ID.

Suggested first-time flow:

1. clone the Rincon repo
2. decide whether the app will be owned by a personal account or an organization
3. create a new GitHub App in that account
4. record the App ID
5. generate and download the private key `.pem`
6. install the app on the target account
7. choose all repositories or selected repositories for that installation
8. use the resulting installation to mint short-lived installation tokens

What this produces:

- App ID
  - identifies the app registration
- private key `.pem`
  - long-lived secret for JWT signing
- installation ID
  - identifies one installation of that app on an account

Important distinction:

- creating the app gives you the App ID
- installing the app gives you the installation ID
- minting produces the short-lived installation token

For the initial Rincon path, the expected operator story is:

- clone Rincon
- create your first Rincon GitHub App
- install it on your account or organization
- store the App ID and `.pem`
- mint `GH_TOKEN` as needed for Rincon runs

## Required Inputs

Long-lived inputs:

- `RINCON_GH_APP_ID`
  - numeric App ID
  - configuration, not a secret
- `RINCON_GH_APP_PEM_FILE`
  - path to the GitHub-generated private key
  - long-lived secret

Resolvable target inputs:

- `RINCON_GH_INSTALLATION_ID`
  - preferred when known
- otherwise `repo=OWNER/REPO`
  - helper resolves installation ID from the repo

Runtime inputs:

- `host=`
  - defaults to `github.com`
- `GH_TOKEN`
  - final short-lived installation token passed to `gh`

## Resolution Order

For minting:

1. require `RINCON_GH_APP_ID`
2. require readable `RINCON_GH_APP_PEM_FILE`
3. use explicit `RINCON_GH_INSTALLATION_ID` if present
4. otherwise require `repo=OWNER/REPO` and resolve installation ID from repo
5. mint installation token
6. export `GH_TOKEN`
7. run `bin/rincon ...` or print token to stdout

## Five Stages

### 1. Read App Credentials

Inputs:

- App ID
- private key `.pem`
- account, repository, or installation target

App ID semantics:

- numeric identifier for a GitHub App registration
- comes from the GitHub App settings page
- low sensitivity
- suitable for env/config storage

Private key semantics:

- GitHub App private key used to sign the JWT in stage 2
- the real long-lived secret
- generated and downloaded from the GitHub App settings page
- PEM, documented by GitHub as `PKCS#1 RSAPrivateKey` when exact encoding matters
- should live in a narrow-permission user path such as
  `${XDG_CONFIG_HOME:-$HOME/.config}/rincon/github-app.pem`

Toolchain:

- shell
- filesystem access

Network:

- none

### 2. Generate App JWT

Build a short-lived JWT signed with the private key.

Implementation notes:

- backdate `iat` slightly for clock skew
- keep `exp` under GitHub’s 10-minute maximum
- use RS256 signing

Toolchain:

- `openssl`
- shell utilities such as `date`, `printf`, `tr`

Network:

- none

### 3. Resolve Installation and Mint Token

If `RINCON_GH_INSTALLATION_ID` is absent, resolve it first from the repo:

- `GET /repos/{owner}/{repo}/installation`

Then mint the token:

- `POST /app/installations/{installation_id}/access_tokens`

Implementation notes:

- installation is account-level first, but repo-based resolution is a good
  default input path for Rincon
- token response should capture both `.token` and `.expires_at`
- helper should fail hard if `.token` is null or empty

Toolchain:

- `curl`
- `jq`

Network:

- required
- talks to the selected GitHub API host

### 4. Export `GH_TOKEN`

Make the token available only to the current process or child process.

Implementation notes:

- prefer `GH_TOKEN="$(...)" bin/rincon ...` or `export GH_TOKEN`
- do not write the token to disk by default
- do not print the token in logs, diagnostics, or error messages

Toolchain:

- shell

Network:

- none

### 5. Run Rincon via `gh`

Rincon runs `gh`, and `gh` authenticates with the provided token.

Toolchain:

- `gh`
- `jq`
- Rincon itself

Network:

- required for live repository operations
- not required for pure local checks or dry-run payload generation

## Concrete Helper Plan

Planned helper:

- `scripts/gh_app_token.sh`

Responsibilities:

1. validate required env vars and file readability
2. generate JWT
3. resolve installation ID if needed
4. mint installation token
5. print token to stdout

Optional companion helper:

- `scripts/rincon-gh.sh`

Responsibilities:

1. call `scripts/gh_app_token.sh`
2. set `GH_TOKEN` for one child process
3. exec `bin/rincon "$@"`

This keeps secret-handling and Rincon invocation separate, while still giving
operators a simple entrypoint.

## Justfile Plan

Useful recipes:

- `just gh-app-token ruby/ruby`
  - print a fresh token only
- `just gh-kitchen-sink ruby/ruby`
  - mint token and run `action=kitchen_sink`
- `just gh-list-open ruby/ruby`
  - mint token and run `action=list_open`

These recipes should call scripts, not inline the full JWT logic in Justfile.

## Diagnostics Plan

Rincon’s current status actions should eventually distinguish:

- env token present
- stored `gh auth` account usable
- App ID configured
- PEM readable
- installation ID configured
- installation ID resolved from repo
- token minted
- token expiry timestamp
- remote repo reachable with current token

This is the right place for `kitchen_sink` to report both auth-source state and
effective runtime capability.

## Failure Cases to Handle Explicitly

- missing `RINCON_GH_APP_ID`
- missing or unreadable PEM file
- bad PEM format
- JWT signing failure
- repo provided but installation lookup fails
- installation ID invalid
- token mint response missing `.token`
- network unreachable
- token minted but insufficient repo permissions
- token minted but repo not included in selected installation repos

Failures should be specific and attributable to a stage.

## Practical Consequence

`gh` is enough for token usage, but not enough for token minting.

Minimum practical minting stack for the helper:

- `openssl`
- `curl`
- `jq`

Runtime shape:

```sh
GH_TOKEN="$(scripts/gh_app_token.sh repo=ruby/ruby)"
export GH_TOKEN
bin/rincon action=list_open forge=github artifact=issue repo=ruby/ruby
```

User-level `systemd` shape:

```ini
[Service]
Type=oneshot
EnvironmentFile=%h/.config/rincon/env
ExecStart=%h/git/rincon/bin/rincon action=kitchen_sink forge=github artifact=issue repo=OWNER/REPO
```

The project defaults to user-level units and XDG locations, but the same flow
can be adapted for other schedulers or secret-storage systems.

## Current Policy

For the current prototype:

- `GH_TOKEN` may be provided externally
- Rincon should continue to work with externally supplied tokens
- first-party minting should be implemented as a helper around Rincon, not as
  core dispatcher behavior

## References

- [GH_DOC_REFERENCE.md](/home/rwh/git/rincon/docs/GH_DOC_REFERENCE.md)
- [TERMINOLOGY.md](/home/rwh/git/rincon/docs/TERMINOLOGY.md)

Official references:

- Managing private keys for GitHub Apps: https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps
- Generating a JWT for a GitHub App: https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app
- Generating an installation access token: https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app
