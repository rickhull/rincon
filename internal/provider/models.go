package provider

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "os"
  "path/filepath"
  "sort"
  "strings"
  "time"
)

const (
  defaultModelsPath = "/models"
  defaultAuthStyle  = "bearer"
  httpTimeout       = 15 * time.Second
)

// ModelInfo is the normalized per-model record extracted from a provider's
// /models response.
type ModelInfo struct {
  ID string `json:"id"`
}

// ModelCache is the on-disk shape written to ~/.cache/rincon/models/<key>.json.
type ModelCache struct {
  Provider  string          `json:"provider"`
  FetchedAt time.Time       `json:"fetched_at"`
  Endpoint  string          `json:"endpoint"`
  Models    []ModelInfo     `json:"models"`
  Raw       json.RawMessage `json:"raw,omitempty"`
}

// CacheDir returns the XDG cache directory for rincon model lists.
func CacheDir() string {
  base := os.Getenv("XDG_CACHE_HOME")
  if base == "" {
    if home, err := os.UserHomeDir(); err == nil {
      base = filepath.Join(home, ".cache")
    }
  }
  return filepath.Join(base, "rincon", "models")
}

func cachePath(key string) string {
  return filepath.Join(CacheDir(), key+".json")
}

// ModelsURL returns the full /models endpoint URL for a provider, before
// applying any auth-style query-string transformation.
func ModelsURL(m Metadata) string {
  path := m.ModelsPath
  if path == "" {
    path = defaultModelsPath
  }
  return strings.TrimRight(m.APIBase, "/") + path
}

// FetchModels GETs the named provider's /models endpoint, parses common
// response shapes, and writes the normalized result to the XDG cache.
func FetchModels(key string) (*ModelCache, error) {
  m, ok, err := Lookup(key)
  if err != nil {
    return nil, err
  }
  if !ok {
    return nil, fmt.Errorf("unknown provider: %s", key)
  }
  apiKey := os.Getenv(m.KeyEnv)
  style := m.AuthStyle
  if style == "" {
    style = defaultAuthStyle
  }
  url := ModelsURL(m)
  if style == "query-key" {
    if apiKey == "" {
      return nil, fmt.Errorf("%s: %s not set", key, m.KeyEnv)
    }
    url += "?key=" + apiKey
  }
  req, err := http.NewRequest("GET", url, nil)
  if err != nil {
    return nil, err
  }
  switch style {
  case "bearer":
    if apiKey != "" {
      req.Header.Set("Authorization", "Bearer "+apiKey)
    }
  case "x-api-key":
    if apiKey == "" {
      return nil, fmt.Errorf("%s: %s not set", key, m.KeyEnv)
    }
    req.Header.Set("x-api-key", apiKey)
    req.Header.Set("anthropic-version", "2023-06-01")
  }
  req.Header.Set("Accept", "application/json")

  client := &http.Client{Timeout: httpTimeout}
  resp, err := client.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()
  body, err := io.ReadAll(resp.Body)
  if err != nil {
    return nil, err
  }
  if resp.StatusCode >= 300 {
    return nil, fmt.Errorf("%s: HTTP %d: %s", key, resp.StatusCode, truncate(body))
  }
  models, err := parseModelList(body)
  if err != nil {
    return nil, fmt.Errorf("%s: parse: %w", key, err)
  }
  cache := &ModelCache{
    Provider:  key,
    FetchedAt: time.Now().UTC(),
    Endpoint:  ModelsURL(m),
    Models:    models,
    Raw:       body,
  }
  if err := writeCache(key, cache); err != nil {
    return nil, err
  }
  return cache, nil
}

// ReadCache returns the cached model list for a provider, or (nil, nil) if
// no cache exists.
func ReadCache(key string) (*ModelCache, error) {
  data, err := os.ReadFile(cachePath(key))
  if err != nil {
    if os.IsNotExist(err) {
      return nil, nil
    }
    return nil, err
  }
  var cache ModelCache
  if err := json.Unmarshal(data, &cache); err != nil {
    return nil, err
  }
  return &cache, nil
}

// FreeTier values:
//   - "all"    every listed model is reachable on the provider's free tier
//   - "tagged" the response tags individual free models (today: openrouter
//     uses a ":free" suffix on the id)
//   - "none"   no free tier; filtering for free yields nothing
//   - ""       unknown / not declared; treated like "none"
const (
  FreeTierAll    = "all"
  FreeTierTagged = "tagged"
  FreeTierNone   = "none"
)

// IsFreeModel reports whether the given model id is on the provider's free
// tier. Driven by the catalog free_tier field; for "tagged" providers the
// per-model rule is currently the openrouter ":free" suffix convention.
func IsFreeModel(m Metadata, modelID string) bool {
  switch m.FreeTier {
  case FreeTierAll:
    return true
  case FreeTierTagged:
    return strings.HasSuffix(modelID, ":free")
  }
  return false
}

// FilterFreeModels returns the subset of models on the provider's free tier.
// For FreeTierAll providers the input is returned unchanged.
func FilterFreeModels(m Metadata, models []ModelInfo) []ModelInfo {
  if m.FreeTier == FreeTierAll {
    return models
  }
  if m.FreeTier != FreeTierTagged {
    return nil
  }
  out := make([]ModelInfo, 0, len(models))
  for _, mi := range models {
    if IsFreeModel(m, mi.ID) {
      out = append(out, mi)
    }
  }
  return out
}

