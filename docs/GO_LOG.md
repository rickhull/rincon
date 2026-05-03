# Go Absorption Log

Rincon has replaced its POSIX shell implementation with Go. All 25 actions are handled natively by the Go binary at `cmd/rincon/main.go`. The `lib/` directory (16 files, ~1800 lines) and `bin/rincon.shell` have been deleted.

## Plan

The full plan is at `~/.claude/plans/zippy-inventing-marble.md`. Eight phases, dependency-ordered:

1. Wire adapter into main binary (CRUD + dry-run)
2. Diagnostics + tools
3. Verify functions
4. Forge metadata
5. Auth cache + JWT + mint\_token
6. Auth setup wizard
7. Harness
8. Remove shell delegation

Design decisions made up front:

- JWT signing uses Go `crypto/rsa` — no openssl subprocess
- `bin/forge` stays as awk; Go calls it as subprocess (not in `lib/`)
- HTTP calls use `net/http` — no curl subprocess
- Interactive I/O uses injectable `io.Reader`/`io.Writer` for testability

## Accomplished

All 8 phases are complete. **98 tests passing** across 7 packages (22 baseline + 76 new). The Go binary handles all 25 actions natively with no shell delegation.

**Phase 1 — CRUD + dry-run.** `adapter/dryrun.go` ports `lib/artifact/create.sh`. `cmd/rincon/main.go` dispatches create, read, list, select, comment, update, label, close, reopen through `adapter.GitHubAdapter` directly. The dry-run tests went from ~0.6s to 0.00s (no subprocess overhead).

**Phase 2 — Diagnostics.** `internal/diagnostics/` ports `lib/diagnostics.sh`. `tools` and `diagnostics` actions are now Go-native.

**Phase 3 — Verify functions.** `adapter/verify.go` ports verify\_auth, verify\_git, verify\_repo, verify\_label, verify\_all, status\_base, status\_tools, and list\_repos from `lib/adapter/github.sh` (455 lines). All verify actions wired into main.go.

**Phase 4 — Forge metadata.** `internal/forge/resolve.go` ports `lib/forge_meta.sh` (17 lines). Calls `bin/forge` as subprocess for hostname/cli resolution.

**Phase 5 — Auth.** `internal/auth/cache.go` ports `lib/auth/cache.sh` (token cache with expiry). `internal/auth/jwt.go` ports `lib/auth/github.sh` (89 lines) — RS256 JWT signing via `crypto/rsa`, GitHub API calls via `net/http`, token minting with cache. `mint_token` and `shell` actions wired into main.go.

**Phase 6 — Auth setup wizard.** `internal/auth/setup.go` ports `lib/auth/setup.sh` (261 lines, 10-step interactive wizard). Uses shared `bufio.Reader` for all interactive I/O through injectable `io.Reader`/`io.Writer`. Path helpers (`configDir`, `configFilePath`, `pemFilePath`) extracted for reuse by `jwt.go`. Wires `setup_wizard`, `ensure_setup`, `start_over`.

**Phase 7 — Harness.** `internal/harness/` ports `lib/harness.sh` (187 lines).
`Backend` interface with `CodexBackend` implementation. Mode-to-sandbox mapping
for codex (`dev`→`danger-full-access`, `run`/`research`→`workspace-write`).
Outcome JSON written via `encoding/json`. Wires `run` and `run_check`.

Later replaced by the generic runner: `Backend` interface and `HarnessName`
enum deleted; harness invocation now reads from `.rincon.toml` `[harness]`
block. See `docs/HARNESS_PROPOSAL.md`.

**Phase 8 — Remove shell delegation.** Deleted `delegateToShell()` from main.go. Deleted `bin/rincon.shell`, `bin/gh.sh`, and all 16 `lib/*.sh` files. Removed `shellcheck` from Justfile. Expanded `go-test` to run `go test ./...`.

### Go packages

```
cli/                         arg parsing, validation, normalization, errors, usage
adapter/                     GitHubAdapter: CRUD, dry-run, verify, status
internal/auth/               token cache, JWT signing, mint_token, setup wizard
internal/diagnostics/        tools and diagnostics reporting
internal/forge/              forge metadata resolution via bin/forge
internal/harness/            generic runner, RunCheck, RunTask
internal/rincon/             subprocess client, fakegh mock, baseline tests
cmd/rincon/                  Go binary entry point
```

## Post-Absorption Cleanup

Forge metadata was later embedded into `internal/forge/forges.config` and exposed through `rincon forge ...`. The external `etc/forges.config` data file and `bin/forge` helper were removed from the current runtime surface.
