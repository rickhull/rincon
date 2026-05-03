package capabilities

import "testing"

func TestProviderKeysDerivedFromCatalog(t *testing.T) {
	if len(ProviderKeys) == 0 {
		t.Fatal("ProviderKeys is empty")
	}
	want := []string{
		"ANTHROPIC_API_KEY",
		"DEEPSEEK_API_KEY",
		"GEMINI_API_KEY",
		"MISTRAL_API_KEY",
		"OPENAI_API_KEY",
		"XAI_API_KEY",
		"ZAI_API_KEY",
	}
	seen := map[string]bool{}
	for _, k := range ProviderKeys {
		seen[k] = true
	}
	for _, w := range want {
		if !seen[w] {
			t.Errorf("ProviderKeys missing %s", w)
		}
	}
}
