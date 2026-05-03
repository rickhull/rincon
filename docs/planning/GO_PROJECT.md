# Go Project Shape — Residual

Implementation status of the earlier `internal/` boundary plan:

- `cli/` → `internal/cli/` — done
- `adapter/` → `internal/adapter/` — done
- `go list ./...` reports only `cmd/rincon` and `internal/...` — done

The working-doc description of the current layout and the "Rincon is a CLI,
not a library" identity principle has been promoted to
`docs/ARCHITECTURE.md`.

What remains:

## Document Install Path

Before the first public semver tag, document the canonical command install
path in `README.md`:

```sh
go install github.com/rickhull/rincon/cmd/rincon@v0.1.0
```

Do not document imports from implementation packages.

## Tag Only After Boundary Cleanup

Before the first public semver tag:

- confirm no docs imply `adapter` or `cli` are public libraries
- confirm README install guidance points at `cmd/rincon`
- confirm the adapter boundary has absorbed at least one non-GH adapter, so
  that whatever shape gets frozen is not purely GitHub-shaped

## Future Public API

If a Go API becomes useful later, introduce it deliberately. Possible future
public packages:

- `rincon` for a small orchestration API
- `rincon/config` for typed config loading
- `rincon/artifact` for stable artifact types

Do not promote these until there is a concrete external user and a willingness
to maintain compatibility.

The default answer for now is: Rincon is a Go CLI application, not a Go
library.
