# Architecture

Rincon is an async delegation framework that runs coding agents on schedule. It
is a Go CLI. Forge metadata is embedded in the Go binary and exposed through
`rincon forge ...`. The previous POSIX shell implementation was absorbed into
Go; historical shell migration notes live in `docs/PROPOSAL_LOG.md` and
`docs/GO_LOG.md`.

## Design philosophy

Agents like Claude Code, Codex, and Gemini work at human-scale throughput. They
are faster than a human at some tasks (searching codebases, generating
boilerplate) and slower at others (queuing for model capacity, getting stuck in
loops). In aggregate, the work rate is comparable to a competent human.

Sync tools (Claude Code, Codex, Cursor) pair the human and agent in a tight
interactive loop. The human waits while the agent works. The experience is
limited by the agent's throughput and the human's attention span.

Rincon takes the same human-scale throughput and decouples it from the human's
time. The agent works on schedule — hourly, daily, on commit, on event. The
human reviews outcomes, not processes. This is async delegation: the same work,
a fundamentally different experience.

The async model unlocks things that don't work in sync:

- **Patience is free.** Rate-limited by a free API tier? Retry next cycle. No
  human is blocked. This makes free-tier providers production-viable.
- **Coverage compounds.** You'd never sit and watch an agent check for
  misspellings every morning. But if it just happens, that's valuable.
- **Scale is horizontal.** Multiple agents can work different repos and tasks
  simultaneously because none need human attention while running.
- **Consistency is automatic.** The agent applies the same standards every time,
  without fatigue, across every repo, on every cycle.

Rincon does not promise speed. It promises availability, consistency, and
decoupling from human time.

## Dispatch Flow

1. `cmd/rincon/main.go` receives `action [key=value ...]` arguments.
2. Namespaced commands are normalized, e.g. `auth token` -> `mint_token` and
   `verify all` -> `verify_all`.
3. `cli.ParseArgs` applies defaults from `cli.DefaultConfig`, overlays
   `RINCON_*` environment variables, then applies explicit `key=value` args.
4. `cmd/rincon` dispatches through a single `actionHandlers` table.
5. Handler packages perform the work and write either text output or JSON.

The `capabilities` action reads the embedded catalog, probes which harness
binaries are on PATH, and prints a table of per-capability availability.
Catalog entries live in `internal/capabilities/catalog.go`. The companion
`do` action dispatches a single capability end-to-end — see
`docs/CAPABILITIES.md`.

The public CLI deliberately keeps the old shell-friendly `key=value` shape. The
implementation should prefer typed Go internals behind that boundary.

## Project Identity

Rincon is a Go CLI application, not a Go library. The intended public surface
is the `rincon` command, its `key=value` argument shape, its `.rincon.toml` and
`RINCON.md` conventions, and its documented artifact vocabulary (`issue`,
`pull_request`). Go packages are deliberately kept under `internal/` so they
cannot be imported by external modules; no current Go package API is part of
the public surface. No public Go API is planned until there is a concrete
external user and a willingness to maintain compatibility.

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
  adapter.go         adapter interface, domain types, UnsupportedError,
                     NewAdapter factory
  runner.go          Runner interface and ExecRunner for subprocess execution
  gh.go              gh CLI adapter (GHAdapter): issue/PR operations
  glab.go            glab CLI adapter (GitLab)
  fj.go              fj CLI adapter (Forgejo/Codeberg)
  tea.go             tea CLI adapter (Gitea)
  dryrun.go          dry-run JSON payloads
  verify.go          auth/git/repo/label/status checks
  *_verify.go        adapter-specific verify helpers

internal/auth/
  cache.go           XDG token cache
  jwt.go             GitHub App JWT and installation token minting
  setup.go           interactive GitHub App setup wizard

internal/probe/
  probe.go           typed Status (ok/missing/invalid/error), Result struct
  binary.go          BinaryProbe — PATH lookup via exec.LookPath
  network.go         NetworkProbe — DNS, TCP, HTTP reachability; injectable test vars
  file.go            FileProbe — exists/readable/writable/executable checks
  env.go             EnvProbe — presence-only env var check; value never read
  key.go             KeyProbe — authenticated HTTP probe (bearer/x-api-key/query);
                     ProviderKeyProbes map; ProbeForProvider()

internal/diagnostics/
  diagnostics.go     local paths, systemd, tool availability
  reachability.go    provider and forge endpoint reachability probes;
                     level=network/auth/key/model; harnessSpecs expands
                     multi-provider harnesses; groq and openrouter model-stage probes

internal/readiness/
  readiness.go       local-level readiness snapshot for setup/status views:
                     project, tools, harness PATH, provider key presence,
                     capability tier rollups, route fact structs

internal/queue/
  queue.go           work-item selection for tick; first selector maps oldest
                     labeled forge issue to triage_issue

internal/state/
  state.go           per-repo run lock and .rincon/state.json atomic writes

