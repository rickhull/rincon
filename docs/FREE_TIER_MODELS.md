# Free-Tier Coding Models: OpenRouter & Groq
**Reference guide — sourced April 27, 2026**

---

## Rate Limits Explained

### OpenRouter Free Tier

#### Per-account limits
OpenRouter stacks two separate limit systems. The first is an **account-level daily cap** that applies across all free models combined:

- **No credits purchased:** 50 requests/day total, shared across every `:free` model you use. If you burn 30 testing DeepSeek, you have 20 left for everything else that day.
- **After a one-time $10 credit purchase:** 1,000 requests/day total. You keep this elevated limit even if your balance later drops to zero. This is the single most impactful free-tier upgrade available.

#### Per-model limits
On top of the account cap, each individual free model enforces its own ceiling:

- **200 requests/day** per model (resets daily)
- **20 requests/minute** per model
- Failed requests (429 errors) **still count** against your daily quota — failed attempts are not refunded.

#### Key implications
- Model-hopping is **explicitly supported** as a valid strategy. Limits are tracked separately per model, so rotating across 10–15 free models can give you 2,000–3,000 theoretical requests/day (bounded by the account-level cap above).
- The `openrouter/free` router auto-selects an available free model per request, filtering for required capabilities (tool use, vision, etc.). It trades model control for automatic rotation.
- Free models may be added, removed, or have limits adjusted without notice. Not recommended for production.

---

### Groq Free Tier

Groq is a separate inference provider (not accessible through OpenRouter) built on custom LPU (Language Processing Unit) silicon. It is not a model family — it is a hardware-accelerated inference platform running open-source models at 300–1,000 tokens/second, 3–10× faster than standard GPU inference.

#### Per-account / per-organization limits
Groq's limits are **per organization** (not per API key), so creating additional keys within the same org does not multiply your quota. Sign up at `console.groq.com` — no credit card required.

#### Per-model limits (standard tier, most models)
| Dimension | Standard models | Notes |
|---|---|---|
| Requests/minute (RPM) | 30 | One request every ~2 seconds |
| Tokens/minute (TPM) | 6,000 | **The binding constraint** — a long prompt + response can consume an entire minute's budget in one call |
| Requests/day (RPD) | 1,000 | Resets daily |

#### Per-model exceptions (April 2026)
| Model | RPM | TPM | RPD |
|---|---|---|---|
| Llama 3.1 8B Instant | 30 | 6,000 | 14,400 |
| Qwen3 32B | 60 | 6,000 | 1,000 |
| Llama 4 Maverick | 30 | 6,000 | 500 |
| Gemma 2 9B | 30 | 15,000 | 14,400 |

#### Key implications
- Limits are **per model, per org** — rotating between models gives you separate pools (e.g., 1,000 req/day on Llama 3.3 70B plus 1,000 req/day on Kimi K2, independently).
- The **6,000 TPM cap** is the real bottleneck for coding use. Long prompts with large context windows will exhaust the per-minute token budget in a single call. Groq is optimized for fast, short-to-medium exchanges, not 50K-token repo dumps.
- Speed advantage is genuine: at 300+ t/s, interactive coding loops feel near-instant compared to GPU-hosted alternatives.
- **No proprietary models.** Groq runs open-weight models only — no GPT, Claude, or Gemini. Model selection is narrower than OpenRouter.

---

## OpenRouter: Free Coding Models

> All models use the `:free` suffix in model ID. Context windows are native maximums as listed on OpenRouter. SWE-bench Verified scores are scaffold-dependent and not directly comparable across rows. "—" = not officially published. Tier = estimated coding capability cluster (S/A/B). Tool use = supports function calling. Data sourced from OpenRouter collections page, BenchLM.ai, Lushbinary, Scale SWE-bench Pro leaderboard, official model blogs — April 2026.

