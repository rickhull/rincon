# Terminology

## Sync vs Async

**Sync** (synchronous) describes the interactive pairing mode used by tools
like Claude Code, Codex, and Cursor. The human and agent work together in a
tight loop. The human waits while the agent thinks, generates, and iterates.
Agent throughput is human-scale — fast at some things, slow at others, netting
out to roughly the speed of a competent human. The human is blocked during
agent work.

**Async** (asynchronous) describes Rincon's delegation mode. The same
human-scale throughput, decoupled from human attention. Tasks run on schedule.
The human reviews outcomes, not processes. Rate limits are retried next cycle.
Free tiers become viable because patience costs nothing.

The throughput is the same. The difference is whether the human is waiting.

## Delegation

Delegation is Rincon's core interaction pattern. The human defines a task,
assigns a schedule, and the agent executes asynchronously. This is analogous to
delegating to a remote team in a different timezone: write the brief, they work
while you sleep, you review in the morning.

Delegation is not automation. Automation implies deterministic, high-speed
execution. Delegation implies judgment, adaptability, and human-scale pacing.

## Forge

A `forge` is the repository-hosting family or named service Rincon targets.

Examples:

- `github`
- `gitlab`
- `codeberg`
- `gitea`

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

Hosted forges can supply a default host. Self-hosted families such as Gitea
generally require `host=` to be set explicitly.

## CLI

A `cli` is the major command-line client Rincon drives for a forge.

Examples:

- `gh`
- `glab`
- `fj`
- `tea`

Rincon's prototype targets major CLIs first. The internal adapter is the
implementation for a resolved `(forge, cli)` pair.

## Actions

Every Rincon command is a flat action name followed by optional `key=value`
arguments:

```
rincon <action> [key=value ...]
```

The only positional sugar is `run check` which normalizes to `run_check`.

## Verification Actions

Rincon exposes machine-readable verification actions that report environment,
auth, and target-repository state.

- `verify_auth` — auth and token status
- `verify_git` — local git repo state
- `verify_repo` — remote repo accessibility
- `verify_label` — label existence on repo
- `reachability` — network reachability across forge and harness/provider HTTP surfaces
- `verify_all` — aggregate preflight check

`verify_all` is the broad preflight action. It aggregates all checks for the
current `(forge, host, cli)` selection into one line-oriented report.

## Capacity vs Quota

These are different failure classes and should not be collapsed into one
"rate limit" bucket.

### Capacity

`capacity` means the upstream service or model route is temporarily unable
to serve the request, even though the route is otherwise valid.

Examples:

- provider overload
- temporary free-tier saturation
- transient `429` from a popular upstream free model

Capacity failures are:

- transient
- often not fully predictable
- usually retryable

### Quota

`quota` means the account, key, provider, or model has hit a known or
knowable usage limit.

Examples:

- per-model API-key limit
- per-provider API-key limit
- daily free-tier request cap

Quota failures are:

- more predictable than capacity failures
- useful for route selection and budgeting
- often avoidable with better preflight knowledge

Recommended Rincon distinction:

- `capacity failure` — valid route, transient upstream shortage
- `quota failure` — valid route, but consumption limit reached

## Reasoning vs Thinking

These terms are related but not interchangeable in Rincon.

### Reasoning

`reasoning` is a coarse model trait: the model is generally oriented toward
multi-step problem solving.

In Rincon, this is a broad capability signal used for filtering and ranking
candidate models. It is not enough to construct provider-specific request
parameters on its own.

### Thinking

`thinking` is typically a provider-specific product or API surface for exposing
or controlling reasoning behavior.

Depending on provider, thinking can mean:

- a specialized model variant
- a mode toggle
- a specific output/trace format
- provider-defined behavior that is not directly comparable across providers

In Rincon, thinking should be treated as contract-level behavior, not as a
synonym for reasoning.

### Reasoning Effort

`reasoning_effort` (or equivalent) is a request-time control parameter for
how much reasoning budget the model should spend.

Important: `reasoning=true` does not imply `reasoning_effort` is supported.
Support is provider+model specific and must be gated by explicit metadata or
runtime contract checks.

### Thinking Levels / Effort Levels

Terms like `low`, `medium`, `high`, or provider-specific level names represent
control values for reasoning/thinking budget. These are not universal enums.

In Rincon, levels should be treated as:

- provider-specific value sets
- model-scoped support
- subject to validation errors when sent to unsupported models

### Rincon usage rules

- Use `reasoning` for coarse capability selection only.
- Use explicit contract fields for request construction:
  - `SupportsReasoningEffort`
  - `ThinkingFormat`
  - `SupportedParameters`
  - `HasCompat`
- If support is unknown, prefer conservative behavior:
  - omit optional reasoning controls, or
  - run explicit probe/playtest first
