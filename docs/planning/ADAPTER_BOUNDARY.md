# Adapter Boundary — Residual

Status of the earlier adapter-boundary plan:

- Domain types (`Artifact`, `ArtifactKind`, `Capabilities`, `VerifyReport`,
  `UnsupportedError`) — **done**, in `internal/adapter/adapter.go`
- `Runner` / `ExecRunner` subprocess seam — **done**, in
  `internal/adapter/runner.go`; all `exec.Command` sites in `gh.go` and
  `verify.go` now go through the runner
- `NewAdapter(cfg, runner)` factory — **done**, dispatches on `cfg.CLI`;
  unknown CLIs return `*UnsupportedError`
- GitHub adapter renamed to reflect CLI specificity — **done**
  (`GitHubAdapter` → `GHAdapter`, `github.go` → `gh.go`)

The working-doc description of the adapter entry point, runner seam, and
file layout has been promoted to `docs/ARCHITECTURE.md`.

What remains:

## Adapter Interface

`NewAdapter` currently returns `*GHAdapter`. Introduce a polymorphic
`Adapter` interface when a second implementation lands — not before. An
interface with one implementation freezes whatever shape the single
implementation happens to have, which is precisely the problem this plan is
trying to avoid.

When the interface does land, target shape:

```go
type Adapter interface {
    Create(ctx context.Context) (Artifact, error)
    Read(ctx context.Context) (Artifact, error)
    List(ctx context.Context) ([]Artifact, error)
    Select(ctx context.Context) (*Artifact, error)
    Comment(ctx context.Context) error
    Update(ctx context.Context) error
    Close(ctx context.Context) error
    Reopen(ctx context.Context) error
    Label(ctx context.Context) error

    Verify(ctx context.Context) (VerifyReport, error)
    Capabilities() Capabilities
}
```

Migrating to this shape means replacing the current `map[string]any` returns
with typed `Artifact` values and collapsing `VerifyAuth` / `VerifyGit` /
`VerifyRepo` / `VerifyLabel` / `VerifyAll` into a single `Verify` returning
`VerifyReport`. `cmd/rincon/main.go`'s 26-entry action handler table will
need touch-ups where it currently indexes into the untyped maps.

## `glab` Vertical Slice

Implement a narrow GitLab path before implementing the full surface. Add a
`NewGLabAdapter` and dispatch it from `NewAdapter` on `cfg.CLI == "glab"`.

Suggested first slice:

- verify CLI exists
- verify auth
- list issues
- read issue
- comment on issue

Do not start with merge-request support. That will force terminology and
capability questions too early.

## `fj` Vertical Slice

Implement the smallest useful Codeberg/Forgejo path after `glab`.

Suggested first slice:

- verify CLI exists
- verify configured login
- list issues
- read issue
- comment on issue

Treat pull-request behavior as a separate capability because Tea support and
host behavior may vary.

## Artifact Vocabulary Across Forges

Rincon should keep `pull_request` as the internal artifact name even when the
underlying forge uses different terms. The adapter owns CLI-specific naming.

- GitHub: `pull_request` maps to `gh pr`
- GitLab: `pull_request` maps to `glab mr`
- Codeberg/Forgejo: `pull_request` maps to the corresponding `fj` command,
  when available

This keeps user-facing config stable:

```toml
[repo]
artifact = "pull_request"
```

## Auth Boundary

GitHub App token minting is GitHub-specific. It should not become Rincon's
general authentication story. For cross-forge support, auth should be
treated as adapter-owned behavior:

- `gh` may use existing GitHub CLI auth or a minted GitHub App token
- `glab` will usually rely on GitLab CLI auth or GitLab tokens
- `fj` will usually rely on Forgejo CLI configuration or host-specific tokens

Rincon should expose common verification results, but each adapter should
know how to check and prepare auth for its CLI.

## Harness Boundary

The harness side is healthier than the forge side because it already has a
backend interface. Still, it should avoid encoding aider or codex
assumptions into global config:

- model defaults should be backend-specific
- mode-to-flag translation should live inside each backend
- prompt composition should happen before backend execution
- backend results should be structured enough for reporting and outcomes

Target shape:

```go
type Backend interface {
    Check(ctx context.Context) error
    Run(ctx context.Context, cfg Config, prompt string) (Result, error)
}
```

Where `Result` can eventually include exit code, summary, changed files,
branch, commit, output path, and error classification.

## `go-gh`

Do not adopt `go-gh` before the adapter boundary is stable across at least
two forge CLIs.

- `go-gh` only helps GitHub
- adopting it now would make `gh` special while Rincon is trying to support
  `gh`, `glab`, and `fj` symmetrically
- it does not solve the cross-forge adapter model
- the `gh` adapter can switch to `go-gh` later without changing the adapter
  package's public surface, once that surface is meaningful

## Success Criteria

The adapter boundary is healthy when:

- `cfg.CLI` determines the adapter used for artifact operations
- `gh`, `glab`, and `fj` can be tested with the same fake runner mechanism
- unsupported actions fail with clear capability errors
- adapter methods return typed Rincon domain values
- GitHub App auth is isolated to the GitHub adapter path
- adding a new CLI does not require changing command handlers
- prompt and harness behavior do not depend on forge-specific details
