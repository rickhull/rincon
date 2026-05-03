package harness

import (
  "slices"
  "strings"

  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/route"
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
  rt := route.ResolveRoute(hc, cfg)
  return map[string]string{
    "codex_sandbox":  codexSandbox(entry),
    "pi_tools":       piTools(entry),
    "model":          rt.QualifiedModel(),
    "provider_model": rt.NativeModelID(),
    "provider_slug":  rt.ProviderSlug(),
  }
}

// Re-export ResolveRoute from route package.
var ResolveRoute = route.ResolveRoute

func codexSandbox(entry capabilities.Entry) string {
  if slices.Contains(entry.Tools, "edit") && slices.Contains(entry.Tools, "write") {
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
