# GitLab

## Authentication Setup

GitLab does not have a GitHub App model. Authentication uses a personal access
token (PAT) or project access token, set via environment variable. There is no
RSA private key, no JWT signing, no app registration wizard, and no
installation scoping. A single token grants access to everything the token's
scopes allow.

| Variable | Notes |
|---|---|
| `GITLAB_TOKEN` | Primary. Overrides stored credentials. |
| `GITLAB_ACCESS_TOKEN` | Alias for `GITLAB_TOKEN`. |
| `OAUTH_TOKEN` | OAuth token (same effect). |

Token precedence: env vars > stored credentials (`glab auth login`) > CI job
token.

### Create a project access token

On your GitLab project: **Settings → Access Tokens**

- **Role**: Developer (or higher)
- **Scope**: `api`
- **Expiration**: up to 1 year on gitlab.com (longer on self-hosted instances)

Copy the token value (`glpat-...`). It is shown only once.

### Store the token

Add it to `~/.config/rincon/rincon.config` (mode 600, not checked into any repo):

```
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
```

This is the same file that stores GitHub credentials (`RINCON_GH_CLIENT_ID`,
etc.). Rincon reads it on each invocation and exports the token to the
environment before running `glab` commands.

### Repo-level policy

Create `.rincon.toml` in your repo root (checked in, no secrets):

```toml
forge = "gitlab"
repo = "owner/repo"
artifact = "issue"
label = "rincon"
```

This tells Rincon *what* to do. The `rincon.config` file tells Rincon *how to
authenticate*. Secrets never enter the repo.

### systemd timers

No additional setup. The service runs as your user and reads the same
`~/.config/rincon/rincon.config`. As long as the token has not expired, the
timer will work. Set a calendar reminder to rotate the token before it expires.

### How this differs from GitHub

| | GitHub | GitLab |
|---|---|---|
| Credential | RSA private key (`rincon.pem`) | Project access token |
| Setup | `rincon auth setup` wizard | Manual token creation on GitLab |
| Token lifetime | 1 hour (auto-minted from key) | Up to 1 year (manual rotation) |
| Auto-refresh | Yes (JWT → installation token) | No |
| Stored in | `~/.config/rincon/rincon.pem` | `~/.config/rincon/rincon.config` |

## Forge Resolution

Rincon's forge metadata already maps 8 GitLab instances:

```
gitlab        → gitlab.com
freedesktop   → gitlab.freedesktop.org
gnome         → gitlab.gnome.org
kde           → invent.kde.org
debian        → salsa.debian.org
haskell       → gitlab.haskell.org
videolan      → code.videolan.org
archlinux     → gitlab.archlinux.org
```

All resolve to `cli=glab`. Pass `forge=gitlab` (or any of the above keys) and
Rincon fills in `host` and `cli` automatically.

## CLI Differences: gh vs glab

### Flag mapping

| Concern | `gh` | `glab` |
|---|---|---|
| JSON output | `--json number,title,...` | `--output json` (returns all fields) |
| Pagination | `--limit N` | `--per-page N` |
| State: open | `--state open` | default (no flag) |
| State: closed | `--state closed` | `--closed` |
| State: all | `--state all` | `--all` |
| Body text | `--body` | `--description` |
| Comment body | `--body` | `--message` |
| Base branch | `--base` | `--target-branch` |
| Head branch | `--head` | `--source-branch` |
| Add label | `--add-label` | `--label` |
| Remove label | `--remove-label` | `--unlabel` |

### Subcommand mapping

| Operation | `gh` | `glab` |
|---|---|---|
| Issue view | `gh issue view ID --json ...` | `glab issue view ID --output json` |
| Issue list | `gh issue list --state open --json ...` | `glab issue list --output json` |
| Issue create | `gh issue create --title ... --body ...` | `glab issue create --title ... --description ...` |
| Issue comment | `gh issue comment ID --body ...` | `glab issue note ID --message ...` |
| Issue edit | `gh issue edit ID --title ...` | `glab issue update ID --title ...` |
| Issue close | `gh issue close ID` | `glab issue close ID` |
| Issue reopen | `gh issue reopen ID` | `glab issue reopen ID` |
| MR view | `gh pr view ID --json ...` | `glab mr view ID --output json` |
| MR list | `gh pr list --json ...` | `glab mr list --output json` |
| MR create | `gh pr create --base ... --head ...` | `glab mr create --target-branch ... --source-branch ...` |
| MR comment | `gh pr comment ID --body ...` | `glab mr note create ID --message ...` |
| MR edit | `gh pr edit ID --title ...` | `glab mr update ID --title ...` |
| MR close | `gh pr close ID` | `glab mr close ID` |
| MR reopen | `gh pr reopen ID` | `glab mr reopen ID` |
| Artifact: pull_request | `pr` | `mr` |

### JSON field name differences

`gh --json` lets you select specific fields. `glab --output json` returns all
fields with different names:

| Concept | `gh` field | `glab` field |
|---|---|---|
| Issue/MR number | `number` | `iid` |
| Body text | `body` | `description` |
| URL | `url` | `web_url` |
| Created at | `createdAt` | `created_at` |
| Head branch | `headRefName` | `source_branch` |
| Base branch | `baseRefName` | `target_branch` |
| State value | `OPEN`, `CLOSED` | `opened`, `closed` |

Rincon's `GLabAdapter` translates these back to the same output structure used
by the `GHAdapter`, so consumers don't need to handle field name differences.

### Inconsistent short flags in glab

The short flag for `--output` varies by command in glab (`-O` on `issue list`,
`-F` on most others). Rincon uses the long form `--output json` everywhere.

## Commands

```sh
# Auth
rincon verify auth forge=gitlab                    # verify glab auth works

# Operations
rincon list forge=gitlab repo=OWNER/REPO artifact=issue
rincon list forge=gitlab repo=OWNER/REPO artifact=pull_request
rincon create forge=gitlab repo=OWNER/REPO artifact=issue \
    title="..." body="..."
rincon create forge=gitlab repo=OWNER/REPO artifact=pull_request \
    title="..." body="..." head_branch=my-branch
rincon comment forge=gitlab repo=OWNER/REPO artifact=issue id=42 \
    comment_body="..."

# Verification
rincon verify auth forge=gitlab
rincon verify repo forge=gitlab repo=OWNER/REPO
rincon verify all forge=gitlab repo=OWNER/REPO

# Dry run
rincon create forge=gitlab repo=OWNER/REPO artifact=issue \
    dry_run=1 title="..." body="..."
```

## Repositories

GitLab has no equivalent to GitHub's app installation model. `list_repos` uses
`glab api /projects?membership=true` to list projects the token can access.

## Security Posture

- Compromised token → access scoped to token's permissions, revocable on the
  GitLab instance
- No private key to guard (unlike GitHub's RSA PEM file)
- Token scope should be limited to `api` (or narrower) at creation time
- Use project-level access tokens when possible

## References

- [glab manual](https://gitlab.com/gitlab-org/cli/-/tree/main/docs/source)
- [glab auth login](https://gitlab.com/gitlab-org/cli/-/blob/main/docs/source/auth/login.md)
- [GitLab personal access tokens](https://docs.gitlab.com/ee/user/profile/personal_access_tokens.html)
