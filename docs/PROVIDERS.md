| Provider | Model | Cost | Context / Output | Notes |
|---|---:|---:|---:|---|
| google / google-vertex | gemini-1.5-flash-8b | $0.0375/$0.15 | 1M / 8k | cheap long-context + image, older/small |
| openrouter | openai/gpt-oss-120b | $0.039/$0.18 | 131k / 4k | cheap reasoning, output cap is the drawback |
| openrouter | nvidia/nemotron-3-nano-30b-a3b | $0.05/$0.20 | 262k / 228k | reasoning, huge output budget |
| fireworks | accounts/fireworks/models/gpt-oss-20b | $0.05/$0.20 | 131k / 32k | direct provider alternative, smaller model |
| openrouter | qwen/qwen3.5-flash-02-23 | $0.065/$0.26 | 1M / 65k | reasoning + image, very close DeepSeek-like shape |
| openrouter | qwen/qwen3-235b-a22b-2507 | $0.071/$0.10 | 262k / 16k | strongest price  per-size candidate |
| openrouter | qwen/qwen3-coder-30b-a3b-instruct | $0.07/$0.27 | 160k / 32k | likely worth testing for code tasks |
| openrouter | mistralai/mistral-small-3.2-24b-instruct | $0.075/$0.20 | 128k / 16k | solid cheap generalist candidate |
| openrouter | google/gemma-3-27b-it | $0.08/$0.16 | 131k / 16k | cheap vision-capable open model |
| deepseek | deepseek-v4-flash | $0.14/$0.28 | 1M / 384k | anchor / current ceiling |





amazon-bedrock - Gateway, AWS ecosystem
anthropic
azure-openai-responses - Gateway, Azure ecosystem
cerebras - Fast responses
cloudflare-ai-gateway - Gateway, Cloudflare ecosystem
cloudflare-workers-ai - Gateway, Cloudflare ecosystem
deepseek
fireworks - Inexpensive
github-copilot - github ecosystem
google
google-vertex - GCP ecosystem
groq - Special hardware
huggingface - Open models
kimi-coding - Moonshot AI coding models
minimax - Direct provider
minimax-cn - Direct provider (CN)
mistral - Direct Provider
moonshotai - Direct Provider
moonshotai-cn - Direct Provider (CN)
openai
openai-codex - Coding models
opencode
opencode-go
openrouter - Gateway
vercel-ai-gateway Gateway
xai - Direct provider
zai - Direct provider
