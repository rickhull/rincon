package provider

import (
  "bufio"
  "embed"
  "sort"
  "strings"
)

//go:embed providers.config
var embeddedConfig embed.FS

type Kind string

const (
  KindDirect  Kind = "direct"
  KindGateway Kind = "gateway"
)

// LLMHints carries provider-specific knobs the llm CLI needs.
type LLMHints struct {
  Plugin       string `json:"plugin,omitempty"`
  KeyEnv       string `json:"key_env,omitempty"`
  NeedsRefresh bool   `json:"needs_refresh,omitempty"`
}

type Metadata struct {
  Key          string            `json:"key"`
  Alias        string            `json:"alias,omitempty"`
  Kind         Kind              `json:"kind"`
  APIBase      string            `json:"api_base"`
  DefaultModel string            `json:"default_model,omitempty"`
  KeyEnv       string            `json:"key_env,omitempty"`
  Prefix       string            `json:"prefix,omitempty"`
  Harnesses    []string          `json:"harnesses,omitempty"`
  Aliases      map[string]string `json:"aliases,omitempty"`
  LLM          *LLMHints         `json:"llm,omitempty"`
  ModelsPath   string            `json:"models_path,omitempty"`
  AuthStyle    string            `json:"auth_style,omitempty"`
  FreeTier     string            `json:"free_tier,omitempty"`
}

// AliasFor returns the harness-native slug for this provider, falling back
// to the catalog Key when no alias is registered.
func (m Metadata) AliasFor(harness string) string {
  if slug, ok := m.Aliases[harness]; ok {
    return slug
  }
  return m.Key
}

// SupportsHarness reports whether this provider declares support for the
// named harness via its harnesses list.
func (m Metadata) SupportsHarness(harness string) bool {
  for _, h := range m.Harnesses {
    if h == harness {
      return true
    }
  }
  return false
}

func All() ([]Metadata, error) {
  data, err := embeddedConfig.ReadFile("providers.config")
  if err != nil {
    return nil, err
  }
  return parseConfig(string(data))
}

func parseConfig(data string) ([]Metadata, error) {
  byKey := map[string]*Metadata{}
  scanner := bufio.NewScanner(strings.NewReader(data))
  for scanner.Scan() {
    line := strings.TrimSpace(scanner.Text())
    if line == "" || strings.HasPrefix(line, "#") {
      continue
    }
    keyField, value, ok := strings.Cut(line, "=")
    if !ok {
      continue
    }
    key, field, ok := strings.Cut(keyField, ".")
    if !ok || key == "" || field == "" {
      continue
    }
    m := byKey[key]
    if m == nil {
      m = &Metadata{Key: key}
      byKey[key] = m
    }
    setMetadataField(m, field, value)
  }
  if err := scanner.Err(); err != nil {
    return nil, err
  }

  items := make([]Metadata, 0, len(byKey))
  for _, m := range byKey {
    items = append(items, *m)
  }
  sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
  return items, nil
}

func setMetadataField(m *Metadata, field, value string) {
  switch field {
  case "kind":
    m.Kind = Kind(value)
  case "alias":
    m.Alias = value
  case "api_base":
    m.APIBase = value
  case "default_model":
    m.DefaultModel = value
  case "key_env":
    m.KeyEnv = value
  case "prefix":
    m.Prefix = value
  case "harnesses":
    m.Harnesses = splitCSV(value)
    return
  case "models_path":
    m.ModelsPath = value
  case "auth_style":
    m.AuthStyle = value
  case "free_tier":
    m.FreeTier = value
  }
  if sub, name, ok := strings.Cut(field, "."); ok {
    switch sub {
    case "aliases":
      if m.Aliases == nil {
        m.Aliases = map[string]string{}
      }
      m.Aliases[name] = value
    case "llm":
      if m.LLM == nil {
        m.LLM = &LLMHints{}
      }
      switch name {
      case "plugin":
        m.LLM.Plugin = value
      case "key_env":
        m.LLM.KeyEnv = value
      case "needs_refresh":
        m.LLM.NeedsRefresh = value == "true"
      }
    }
  }
}

func splitCSV(value string) []string {
  if value == "" {
    return nil
  }
  parts := strings.Split(value, ",")
  out := make([]string, 0, len(parts))
  for _, p := range parts {
    if t := strings.TrimSpace(p); t != "" {
      out = append(out, t)
    }
  }
  return out
}

func Lookup(key string) (Metadata, bool, error) {
  items, err := All()
  if err != nil {
    return Metadata{}, false, err
  }
  for _, item := range items {
    if item.Key == key {
      return item, true, nil
    }
  }
  return Metadata{}, false, nil
}

// LookupAlias returns the provider whose Alias field matches.
func LookupAlias(alias string) (Metadata, bool, error) {
  items, err := All()
  if err != nil {
    return Metadata{}, false, err
  }
  for _, item := range items {
    if item.Alias == alias {
      return item, true, nil
    }
  }
  return Metadata{}, false, nil
}

// ResolveKey resolves an input string to a provider by key first, then by
// alias. Mirrors forge.ResolveKey.
func ResolveKey(input string) (Metadata, bool, error) {
  if m, ok, err := Lookup(input); err != nil || ok {
    return m, ok, err
  }
  return LookupAlias(input)
}

// SupportedBy returns provider keys (in catalog order) that declare support
// for the named harness.
func SupportedBy(harness string) []string {
  items, err := All()
  if err != nil {
    return nil
  }
  var out []string
  for _, item := range items {
    if item.SupportsHarness(harness) {
      out = append(out, item.Key)
    }
  }
  return out
}
