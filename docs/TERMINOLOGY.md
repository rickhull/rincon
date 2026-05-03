# Terminology

## Forge

A `forge` is the repository-hosting family or named service Rincon targets.

Examples:

- `github`
- `gitlab`
- `gitea`
- `forgejo`
- `codeberg`

For the prototype, a forge selects defaults for `host` and `cli`.

## GitHub Model

GitHub has two first-class account types relevant to Rincon:

- personal accounts
- organizations

For Rincon documentation, `account` is the umbrella term for either of these.

GitHub App terms:

- app registration
  - the GitHub App definition itself
  - owned by either a personal account or an organization
  - identified by an App ID
- installation
  - the act of installing an app on an account
  - grants the app access to account and repository resources
  - may be limited to selected repositories
  - identified by an installation ID
- installation token
  - a short-lived token minted for one installation
  - scoped to that installation and its granted permissions

Implications for Rincon:

- GitHub is not organization-only
- a user can operate Rincon from a personal account without any organization
- an organization can also operate Rincon at org scope
- repo enablement is separate from app registration and installation
- delegation to a human maintainer is a separate policy layer

Recommended Rincon mental model:

1. app registration
2. account-level installation
3. repository selection or enablement
4. delegated maintainer or owner

## Host

A `host` is the concrete server Rincon addresses for a forge.

Examples:

- `github.com`
- `gitlab.com`
- `codeberg.org`
- `gitlab.example.com`
- `forgejo.example.com`

Hosted forges can supply a default host. Self-hosted families such as Gitea
and Forgejo generally require `host=` to be set explicitly.

## CLI

A `cli` is the major command-line client Rincon drives for a forge.

Examples:

- `gh`
- `glab`
- `fj`
- `tea`

Rincon's prototype targets major CLIs first. The internal adapter is the
implementation for a resolved `(forge, cli)` pair.

## Verification Actions

Rincon exposes machine-readable verification actions that report environment,
auth, and target-repository state.

- `verify_auth` — auth and token status
- `verify_git` — local git repo state
- `verify_repo` — remote repo accessibility
- `verify_label` — label existence on repo
- `verify_all` — aggregate preflight check

`verify_all` is the broad preflight action. It aggregates all checks for the
current `(forge, host, cli)` selection into one JSON object.

## Label

A `label` is a public Rincon tag attached using native forge or CLI features
when available.

Examples:

- GitHub PR label: `rincon`
- GitHub issue label: `rincon`

Labels are meant to be easy to filter, query, and inspect. When a forge
supports labels directly, Rincon should prefer them as the primary public tag.

## Marker

A `marker` is an embedded, unobtrusive Rincon tag carried inside the artifact
body as fallback metadata.

Markers should be machine-readable and low-noise. Hidden markers are preferred
when the platform allows them. On GitHub, the current form is an HTML comment:

```html
<!-- rincon: forge=github host=github.com cli=gh artifact=pull_request -->
```

Markers are the fallback when:

- labels are unavailable
- labels are unreliable
- Rincon needs a second identification signal beyond a public label

## Artifact

An `artifact` is a forge-native object Rincon operates on:

- `pull_request` — a merge request (GitHub PR, GitLab MR, etc.)
- `issue` — a tracking item

Operations on artifacts: `create`, `list`, `read`, `update`, `comment`,
`label`, `close`, `reopen`.

## Harness

The `harness` is the bounded agent execution subsystem. It composes prompts,
invokes an agent backend (codex, aider, etc.), and produces structured outcomes.

## Current Policy

Current default mappings are:

- `github` -> `github.com` + `gh`
- `gitlab` -> `gitlab.com` + `glab`
- `codeberg` -> `codeberg.org` + `fj`
- `gitea` -> `gitea.com` + `tea`
- `forgejo` -> explicit `host=` and a compatible CLI

For GitHub via `gh`, Rincon currently uses:

- `label` as the primary public tag, defaulting to `rincon`
- `marker` as a hidden HTML comment appended to the body
