# Pivot

## Where We Started

Rincon began as a dispatcher for forge artifact operations — a common entry point
that abstracts `gh`, `glab`, and `tea` behind a consistent `key=value` interface.
The original framing: a repository owner wants controlled, scheduled, agentic
activity across multiple forge families, and Rincon is the tool that makes that
possible regardless of which CLI is underneath.

This produced a working implementation: a dispatcher (`bin/rincon`), a forge
registry (`bin/forge`, `forges.config`), and a GitHub adapter (`bin/gh.sh`) with
auth, artifact creation, commenting, listing, and a full suite of diagnostics.
The GitHub App auth flow — JWT minting, token caching, setup wizard — is solid and
non-trivial. That work stands.

## The Higher Hilltop

After building the auth foundation and beginning work on the agent harness, the
view shifted. A few things became clear:

**The agent doesn't need Rincon as a forge abstraction.** The agent uses `gh`
directly. It already knows how to create issues and pull requests. Asking it to
learn `bin/rincon create` instead adds complexity with no benefit. The agent's
tools are the standard CLIs; Rincon's job is to set up the environment those tools
run in.

**Rincon's real value is in two places.** First, auth: GitHub App JWT minting and
token management is genuinely hard, and Rincon does it well. Second, the harness:
scheduling, environment preparation, prompt composition, and structured output
capture. These are the things the agent cannot do for itself.

**The Justfile is an admin tool, not the operational interface.** Normal operation
originates from the user's target repository — a different directory entirely.
`bin/rincon` and `bin/rincon-run` must be on PATH, invoked from wherever the user
is standing. The Justfile serves rincon's own development: shellcheck, install,
diagnostics, harness testing.

## The Tension

We built a cross-CLI forge operation library. We are now reconsidering whether
the agent should use it. The answer is: probably not for routine operations, but
the common layer still earns its keep for two reasons.

First, it normalizes the artifact shape across CLIs. Running `bin/rincon create`
against GitHub, GitLab, and Gitea will expose where the adapters diverge — that
is useful knowledge even if the agent never calls it directly.

Second, it gives the human operator one entry point. A maintainer testing Rincon's
behavior doesn't want to know whether `gh issue create` or `glab issue create` is
underneath. The abstraction serves the human, not the agent.

## The Next Summit

Rincon is an **agent environment setup and harness tool** first. The forge
operation library is a useful secondary layer — for human operators and for
fleshing out adapter differences — but it is not the core.

The tightest foundation going forward:

- **Auth**: `setup_wizard`, `ensure_setup`, `mint_token`, `verify`, `shell`
- **Harness**: `bin/rincon-run` with preamble + task composition, `mode=` for
  sandbox tiers, structured JSON output
- **Common layer**: `create`, `comment`, `list_open` — kept, but understood as a
  human-facing and adapter-testing interface, not an agent API
- **Operational posture**: `bin/rincon` and `bin/rincon-run` on PATH, invoked from
  the target repository; Justfile scoped to rincon's own admin tasks

The dispatcher-adapter model is correct. The scope of what the dispatcher exposes
to agents is narrower than originally imagined.