| Model | Model ID | Provider | Tier | Context | SWE-bench V | SWE-bench Pro | LiveCodeBench | HumanEval | Params (total/active) | Tool use | License | Notes |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| MiniMax M2.5 | `minimax/minimax-m2.5:free` | MiniMax | S | 197K | **80.2%** | 51.3% | 65.0% | 89.6% | 230B / 10B | ✓ | Proprietary | Highest SWE-bench of any free model. Also 76.3% BrowseComp. Trained in real agentic environments. |
| Qwen3 Coder 480B A35B | `qwen/qwen3-coder:free` | Alibaba | S | 262K | ~66.5% | 38.7% | — | — | 480B / 35B | ✓ | Apache 2.0 | Purpose-built for agentic coding, function calling, repo-level reasoning. Largest free model by params. |
| DeepSeek V3.2 | `deepseek/deepseek-v3:free` | DeepSeek | S | 128K | 67.8% | 15.6% | 74.1% | — | 685B / 37B | ✓ | Non-standard | Not in curated list but free via OpenRouter partnership. Strong all-rounder. **Legacy: v3 is EOL on DeepSeek-direct (current direct catalog is v4-flash / v4-pro only); OpenRouter may keep serving v3 for some time.** Data privacy caveats apply. |
| DeepSeek R1 (0528) | `deepseek/deepseek-r1:free` | DeepSeek | A | 164K | ~49% | — | 65.9% | 90.2% | 671B / 37B | ✓ | MIT | Best free reasoning model. Shows thinking chain. MATH-500 97.3%. Strong for algorithm/math-heavy code. |
| NVIDIA Nemotron 3 Super 120B | `nvidia/nemotron-3-super-120b-a12b:free` | NVIDIA | A | 262K | 60.5% | — | — | — | 120B / 12B | ✓ | NVIDIA Open | Hybrid Mamba-Transformer MoE. 2.2x throughput vs prior gen. MATH-500 97.4. #4 programming on OpenRouter usage. |
| Google Gemma 4 31B | `google/gemma-4-31b-it:free` | Google | A | 262K | 61.4% | 11.4% | 64.7% | 92.1% | 31B dense | ✓ | Apache 2.0 | Dense model, no MoE complexity. Multimodal. Configurable thinking mode. 140+ languages. Cleanest license. |
| OpenAI GPT-OSS 120B | `openai/gpt-oss-120b:free` | OpenAI | A | 131K | 62.4% | 16.2% | — | 88.3% | 117B / 5.1B | ✓ | Apache 2.0 | First open-weight model from OpenAI. Single H100 native. AIME 97.9%. Fine-tunable. |
| Qwen3 Next 80B A3B | `qwen/qwen3-next-80b-a3b-instruct:free` | Alibaba | A | 262K | — | — | — | — | 80B / 3B | ✓ | Apache 2.0 | Best Pass@5 on SWE-rebench among free open models (Nebius). Only ~3B active params — very fast. |
| Tencent Hy3 Preview | `tencent/hy3-preview:free` | Tencent | A | 262K | — | — | — | — | Unknown MoE | ✓ | Unknown | #13 programming on OpenRouter usage rankings. Configurable reasoning levels. Strong code generation. |
| inclusionAI Ling-2.6-1T | `inclusionai/ling-2.6-1t:free` | inclusionAI | A | 262K | — | — | — | — | ~1T flagship | ✓ | Unknown | AIME26 SOTA claimed. Fast-thinking approach. #16 programming usage. Benchmarks not yet widely replicated. |
| Google Gemma 4 26B A4B | `google/gemma-4-26b-a4b-it:free` | Google | B | 262K | — | — | — | — | 25.2B / 3.8B | ✓ | Apache 2.0 | MoE variant. Near-31B quality at fraction of compute. Multimodal. Natural fallback if Gemma 4 31B rate-limited. |
| Z.ai GLM 4.5 Air | `z-ai/glm-4.5-air:free` | Z.ai | B | 131K | — | — | — | — | Compact MoE | ✓ | Unknown | Lightweight variant of GLM-4.5. Thinking + non-thinking mode. GLM family leads open SWE-bench at 77.8% (paid). |
| inclusionAI Ling-2.6-flash | `inclusionai/ling-2.6-flash:free` | inclusionAI | B | 262K | — | — | — | — | 104B / 7.4B | ✓ | Unknown | Fast-inference compact MoE. Designed for lightweight agents and doc processing. #15 programming usage. |
| Meta Llama 3.3 70B | `meta-llama/llama-3.3-70b-instruct:free` | Meta | B | 66K | — | — | — | — | 70B dense | ✓ | Llama 3 | Most mature ecosystem. Broadest community tooling. Reliable for function/file-level tasks. |
| NVIDIA Nemotron 3 Nano 30B A3B | `nvidia/nemotron-3-nano-30b-a3b:free` | NVIDIA | B | 256K | — | — | — | — | 30B / 3B | ✓ | NVIDIA Open | Large context in small active-param footprint. MMLU-Pro 78.1. Good for long-context coding. |
| OpenAI GPT-OSS 20B | `openai/gpt-oss-20b:free` | OpenAI | B | 131K | — | — | — | — | 21B / 3.6B | ✓ | Apache 2.0 | Consumer-GPU target. Reasoning level configurable. Fine-tunable. Apache 2.0 lineage. |
| NVIDIA Nemotron Nano 9B V2 | `nvidia/nemotron-nano-9b-v2:free` | NVIDIA | B | 128K | — | — | — | — | 9B | ✓ | NVIDIA Open | Unified reasoning + non-reasoning. Thinking trace togglable via system prompt. |
| Google Gemma 3 27B | `google/gemma-3-27b-it:free` | Google | B | 131K | 11.4% | — | — | — | 27B dense | ✗ | Apache 2.0 | No tool use. Vision capable. Good general capability, older generation than Gemma 4. |

