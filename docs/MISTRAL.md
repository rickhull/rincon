# Mistral Provider

API endpoint: `https://api.mistral.ai/v1`
Auth: `MISTRAL_API_KEY`
Default model: `mistral-large-latest`

Mistral is modeled in Rincon as a direct provider:

```text
mistral.kind=direct
mistral.key_env=MISTRAL_API_KEY
mistral.prefix=mistral/
mistral.default_model=mistral-large-latest
```

## Auth and plan

The local `MISTRAL_API_KEY` is for Mistral's free Experiment plan, not a
paid credit balance. In this setup, direct Mistral API use can hit free-tier
rate limits, but it should not lose money because no credits are attached.

Manage keys at:

```text
https://admin.mistral.ai/organization/api-keys
```

Mistral documents the Experiment plan as a free API plan for evaluation
and prototyping. It requires a verified phone number and does not require
a credit card. The plan is separate from OpenRouter-hosted Mistral models.

Data note: Mistral says Experiment-plan API input/output may be used for
training, while the Scale plan has different data-use terms. Do not route
sensitive code through the Experiment plan unless that policy is acceptable.

## Direct Mistral vs OpenRouter Mistral

There are two different ways to use Mistral models:

| Route | Example model | Key | Cost shape |
|---|---|---|---|
| Direct Mistral | `mistral/mistral-large-latest` | `MISTRAL_API_KEY` | Free Experiment plan in this setup; rate limited, no credits attached |
| OpenRouter Mistral free | `openrouter/mistralai/mistral-small-3.1-24b-instruct:free` | `OPENROUTER_API_KEY` | OpenRouter free model pool |
| OpenRouter Mistral paid | `openrouter/mistralai/<model>` | `OPENROUTER_API_KEY` | OpenRouter-priced |

When using Rincon's provider-qualified model strings:

- `mistral/mistral-large-latest` means direct Mistral.
- `openrouter/mistralai/...:free` means OpenRouter gateway routing.

Do not infer from the word "Mistral" alone which billing/auth path is in
use. The provider prefix controls the route.

## Rincon integration

- `QualifyModel("mistral", "mistral-large-latest")` →
  `mistral/mistral-large-latest`
- `InferProvider("mistral/mistral-large-latest")` → `mistral`
- `NativeModelID("mistral", "mistral/mistral-large-latest")` →
  `mistral-large-latest`

Harness notes:

- `aider-ask` completed `summarize_file` and `review_file` on
  `mistral/mistral-large-latest` with clean markdown output.
- `llm` requires the `llm-mistral` plugin and Rincon maps
  `MISTRAL_API_KEY` to `LLM_MISTRAL_KEY` for the child process.
- `dirac`, `pi`, and `opencode` can use provider-qualified model strings
  according to their own model-routing rules.

## Field notes

Live smoke tests on 2026-04-28:

- `aider-ask` + `mistral/mistral-large-latest` completed
  `summarize_file` on `docs/README.md`.
- `aider-ask` + `mistral/mistral-large-latest` completed `review_file`
  on `internal/cli/kinds.go`.
- Output was among the cleanest observed in the Aider free/cheap matrix.

The review output still showed a common prompt/context limitation: when
only one file is supplied, models may flag symbols defined elsewhere as
"missing." For code review quality, prefer input sets that include the
referenced definitions or use a repo-navigation harness once Tier B is
executable.

## See also

- `docs/FREE_TIER.md` — provider cost/free-tier strategy.
- `docs/AIDER.md` — Aider variant behavior and field notes.
- `docs/LLM_SETUP.md` — `llm-mistral` plugin setup.
- `internal/provider/providers.overlay` — Rincon-specific provider metadata.
