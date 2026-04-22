# Pivot

## Where We Started

Rincon began as a dispatcher for forge artifact operations — a common entry
point that abstracts `gh`, `glab`, and `tea` behind a consistent `key=value`
interface. The original framing: a repository owner wants controlled, scheduled,
agentic activity across multiple forge families, and Rincon is the tool that
makes that possible regardless of which CLI is underneath. This produced a
working implementation: the dispatcher (`bin/rincon`), the forge registry
(`bin/forge`, `forges.config`), and a GitHub adapter (`bin/gh.sh`) with auth,
artifact creation, commenting, listing, and diagnostics. The GitHub App auth
flow — JWT minting, token caching, setup wizard — is solid and non-trivial.
That work stands.

## The Cloud

Partway through building the agent harness, the vision went cloudy. It looked
for a while like the forge abstraction was the wrong altitude — that the agent
would use `gh` directly, that Rincon's real value was only auth and the
harness, and that the common layer (`create`, `comment`, `list_open`) was
scaffolding the agent would route around. The harness milestone in
`bin/rincon-run` — bounded codex execution, sandbox tiers, minted token,
structured JSON output — only sharpened the question: if the harness is
the point, what is the dispatcher for?

## The Clearing

The premise, restated, resolves it: a systemd timer fires; the agent wakes up
in the target repo; it reads `RINCON.md` plus open issues plus recent history;
it picks one bounded, scoped work item; it works to acceptance; Rincon's
contract is that exactly one forge artifact — a PR, a new issue, or an update
to an existing artifact — represents the run. The agent declares intent by
writing a single outcome file (`.rincon/outcome.branch|issue|comment`) and
Rincon, from outside the sandbox, performs the forge write with the correct
label and marker. The agent never calls `gh` for writes. Rincon owns every
write to the forge.

## The New Direction

Rincon is **the thing that owns the remote forge on behalf of the agent.**
The common layer is not scaffolding — it is the core responsibility on the
forge side, and it needs to be a complete artifact toolkit: create, update,
read, link, label, close/reopen, comment, review. The harness (`rincon-run`)
composes prompts from a layered library, mints a token scoped by
`.rincon.toml` policy, runs codex in the target repo, and finalizes outcomes
by calling the common layer. `RINCON.md` is in-band agent context;
`.rincon.toml` is out-of-band Rincon-only policy. State lives on the forge:
issues with the `rincon` label are the work queue. Each run is stateless and
emits one JSON record on disk. The agent is autonomous; policy is the brake.

## Open Questions

The shape is clear but several design points remain. What are the exact
schemas of the three outcome files — enough for Rincon to finalize without
guessing, strict enough to parse reliably? How does token scope derive from
`.rincon.toml` policy, and which fields belong there? When many candidate
work items exist, does the agent choose (guided by prompt) or does Rincon
select before launching? Should a filed issue ever trigger a follow-on deep
run automatically, or must a human gate that transition? How does the prompt
library layer system defaults, mode chunks, and user overrides without
drifting toward a composition DSL? These are the next things to decide
before the foundation is rebuilt to match.