### OpenRouter Free Tier — Top 5

**1. MiniMax M2.5**
The most powerful free coding model by the metric that matters most for real software engineering work: SWE-bench Verified at 80.2%, higher than most paid frontier models and matching Claude Opus 4.6 within rounding error. It scores 51.3% on Multi-SWE-Bench and 76.3% on BrowseComp, and MiniMax reports M2.5-generated code now accounts for 80% of their own company's committed code. With a 197K context window, tool use support, and training explicitly in real-world agentic environments, this is the go-to choice for autonomous bug fixing, PR resolution, and anything that looks like a complete software engineering loop.

**2. Qwen3 Coder 480B A35B**
The only model on this list designed from the ground up specifically for coding agents. At 480B total parameters with 35B active (MoE), it is the largest free model available anywhere by parameter count. Its SWE-bench score (~66.5% via OpenHands) understates its practical value: it was built for function calling, tool use, multi-file reasoning, and long-context repository analysis, with a 262K native context window extensible to 1M. Apache 2.0 licensed. If your workflow involves agentic coding scaffolds like Cline, Roo Code, or OpenHands, this is the natural free-tier default.

**3. DeepSeek V3.2**
Not in OpenRouter's curated free list but available via their DeepSeek partnership — an important omission to know about. V3.2 scores 67.8% on SWE-bench Verified and 74.1% on LiveCodeBench, putting it solidly in the top tier of open-weight coding models. At 685B total / 37B active parameters it is architecturally comparable to the other large MoE models, with strong all-round performance across reasoning, math, and code. The meaningful caveat: DeepSeek's servers are in China, every prompt may be used for training with no opt-out, and Chinese law requires government data access cooperation. Do not route proprietary or sensitive code through it.

**4. DeepSeek R1**
The best free reasoning model available on OpenRouter, and the right choice when coding tasks require deep algorithmic thinking rather than raw code generation volume. It scores 90.2% on HumanEval and 97.3% on MATH-500, and its visible chain-of-thought reasoning means you can follow and steer its logic mid-task. At 164K context and MIT licensed, it remains highly relevant for competitive programming, mathematical proofs embedded in code, and debugging sessions where step-by-step reasoning is more valuable than speed. The same data-handling caveats as V3.2 apply.