- Classify unsupported-parameter responses as contract failures, not capacity
  failures.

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

## Issue

An `issue` is one specific kind of forge artifact.

Examples:

- a GitHub issue
- a GitLab issue
- a Codeberg issue

In Rincon, `issue` should be reserved for the forge-native tracking
artifact, not used as a generic word for any problem the agent notices.

## Finding

A `finding` is a discovered problem, discrepancy, observation, or
recommendation produced by a capability run.

Examples:

- a misspelling in a document
- a suspicious code path in a review
- an outdated reference in docs

A finding may lead Rincon to:

- create an `issue`
- update an existing `issue`
- emit a `report`
- or do nothing if the findings are empty or non-actionable

Recommended Rincon vocabulary:

- `finding` — what the agent discovered
- `issue` — the forge artifact that may be filed because of those findings
- `artifact` — the broader forge category containing `issue`,
  `pull_request`, and later others

## Harness

The `harness` is the bounded agent execution subsystem. It composes prompts,
invokes an agent command configured in `.rincon.toml`, and produces structured
outcomes.

## Service

A `service` is an LLM API surface that Rincon can route through. Services are
the current umbrella term for providers and gateways. This term is useful
during the pivot because providers and gateways expose similar operational
surfaces: API base, auth, model listing, reachability, harness support, and
route selection.

The term may change later. For now, `service` means "provider or gateway" and
does not imply that both are the same data type.

The pi catalog (`models.generated.ts`) provides a flat list of API surfaces and
their model IDs. Rincon's `snorkel exhale` classifies each entry as either a
provider or a gateway.

## Provider

A `provider` is where a model belongs. It owns model identity. In Rincon's
current catalog, a provider is also a direct API surface with its own
authentication, base URL, and model catalog.

Models come from providers. Gateways may expose provider models, but the
gateway does not become the model's provider.

Model IDs within a provider are flat (no provider-addressing namespace):

```
gemini-2.5-flash          # google provider
claude-sonnet-4-6          # anthropic provider
mistral-large-latest       # mistral provider
```

A provider's models are referenced by bare name within that provider's context,
or by qualified name (`provider/model`) when the provider is not yet
established.

Examples: `anthropic`, `google`, `openai`, `deepseek`, `mistral`, `xai`,
`zai`, `amazon-bedrock`, `cerebras`, `github-copilot`, `minimax`.

## Gateway

A `gateway` is an API surface that reaches models from one or more providers
through gateway-owned authentication and routing. Gateways are not providers:
they are access paths to provider-owned models.

Gateways often use **provider-addressing** — their model IDs carry an upstream
namespace prefix that identifies which provider the model belongs to.

### Upstream

An `upstream` is the provider that a gateway model originates from, as indicated
by the namespace prefix in the model ID. For gateways, the upstream is
identified by the first path segment before the `/`:

```
groq/meta-llama/llama-4-maverick-17b-128e-instruct
 ^       ^          ^
gateway upstream    model
```

The upstream is a logical provider identity, not necessarily a physical routing
target. Groq hosts `meta-llama` models on its own TPU infra — the upstream
identifies the model's origin, not where the inference runs.

### Gateway first-party models

A gateway may also serve its own first-party models without upstream addressing:

```
groq/compound             # groq's own model (no upstream)
openrouter/free           # openrouter's own meta-router
```

These are bare model names within the gateway's namespace.

For these models, the gateway is acting as the provider of that model identity.
Rincon still represents the access surface as a gateway because the service as
a whole has gateway semantics.

### The gateway/provider distinction

The litmus test is **provider-addressing**: does the service use model IDs that
carry an upstream provider namespace (e.g., `meta-llama/`, `qwen/`,
`anthropic/`)? If yes, it's a gateway. If the model namespace is flat
(regardless of who originally trained the model), it's a provider.

- `groq` is a **gateway**. It hosts third-party models on its own infra but
  uses upstream-addressed model IDs (`meta-llama/llama-4-maverick-...`,
  `moonshotai/kimi-k2-instruct`, `qwen/qwen3-32b`).
- `openrouter` is a **gateway**. Its model IDs use upstream namespaces
  (`nvidia/nemotron-...`, `anthropic/claude-sonnet-4-6`).
- `amazon-bedrock` is a **provider**. It hosts third-party models but addresses
  them in a flat namespace (`anthropic.claude-opus-4-6-v1`). No upstream
  addressing.
- `google-vertex` is a **provider** by the same reasoning — flat namespace.

### Classification in the catalog

`snorkel exhale` currently classifies services with a static expectation table
informed by provider-addressing. Known gateways are emitted into the generated
`gateways` map. Known direct providers with Rincon overlay entries are emitted
into the generated `providers` map.

The CLI mirrors the split:

