package probe

import (
  "context"
  "crypto/tls"
  "fmt"
  "io"
  "net/http"
)

type AuthStyle string

const (
  AuthBearer  AuthStyle = "bearer"
  AuthXAPIKey AuthStyle = "x-api-key"
  AuthQuery   AuthStyle = "query"
)

// KeyProbe validates an API key against a provider's lightweight auth endpoint.
// It reads the key value only for the HTTP probe — the key is never logged.
type KeyProbe struct {
  ProviderKey string
  Endpoint    string
  AuthStyle   AuthStyle
  QueryParam  string // only used when AuthStyle == AuthQuery
  KeyValue    string
  // ExtraHeaders are sent on every request (e.g. anthropic-version).
  ExtraHeaders map[string]string
}

func (p KeyProbe) Run(ctx context.Context) Result {
  r := Result{Target: p.ProviderKey}
  if p.KeyValue == "" {
    r.Status = StatusMissing
    r.Detail = "key not set"
    return r
  }

  targetURL := p.Endpoint
  if p.AuthStyle == AuthQuery && p.QueryParam != "" {
    targetURL = fmt.Sprintf("%s?%s=%s", p.Endpoint, p.QueryParam, p.KeyValue)
  }

  req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
  if err != nil {
    r.Status = StatusError
    r.Detail = err.Error()
    return r
  }

  switch p.AuthStyle {
  case AuthBearer:
    req.Header.Set("Authorization", "Bearer "+p.KeyValue)
  case AuthXAPIKey:
    req.Header.Set("x-api-key", p.KeyValue)
  }
  for k, v := range p.ExtraHeaders {
    req.Header.Set(k, v)
  }

  client := &http.Client{
    Timeout: httpTimeout,
    Transport: &http.Transport{
      TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
    },
  }
  resp, err := client.Do(req)
  if err != nil {
    r.Status = StatusError
    r.Detail = err.Error()
    return r
  }
  defer resp.Body.Close()
  _, _ = io.Copy(io.Discard, resp.Body)

  if resp.StatusCode == http.StatusOK {
    r.Status = StatusOK
    r.Detail = "key accepted"
    return r
  }
  r.Status = StatusInvalid
  r.Detail = fmt.Sprintf("key rejected (HTTP %d)", resp.StatusCode)
  return r
}

// ProviderKeyProbes returns KeyProbe descriptors for known providers.
// KeyValue must be populated by the caller from the environment.
var ProviderKeyProbes = map[string]KeyProbe{
  "groq": {
    ProviderKey: "groq",
    Endpoint:    "https://api.groq.com/openai/v1/models",
    AuthStyle:   AuthBearer,
  },
  "openrouter": {
    ProviderKey: "openrouter",
    Endpoint:    "https://openrouter.ai/api/v1/auth/key",
    AuthStyle:   AuthBearer,
  },
  "anthropic": {
    ProviderKey: "anthropic",
    Endpoint:    "https://api.anthropic.com/v1/models",
    AuthStyle:   AuthXAPIKey,
    ExtraHeaders: map[string]string{
      "anthropic-version": "2023-06-01",
    },
  },
  "mistral": {
    ProviderKey: "mistral",
    Endpoint:    "https://api.mistral.ai/v1/models",
    AuthStyle:   AuthBearer,
  },
  "deepseek": {
    ProviderKey: "deepseek",
    Endpoint:    "https://api.deepseek.com/models",
    AuthStyle:   AuthBearer,
  },
  "xai": {
    ProviderKey: "xai",
    Endpoint:    "https://api.x.ai/v1/models",
    AuthStyle:   AuthBearer,
  },
  "gemini": {
    ProviderKey: "gemini",
    Endpoint:    "https://generativelanguage.googleapis.com/v1beta/models",
    AuthStyle:   AuthQuery,
    QueryParam:  "key",
  },
}

// ProbeForProvider returns the KeyProbe for a provider with KeyValue populated
// from the given key string. Returns false if no probe is defined.
func ProbeForProvider(providerKey, keyValue string) (KeyProbe, bool) {
  tmpl, ok := ProviderKeyProbes[providerKey]
  if !ok {
    return KeyProbe{}, false
  }
  tmpl.KeyValue = keyValue
  return tmpl, true
}
