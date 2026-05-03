package capabilities

import (
  "context"

  "github.com/rickhull/rincon/internal/probe"
  "github.com/rickhull/rincon/internal/provider"
)

// KeyStatus is the per-env-var probe result. There is no Value field
// by design — see internal/secrets for the trust boundary that ensures
// Rincon never reads or stores API-key values.
type KeyStatus struct {
  Name    string
  Present bool
}

// ProviderKeys is the set of provider API-key env vars Rincon surfaces in
// `rincon capabilities`. It is derived from the generated provider catalog
// so provider-key reporting stays aligned with providers.overlay.
//
// Names listed here are passed to probe.EnvProbe for a presence-only check.
// Their values are never read by Rincon code; child harness processes inherit
// them via os.Environ().
var ProviderKeys = providerKeyEnvs()

func providerKeyEnvs() []string {
  seen := map[string]bool{}
  var out []string
  for _, p := range provider.All() {
    if p.KeyEnv == "" || seen[p.KeyEnv] {
      continue
    }
    seen[p.KeyEnv] = true
    out = append(out, p.KeyEnv)
  }
  return out
}

// ProbeKeys checks each name in ProviderKeys via the secrets package
// and returns presence-only status keyed by env var name. An env var
// set to the empty string is reported as not present.
func ProbeKeys() map[string]KeyStatus {
  out := make(map[string]KeyStatus, len(ProviderKeys))
  for _, name := range ProviderKeys {
    r := probe.EnvProbe{Name: name}.Run(context.Background())
    out[name] = KeyStatus{Name: name, Present: r.Status == probe.StatusOK}
  }
  return out
}
