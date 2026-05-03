package provider

import (
  "maps"
  "slices"
  "strings"
)

// LLMPluginPackage returns the llm plugin package name needed for a provider.
func LLMPluginPackage(provider string) string {
  p, ok := Lookup(provider)
  if !ok || p.LLM == nil {
    return ""
  }
  return p.LLM.Plugin
}

// LLMKeyEnvMapping returns a map from the standard provider API key env var
// to the env var name that the corresponding llm plugin reads.
func LLMKeyEnvMapping() map[string]string {
  all := All()
  out := map[string]string{}
  for _, p := range all {
    if p.LLM == nil || p.LLM.KeyEnv == "" || p.KeyEnv == "" {
      continue
    }
    if p.LLM.KeyEnv == p.KeyEnv {
      continue
    }
    out[p.KeyEnv] = p.LLM.KeyEnv
  }
  return out
}

// LLMKeyEnvForStandard returns the llm-specific env var name for a standard
// provider key var.
func LLMKeyEnvForStandard(standardVar string) string {
  return LLMKeyEnvMapping()[standardVar]
}

// LLMNeedsRefresh reports whether the llm plugin for a provider requires a
// model cache refresh before models become visible to the llm CLI.
func LLMNeedsRefresh(provider string) bool {
  p, ok := Lookup(provider)
  if !ok || p.LLM == nil {
    return false
  }
  return p.LLM.NeedsRefresh
}

// HasProviderPrefix reports whether s starts with a known provider prefix
// followed by at least one character (e.g. "groq/llama-3.3-70b-versatile").
func HasProviderPrefix(s string) bool {
  idx := strings.Index(s, "/")
  if idx <= 0 {
    return false
  }
  prov := s[:idx]
  if _, ok := Lookup(prov); ok {
    return len(s) > idx+1
  }
  return false
}

// QualifyModel ensures a model ID is fully qualified with a provider prefix.
func QualifyModel(prov, model string) string {
  model = strings.TrimSpace(model)
  if model == "" {
    return ""
  }
  if HasProviderPrefix(model) {
    return model
  }
  p, ok := Lookup(prov)
  if !ok || p.Prefix == "" {
    return model
  }
  return p.Prefix + model
}

// NativeModelID removes the provider qualification prefix from model,
// returning the provider-native upstream model ID.
func NativeModelID(prov, model string) string {
  model = strings.TrimSpace(model)
  if model == "" {
    return ""
  }
  p, ok := Lookup(prov)
  if !ok || p.Prefix == "" {
    return model
  }
  if !strings.HasPrefix(model, p.Prefix) {
    return model
  }
  rest := strings.TrimPrefix(model, p.Prefix)
  if rest == "" {
    return model
  }
  return rest
}

// InferProvider returns the provider key implied by a qualified model string.
// Splits on the first "/" and checks if it's a known provider.
func InferProvider(model string) string {
  model = strings.TrimSpace(model)
  if model == "" {
    return ""
  }
  idx := strings.Index(model, "/")
  if idx <= 0 {
    return ""
  }
  prov := model[:idx]
  if _, ok := Lookup(prov); ok {
    return prov
  }
  return ""
}

// HarnessSlug returns the harness-native provider id for a catalog provider
// key, looking up the per-harness alias declared in the catalog.
func HarnessSlug(harness, provider string) string {
  p, ok := Lookup(provider)
  if !ok {
    return provider
  }
  return p.AliasFor(harness)
}

// DiracSlug is a back-compat thin wrapper around HarnessSlug for the
// dirac harness.
func DiracSlug(provider string) string {
  return HarnessSlug("dirac", provider)
}

// AllProviderKeys returns all provider keys, sorted.
func AllProviderKeys() []string {
  return slices.Sorted(maps.Keys(providers))
}
