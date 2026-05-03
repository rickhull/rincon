package provider

import "testing"

func TestLLMPluginPackage(t *testing.T) {
  cases := []struct {
    provider string
    want     string
  }{
    {"openrouter", "llm-openrouter"},
    {"groq", "llm-groq"},
    {"gemini", "llm-gemini"},
    {"anthropic", "llm-anthropic"},
    {"mistral", "llm-mistral"},
    {"deepseek", "llm-deepseek"},
    {"xai", "llm-grok"},
    {"openai", ""},
  }
  for _, tc := range cases {
    if got := LLMPluginPackage(tc.provider); got != tc.want {
      t.Errorf("LLMPluginPackage(%q) = %q, want %q", tc.provider, got, tc.want)
    }
  }
}

func TestHasProviderPrefix(t *testing.T) {
  cases := []struct {
    input string
    want  bool
  }{
    {"groq/llama-3.3-70b-versatile", true},
    {"openrouter/qwen/qwen3-coder:free", true},
    {"anthropic/claude-sonnet-4-6", true},
    {"llama-3.3-70b-versatile", false},
    {"groq/", false},
    {"", false},
    {"gemini/gemini-2.5-flash", true},
    {"zai/glm-4.6", true},
    {"xai/grok-4-latest", true},
    {"google/gemini-2.5-flash", true}, // alias-derived prefix
    {"google/", false},                // alias prefix but no model
  }
  for _, tc := range cases {
    if got := HasProviderPrefix(tc.input); got != tc.want {
      t.Errorf("HasProviderPrefix(%q) = %v, want %v", tc.input, got, tc.want)
    }
  }
}

func TestQualifyModel(t *testing.T) {
  cases := []struct {
    provider string
    model    string
    want     string
  }{
    {"openrouter", "openrouter/free", "openrouter/openrouter/free"},
    {"openrouter", "openrouter/openrouter/free", "openrouter/openrouter/free"},
    {"openrouter", "qwen/qwen3-coder:free", "openrouter/qwen/qwen3-coder:free"},
    {"openrouter", "openrouter/qwen/qwen3-coder:free", "openrouter/qwen/qwen3-coder:free"},
    {"openrouter", "qwen3-coder:free", "openrouter/qwen3-coder:free"},
    {"groq", "llama-3.3-70b-versatile", "groq/llama-3.3-70b-versatile"},
    {"groq", "groq/llama-3.3-70b-versatile", "groq/llama-3.3-70b-versatile"},
    {"mistral", "mistral-large-latest", "mistral/mistral-large-latest"},
    {"mistral", "mistral/mistral-large-latest", "mistral/mistral-large-latest"},
    {"gemini", "gemini-2.5-flash", "gemini/gemini-2.5-flash"},
    {"gemini", "gemini/gemini-2.5-flash", "gemini/gemini-2.5-flash"},
    {"anthropic", "claude-sonnet-4-6", "anthropic/claude-sonnet-4-6"},
    {"deepseek", "deepseek-v4-flash", "deepseek/deepseek-v4-flash"},
    {"xai", "grok-4-latest", "xai/grok-4-latest"},
    {"zai", "glm-4.6", "zai/glm-4.6"},
    {"unknown", "some-model", "some-model"},
  }
  for _, tc := range cases {
    if got := QualifyModel(tc.provider, tc.model); got != tc.want {
      t.Errorf("QualifyModel(%q, %q) = %q, want %q", tc.provider, tc.model, got, tc.want)
    }
  }
}

func TestNativeModelID(t *testing.T) {
  cases := []struct {
    provider string
    model    string
    want     string
  }{
    {"openrouter", "openrouter/openrouter/free", "openrouter/free"},
    {"openrouter", "openrouter/qwen/qwen3-coder:free", "qwen/qwen3-coder:free"},
    {"openrouter", "openrouter/free", "openrouter/free"},
    {"openrouter", "qwen/qwen3-coder:free", "qwen/qwen3-coder:free"},
    {"groq", "groq/llama-3.3-70b-versatile", "llama-3.3-70b-versatile"},
    {"groq", "llama-3.3-70b-versatile", "llama-3.3-70b-versatile"},
    {"anthropic", "claude-sonnet-4-6", "claude-sonnet-4-6"},
    // cross-provider: harness is openrouter, model carries a different prefix
    {"openrouter", "deepseek/deepseek-v4-flash", "deepseek-v4-flash"},
    {"openrouter", "groq/llama-3.3-70b-versatile", "llama-3.3-70b-versatile"},
    {"openrouter", "anthropic/claude-sonnet-4-6", "claude-sonnet-4-6"},
    {"openrouter", "mistral/mistral-large-latest", "mistral-large-latest"},
    {"openrouter", "gemini/gemini-2.5-flash", "gemini-2.5-flash"},
    {"openrouter", "xai/grok-4-latest", "grok-4-latest"},
  }
  for _, tc := range cases {
    if got := NativeModelID(tc.provider, tc.model); got != tc.want {
      t.Errorf("NativeModelID(%q, %q) = %q, want %q", tc.provider, tc.model, got, tc.want)
    }
  }
}

func TestInferProvider(t *testing.T) {
  cases := []struct {
    model string
    want  string
  }{
    {"deepseek/deepseek-v4-flash", "deepseek"},
    {"groq/llama-3.3-70b-versatile", "groq"},
    {"anthropic/claude-sonnet-4-6", "anthropic"},
    {"mistral/mistral-large-latest", "mistral"},
    {"gemini/gemini-2.5-flash", "gemini"},
    {"xai/grok-4-latest", "xai"},
    {"zai/glm-4.6", "zai"},
    {"openrouter/qwen/qwen3-coder:free", "openrouter"},
    {"openrouter/free", ""},
    {"llama-3.3-70b-versatile", ""},
    {"unknown/some-model", ""},
    {"google/gemini-2.5-flash", "gemini"}, // alias-derived prefix
    {"", ""},
  }
  for _, tc := range cases {
    if got := InferProvider(tc.model); got != tc.want {
      t.Errorf("InferProvider(%q) = %q, want %q", tc.model, got, tc.want)
    }
  }
}