// FilterByFamily returns the subset whose id begins with "<family>/".
// Bare-id providers (no slash in any id) yield an empty result.
func FilterByFamily(family string, models []ModelInfo) []ModelInfo {
  if family == "" {
    return models
  }
  pfx := family + "/"
  out := make([]ModelInfo, 0, len(models))
  for _, m := range models {
    if strings.HasPrefix(m.ID, pfx) {
      out = append(out, m)
    }
  }
  return out
}

// specialtyPatterns are id substrings (case-insensitive) for non-assistant
// models: classifiers, moderation/safety filters, OCR, audio, embeddings.
// These cannot serve a chat-completion contract.
var specialtyPatterns = []string{
  "whisper",
  "tts",
  "embed", // matches "embed", "embedding"
  "guard", // matches "llama-guard", "prompt-guard"
  "moderation",
  "safeguard",
  "ocr",
}

// minContextLength is the smallest openrouter context_length we keep by
// default; below this a model cannot hold meaningful prompt + repo context.
const minContextLength = 8192

// HardOutByID reports whether a model id is hard-excluded for rincon by id
// alone (specialty classifiers, OCR, embeddings, etc.). Universal across
// providers.
func HardOutByID(id string) bool {
  low := strings.ToLower(id)
  for _, pat := range specialtyPatterns {
    if strings.Contains(low, pat) {
      return true
    }
  }
  return false
}

// HardOutByContext reports whether a model is hard-excluded due to a context
// window below minContextLength. Returns false when context length is unknown
// (most providers don't surface it; only openrouter does today).
func HardOutByContext(ctx int) bool {
  return ctx > 0 && ctx < minContextLength
}

// FilterDefault drops the hard-out set: id-based specialty matches always,
// and openrouter's tiny-context entries when the raw response exposes
// context_length. Other providers fall through unchanged for context.
func FilterDefault(cache *ModelCache) []ModelInfo {
  if cache == nil {
    return nil
  }
  contexts := openrouterContextLengths(cache)
  out := make([]ModelInfo, 0, len(cache.Models))
  for _, m := range cache.Models {
    if HardOutByID(m.ID) {
      continue
    }
    if ctx, ok := contexts[m.ID]; ok && HardOutByContext(ctx) {
      continue
    }
    out = append(out, m)
  }
  return out
}

// openrouterContextLengths extracts {id: context_length} from the cached
// raw response for openrouter. Returns nil for non-openrouter caches or
// when the raw payload is absent.
func openrouterContextLengths(cache *ModelCache) map[string]int {
  if cache == nil || cache.Provider != "openrouter" || len(cache.Raw) == 0 {
    return nil
  }
  var parsed struct {
    Data []struct {
      ID            string `json:"id"`
      ContextLength int    `json:"context_length"`
    } `json:"data"`
  }
  if err := json.Unmarshal(cache.Raw, &parsed); err != nil {
    return nil
  }
  out := make(map[string]int, len(parsed.Data))
  for _, d := range parsed.Data {
    out[d.ID] = d.ContextLength
  }
  return out
}

// FilterByMatch returns the subset whose id contains the given substring.
// An empty match returns the input unchanged.
func FilterByMatch(match string, models []ModelInfo) []ModelInfo {
  if match == "" {
    return models
  }
  out := make([]ModelInfo, 0, len(models))
  for _, m := range models {
    if strings.Contains(m.ID, match) {
      out = append(out, m)
    }
  }
  return out
}

// CachedProviders returns the catalog keys that have a cache file on disk,
// in catalog order.
func CachedProviders() ([]string, error) {
  all, err := All()
  if err != nil {
    return nil, err
  }
  var out []string
  for _, m := range all {
    if _, err := os.Stat(cachePath(m.Key)); err == nil {
      out = append(out, m.Key)
    }
  }
  return out, nil
}

func parseModelList(body []byte) ([]ModelInfo, error) {
  var generic struct {
    Data []struct {
      ID string `json:"id"`
    } `json:"data"`
    Models []struct {
      Name string `json:"name"`
      ID   string `json:"id"`
    } `json:"models"`
  }
  if err := json.Unmarshal(body, &generic); err != nil {
    return nil, err
  }
  seen := map[string]bool{}
  var out []ModelInfo
  add := func(id string) {
    id = strings.TrimSpace(id)
    if id == "" || seen[id] {
      return
    }
    seen[id] = true
    out = append(out, ModelInfo{ID: id})
  }
  for _, d := range generic.Data {
    add(d.ID)
  }
  for _, mm := range generic.Models {
    if mm.ID != "" {
      add(mm.ID)
      continue
    }
    add(strings.TrimPrefix(mm.Name, "models/"))
  }
  sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
  return out, nil
}

func writeCache(key string, cache *ModelCache) error {
  if err := os.MkdirAll(CacheDir(), 0o755); err != nil {
    return err
  }
  data, err := json.MarshalIndent(cache, "", "  ")
  if err != nil {
    return err
  }
  return os.WriteFile(cachePath(key), data, 0o644)
}

func truncate(b []byte) string {
  s := strings.TrimSpace(string(b))
  if len(s) > 200 {
    s = s[:200] + "..."
  }
  return s
}
