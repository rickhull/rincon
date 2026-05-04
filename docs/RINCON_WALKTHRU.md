# Rincon Walkthrough

A guided tour from fresh clone to running capabilities. No assumed dev
setup — just Go, a forge CLI, and an LLM provider key.

## What Rincon does

Rincon runs named capabilities (code review, spelling check, commit
message draft) against a repository by invoking a local LLM harness,
then optionally writing the result as a forge artifact (GitHub issue,
etc.).

The two moving parts:

- **Harness** — a local CLI tool that talks to an LLM provider (`llm`,
  `gemini`, `claude`, etc.)
- **Forge** — the git hosting service where artifacts land (`gh` for
  GitHub, `glab` for GitLab, etc.)

Both must be set up independently. Rincon wires them together.

---

## Phase 0 — Build

Prerequisites: Go 1.21+, [just](https://github.com/casey/just).

```sh
git clone https://github.com/rickhull/rincon
cd rincon
just build
```

The binary lands at `bin/rincon`. The Justfile adds `bin/` to `PATH`
for all recipes, so `just run` and similar work directly. For ad-hoc
use outside just:

```sh
bin/rincon
```

Prints the action list. No args, no side effects.

---

## Phase 0b — Initialize A Target Repo

From inside the repository Rincon should manage:

```sh
rincon init
```

This creates any missing repo-local control-plane files without overwriting
existing ones:

```text
.rincon.toml
RINCON.md
```

If git remotes identify a known forge, the generated `.rincon.toml` includes
the inferred `[forge]` block.

---

## Phase 1 — See

These commands read local state only. No network, no auth, no config
required.

### Am I set up?

```sh
rincon status
```

```
Rincon Status

[project]      /home/user/src/repo (config: /home/user/src/repo/.rincon.toml)
[harnesses]    13/13 on PATH
[provider keys] 7/8 set (missing: OPENAI_API_KEY)
[forge]        github repo=owner/repo
[capabilities]
  Tier A: 9 runnable
  Tier B: 2 runnable, 7 broken
  Tier C: 3 planned
```

For the full reachability matrix in the same report:

```sh
rincon status verbose=1
```

### What would Rincon work on next?

```sh
rincon tick dry_run=1
```

```
tick: selected work item
  source:     forge_issue
  capability: triage_issue
  artifact:   issue
  id:         17
  url:        https://github.com/owner/repo/issues/17
  title:      Example queued issue
```

Without `dry_run=1`, `tick` takes the repo lock, runs the selected
`triage_issue`, posts its comment output, writes an outcome, and records
state under the project XDG data directory.

### What tools are available

```sh
rincon tools
```

```
gh: /home/user/.local/bin/gh
glab: not found
git: /usr/bin/git
llm: /home/user/.local/bin/llm
...
```

### What capabilities and harnesses are detected

```sh
rincon capabilities
```

```
Rincon Capabilities

[harnesses]
llm:       /home/user/.local/bin/llm
claude:    not found
...

[provider keys]  (presence-only; values never read)
GROQ_API_KEY:        set
OPENROUTER_API_KEY:  set
OPENAI_API_KEY:      missing
...

[capabilities]
CAPABILITY            TIER  STATE     AVAIL  PREFERRED  HARNESSES
spelling_grammar      A     runnable  1/6    llm        llm, ...
review_file           A     no_harness  0/6  -          ...
```

`STATE=runnable` means at least one harness is available. `no_harness`
means the capability exists but nothing can run it yet.

### What providers are known

```sh
rincon providers
```

Lists the embedded provider catalog: name, kind (direct/gateway),
default model, API base.

### Network and auth reachability

```sh
rincon reachability
```

Probes DNS, TCP, and HTTP for every configured forge and provider:

```
level=network
kind      name        harness   provider    dns tcp http status ...
forge     github      -         -           yes yes yes  200    ...
provider  groq        llm       groq        yes yes yes  404    ...
provider  openrouter  llm       openrouter  yes yes yes  200    ...
```

Go deeper to verify keys:

```sh
rincon reachability level=auth
rincon reachability level=key
```

`level=auth` checks that each provider's API key env var is set.
`level=key` makes a lightweight authenticated probe to confirm the key
is accepted by the provider (no tokens consumed).

```
provider  groq  llm  groq  ...  key_present  key_valid  ...
```

`key_valid` means the provider confirmed the key without running
inference. `key_missing` means the env var is not set.

At the end of Phase 1 you know exactly what harnesses and keys are
present, which capabilities are runnable, and whether provider
endpoints are reachable.

---

## Phase 2 — Set up a harness

Rincon's primary task harness is **`pi`** — it provides autonomous capability,
tool use, fine-grained provider/model control, and the best free-tier
performance. **Do not use `llm` + `openrouter` for production tasks.**

For quick ad-hoc testing of models and providers, `llm` is a useful accessory.
It's lightweight but has limited API control and the `llm-openrouter` combo
is overloaded and unreliable for free tiers.

### Primary: Install pi

Pi is already available in many environments. For setup details, see
`docs/PI.md`.

### Accessory: Install llm (optional)

For quick model testing and provider exploration, Simon Willison's `llm` CLI
is handy. It supports multiple providers via plugins.

```sh
pip install llm
# or via uv:
uv tool install llm
```

Install provider plugins for exploration:

```sh
llm install llm-groq          # Groq (recommended for free tier)
llm install llm-gemini        # Google Gemini (strong free tier)
llm install llm-openrouter    # OpenRouter (many models, free tier overloaded)
```

Set the key:

```sh
export GROQ_API_KEY=gsk_...
export OPENROUTER_API_KEY=sk-or-...
```

Add these to your shell profile to persist across sessions.

### Verify the harness is wired

```sh
rincon capabilities
```

`llm` should now appear under `[harnesses]` with a path. Provider keys
should show `set`. Any Tier A capability should show `runnable`.

```sh
rincon reachability level=key
```

Groq and OpenRouter rows should show `key_valid`.

```sh
rincon run check harness=llm
```

```
llm: ready (/home/user/.local/bin/llm)
```

---

## Phase 3 — Set up a forge

Rincon acts as a **GitHub App** — not a personal user. It never uses
`gh auth login`. Instead, Rincon mints short-lived installation tokens
(1 hour) from a private key using the GitHub App token flow. The `gh`
CLI receives the token via `GH_TOKEN` and never stores any credentials.

### Register the GitHub App

Run the setup wizard once per forge account:

```sh
rincon setup_wizard
```

The wizard is interactive and resume-safe (each value is written
immediately). It will:

1. Prompt for an app name (default: `Rincon-agent`)
2. Print a pre-filled GitHub registration URL — open it in a browser
3. Prompt for the Client ID from the registration success page
4. Guide you through generating a private key (a `.pem` file downloads)
5. Walk through installing the app on your account
6. Prompt for the Installation ID (found via Settings → Applications)
7. Place the `.pem` file at `~/.config/rincon/rincon.pem`

Credentials are stored at `~/.config/rincon/rincon.config` (mode 600).

To verify existing setup without re-running the wizard:

```sh
rincon ensure_setup
```

### Enable the forge

```sh
rincon enable_forge forge=github
```

Marks GitHub as active in the forge catalog. To disable:

```sh
rincon disable_forge forge=github
```

### Mint a token and verify

```sh
rincon mint_token forge=github
```

Prints the installation token (or returns a cached one if valid).
The flow: PEM + Client ID → RSA-signed JWT → POST to GitHub API →
installation token → cached to `~/.config/rincon/token`.

To open a subshell with `GH_TOKEN` set from the minted token:

```sh
rincon shell forge=github
```

Verify `gh` can see the token:

```sh
rincon verify_auth forge=github
```

```json
{"host":"github.com","ok":true,"status":0,"token_valid":true}
```

### Write .rincon.toml for the target repo

Run this from inside the repository you want Rincon to work against:

```sh
cd /path/to/your/repo
```

Detect the forge automatically from git remotes:

```sh
rincon detect_forge
```

```
detected (unambiguous):
  remote:   origin
  forge:    github
  repo:     owner/repo
```

Write the forge section to `.rincon.toml`:

```sh
rincon init_forge
```

```
wrote [forge] to .rincon.toml
  forge = "github"
  repo  = "owner/repo"
  label = "rincon"
```

### Create the rincon label on the repo

Rincon tags every artifact it creates so later runs can find and update
rather than duplicate.

```sh
rincon verify_label
```

```json
{"ok": false, "label": "rincon", "exists": false}
```

```sh
rincon create_label
```

Idempotent — safe to run if the label already exists.

### End-to-end check

```sh
rincon verify_all
```

Runs forge CLI auth, git state, repo access, and label existence in one
pass. All sections should show `ok: true` before proceeding to Phase 4.

---

## Phase 4 — Run capabilities

`rincon do` is the headline action. It looks up a capability by name,
picks the highest-priority available harness, prepares the declared
input, invokes the harness, prints output, and writes an outcome record
under `${XDG_DATA_HOME:-$HOME/.local/share}/rincon/projects/<hash>/outcomes`.

### Recommended first run: spelling_grammar

Easiest Tier A task. If this doesn't produce useful output, wiring is
broken.

```sh
rincon do name=spelling_grammar file=README.md
```

The harness receives the file content appended to the
`spelling_grammar` prompt and returns findings. If the capability's
output is `issue`, Rincon will create or update a forge issue
automatically.

### Input shapes

All three input shapes, from simplest to most complex:

```sh
# Single file
rincon do name=review_file file=internal/adapter/gh.go

# Git diff (default: default-branch...HEAD)
rincon do name=commit_message

# Diff with explicit range
rincon do name=review_diff diff_base=HEAD~5 diff_head=HEAD

# Multiple files concatenated
rincon do name=doc_vs_code files=docs/CLI.md,internal/cli/kinds.go
```

### Specifying harness and model

```sh
# Force a specific harness
rincon do name=spelling_grammar file=README.md harness=llm

# Force a specific model (passed through to the harness)
rincon do name=spelling_grammar file=README.md harness=llm model=groq/llama-3.3-70b-versatile
```

Live model runs can incur real provider cost, but not all paid routes are
expensive. For testing, prefer a free or explicitly cheap route with proven
reliability:

```sh
# Primary: pi with Gemini free tier (highly reliable)
rincon do name=summarize_file file=docs/README.md harness=pi model=gemini-2.5-flash

# Alternative: pi with Groq free tier (fast, consistent)
rincon do name=summarize_file file=docs/README.md harness=pi model=groq/llama-3.3-70b-versatile

# When you need explicit models: specify via pi, not llm
rincon do name=summarize_file file=docs/README.md harness=pi \
  model=openrouter/qwen/qwen3-coder:free

# Do NOT use llm with openrouter/free: llm-openrouter doesn't support
# the free router properly and is overloaded on free tiers.

# Cheap direct API: suitable for repeated small tests when cost is intentional
rincon do name=summarize_file file=docs/README.md harness=pi model=deepseek-v4-flash
```

Subscription-backed CLIs complicate the key story:

- Claude Code can work from Claude subscription/web credentials even when
  `ANTHROPIC_API_KEY` is unrelated or absent.
- Codex can work from OpenAI/Codex web credentials even when
  `OPENAI_API_KEY` is absent.
- Z.ai can be a cheap Claude-style front end that still uses API-key
  overrides.

Treat `rincon capabilities` and `reachability` as complementary signals:
binary/subscription auth and provider API-key auth are different checks.

Current harness notes:

- `aider-ask` is the right Aider mode for Tier A pipe-shaped routes. It
  has completed `summarize_file`, `review_file`, and `doc_vs_code` smoke
  runs, but its stdout includes Aider banners/token accounting.
- Recent `aider-ask` smoke tests were most consistent on Groq and Mistral.
  Gemini Flash succeeded but may hit temporary high-demand 503s. OpenRouter/free
  is better treated as invocation smoke coverage than quality coverage.
- `aider-nav` and `aider-edit` are wired, but Tier B execution is still
  planned, so `rincon do name=scan_repo harness=aider-nav` is rejected
  before the harness runs.
- `dirac` can produce very clean summaries on some models, but is not yet
  default-safe. It has shown malformed tool-call failures on simple Tier
  A routes and can exceed cheap-provider token limits.

### outcome.json

Every `do` invocation writes one outcome record regardless of exit
status:

```json
{
  "status": "success",
  "capability": "spelling_grammar",
  "harness": "llm",
  "input_kind": "file",
  "input_ref": "README.md",
  "input_hash": "sha256:...",
  "artifact_id": "42",
  "artifact_url": "https://github.com/owner/repo/issues/42",
  "exit_code": 0,
  "duration_seconds": 8.3,
  "failure_class": ""
}
```

`failure_class` is empty on success. On provider-side failures it will
be `capacity` (transient rate limit) or `quota` (account limit
exhausted) — these are distinct and mean different things for retry
strategy.

### Recommended capability sequence

| Capability | Input | Covers |
|---|---|---|
| `spelling_grammar` | any prose file | easiest; validates wiring |
| `review_file` | a source file | file input + review output |
| `commit_message` | (uses diff) | diff input shape |
| `doc_vs_code` | two files | multi-file input shape |

If only one run: `spelling_grammar` on a file you know has issues, so
you can judge output quality.

---

## What is not yet implemented

| Gap | Status |
|---|---|
| Tier B capabilities (`scan_repo`, `propose_fix`, etc.) | `planned` — require tool use; current `do` path is Tier A only |
| `comment` and `pull_request` output kinds | deferred — Tier A uses `report` or `issue` only |
| Scheduled / automated runs | partial — `rincon tick` can run one wake/select/run/sync/record cycle; scheduler packaging is next |
| `rincon harnesses` debug view | not yet wired |

---

## Action reference

| Action | Phase | Purpose |
|---|---|---|
| `tools` | 1 | List discovered CLIs |
| `diagnostics` | 1 | Environment, paths, git remote resolution |
| `capabilities` | 1 | Harnesses, provider keys, capability catalog |
| `providers` | 1 | Embedded provider catalog |
| `reachability` | 1 | Network / auth / key / model probe chain |
| `setup_wizard` | 3 | Interactive GitHub App registration wizard |
| `ensure_setup` | 3 | Validate App config without re-running wizard |
| `enable_forge` | 3 | Mark a forge as active in the catalog |
| `disable_forge` | 3 | Mark a forge as inactive |
| `mint_token` | 3 | Mint (or return cached) installation token |
| `shell` | 3 | Spawn subshell with `GH_TOKEN` set |
| `verify_auth` | 3 | Test forge CLI authentication |
| `detect_forge` | 3 | Dry-run forge inference from git remotes |
| `init_forge` | 3 | Write `[forge]` to `.rincon.toml` |
| `verify_label` | 3 | Check `rincon` label exists on repo |
| `create_label` | 3 | Create `rincon` label |
| `verify_all` | 3 | End-to-end forge readiness check |
| `run check` | 3 | Verify harness binary is on PATH |
| `do` | 4 | Run a capability end-to-end |
| `list` / `read` | 4 | Read forge artifacts |
| `create` / `comment` / `label` | 4 | Write forge artifacts directly |
