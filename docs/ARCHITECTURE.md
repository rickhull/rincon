# Architecture

Rincon is now a Go CLI. Forge metadata is embedded in the Go binary and exposed
through `rincon forge ...`. The previous POSIX shell implementation was
absorbed into Go; historical shell migration notes live in `docs/PROPOSAL_LOG.md`
and `docs/GO_LOG.md`.

## Dispatch Flow

1. `cmd/rincon/main.go` receives `action [key=value ...]` arguments.
2. Namespaced commands are normalized, e.g. `auth token` -> `mint_token` and
   `verify all` -> `verify_all`.
3. `cli.ParseArgs` applies defaults from `cli.DefaultConfig`, overlays
   `RINCON_*` environment variables, then applies explicit `key=value` args.
4. `cmd/rincon` dispatches through a single `actionHandlers` table.
5. Handler packages perform the work and write either text output or JSON.

The public CLI deliberately keeps the old shell-friendly `key=value` shape. The
implementation should prefer typed Go internals behind that boundary.

## Project Identity

Rincon is a Go CLI application, not a Go library. The intended public surface
is the `rincon` command, its `key=value` argument shape, its `.rincon.toml` and
`RINCON.md` conventions, and its documented artifact vocabulary (`issue`,
`pull_request`). Go packages are deliberately kept under `internal/` so they
cannot be imported by external modules; no current Go package API is part of
the public surface.

## Module Layout

```text
cmd/rincon/
  main.go            executable entry point and action handler table

internal/cli/
  cli.go             Config, defaults, env overlay, key=value parsing, usage
  normalize.go       namespaced command normalization
  validate.go        action/key validation helpers
  errors.go          structured fatal error codes

internal/adapter/
  adapter.go         domain types (Artifact, Capabilities, VerifyReport,
                     UnsupportedError) and NewAdapter factory
  runner.go          Runner interface and ExecRunner for subprocess execution
  gh.go              gh CLI adapter (GHAdapter): issue/PR operations
  dryrun.go          dry-run JSON payloads
  verify.go          auth/git/repo/label/status checks

internal/auth/
  cache.go           XDG token cache
  jwt.go             GitHub App JWT and installation token minting
  setup.go           interactive GitHub App setup wizard

internal/diagnostics/
  diagnostics.go     local paths, systemd, tool availability

internal/forge/
  forges.config      embedded forge metadata source
  metadata.go        metadata parsing, lookup, enablement state
  command.go         `rincon forge ...` command implementation
  resolve.go         forge/host/cli defaults from embedded metadata

internal/harness/
  harness.go         backend abstraction, prompt loading, outcome writing
  aider.go           aider backend
  codex.go           codex backend

internal/rincon/
  client.go          subprocess client used by CLI-level tests
  fakegh.go          fake gh compiler/helper for tests
  testdata/fakegh/   Go fake for gh command responses

bin/
  rincon             ignored build artifact from go-build
```

## Adapter Boundary

Forge operations go through `internal/adapter`. The current entry point is:

```go
a, err := adapter.NewAdapter(cfg, nil) // nil Runner → ExecRunner
```

`NewAdapter` dispatches on `cfg.CLI`. Only `gh` is implemented; other values
return `*adapter.UnsupportedError`. The factory returns `*GHAdapter` today; a
polymorphic `Adapter` interface is deferred until a second implementation
(`glab`, `tea`) earns it.

Subprocess execution is isolated behind `adapter.Runner`. `GHAdapter` and its
verify helpers invoke `gh` and `git` through the runner, so tests can inject
fakes without compiling a `gh` replacement onto `PATH`. Production callers use
`ExecRunner` implicitly by passing `nil`.

Typed domain vocabulary (`Artifact`, `ArtifactKind`, `Capabilities`,
`VerifyReport`) lives in `adapter.go` as the target shape for future migration
away from `map[string]any` returns. Current method signatures still return
untyped maps; `main.go` encodes those directly as JSON.

## Build And Test Entry Points

- `just build` or `just go-build`: build `bin/rincon`.
- `just test` or `just go-test`: run local Go tests.
- `just check`: build, verify the adapter through the CLI, then run Go tests.
- `just fmt`: run `gofmt` over Go source directories.
- `just install`: install to `~/.local/lib/rincon` and create PATH wrappers.

`bin/rincon` must not be committed. It is ignored by `.gitignore`.

## Runtime Conventions

- CLI arguments use `key=value` for easy shell/systemd integration.
- Environment defaults use `RINCON_*` names.
- Config and credentials default to `${XDG_CONFIG_HOME:-$HOME/.config}/rincon`.
- Forge metadata is embedded from `internal/forge/forges.config`; no external
  forge data file is required at runtime.
- GitHub operations currently use the `gh` CLI rather than direct GraphQL/REST
  for issue and PR CRUD.
- GitHub App token minting uses Go `net/http` and `crypto/rsa` directly.
- Harness backends are selected by `harness=aider|codex`.