**5. NVIDIA Nemotron 3 Super 120B**
The cleanest free option for teams that want frontier-class coding capability without DeepSeek's data-handling concerns or MiniMax's proprietary licensing. At 60.5% SWE-bench Verified and MATH-500 of 97.4%, it matches DeepSeek R1 on math while offering broader coding capability. The hybrid Mamba-Transformer MoE architecture delivers 2.2× higher throughput than prior-generation models, making it practically faster under load. NVIDIA's open license permits customization and private deployment. It ranks #4 on OpenRouter's programming usage leaderboard — real-world signal that developers are getting results.

---

## Groq: Free Coding Models

> Groq is a direct inference provider, not accessible through OpenRouter. Access via `console.groq.com` (no credit card required). Endpoint is OpenAI-compatible: `https://api.groq.com/openai/v1`. All models are open-weight — no proprietary models (GPT, Claude, Gemini) available. Speed figures reflect Groq LPU hardware. SWE-bench and HumanEval scores reflect the underlying model capability, not Groq-specific evaluation. "—" = not officially published. Data sourced from Groq documentation, TokenMix, AwesomeAgents, and official model blogs — April 2026.

| Model | Groq Model ID | Tier | Context | SWE-bench V | LiveCodeBench | HumanEval | Speed (t/s) | RPM | TPM | RPD | License | Notes |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Kimi K2 | `kimi-k2-instruct` | S | 262K | 76.8% | — | 99.0% | ~300 | 30 | 6,000 | 1,000 | MIT | Best Pass@1 on SWE-rebench among open models. 1T total / 32B active. Strong agentic coding. |
| Llama 3.3 70B Versatile | `llama-3.3-70b-versatile` | A | 128K | — | — | — | ~276 | 30 | 6,000 | 1,000 | Llama 3 | Most reliable all-rounder on Groq. GPT-4 level general performance. Best quality/speed for general coding. |
| Llama 4 Scout | `llama-4-scout-17b-16e-instruct` | A | 10M | — | — | — | ~400 | 30 | 6,000 | 1,000 | Llama 4 | 10M context window — longest on Groq. MoE (17B active / 109B total). Unique for repo-scale analysis. |
| DeepSeek R1 Distill 70B | `deepseek-r1-distill-llama-70b` | A | 128K | — | 65.9% | 90.2% | ~250 | 30 | 6,000 | 1,000 | MIT | Distilled from full DeepSeek R1. Visible chain-of-thought reasoning. Strong math/algorithm coding. |
| Qwen3 32B | `qwen3-32b` | A | 131K | — | — | — | ~350 | **60** | 6,000 | 1,000 | Apache 2.0 | Double the RPM of most models (60 vs 30). Thinking mode available. Good for high-frequency coding exchanges. |
| Llama 3.1 8B Instant | `llama-3.1-8b-instant` | B | 128K | — | — | — | **~1,000+** | 30 | 6,000 | **14,400** | Llama 3 | 14.4× more daily requests than 70B models. Fastest model on Groq. Best for high-volume, simple coding tasks. |
| DeepSeek R1 Distill Qwen 32B | `deepseek-r1-distill-qwen-32b` | B | 128K | — | — | — | ~350 | 30 | 6,000 | 1,000 | MIT | Smaller distill of R1. Good reasoning at lower compute than 70B distill. |
| Qwen QwQ 32B | `qwen-qwq-32b` | B | 131K | — | — | — | ~350 | 30 | 6,000 | 1,000 | Apache 2.0 | Reasoning-focused Qwen model. Strong on math and structured problem solving. |
| Mistral Saba 24B | `mistral-saba-24b` | B | 32K | — | — | — | ~400 | 30 | 6,000 | 1,000 | Apache 2.0 | Efficient mid-size model. Good for structured code generation and instruction following. |
| Gemma 2 9B | `gemma2-9b-it` | B | 8K | — | — | — | ~500 | 30 | **15,000** | 14,400 | Apache 2.0 | 2.5× higher TPM than other models (15K vs 6K). Best for long-prompt coding tasks on Groq free tier. |
| Llama 3.3 70B SpecDec | `llama-3.3-70b-specdec` | B | 8K | — | — | — | ~400 | 30 | 6,000 | 1,000 | Llama 3 | Speculative decoding variant. Faster TTFT than versatile. Short context (8K) limits coding use. |
| Allam 2 7B | `allam-2-7b` | C | 4K | — | — | — | ~800 | 30 | 6,000 | 1,000 | Apache 2.0 | Arabic-focused model. Very small context. Limited coding utility. |

