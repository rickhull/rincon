package capabilities

import (
  "context"

  "github.com/rickhull/rincon/internal/probe"
)

// KeyStatus is the per-env-var probe result. There is no Value field
// by design — see internal/secrets for the trust boundary that ensures
// Rincon never reads or stores API-key values.
type KeyStatus struct {
  Name    string
  Present bool
}

// ProviderKeys is the set of LLM-provider API-key env vars Rincon
// surfaces in `rincon capabilities`. Order is alphabetical so report
// output is stable.
//
// Names listed here are passed to internal/secrets.IsNonEmpty for a
// presence-only check. Their values are never read by Rincon code;
// child harness processes inherit them via os.Environ().
var ProviderKeys = []string{
  "ANTHROPIC_API_KEY",
  "DEEPSEEK_API_KEY",
  "GEMINI_API_KEY",
  "GROQ_API_KEY",
  "OPENAI_API_KEY",
  "OPENROUTER_API_KEY",
  "XAI_API_KEY",
  "ZAI_API_KEY",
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
