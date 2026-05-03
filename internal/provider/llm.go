package provider

import "strings"

// LLMPluginPackage returns the llm plugin package name needed for a provider.
// Empty means Rincon does not currently model a plugin requirement.
func LLMPluginPackage(provider string) string {
  m, ok, err := Lookup(provider)
  if err != nil || !ok || m.LLM == nil {
    return ""
  }
  return m.LLM.Plugin
}

// LLMKeyEnvMapping returns a map from the standard provider API key env var
// to the env var name that the corresponding llm plugin reads. Only entries
// where the names differ are included; providers where they match are omitted.
func LLMKeyEnvMapping() map[string]string {
  all, err := All()
  if err != nil {
    return nil
  }
  out := map[string]string{}
  for _, m := range all {
    if m.LLM == nil || m.LLM.KeyEnv == "" || m.KeyEnv == "" {
      continue
    }
    if m.LLM.KeyEnv == m.KeyEnv {
      continue
    }
    out[m.KeyEnv] = m.LLM.KeyEnv
  }
  return out
}

// LLMKeyEnvForStandard returns the llm-specific env var name for a standard
// provider key var. Returns empty if no mapping exists (names match or unknown).
func LLMKeyEnvForStandard(standardVar string) string {
  return LLMKeyEnvMapping()[standardVar]
}

// LLMNeedsRefresh reports whether the llm plugin for a provider requires a
// model cache refresh before models become visible to the llm CLI.
func LLMNeedsRefresh(provider string) bool {
  m, ok, err := Lookup(provider)
  if err != nil || !ok || m.LLM == nil {
    return false
  }
  return m.LLM.NeedsRefresh
}

// qualifiedPrefixes returns the set of provider prefixes recognized as
// already-qualified, derived from the catalog plus alias-derived prefixes.
func qualifiedPrefixes() []string {
  all, err := All()
  if err != nil {
    return nil
  }
  out := make([]string, 0, len(all)*2)
  for _, m := range all {
    if m.Prefix != "" {
      out = append(out, m.Prefix)
    }
    if m.Alias != "" {
      out = append(out, m.Alias+"/")
    }
  }
  return out
}

// HasProviderPrefix reports whether s starts with a known provider prefix
// followed by at least one character (e.g. "groq/llama-3.3-70b-versatile").
func HasProviderPrefix(s string) bool {
  for _, prefix := range qualifiedPrefixes() {
    if strings.HasPrefix(s, prefix) {
      rest := strings.TrimPrefix(s, prefix)
      if rest != "" {
        return true
      }
    }
  }
  return false
}

func hasQualifiedPrefix(model string) bool {
  all, err := All()
  if err != nil {
    return false
  }
  for _, m := range all {
    if m.Prefix == "" {
      continue
    }
    if !strings.HasPrefix(model, m.Prefix) {
      continue
    }
    rest := strings.TrimPrefix(model, m.Prefix)
    if rest == "" {
      return false
    }
    // Gateway providers expose native model IDs that themselves start
    // with the gateway prefix (e.g. openrouter/free). Treat only
    // provider/family/model as already qualified for gateways so native
    // router IDs still get catalog-qualified.
    if m.Kind == KindGateway {
      return strings.Contains(rest, "/")
    }
    return true
  }
  // Check alias-derived prefixes (e.g. "google/" for gemini).
  for _, m := range all {
    if m.Alias == "" {
      continue
    }
    aliasPrefix := m.Alias + "/"
    if strings.HasPrefix(model, aliasPrefix) {
      rest := strings.TrimPrefix(model, aliasPrefix)
      return rest != ""
    }
  }
  return false
}

// QualifyModel ensures a model ID is fully qualified with a provider prefix.
// If the model is already fully qualified, it is returned as-is. Gateway
// providers are special because native model IDs can also start with the
// gateway prefix.
func QualifyModel(prov, model string) string {
  model = strings.TrimSpace(model)
  if model == "" {
    return ""
  }
  if hasQualifiedPrefix(model) {
    return model
  }
  m, ok, err := Lookup(prov)
  if err != nil || !ok || m.Prefix == "" {
    return model
  }
  return m.Prefix + model
}

// NativeModelID removes any known provider qualification from model,
// returning the provider-native upstream model ID. It first tries the
// harness provider's own prefix, then falls back to any catalog prefix,
// so multi-provider harnesses (llm, dirac) can resolve cross-provider
// models like "deepseek/deepseek-v4-flash" correctly.
func NativeModelID(prov, model string) string {
  model = strings.TrimSpace(model)
  if model == "" {
    return ""
  }
  if stripped := stripProviderPrefix(prov, model); stripped != "" {
    return stripped
  }
  all, err := All()
  if err != nil {
    return model
  }
  for _, m := range all {
    if m.Key == prov || m.Prefix == "" {
      continue
    }
    if stripped := stripProviderPrefix(m.Key, model); stripped != "" {
      return stripped
    }
  }
  return model
}

// InferProvider returns the catalog provider key implied by a qualified model
// string. It returns empty when model is unqualified or only matches a gateway
// prefix without a provider-native family segment.
func InferProvider(model string) string {
  model = strings.TrimSpace(model)
  if model == "" {
    return ""
  }
  all, err := All()
  if err != nil {
    return ""
  }
  for _, m := range all {
    if m.Prefix == "" {
      continue
    }
    if stripped := stripProviderPrefix(m.Key, model); stripped != "" {
      return m.Key
    }
  }
  // Check alias-derived prefixes (e.g. "google/gemini-2.5-flash" → "gemini").
  for _, m := range all {
    if m.Alias == "" {
      continue
    }
    aliasPrefix := m.Alias + "/"
    if strings.HasPrefix(model, aliasPrefix) {
      rest := strings.TrimPrefix(model, aliasPrefix)
      if rest != "" {
        return m.Key
      }
    }
  }
  return ""
}

// stripProviderPrefix strips the catalog provider prefix from model.
// Returns empty string if the prefix doesn't match or the result would
// be empty. Gateway providers require a family segment in the remainder
// (e.g. "qwen/qwen3-coder:free" from "openrouter/qwen/qwen3-coder:free").
func stripProviderPrefix(prov, model string) string {
  m, ok, err := Lookup(prov)
  if err != nil || !ok || m.Prefix == "" {
    return ""
  }
  if !strings.HasPrefix(model, m.Prefix) {
    return ""
  }
  rest := strings.TrimPrefix(model, m.Prefix)
  if rest == "" {
    return ""
  }
  if m.Kind == KindGateway && !strings.Contains(rest, "/") {
    return ""
  }
  return rest
}

// HarnessSlug returns the harness-native provider id for a Rincon catalog
// provider key, looking up the per-harness alias declared in the catalog.
// Falls back to the catalog key (or the raw input) when no alias is
// registered or the provider is unknown.
//
// Rincon's catalog keys (gemini, openai, groq, ...) are the canonical
// reference; per-harness slug names live in `<provider>.aliases.<harness>`
// in providers.config and are resolved here at run time.
func HarnessSlug(harness, provider string) string {
  m, ok, err := Lookup(provider)
  if err != nil || !ok {
    return provider
  }
  return m.AliasFor(harness)
}

// DiracSlug is a back-compat thin wrapper around HarnessSlug for the
// dirac harness. New code should call HarnessSlug directly.
func DiracSlug(provider string) string {
  return HarnessSlug("dirac", provider)
}
