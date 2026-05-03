package capabilities

import "testing"

func TestProviderKeysDerivedFromCatalog(t *testing.T) {
  want := []string{
    "ANTHROPIC_API_KEY",
    "DEEPSEEK_API_KEY",
    "GEMINI_API_KEY",
    "GROQ_API_KEY",
    "MISTRAL_API_KEY",
    "OPENAI_API_KEY",
    "OPENROUTER_API_KEY",
    "XAI_API_KEY",
    "ZAI_API_KEY",
  }
  if !equalStrings(ProviderKeys, want) {
    t.Fatalf("ProviderKeys = %v, want %v", ProviderKeys, want)
  }
}

func equalStrings(a, b []string) bool {
  if len(a) != len(b) {
    return false
  }
  for i := range a {
    if a[i] != b[i] {
      return false
    }
  }
  return true
}
