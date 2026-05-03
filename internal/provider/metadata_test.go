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
    "openrouter": false,
    "anthropic":  false,
    "openai":     false,
    "google":     false,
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
  m, ok := Lookup("openrouter")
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

func TestLookupGoogle(t *testing.T) {
  m, ok := Lookup("google")
  if !ok {
    t.Fatal("Lookup(google) not found")
  }
  if m.Kind != KindDirect {
    t.Errorf("google kind = %q, want direct", m.Kind)
  }
  if m.DefaultModel != "gemini-2.5-flash" {
    t.Errorf("google default_model = %q", m.DefaultModel)
  }
  if m.KeyEnv != "GEMINI_API_KEY" {
    t.Errorf("google key_env = %q, want GEMINI_API_KEY", m.KeyEnv)
  }
  if m.Alias != "gemini" {
    t.Errorf("google alias = %q, want gemini", m.Alias)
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

func TestLookupCatalogFields(t *testing.T) {
  openai, ok := Lookup("openai")
  if !ok {
    t.Fatal("Lookup(openai) not found")
  }
  if openai.Aliases["dirac"] != "openai-native" {
    t.Errorf("openai.aliases.dirac = %q, want openai-native", openai.Aliases["dirac"])
  }
  if openai.Prefix != "openai/" {
    t.Errorf("openai.prefix = %q", openai.Prefix)
  }

  groq, ok := Lookup("groq")
  if !ok {
    t.Fatal("Lookup(groq) not found")
  }
  if groq.LLM == nil || groq.LLM.Plugin != "llm-groq" || !groq.LLM.NeedsRefresh {
    t.Errorf("groq.llm = %+v", groq.LLM)
  }
  if groq.LLM.KeyEnv != "LLM_GROQ_KEY" {
    t.Errorf("groq.llm.key_env = %q", groq.LLM.KeyEnv)
  }

  zai, ok := Lookup("zai")
  if !ok {
    t.Fatal("Lookup(zai) not found")
  }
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
  wantLLM := []string{"anthropic", "deepseek", "google", "groq", "mistral", "openrouter", "xai"}
  if !equalStringSlices(llm, wantLLM) {
    t.Errorf("SupportedBy(llm) = %v, want %v", llm, wantLLM)
  }
  dirac := SupportedBy("dirac")
  wantDirac := []string{"anthropic", "deepseek", "google", "groq", "mistral", "openai", "openrouter", "xai", "zai"}
  if !equalStringSlices(dirac, wantDirac) {
    t.Errorf("SupportedBy(dirac) = %v, want %v", dirac, wantDirac)
  }
  aider := SupportedBy("aider")
  wantAider := []string{"anthropic", "deepseek", "google", "groq", "mistral", "openrouter", "xai"}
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
  _, ok := Lookup("nonexistent")
  if ok {
    t.Error("Lookup(nonexistent) should not be found")
  }
}

func TestResolveKey(t *testing.T) {
  // By canonical key
  m, ok := ResolveKey("google")
  if !ok || m.Key != "google" {
    t.Fatalf("ResolveKey(google) = %q, ok=%v", m.Key, ok)
  }

  // By alias (gemini → google)
  m, ok = ResolveKey("gemini")
  if !ok || m.Key != "google" {
    t.Fatalf("ResolveKey(gemini) = %q, ok=%v", m.Key, ok)
  }

  // Not found
  _, ok = ResolveKey("nonexistent")
  if ok {
    t.Error("ResolveKey(nonexistent) should not be found")
  }
}

func TestAllModels(t *testing.T) {
  items := AllModels("openrouter")
  if len(items) == 0 {
    t.Fatal("AllModels(openrouter) returned empty")
  }
  for i := 1; i < len(items); i++ {
    if items[i-1].ID > items[i].ID {
      t.Fatalf("AllModels(openrouter) not sorted at %d: %q > %q", i, items[i-1].ID, items[i].ID)
    }
  }
  foundDefault := false
  for _, m := range items {
    if m.ID == "openrouter/free" {
      foundDefault = true
      if m.ContextWindow == 0 {
        t.Errorf("openrouter/free ContextWindow = 0")
      }
    }
  }
  if !foundDefault {
    t.Error("AllModels(openrouter) missing openrouter/free")
  }
}

func TestCatalogModelFilters(t *testing.T) {
  openrouter, ok := Lookup("openrouter")
  if !ok {
    t.Fatal("Lookup(openrouter) not found")
  }
  free := FilterModelsFree(openrouter, AllModels("openrouter"))
  if len(free) == 0 {
    t.Fatal("FilterModelsFree(openrouter) returned empty")
  }
  for _, m := range free {
    if !IsFreeModel(openrouter, m.ID) {
      t.Fatalf("free model %q is not free under provider policy", m.ID)
    }
  }

  qwen := FilterModelsByFamily("qwen", free)
  if len(qwen) == 0 {
    t.Fatal("FilterModelsByFamily(qwen) returned empty")
  }
  for _, m := range qwen {
    if !strings.HasPrefix(m.ID, "qwen/") {
      t.Fatalf("family filter returned %q", m.ID)
    }
  }

  matched := FilterModelsByMatch("coder", qwen)
  if len(matched) == 0 {
    t.Fatal("FilterModelsByMatch(coder) returned empty")
  }
  for _, m := range matched {
    if !strings.Contains(m.ID, "coder") {
      t.Fatalf("match filter returned %q", m.ID)
    }
  }
}