- `rincon services` lists the current union
- `rincon providers` lists direct providers
- `rincon gateways` lists gateways

## Model Slug

A `model slug` is the string Rincon uses to identify a model. It takes one of
three forms depending on context:

1. **Bare:** `gemini-2.5-flash` — service inferred from harness config
2. **Qualified:** `google/gemini-2.5-flash` — provider explicit
3. **Triple:** `groq/meta-llama/llama-4-maverick-17b-128e-instruct` — gateway
   and upstream both explicit

For gateway first-party models, the qualified form doubles as the slug:
`groq/compound` (gateway + bare model, no upstream).

See `docs/planning/GATEWAY_TRIPLE.md` for the full resolution semantics.

## Route

A `route` is the resolved pairing of a service (provider or gateway) and a
model for a single harness invocation. Route resolution is the process of
determining the effective service and model from harness config, CLI arguments,
and model slug parsing.

## Enum Inventory

These are the values in Rincon that behave like enums, or are close enough that
they influence code shape. The important split is between true bounded sets and
free-form strings that only look enum-like because they appear in CLI syntax.

### Strong Enum Candidates (typed as Go named string types)

These have closed value sets used in control flow and are represented as named
string types.

| Term | Go type | Values |
|---|---|---|
| `artifact` | `ArtifactKind` | `issue`, `pull_request` |
| `state` | `StateKind` | `open`, `closed`, `all` |
| `mode` | `RunMode` | `dev`, `run`, `research` |
| ~~`harness`~~ | ~~`HarnessName`~~ | removed; harness is now config-driven |
| `action` | `ActionName` | flat command vocabulary (see below) |
| `cli` | `CLIName` | `gh`, `glab`, `fj`, `tea` |
| `forge` | `ForgeKey` | registry-backed, any key in `forges.config` |
| `service kind` | — | `provider`, `gateway`; separate Go types, not a field on Provider |
| `fatal error code` | `FatalCode` | `FATAL_ERROR_BAD_ARG`, `FATAL_ERROR_UNSUPPORTED`, `FATAL_ERROR_MISSING`, `FATAL_ERROR_UNAVAILABLE`, `FATAL_ERROR_NOT_FOUND`, `FATAL_ERROR_BAD_RESPONSE` |

### Action Vocabulary

All actions are flat names dispatched through a single `actionHandlers` map.
Parseable via `key=value` arguments through `ParseArgs`.

**Local checks:** `tools`, `diagnostics`

**Forge queries and management:** `forge`, `enable_forge`, `disable_forge`

**App lifecycle:** `start_over`, `setup_wizard`, `ensure_setup`, `mint_token`,
`shell`, `token`

**Artifact operations:** `list_repos`, `list`, `create`, `comment`, `read`,
`select`, `update`, `label`, `close`, `reopen`

**Verification:** `verify_auth`, `verify_git`, `verify_repo`, `verify_label`,
`verify_all`, `reachability`

**Harness:** `run`, `run_check`

**Capability dispatch:** `do`, `capabilities`

**Provider catalog:** `models` (with subaction `models refresh`)

### Registry-Backed Types

| Term | Values | Notes |
|---|---|---|
| `forge` | `github`, `gitlab`, `codeberg`, `gitea`, plus any keys in embedded metadata | source of truth is `forges.config` |
| `forge field` | `hostname`, `name`, `cli` | internal metadata field selector (`FieldName`) |

### Borderline, Usually Not Enums

These show up in CLI arguments and routing logic, but they should stay plain
strings unless a concrete bug or design pressure appears.

| Term | Examples | Why not an enum |
|---|---|---|
| `host` | `github.com`, `gitlab.com`, `codeberg.org` | open-ended, self-hosted, user-supplied |
| `repo` | `OWNER/REPO` | repository identity, not a bounded category |
| `label` | `rincon`, `bug`, `triage` | user-defined taxonomy |
| `model` | `claude-sonnet`, `gpt-4.1`, future names | provider-driven and open-ended |
| `branch` | `main`, `feature/foo` | user-controlled git refs |
| `filter` | `enabled` | query modifier, may grow |
| `token` / `value` | secrets and credentials | payload, not a category |

### Remaining Untyped Candidates

These are accepted enum candidates that are still plain strings today.

| Term | Values | Notes |
|---|---|---|
| `harness outcome status` | `success`, `timeout`, `retryable_failure` | no control flow yet |

## Current Policy

Current default mappings are:

- `github` -> `github.com` + `gh`
- `gitlab` -> `gitlab.com` + `glab`
- `codeberg` -> `codeberg.org` + `fj`
- `gitea` -> `gitea.com` + `tea`

For GitHub via `gh`, Rincon currently uses:

- `label` as the primary public tag, defaulting to `rincon`
- `marker` as a hidden HTML comment appended to the body
