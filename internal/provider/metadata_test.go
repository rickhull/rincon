package provider

import (
	"strings"
	"testing"
)

func TestAll(t *testing.T) {
	items := All()
	if len(items) == 0 {
		t.Fatal("All() returned empty")
	}

	want := map[string]bool{
		"anthropic": false,
		"openai":    false,
		"google":    false,
		"mistral":   false,
		"deepseek":  false,
		"xai":       false,
		"zai":       false,
	}
	for _, item := range items {
		if _, ok := want[item.Key]; ok {
			want[item.Key] = true
		}
	}
	for key, found := range want {
		if !found {
			t.Errorf("provider %s not found in All()", key)
		}
	}
}

func TestLookup(t *testing.T) {
	m, ok := Lookup("anthropic")
	if !ok {
		t.Fatal("Lookup(anthropic) not found")
	}
	if m.APIBase != "https://api.anthropic.com" {
		t.Errorf("anthropic api_base = %q", m.APIBase)
	}
	if m.DefaultModel != "claude-sonnet-4-6" {
		t.Errorf("anthropic default_model = %q", m.DefaultModel)
	}
	if m.KeyEnv != "ANTHROPIC_API_KEY" {
		t.Errorf("anthropic key_env = %q, want ANTHROPIC_API_KEY", m.KeyEnv)
	}
}

func TestLookupGoogle(t *testing.T) {
	m, ok := Lookup("google")
	if !ok {
		t.Fatal("Lookup(google) not found")
	}
	if m.DefaultModel != "gemini-2.5-flash" {
		t.Errorf("google default_model = %q", m.DefaultModel)
	}
	if m.KeyEnv != "GEMINI_API_KEY" {
		t.Errorf("google key_env = %q, want GEMINI_API_KEY", m.KeyEnv)
	}
}

func TestLookupKeyEnv(t *testing.T) {
	cases := []struct {
		provider string
		wantEnv  string
	}{
		{"anthropic", "ANTHROPIC_API_KEY"},
		{"openai", "OPENAI_API_KEY"},
		{"google", "GEMINI_API_KEY"},
		{"mistral", "MISTRAL_API_KEY"},
		{"deepseek", "DEEPSEEK_API_KEY"},
		{"xai", "XAI_API_KEY"},
	}
	for _, tc := range cases {
		m, ok := Lookup(tc.provider)
		if !ok {
			t.Fatalf("Lookup(%s) not found", tc.provider)
		}
		if m.KeyEnv != tc.wantEnv {
			t.Errorf("%s key_env = %q, want %q", tc.provider, m.KeyEnv, tc.wantEnv)
		}
	}
}

func TestLookupNotFound(t *testing.T) {
	_, ok := Lookup("nonexistent")
	if ok {
		t.Error("Lookup(nonexistent) should not be found")
	}
}

func TestResolveKey(t *testing.T) {
	m, ok := ResolveKey("google")
	if !ok || m.Key != "google" {
		t.Fatalf("ResolveKey(google) = %q, ok=%v", m.Key, ok)
	}

	_, ok = ResolveKey("nonexistent")
	if ok {
		t.Error("ResolveKey(nonexistent) should not be found")
	}
}

func TestAllModels(t *testing.T) {
	items := AllModels("google")
	if len(items) == 0 {
		t.Fatal("AllModels(google) returned empty")
	}
	for i := 1; i < len(items); i++ {
		if items[i-1].ID > items[i].ID {
			t.Fatalf("AllModels(google) not sorted at %d: %q > %q", i, items[i-1].ID, items[i].ID)
		}
	}
	foundDefault := false
	for _, m := range items {
		if m.ID == "gemini-2.5-flash" {
			foundDefault = true
			if m.ContextWindow == 0 {
				t.Errorf("gemini-2.5-flash ContextWindow = 0")
			}
		}
	}
	if !foundDefault {
		t.Error("AllModels(google) missing gemini-2.5-flash")
	}
}

func TestCatalogModelFilters(t *testing.T) {
	all := AllModels("google")
	if len(all) == 0 {
		t.Fatal("AllModels(google) returned empty")
	}

	free := FilterModelsFree(all)
	if len(free) == 0 {
		t.Fatal("FilterModelsFree(google) returned empty")
	}

	matched := FilterModelsByMatch("gemma", free)
	if len(matched) == 0 {
		t.Fatal("FilterModelsByMatch(gemma) returned empty")
	}
	for _, m := range matched {
		if !strings.Contains(m.ID, "gemma") {
			t.Fatalf("match filter returned %q", m.ID)
		}
	}
}

func TestCatalogRicherCapabilities(t *testing.T) {
	m, ok := LookupModel("moonshotai", "kimi-k2-thinking")
	if !ok {
		t.Fatal("LookupModel(moonshotai, kimi-k2-thinking) not found")
	}
	if !m.HasCompat {
		t.Fatal("kimi-k2-thinking expected compat metadata")
	}
	if m.SupportsReasoningEffort {
		t.Fatal("kimi-k2-thinking supports_reasoning_effort = true, want false")
	}
}
