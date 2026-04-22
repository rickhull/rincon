```
NOTE: This is a living proposal, subject to amendment.
```

Here is the final proposal I’d endorse.

## Final architecture

Prototype in **POSIX `sh`**, with a real `lib/` split. Keep the public surface small and formal now, and use the shell implementation to settle boundaries before a later Go rewrite.

### Public commands

Two public tools:

* `forge`
* `rincon`

### `forge`

`forge` remains a **standalone, pure shell tool** over `forges.config`.

Properties:

* no `lib/` sourcing
* no network
* no secrets
* no side effects
* trivially auditable
* stable utility for querying forge metadata

Its job is only static metadata lookup. This preserves the strongest part of the earlier design discussion: the tiny config-query tool stays tiny instead of absorbing the most security-sensitive responsibilities. 

Typical scope:

* `forge lookup`
* `forge host`
* `forge cli`
* static config-backed fields only

No auth, no setup, no token minting.

### `rincon`

`rincon` becomes the **sole operational entry point**.

It owns:

* auth and setup flows
* artifact operations
* diagnostics
* harness / agent execution
* adapter dispatch

There is **no separate `rincon-run`**. Harness behavior becomes a `rincon` subcommand. This keeps the external surface smaller while still preserving the internal split by concern. That retains the benefit of scoped diagnostics and a clean mental model without forcing extra public binaries. 

---

## Internal structure

`rincon` is shell, but not a monolith. The structure lives in `lib/`.

Example layout:

```text
~/.local/lib/rincon/
  bin/
    forge
    rincon
  lib/
    cli.sh
    dispatch.sh
    output.sh
    validate.sh
    diagnostics.sh
    harness.sh
    forge_meta.sh

    auth/
      auth.sh
      github.sh
      cache.sh
      setup.sh

    adapter/
      github.sh

    artifact/
      create.sh
      update.sh
      read.sh
      list.sh
      comment.sh
      label.sh
      close.sh
      reopen.sh

  etc/
    forges.config
  share/
    docs/...
```

Rules:

* `bin/forge` does not source `lib/`
* `bin/rincon` sources `lib/`
* `lib/` may invoke `bin/forge` as an external helper
* auth internals stay in `lib/auth/`
* forge-specific wire behavior stays in `lib/adapter/`
* portable artifact vocabulary stays in `lib/artifact/`

Principle: **domain boundaries in `lib/`, conservative boundaries in `bin/`.**
`lib/` reflects the design you believe in; `bin/` reflects the interfaces you
can justify today. Those are not the same thing, and that is okay.

### Module responsibilities

`lib/forge_meta.sh` — static forge metadata only. Resolve forge keys, host
lookup, CLI lookup, config parsing. No network, no secrets, no side effects.
Wraps `bin/forge` as an external helper.

`lib/auth/` — authentication lifecycle. Setup wizard, token minting, token
caching, auth verification, shell env injection. This is the sensitive code.
Forge-specific auth lives in sub-modules (e.g. `lib/auth/github.sh`).

`lib/adapter/` — forge-specific wire behavior. Maps generic artifact ops to
CLI semantics, parses forge responses, handles quirks. One module per forge
family.

`lib/artifact/` — portable artifact vocabulary. Validates generic actions,
defines common required args, normalizes nouns like `issue`, `pull_request`,
`comment`. No forge-specific logic.

`lib/dispatch.sh` — top-level routing. Parses argv, determines action, invokes
forge/auth/adapter layers in order.

`lib/output.sh` — output contract. Stdout shape, stderr conventions, exit
codes, machine-readable mode if needed later.

`lib/diagnostics.sh` — scoped verify and check logic. Auth verify, adapter
verify, harness verify, aggregate check-all.

`lib/harness.sh` — bounded agent execution. Prompt composition, sandboxed
codex invocation, outcome file parsing, structured JSON emission.

`lib/validate.sh` — input validation shared across modules.

`lib/cli.sh` — argument parsing, usage text, help formatting.

That gives you the right “prototype in shell, but with settled boundaries” story for the later Go port.