### Groq Free Tier — Top 5

**1. Kimi K2**
The strongest coding model Groq carries, and one of the strongest free coding options anywhere. At 76.8% SWE-bench Verified and 99.0% HumanEval (essentially saturating that benchmark), Kimi K2 is the best Pass@1 on SWE-rebench among open models as of April 2026. It runs at 1T total / 32B active parameters under an MIT license, with a 262K context window. On Groq's LPU hardware at ~300 t/s, it delivers frontier-class code generation at interactive speeds. This is the first model to reach for on Groq for any serious coding task.

**2. Llama 3.3 70B Versatile**
The most reliable workhorse on Groq and the right choice when you want consistent, predictable behavior across a wide variety of coding tasks. It runs at ~276 t/s — fast enough that a typical code generation response arrives in under two seconds — with GPT-4 level general performance. The 1,000 req/day limit is shared with other 70B models, so pair it with Kimi K2 for rotation. It has the broadest community tooling and integration support of any model on this list, which matters for debugging and framework-specific questions.

**3. Llama 4 Scout**
The uniquely capable choice on Groq for anything involving large codebases. Its 10M token context window is the longest available on any free tier anywhere — dwarfing every other model on this list — and Groq's LPU hardware makes practical use of it feasible where GPU latency would make 10M-token calls prohibitively slow. Scout uses a 16-expert MoE architecture (17B active / 109B total) for efficiency. The tradeoff is that the 6,000 TPM cap bites hard at large context: a single 10K-token prompt consumes most of your per-minute budget, so throttle carefully.

**4. DeepSeek R1 Distill 70B**
The best option on Groq when your coding problem requires deep reasoning — algorithm design, proof-of-correctness thinking, complex debugging chains — rather than raw code production volume. Distilled from the full 671B DeepSeek R1, it preserves the visible chain-of-thought reasoning that makes R1 valuable, at a size Groq can run at ~250 t/s. HumanEval 90.2% and LiveCodeBench 65.9% are competitive scores. MIT licensed. Same data-handling caveats as other DeepSeek models if that matters for your use case.

**5. Qwen3 32B**
The most request-efficient model on Groq's free tier: it runs at 60 RPM rather than the standard 30, giving you twice the throughput for interactive coding exchanges within the same TPM budget. At ~350 t/s with a 131K context window and Apache 2.0 licensing, it is a strong all-rounder for coding tasks that benefit from rapid back-and-forth iteration — short refactors, test generation, quick explanations — where the doubled RPM makes a meaningful difference. Thinking mode is available for harder problems.

---

## Combined Quick-Reference

| Need | Best free option | Provider |
|---|---|---|
| Best autonomous bug fixing | MiniMax M2.5 | OpenRouter |
| Best agentic / repo-level coding | Qwen3 Coder 480B | OpenRouter |
| Best reasoning for algorithm problems | DeepSeek R1 | OpenRouter or Groq |
| Fastest interactive coding loop | Kimi K2 or Llama 3.3 70B | Groq |
| Largest context window (free tier) | Llama 4 Scout (10M) | Groq |
| High request volume / rotation | Llama 3.1 8B (14,400/day) | Groq |
| Cleanest Apache 2.0 license | Gemma 4 31B or GPT-OSS 120B | OpenRouter |
| No data-privacy concerns, strong coding | Nemotron 3 Super 120B | OpenRouter |
| High-frequency short exchanges | Qwen3 32B (60 RPM) | Groq |

---

*Sources: OpenRouter collections page and provider pages (April 2026), Groq documentation (April 2026), BenchLM.ai, Lushbinary, Scale SWE-bench Pro leaderboard, SWE-rebench, Onyx AI, buildfastwithai.com, MiniMax official blog, Qwen official blog, NVIDIA model cards, TokenMix, AwesomeAgents.*
