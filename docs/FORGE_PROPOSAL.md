# Proposal: Promote `bin/forge` to the Identity and Credentials Layer

## Summary

Move auth, token minting, setup wizards, and forge-reachability checks out of
`bin/rincon` and into `bin/forge`. The result is three binaries with three
distinct domains: `bin/forge` owns *who and where*, `bin/rincon` owns *what*
(forge-side operations), and `bin/rincon-run` owns *how* (bounded agent
execution). One-way dependency: `rincon-run → rincon → forge → adapter`.

## Current State

`bin/forge` today is a tight lookup tool over `forges.config` — given a key,
hostname, or dotted `key.field`, it returns the corresponding value. No
network, no credentials, no side effects.

`bin/rincon` today carries three mixed responsibilities:

1. **Dispatch** — parse `action [key=value ...]`, resolve forge via
   `bin/forge`, exec the correct adapter (`bin/<cli>.sh`).
2. **Auth** — GitHub App setup wizard, `ensure_setup`, `mint_token`,
   credential file management under `~/.config/rincon/`.
3. **Diagnostics** — `verify`, `check-auth`, `check-all`, `diagnostics`.

`bin/rincon-run` today is the harness: prompt composition, sandboxed codex
execution, JSON outcome emission. It calls `bin/rincon mint_token` directly
to obtain a GitHub token.

## Proposed Layout

### `bin/forge` — identity and credentials

Extend `bin/forge` with all credential-related actions. Proposed surface:

```
bin/forge lookup   forge=github [field=host|cli|...]    # existing
bin/forge host     forge=github                         # existing
bin/forge cli      forge=github                         # existing
bin/forge token    forge=github repo=OWNER/REPO         # new (from rincon mint_token)
bin/forge setup    forge=github                         # new (from rincon github_app / setup_wizard)
bin/forge ensure   forge=github                         # new (from rincon ensure_setup / ensure_github_app)
bin/forge verify   forge=github [repo=OWNER/REPO]       # new (auth + reachability)
bin/forge shell    forge=github                         # new (from rincon shell — exec with GH_TOKEN)
```

Credential files stay at `${XDG_CONFIG_HOME:-$HOME/.config}/rincon/` for now
to avoid a migration; renaming the directory to `forge/` is a separate
decision. All forge-specific auth logic (JWT minting via openssl, installation
token exchange, token caching) moves into `bin/forge` or into per-forge helper
scripts it sources.

### `bin/rincon` — artifact toolkit

After auth leaves, `bin/rincon` is exactly the common layer. Proposed surface:

```
bin/rincon create     forge=... artifact=issue|pull_request ...
bin/rincon update     forge=... artifact=... id=N ...
bin/rincon read       forge=... artifact=... id=N
bin/rincon list       forge=... artifact=... [label=... state=...]
bin/rincon comment    forge=... artifact=... id=N body=...
bin/rincon link       forge=... from=... to=...
bin/rincon label      forge=... artifact=... id=N add=... remove=...
bin/rincon close      forge=... artifact=... id=N
bin/rincon reopen     forge=... artifact=... id=N
bin/rincon verify     forge=... artifact=...            # adapter correctness
```

Internally it calls `bin/forge token` for credentials and `bin/forge cli` /
`host` for routing, then execs the adapter. It no longer knows anything about
JWTs, installation IDs, or PEM files.

### `bin/rincon-run` — harness

No surface change. Internally it replaces `bin/rincon mint_token` with
`bin/forge token`, and calls `bin/rincon create|comment|update` to finalize
outcomes. Never talks to `bin/forge` for identity beyond token acquisition.

## Outcomes

**Clean mental model.** Each binary corresponds to a distinct noun. A new
contributor can answer "where does X live?" by asking "is X about identity,
forge operations, or agent execution?" and get the right file on first try.

**Coherent identity layer.** `bin/forge token` is reusable by any tool, not
just `bin/rincon`. A future `bin/forge-mirror`, an ad-hoc shell script, or a
systemd unit wanting a short-lived token all call the same interface.

**Split diagnostics by scope.** `bin/forge verify` answers "is my auth
working?"; `bin/rincon verify` answers "does the adapter implement this
action correctly?"; `bin/rincon-run verify` answers "can the harness compose
a prompt and launch codex?" Each verify has an unambiguous owner.

**Per-forge auth extensibility.** Adding GitLab or Gitea auth becomes a
matter of extending `bin/forge`, not `bin/rincon`. The dispatcher stays
identity-agnostic; the identity layer grows per forge family.

**Smaller `bin/rincon`.** The dispatcher shrinks to its essential job and
becomes easier to audit for shell correctness and adapter-routing behavior.

## Tradeoffs

**`bin/forge` stops being a grep over a config file.** It gains a dependency
on openssl (for JWT signing), curl (for GitHub API calls), jq (for response
parsing), and cache directory management. The "it's just lookup" simplicity
is gone. This is the central cost; accept it because the identity layer is
the part that genuinely earns complexity.

**Migration effort is non-trivial.** Every caller of `bin/rincon mint_token`,
`bin/rincon github_app`, `bin/rincon ensure_setup`, `bin/rincon verify`,
`bin/rincon shell`, and the setup-wizard prompts must move. The Justfile
changes. `bin/rincon-run` changes. Existing user muscle memory breaks.

**Two verify actions with overlapping names.** `bin/forge verify` and
`bin/rincon verify` target different layers but sound similar. Needs clear
docs and distinct failure messages, or users will conflate them.

**Credential file location is ambiguous.** Files live under
`~/.config/rincon/` but will be read and written by `bin/forge`. Either
leave the path as-is (simple, slightly weird) or migrate to
`~/.config/forge/` (principled, but a breaking change for existing users
and a second migration on top of the code move).

**Risk of scope creep in `bin/forge`.** Once it owns identity, there is
pressure to add forge-specific capability queries ("does this forge support
draft PRs?"), rate-limit handling, pagination helpers. Draw a line: `bin/forge`
answers identity and credential questions; anything about artifact shape or
adapter behavior stays in `bin/rincon` or the adapter.

## Migration Sketch

1. Introduce the new `bin/forge` actions (`token`, `setup`, `ensure`,
   `verify`, `shell`) as wrappers that shell out to the existing
   `bin/rincon` implementations. No behavior change.
2. Move the implementation bodies into `bin/forge` (or helper scripts it
   sources); reduce the `bin/rincon` actions to thin forwarders that call
   `bin/forge`.
3. Update `bin/rincon-run` and the Justfile to call `bin/forge` directly.
4. Remove the `bin/rincon` forwarders; drop auth-related actions from its
   usage text and docs.
5. Decide separately whether to move the credential directory to
   `~/.config/forge/`.

Each step leaves the system working. The user-visible surface stabilizes
after step 4.

## Open Questions

- Should `bin/forge` cache tokens on disk, in memory per-invocation, or
  not at all? Current behavior is per-invocation mint; caching is a
  separate design decision regardless of where the code lives.
- Does the setup wizard stay interactive, or grow a non-interactive
  `bin/forge setup forge=github --from-env` mode for CI bootstrap?
- Is `bin/forge shell` (exec a child process with `GH_TOKEN` exported)
  still useful, or superseded by `bin/forge token` + shell-side `export`?
