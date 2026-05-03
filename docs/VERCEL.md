# Vercel AI Gateway Provider

API endpoint: `https://ai-gateway.vercel.sh/v1`
Auth: `AI_GATEWAY_API_KEY`
Kind: `gateway`
Canonical name (pi): `vercel-ai-gateway`
Status: not yet in Rincon provider catalog

## Pricing model

Vercel AI Gateway uses AI Gateway Credits. The pricing page was last
updated February 26, 2026.

| Tier | Monthly credit | Model access | Commitment |
|---|---:|---|---|
| Free | `$5/month included` | All available models | None |
| Paid | None | All available models | Pay as you go |

Important details:

- Free credits start when the team makes its first AI Gateway request.
- Buying AI Gateway Credits moves the team to the paid tier, and the
  monthly free credit no longer applies.
- Vercel says Gateway has no model markup. Rates are based on the
  selected provider and model list price.
- Bring-your-own-key requests still use Gateway with zero markup.
- Per-request charges depend on input tokens, output tokens, selected
  provider, and selected model.
- Payment processing fees may still apply.

## Auth and credit probes

The model list is public:

```sh
curl -sS https://ai-gateway.vercel.sh/v1/models
```

The credit balance endpoint requires Gateway auth:

```sh
curl -sS \
  -H "Authorization: Bearer $AI_GATEWAY_API_KEY" \
  https://ai-gateway.vercel.sh/v1/credits
```

Observed while the team credit was blocked:

```json
{"balance":"0","total_used":"0"}
```

A tiny completion request returned:

```text
customer_verification_required
```

That means the API key authenticated, but the Vercel team was not
accepted for Gateway inference. The account should qualify for the free
monthly credit, but something on Vercel's side is blocking activation.
Docs and chatbot guidance suggest a failed or pending small card
verification charge is possible. Hobby accounts do not get direct support
for this path; Vercel redirects to community support.

Do not buy AI Gateway Credits merely to activate the account. Vercel's
pricing docs say buying credits transitions the team to the paid tier and
the monthly free credit no longer applies.

## Model catalog

The public `/v1/models` endpoint returns model IDs, context windows, max
output tokens, tags, and pricing. A live check on April 28, 2026 returned
272 models.

Top owner counts from that check:

```text
openai:    48
alibaba:   29
google:    25
xai:       19
mistral:   18
zai:       13
anthropic: 12
bytedance: 12
voyage:    12
bfl:       10
```

Useful fields:

| Field | What it tells you |
|---|---|
| `id` | Gateway model ID, usually `owner/model` |
| `context_window` | Input context window |
| `max_tokens` | Maximum output tokens |
| `tags` | Capabilities such as `tool-use`, `reasoning`, `file-input`, `vision`, `implicit-caching` |
| `pricing.input` / `pricing.output` | Per-token input/output price |

Provider-specific endpoint breakdowns are available under:

```text
https://ai-gateway.vercel.sh/v1/models/<owner>/<model>/endpoints
```

For example:

```sh
curl -sS \
  https://ai-gateway.vercel.sh/v1/models/deepseek/deepseek-v3/endpoints
```

## DeepSeek notes

DeepSeek through Gateway is not automatically free. The live catalog
showed these prices on April 28, 2026:

| Model | Context | Max output | Input $/M | Output $/M | Notes |
|---|---:|---:|---:|---:|---|
| `deepseek/deepseek-v3` | 163840 | 16384 | 0.77 | 0.77 | Baseten endpoint |
| `deepseek/deepseek-v3` | 163840 | 16384 | 0.27 | 1.12 | Novita endpoint |
| `deepseek/deepseek-v3.1` | 163840 | 8192 | 0.56 | 1.68 | Has cache-read price |
| `deepseek/deepseek-v3.1-terminus` | 131072 | 65536 | 0.27 | 1.00 | Has cache-read price |
| `deepseek/deepseek-v3.2` | 128000 | 8000 | 0.28 | 0.42 | Has implicit caching |
| `deepseek/deepseek-v3.2-thinking` | 128000 | 64000 | 0.28 | 0.42 | Reasoning variant |
| `deepseek/deepseek-v4-flash` | 1000000 | 384000 | 0.14 | 0.28 | Cheapest strong DeepSeek route observed |
| `deepseek/deepseek-v4-pro` | 1000000 | 384000 | 0.435 | 0.87 | More expensive, still discounted versus many frontier routes |

Practical conclusion: do not assume `deepseek/deepseek-v3` is the cheap
route. Prefer `deepseek/deepseek-v4-flash` for Rincon smoke tests when
Gateway credits are available. It is cheaper, larger-context, and served
by a `deepseek` endpoint in the Gateway endpoint breakdown.

Note on v3.x: the v3 / v3.1 / v3.2 entries above are EOL on the
DeepSeek direct API — `deepseek-v4-flash` and `deepseek-v4-pro` are the
entirety of the current direct catalog. Vercel Gateway and other
third-party hosts may continue to serve v3.x for some time, but treat
them as legacy routes and prefer v4-flash by default.

## Rincon integration

Current status: parked. Do not add Vercel to the default route set until
a tiny inference request succeeds and `/v1/credits` reports usable free
credit or nonzero usage.

Vercel is a gateway, like OpenRouter, but there is no free model
suffix convention and no free-router equivalent to `openrouter/free`.
Free-tier behavior is account-credit based, not model-ID based.

Catalog entry shape:

```text
vercel-ai-gateway.api_base=https://ai-gateway.vercel.sh/v1
vercel-ai-gateway.models_path=/models
vercel-ai-gateway.key_env=AI_GATEWAY_API_KEY
vercel-ai-gateway.prefix=vercel-ai-gateway/
```

Open modeling question: Vercel model IDs are already owner-qualified
(`openai/gpt-5.5`, `deepseek/deepseek-v4-flash`,
`anthropic/claude-sonnet-4.6`). If Rincon adds a `vercel/` prefix, the
fully qualified form becomes `vercel/deepseek/deepseek-v4-flash`.
That is workable, but gateway route-resolution should preserve both:

- requested provider: `vercel`
- upstream model/provider identity: `deepseek/deepseek-v4-flash`

This matters for reporting cost, fallback, and any future resolved-model
fields.
