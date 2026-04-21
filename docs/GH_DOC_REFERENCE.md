# GitHub Reference Index

This file is a working index for GitHub and `gh` documentation that is useful
for Rincon.

Priority order:

1. official `gh` CLI docs
2. official GitHub docs
3. other high-signal material

## Official `gh` CLI Docs

- `gh` manual root
  - https://cli.github.com/manual/
  - Best top-level entry point for CLI behavior and command discovery.

- `gh help environment`
  - https://cli.github.com/manual/gh_help_environment
  - Documents `GH_TOKEN`, `GH_HOST`, `GH_REPO`, and related environment
    variables. Essential for Rincon runtime auth and host selection.

- `gh auth`
  - https://cli.github.com/manual/gh_auth
  - Index for login, status, token, refresh, and host/account switching.

- `gh auth login`
  - https://cli.github.com/manual/gh_auth_login
  - Important for understanding stored auth vs env-token auth.

- `gh api`
  - https://cli.github.com/manual/gh_api
  - Useful when the CLI subcommands are insufficient and Rincon needs raw API
    access through `gh`.

## Official GitHub Docs

### GitHub App Model

- Registering a GitHub App
  - https://docs.github.com/apps/building-github-apps/creating-a-github-app
  - Covers app registration ownership under a personal account or organization.

- Making a GitHub App public or private
  - https://docs.github.com/apps/creating-github-apps/registering-a-github-app/making-a-github-app-public-or-private
  - Important for deciding whether Rincon is org-private, user-private, or
    publicly installable.

### Installation Model

- Installing a GitHub App in your personal account
  - https://docs.github.com/apps/using-github-apps/installing-a-github-app-in-your-personal-account
  - Useful for the personal-account path.

- Installing a GitHub App in your organization
  - https://docs.github.com/articles/installing-an-app-in-your-organization
  - Useful for org-level installation and repo-selection behavior.

- Installing a GitHub App from a third party
  - https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party
  - Good general install-flow reference. Clarifies installation scope and repo
    selection.

### GitHub App Auth

- Managing private keys for GitHub Apps
  - https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps
  - Covers private-key generation/download and handling expectations.

- Generating a JWT for a GitHub App
  - https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app
  - Reference for the app JWT step.

- Generating an installation access token for a GitHub App
  - https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app
  - Reference for minting the short-lived token used as `GH_TOKEN`.

- Authenticating as a GitHub App installation
  - https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/authenticating-as-a-github-app-installation
  - Useful overview of installation-token behavior and limits.

## High-Signal GitHub Concepts

- GitHub App permissions and install scope
  - Start from the install docs above.
  - Key idea for Rincon: installation is account-level first, then repo access
    is selected inside that installation.

- Host handling for GitHub Enterprise
  - Start from the `gh` manual root and `gh help environment`.
  - Key variables: `GH_HOST`, `GH_ENTERPRISE_TOKEN`.

## Other Useful Material

- Local Rincon auth notes
  - [GH_AUTH.md](/home/rwh/git/rincon/docs/GH_AUTH.md)
  - Rincon-specific staging of the GitHub App to `GH_TOKEN` flow.

- Local Rincon terminology
  - [TERMINOLOGY.md](/home/rwh/git/rincon/docs/TERMINOLOGY.md)
  - Defines Rincon’s `forge`, `host`, `cli`, label/marker, and GitHub account
    model terms.

- Existing local draft about unattended App tokens
  - [GH_APP_TOKEN.md](/home/rwh/git/rincon/docs/GH_APP_TOKEN.md)
  - Useful as raw background material, but Rincon docs should prefer
    `GH_AUTH.md` as the normalized project view.
