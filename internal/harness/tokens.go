package harness

import (
  "strings"

  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/provider"
)

// CapabilityTokens computes the capability-derived tokens consumed by the
// brace-substitution pass in execHarness. The result is keyed by token name
// (no surrounding braces).
//
// Each token is scoped to a single harness — {codex_sandbox} only ever
// appears in [harness.codex].args, and so on. Returning all of them in a
// flat map is harmless because substitute() is a no-op when the token
// string is absent from the args.
func CapabilityTokens(entry capabilities.Entry, hc *config.HarnessConfig, cfg *cli.Config) map[string]string {
  route := ResolveRoute(hc, cfg)
  return map[string]string{
    "codex_sandbox":  codexSandbox(entry),
    "pi_tools":       piTools(entry),
    "model":          route.QualifiedModel(),
    "provider_model": route.NativeModelID(),
    "provider_slug":  route.ProviderSlug(),
  }
}

// ResolveRoute is the single authority for resolving the effective
// provider and model from a harness config and CLI config. It replaces the
// former resolveProvider/resolveModel/resolveProviderSlug chain, which had
// cross-call dependencies that were fragile under refactoring.
//
// Resolution order for model:
//  1. harness config model
//  2. CLI config model
//  3. provider default model (from catalog)
//
// Resolution order for provider:
//  1. inferred from the qualified model string
//  2. harness config provider
func ResolveRoute(hc *config.HarnessConfig, cfg *cli.Config) RouteResolution {
  if hc == nil {
    return RouteResolution{}
  }

  // CLI provider override (resolved via key or alias).
  var cliProv string
  if cfg != nil && cfg.Provider != "" {
    if p, ok, _ := provider.ResolveKey(cfg.Provider); ok {
      cliProv = p.Key
    } else {
      cliProv = cfg.Provider
    }
  }

  // Resolve model first — provider inference depends on it.
  var model string
  if hc.Model != "" {
    model = hc.Model
  } else if cfg != nil && cfg.Model != "" {
    model = cfg.Model
  } else {
    fallback := cliProv
    if fallback == "" {
      fallback = hc.Provider
    }
    if fallback != "" {
      if p, ok, _ := provider.Lookup(fallback); ok && p.DefaultModel != "" {
        model = p.DefaultModel
      }
    }
  }

  // Resolve provider: explicit CLI override wins, then inference from the
  // qualified model, then harness config.
  var prov string
  if cliProv != "" {
    prov = cliProv
  }
  if prov == "" && model != "" {
    prov = provider.InferProvider(model)
  }
  if prov == "" && hc.Provider != "" {
    prov = hc.Provider
  }

  return RouteResolution{
    RequestedProvider: prov,
    RequestedModel:    model,
    providerSlug:      provider.HarnessSlug(hc.Command, prov),
  }
}

// QualifiedModel returns the model with its provider prefix ensured.
func (r RouteResolution) QualifiedModel() string {
  if r.RequestedModel == "" {
    return ""
  }
  return provider.QualifyModel(r.RequestedProvider, r.RequestedModel)
}

// NativeModelID returns the provider-native model ID (prefix stripped).
func (r RouteResolution) NativeModelID() string {
  if r.RequestedModel == "" {
    return ""
  }
  return provider.NativeModelID(r.RequestedProvider, r.RequestedModel)
}

// ProviderSlug returns the harness-native provider id.
func (r RouteResolution) ProviderSlug() string {
  return r.providerSlug
}

func codexSandbox(entry capabilities.Entry) string {
  if hasTool(entry.Tools, "edit") && hasTool(entry.Tools, "write") {
    return "workspace-write"
  }
  return "read-only"
}

func piTools(entry capabilities.Entry) string {
  if len(entry.Tools) == 0 {
    return "read"
  }
  return strings.Join(entry.Tools, ",")
}

func hasTool(tools []string, name string) bool {
  for _, t := range tools {
    if t == name {
      return true
    }
  }
  return false
}