---

## Command model

### `forge`

Examples:

```sh
forge lookup forge=github field=host
forge host forge=github
forge cli forge=github
```

### `rincon`

Examples:

```sh
rincon auth setup forge=github
rincon auth ensure forge=github
rincon auth token forge=github repo=OWNER/REPO
rincon auth verify forge=github repo=OWNER/REPO

rincon create forge=github artifact=pull_request ...
rincon update forge=github artifact=issue id=123 ...
rincon read forge=github artifact=pull_request id=42
rincon list forge=github artifact=issue ...
rincon comment forge=github artifact=issue id=123 body=...
rincon label forge=github artifact=issue id=123 add=bug
rincon close forge=github artifact=issue id=123
rincon reopen forge=github artifact=issue id=123

rincon run forge=github repo=OWNER/REPO ...

rincon verify auth forge=github repo=OWNER/REPO
rincon verify adapter forge=github artifact=pull_request
rincon verify harness forge=github repo=OWNER/REPO
rincon verify all forge=github repo=OWNER/REPO
```

This is the cleanest final surface: `forge` for config lookup, `rincon` for everything operational.

---

## Execution model

When the agent runs:

* it starts **inside the target repo**
* Rincon tools are on `PATH`
* the target repo is the cwd from process start, not something the agent must `cd` into later
* `rincon` handles the run/harness flow

That keeps repo-relative behavior deterministic and avoids brittle prompt-level bootstrapping.

---

## Installation and deployment story

You want a formal, correct story. I agree.

### Install prefix

Use this as the package root:

```text
~/.local/lib/rincon/
```

This follows XDG convention: `~/.local/lib/` is for application-private libraries
and support files, while `~/.local/bin/` is exclusively for executables on PATH.
Placing the package tree under `lib/` keeps `bin/` clean — only the thin wrappers
live there — and avoids the slight oddity of a package directory inside `bin/`.

Standardize on:

```text
~/.local/lib/rincon/
  bin/
  lib/
  etc/
  share/
```

And place tiny wrappers on PATH:

```text
~/.local/bin/forge
~/.local/bin/rincon
```

### Why `~/.local/lib`

The earlier draft used `~/.local/bin/rincon/`. That works but conflicts with the
convention that `~/.local/bin/` contains executables, not package trees. A user
who runs `ls ~/.local/bin/` expects to see commands, not a directory containing
`lib/` and `etc/`.

`~/.local/lib/rincon/` is the conventional location for an application's private
support files. It pairs naturally with wrappers in `~/.local/bin/`, which is
exactly how tools like `rustup` and `pyenv` structure themselves (runtime in
`~/.rustup/` or `~/.pyenv/`, shims in `~/.local/bin/` or `~/.cargo/bin/`).

The tradeoff: users must know that the package lives in `lib/`, not `bin/`. The
wrappers hide this in normal use. Anyone inspecting the wrapper sees the
`RINCON_ROOT` assignment and can trace it immediately.

### Wrappers

Do **not** expect users to copy or symlink the real `bin/rincon` alone. The deployment unit is the whole package tree.

Install wrappers like:

```sh
#!/bin/sh
RINCON_ROOT="${RINCON_ROOT:-$HOME/.local/lib/rincon}"
export RINCON_ROOT
exec "$RINCON_ROOT/bin/rincon" "$@"
```

and:

```sh
#!/bin/sh
RINCON_ROOT="${RINCON_ROOT:-$HOME/.local/lib/rincon}"
export RINCON_ROOT
exec "$RINCON_ROOT/bin/forge" "$@"
```

This makes the runtime contract explicit and avoids fragile self-location logic in POSIX shell.

---

## `RINCON_ROOT` policy

You said you are willing to bite the bullet on `RINCON_ROOT`. Good. Then make it formal.

### The rule

`RINCON_ROOT` points to the Rincon package root, the directory containing:

* `bin/`
* `lib/`
* `etc/`
* `share/`

Example:

```sh
RINCON_ROOT="$HOME/.local/lib/rincon"
```

### When it is set

For normal users:

* it is set by the installed wrapper automatically
* users normally do **not** set it manually

For developers:

* they may set it in their shell or direnv when running from a checkout

For systemd / automation:

* set it explicitly in the unit or environment file if bypassing the wrapper

### Where it is set

In order of preference:

1. installed wrapper in `~/.local/bin`
2. explicit environment in systemd/service/timer/automation contexts
3. developer shell / direnv for working from a checkout

### How users think about it

User story:

* “Install Rincon into `~/.local/lib/rincon/`.”
* “Put `~/.local/bin` on PATH.”
* “Use `rincon` and `forge` normally.”
* “`RINCON_ROOT` is handled by the wrappers.”

Advanced story:

* “If you bypass the wrappers, export `RINCON_ROOT` yourself.”

That is the cleanest and least surprising model.

---

## Why wrappers are the right call

Because with shell + sibling libs, the supported unit is the package tree, not one script file.

Wrappers give you:

* explicit root discovery
* no dependency on `readlink`/`realpath` portability tricks
* clear install semantics
* easy later migration when Go binaries replace shell entry points

This is much cleaner than trying to make `bin/rincon` magically locate itself under every symlink/copy scenario.

---

## Prototype discipline

To make the shell prototype worth porting later, enforce these rules from the beginning:

* explicit module boundaries under `lib/`
* no hidden cwd assumptions beyond the documented run contract
* clean stdout/stderr separation
* stable exit codes
* no mixed auth/artifact logic in the same module
* `forge` remains pure and standalone
* `rincon` remains thin at the top level; real logic belongs in `lib/`

The point of the shell phase is to settle:

* command surface
* module boundaries
* failure modes
* deployment contract

Then Go becomes a translation of a mature design, not a second design pass.

---

## Graduation path to Go

The long-term plan is right:

### Prototype phase

* implement fully in `sh`
* ship formal package tree under `~/.local/lib/rincon/`
* wrappers in `~/.local/bin`
* stabilize CLI and module boundaries

### Near-completion threshold

When the shell prototype feels functionally complete and the interfaces have stopped moving much:

* port `rincon` internals to Go
* preserve CLI shape
* preserve `forge` behavior unless there is a compelling reason to rewrite it too

### Likely end state

Two plausible outcomes:

1. `forge` stays shell forever because it is tiny and perfect for the job
2. `forge` is later reimplemented in Go only if packaging simplification or consistency truly demands it

I would not force a rewrite of `forge` just for aesthetic symmetry. Its value is precisely that it is tiny, boring, and auditable.

---

## Open questions

These design points remain unresolved and should be settled before the
foundation is rebuilt:

* **Outcome file schemas.** What are the exact schemas of the three outcome
  files (`.rincon/outcome.branch|issue|comment`) — enough for Rincon to
  finalize without guessing, strict enough to parse reliably?
* **Token scope from policy.** How does token scope derive from `.rincon.toml`,
  and which fields belong there?
* **Work item selection.** When many candidate work items exist, does the agent
  choose (guided by prompt) or does Rincon select before launching?
* **Follow-on runs.** Should a filed issue ever trigger a follow-on deep run
  automatically, or must a human gate that transition?
* **Prompt library layering.** How does the prompt library layer system
  defaults, mode chunks, and user overrides without drifting toward a
  composition DSL?

---

## Final recommendation

Adopt this architecture:

* `forge` stays a small standalone shell utility over `forges.config`
* `rincon` is the only operational command
* no `rincon-run`
* shell-only prototype with real `lib/` segmentation
* formal install root at `~/.local/lib/rincon/`
* wrappers in `~/.local/bin`
* `RINCON_ROOT` is a formal part of the runtime contract, usually set by wrappers
* agent starts in the target repo
* later Go rewrite follows the boundaries discovered by the shell prototype

That is the most coherent plan you’ve converged on: minimal public surface, strong auditability where it matters, formal deployment, and a clean path from shell prototype to compiled implementation.
