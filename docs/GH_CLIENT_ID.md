# GitHub App Client ID

## What it is

When you register a GitHub App at `settings/apps/new`, GitHub assigns two identifiers:

- **App ID** — a small integer (e.g. `12345678`)
- **Client ID** — an alphanumeric string (e.g. `Iv1.abc123def456`)

Both are displayed at the top of the app's settings page (`settings/apps/<slug>`).

## Why Rincon uses Client ID

Rincon's `build_app_jwt()` uses the JWT `iss` (issuer) claim to authenticate as the GitHub App. GitHub's current docs state:

> The client ID or application ID of your GitHub App. Use of the client ID is **recommended**.

Rincon uses `RINCON_GH_CLIENT_ID` exclusively. The numeric App ID is not stored or used.

## Implementation

- `setup()` prompts for Client ID (not App ID)
- `build_app_jwt()` uses `RINCON_GH_CLIENT_ID` as `iss`
- `ensure_setup()` validates `RINCON_GH_CLIENT_ID` is present
- `example.config` and `rincon.config` store `RINCON_GH_CLIENT_ID=...`

## Reference

- https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app