internal/provider/
  catalog.go         Model, Provider, Kind, LLMHints types; Lookup, All, ResolveKey, LookupModel
  catalog_generated.go  generated by snorkel exhale: models map + providers map
  models.json        pi model catalog JSON (from snorkel inhale)
  providers.overlay  hand-maintained overlay for fields pi doesn't carry
  llm.go             LLMPluginPackage, LLMKeyEnvMapping, QualifyModel, NativeModelID, InferProvider
  models.go          runtime /models fetching and caching (FetchModels, ReadCache, filters)

internal/forge/
  forges.config      embedded forge metadata source
  metadata.go        metadata parsing, lookup, enablement state
  command.go         `rincon forge ...` command implementation
  resolve.go         forge/host/cli defaults from embedded metadata

internal/harness/
  harness.go         generic runner, built-in harness defaults, outcome writing;
                     applyLLMKeyEnv bridges standard API key vars to llm plugin vars
  do.go              `rincon do` execution path (catalog → harness → input → exec)
  tokens.go          capability-derived token resolvers ({codex_sandbox}, {pi_tools},
                     {community_model}, {llm_model}, {provider_slug})
  gemini.go          .gemini/settings.json read/write for headless auth
  prompts/           legacy `rincon run` task prompts (preamble + body)

internal/config/
  config.go          .rincon.toml loading and writing (forge, agent, queue,
                     state, guardrails, HarnessConfig map keyed by name)

internal/project/
  project.go         target repo discovery: walk upward for .rincon.toml,
                     then fall back to git worktree root

internal/capabilities/
  catalog.go         v1 capability catalog (21 Entry structs: Tier A/B/C)
  lookup.go          by-name catalog lookup (FindEntry)
  prompt.go          embedded Tier A prompt loader (LoadPrompt)
  prompts/           embedded Tier A prompt templates (one .txt per Tier A capability)
  probe.go           harness availability via BinaryProbe; per-capability resolution
  keys.go            provider key presence via EnvProbe (presence-only, value never read)
  report.go          rincon capabilities table output

internal/git/
  git.go             git subprocess helpers

internal/rincon/
  client.go          subprocess client used by CLI-level tests
  fakegh.go          fake gh compiler/helper for tests
  testdata/fakeglab/ Go fake for glab command responses
  testdata/faketea/  Go fake for tea command responses
  testdata/fakegh/   Go fake for gh command responses

bin/
  rincon             ignored build artifact from go-build
```

## Typed Enums

Closed-set values that drive control flow are typed, not raw strings:

- `ArtifactKind`, `StateKind`, `RunMode` — in `internal/cli/kinds.go`
- `ActionName`, `CLIName`, `ForgeKey` — in `internal/cli/kinds.go`
- `FatalCode` — in `internal/cli/errors.go`
- `OutcomeStatus` — in `internal/harness/harness.go`
- `Tier` — in `internal/capabilities/catalog.go`

Each type has a `Parse*` helper at the input boundary and a `String()` method.
Values that are user data, free-form identity, or open-ended remain untyped
strings.

## Adapter Boundary

Forge operations go through `internal/adapter`. The current entry point is:

```go
a, err := adapter.NewAdapter(cfg, nil) // nil Runner → ExecRunner
```

`NewAdapter` dispatches on `cfg.CLI` and currently supports `gh`, `glab`,
`fj`, and `tea`. Unknown CLIs return `*adapter.UnsupportedError`.

`adapter.Adapter` is the shared interface for artifact operations, dry-run
payloads, verification, status reporting, and repo listing. The concrete
adapters are:

- `GHAdapter` for GitHub through `gh`
- `GLabAdapter` for GitLab through `glab`
- `FJAdapter` for Forgejo/Codeberg through `fj`
- `TeaAdapter` for Gitea through `tea`

Subprocess execution is isolated behind `adapter.Runner`. The CLI-backed
adapters invoke their respective binaries through the runner, so tests can
inject fakes without compiling replacements onto `PATH`. Production callers use
`ExecRunner` implicitly by passing `nil`.

`go-gh` exists, but it does not buy a separate adapter path here. It still
shells to `gh` for parts of the workflow, so adopting it would add a special
case without a tangible boundary benefit.

Typed domain vocabulary (`Artifact`, `ArtifactKind`, `Capabilities`, and the
verify/status report structs) lives in `adapter.go`. Some adapter methods
still return untyped maps or strings, so the next cleanup is to tighten that
surface further without changing the CLI contract.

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
- GitHub, GitLab, Forgejo/Codeberg, and Gitea operations currently use their
  respective CLIs rather than direct GraphQL/REST for issue and PR CRUD.
- GitHub App token minting uses Go `net/http` and `crypto/rsa` directly.
- Harness invocations are defined as Go struct literals in
  `internal/harness/harness.go` and overlaid with any
  `[harness.<name>]` blocks in `.rincon.toml`. Override is wholesale
  per name; see `docs/HARNESS_TUNING.md`.
- Tier A capabilities ship with embedded prompt templates under
  `internal/capabilities/prompts/`; `rincon do <name>` composes prompt
  + prepared input and execs the resolved harness.
