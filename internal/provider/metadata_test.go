package provider

import (
  "testing"
)

func TestAll(t *testing.T) {
  items, err := All()
  if err != nil {
    t.Fatalf("All(): %v", err)
  }
  if len(items) == 0 {
    t.Fatal("All() returned empty")
  }

  want := map[string]bool{
    "openrouter": false,
    "anthropic":  false,
    "openai":     false,
    "gemini":     false,
    "groq":       false,
    "mistral":    false,
    "deepseek":   false,
    "xai":        false,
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
  m, ok, err := Lookup("openrouter")
  if err != nil {
    t.Fatalf("Lookup(openrouter): %v", err)
  }
  if !ok {
    t.Fatal("Lookup(openrouter) not found")
  }
  if m.Kind != KindGateway {
    t.Errorf("openrouter kind = %q, want gateway", m.Kind)
  }
  if m.APIBase != "https://openrouter.ai/api/v1" {
    t.Errorf("openrouter api_base = %q", m.APIBase)
  }
  if m.DefaultModel != "openrouter/free" {
    t.Errorf("openrouter default_model = %q", m.DefaultModel)
  }
  if m.KeyEnv != "OPENROUTER_API_KEY" {
    t.Errorf("openrouter key_env = %q, want OPENROUTER_API_KEY", m.KeyEnv)
  }
}

func TestLookupGemini(t *testing.T) {
  m, ok, err := Lookup("gemini")
  if err != nil {
    t.Fatalf("Lookup(gemini): %v", err)
  }
  if !ok {
    t.Fatal("Lookup(gemini) not found")
  }
  if m.Kind != KindDirect {
    t.Errorf("gemini kind = %q, want direct", m.Kind)
  }
  if m.APIBase != "https://generativelanguage.googleapis.com" {
    t.Errorf("gemini api_base = %q", m.APIBase)
  }
  if m.DefaultModel != "gemini-2.5-flash" {
    t.Errorf("gemini default_model = %q", m.DefaultModel)
  }
  if m.KeyEnv != "GEMINI_API_KEY" {
    t.Errorf("gemini key_env = %q, want GEMINI_API_KEY", m.KeyEnv)
  }
}

func TestLookupKeyEnv(t *testing.T) {
  cases := []struct {
    provider string
    wantEnv  string
  }{
    {"openrouter", "OPENROUTER_API_KEY"},
    {"groq", "GROQ_API_KEY"},
    {"anthropic", "ANTHROPIC_API_KEY"},
    {"openai", "OPENAI_API_KEY"},
    {"gemini", "GEMINI_API_KEY"},
    {"mistral", "MISTRAL_API_KEY"},
    {"deepseek", "DEEPSEEK_API_KEY"},
    {"xai", "XAI_API_KEY"},
  }
  for _, tc := range cases {
    m, ok, err := Lookup(tc.provider)
    if err != nil {
      t.Fatalf("Lookup(%s): %v", tc.provider, err)
    }
    if !ok {
      t.Fatalf("Lookup(%s) not found", tc.provider)
    }
    if m.KeyEnv != tc.wantEnv {
      t.Errorf("%s key_env = %q, want %q", tc.provider, m.KeyEnv, tc.wantEnv)
    }
  }
}

func TestLookupCatalogFields(t *testing.T) {
  openai, _, err := Lookup("openai")
  if err != nil {
    t.Fatal(err)
  }
  if openai.Aliases["dirac"] != "openai-native" {
    t.Errorf("openai.aliases.dirac = %q, want openai-native", openai.Aliases["dirac"])
  }
  if openai.Prefix != "openai/" {
    t.Errorf("openai.prefix = %q", openai.Prefix)
  }

  groq, _, _ := Lookup("groq")
  if groq.LLM == nil || groq.LLM.Plugin != "llm-groq" || !groq.LLM.NeedsRefresh {
    t.Errorf("groq.llm = %+v", groq.LLM)
  }
  if groq.LLM.KeyEnv != "LLM_GROQ_KEY" {
    t.Errorf("groq.llm.key_env = %q", groq.LLM.KeyEnv)
  }

  zai, _, _ := Lookup("zai")
  if zai.Prefix != "zai/" {
    t.Errorf("zai.prefix = %q", zai.Prefix)
  }
  if !zai.SupportsHarness("dirac") {
    t.Errorf("zai should support dirac")
  }
  if zai.SupportsHarness("llm") {
    t.Errorf("zai should not support llm")
  }
}

func TestSupportedBy(t *testing.T) {
  llm := SupportedBy("llm")
  wantLLM := []string{"anthropic", "deepseek", "gemini", "groq", "mistral", "openrouter", "xai"}
  if !equalStringSlices(llm, wantLLM) {
    t.Errorf("SupportedBy(llm) = %v, want %v", llm, wantLLM)
  }
  dirac := SupportedBy("dirac")
  wantDirac := []string{"anthropic", "deepseek", "gemini", "groq", "mistral", "openai", "openrouter", "xai", "zai"}
  if !equalStringSlices(dirac, wantDirac) {
    t.Errorf("SupportedBy(dirac) = %v, want %v", dirac, wantDirac)
  }
  aider := SupportedBy("aider")
  wantAider := []string{"anthropic", "deepseek", "gemini", "groq", "mistral", "openrouter", "xai"}
  if !equalStringSlices(aider, wantAider) {
    t.Errorf("SupportedBy(aider) = %v, want %v", aider, wantAider)
  }
}

func equalStringSlices(a, b []string) bool {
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

func TestLookupNotFound(t *testing.T) {
  _, ok, err := Lookup("nonexistent")
  if err != nil {
    t.Fatalf("Lookup(nonexistent): %v", err)
  }
  if ok {
    t.Error("Lookup(nonexistent) should not be found")
  }
}

func TestLookupAlias(t *testing.T) {
  m, ok, err := LookupAlias("google")
  if err != nil {
    t.Fatalf("LookupAlias(google): %v", err)
  }
  if !ok {
    t.Fatal("LookupAlias(google) not found")
  }
  if m.Key != "gemini" {
    t.Errorf("LookupAlias(google).Key = %q, want gemini", m.Key)
  }
  if m.Alias != "google" {
    t.Errorf("LookupAlias(google).Alias = %q, want google", m.Alias)
  }
}

func TestLookupAliasNotFound(t *testing.T) {
  _, ok, err := LookupAlias("nonexistent")
  if err != nil {
    t.Fatalf("LookupAlias(nonexistent): %v", err)
  }
  if ok {
    t.Error("LookupAlias(nonexistent) should not be found")
  }
}

func TestResolveKey(t *testing.T) {
  // By canonical key
  m, ok, err := ResolveKey("gemini")
  if err != nil {
    t.Fatalf("ResolveKey(gemini): %v", err)
  }
  if !ok || m.Key != "gemini" {
    t.Fatalf("ResolveKey(gemini) = %q, ok=%v", m.Key, ok)
  }

  // By alias
  m, ok, err = ResolveKey("google")
  if err != nil {
    t.Fatalf("ResolveKey(google): %v", err)
  }
  if !ok || m.Key != "gemini" {
    t.Fatalf("ResolveKey(google) = %q, ok=%v", m.Key, ok)
  }

  // Not found
  _, ok, err = ResolveKey("nonexistent")
  if err != nil {
    t.Fatalf("ResolveKey(nonexistent): %v", err)
  }
  if ok {
    t.Error("ResolveKey(nonexistent) should not be found")
  }
}
