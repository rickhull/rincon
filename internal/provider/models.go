package provider

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "os"
  "path/filepath"
  "sort"
  "strconv"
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
  ID               string  `json:"id"`
  ContextTokens    int     `json:"context_tokens,omitempty"`
  OutputTokens     int     `json:"output_tokens,omitempty"`
  ToolUse          string  `json:"tool_use,omitempty"`
  Free             string  `json:"free,omitempty"`
  PromptUSDPerMTok float64 `json:"prompt_usd_per_mtok,omitempty"`
  OutputUSDPerMTok float64 `json:"output_usd_per_mtok,omitempty"`
}

const (
  TriYes     = "yes"
  TriNo      = "no"
  TriUnknown = ""
)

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

// ModelsURL returns the full /models endpoint URL for a provider.
func ModelsURL(m Provider) string {
  path := m.ModelsPath
  if path == "" {
    path = defaultModelsPath
  }
  return strings.TrimRight(m.APIBase, "/") + path
}

// FetchModels GETs the named provider's /models endpoint, parses common
// response shapes, and writes the normalized result to the XDG cache.
func FetchModels(key string) (*ModelCache, error) {
  m, ok := Lookup(key)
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
  models, err := parseModelList(key, body)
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

// Free tier constants.
const (
  FreeTierAll    = "all"
  FreeTierTagged = "tagged"
  FreeTierNone   = "none"
)

// IsFreeModel reports whether the given model id is on the provider's free tier.
func IsFreeModel(m Provider, modelID string) bool {
  switch m.FreeTier {
  case FreeTierAll:
    return true
  case FreeTierTagged:
    return strings.HasSuffix(modelID, ":free")
  }
  return false
}

// FilterFreeModels returns the subset of models on the provider's free tier.
func FilterFreeModels(m Provider, models []ModelInfo) []ModelInfo {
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

// specialtyPatterns are id substrings for non-assistant models.
var specialtyPatterns = []string{
  "whisper",
  "tts",
  "embed",
  "guard",
  "moderation",
  "safeguard",
  "ocr",
}

const minContextLength = 8192

// HardOutByID reports whether a model id is hard-excluded by id alone.
func HardOutByID(id string) bool {
  low := strings.ToLower(id)
  for _, pat := range specialtyPatterns {
    if strings.Contains(low, pat) {
      return true
    }
  }
  return false
}

// HardOutByContext reports whether a model is hard-excluded due to tiny context.
func HardOutByContext(ctx int) bool {
  return ctx > 0 && ctx < minContextLength
}

// FilterDefault drops the hard-out set.
func FilterDefault(cache *ModelCache) []ModelInfo {
  if cache == nil {
    return nil
  }
  out := make([]ModelInfo, 0, len(cache.Models))
  for _, m := range cache.Models {
    if HardOutByID(m.ID) {
      continue
    }
    if HardOutByContext(m.ContextTokens) {
      continue
    }
    out = append(out, m)
  }
  return out
}

// FilterByMatch returns the subset whose id contains the given substring.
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
  all := All()
  var out []string
  for _, p := range all {
    if _, err := os.Stat(cachePath(p.Key)); err == nil {
      out = append(out, p.Key)
    }
  }
  return out, nil
}

func parseModelList(key string, body []byte) ([]ModelInfo, error) {
  switch key {
  case "openrouter":
    return parseOpenRouter(body)
  case "groq":
    return parseGroq(body)
  case "google":
    return parseGemini(body)
  case "anthropic":
    return parseAnthropic(body)
  case "mistral":
    return parseMistral(body)
  default:
    return parseGeneric(body)
  }
}

func sortByID(out []ModelInfo) []ModelInfo {
  sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
  return out
}

func parseGeneric(body []byte) ([]ModelInfo, error) {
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
  return sortByID(out), nil
}

func parseOpenRouter(body []byte) ([]ModelInfo, error) {
  var parsed struct {
    Data []struct {
      ID                  string   `json:"id"`
      ContextLength       int      `json:"context_length"`
      SupportedParameters []string `json:"supported_parameters"`
      TopProvider         struct {
        ContextLength       int `json:"context_length"`
        MaxCompletionTokens int `json:"max_completion_tokens"`
      } `json:"top_provider"`
      Pricing struct {
        Prompt     string `json:"prompt"`
        Completion string `json:"completion"`
      } `json:"pricing"`
    } `json:"data"`
  }
  if err := json.Unmarshal(body, &parsed); err != nil {
    return nil, err
  }
  out := make([]ModelInfo, 0, len(parsed.Data))
  for _, d := range parsed.Data {
    id := strings.TrimSpace(d.ID)
    if id == "" {
      continue
    }
    ctx := d.TopProvider.ContextLength
    if ctx == 0 {
      ctx = d.ContextLength
    }
    tool := TriNo
    for _, p := range d.SupportedParameters {
      if p == "tools" || p == "tool_choice" {
        tool = TriYes
        break
      }
    }
    promptUSD := parsePriceUSDPerMTok(d.Pricing.Prompt)
    outputUSD := parsePriceUSDPerMTok(d.Pricing.Completion)
    havePrice := d.Pricing.Prompt != "" || d.Pricing.Completion != ""
    free := TriUnknown
    if strings.HasSuffix(id, ":free") {
      free = TriYes
    } else if havePrice && promptUSD == 0 && outputUSD == 0 {
      free = TriYes
    } else if havePrice {
      free = TriNo
    }
    out = append(out, ModelInfo{
      ID:               id,
      ContextTokens:    ctx,
      OutputTokens:     d.TopProvider.MaxCompletionTokens,
      ToolUse:          tool,
      Free:             free,
      PromptUSDPerMTok: promptUSD,
      OutputUSDPerMTok: outputUSD,
    })
  }
  return sortByID(out), nil
}

func parseGroq(body []byte) ([]ModelInfo, error) {
  var parsed struct {
    Data []struct {
      ID                  string `json:"id"`
      ContextWindow       int    `json:"context_window"`
      MaxCompletionTokens int    `json:"max_completion_tokens"`
    } `json:"data"`
  }
  if err := json.Unmarshal(body, &parsed); err != nil {
    return nil, err
  }
  out := make([]ModelInfo, 0, len(parsed.Data))
  for _, d := range parsed.Data {
    id := strings.TrimSpace(d.ID)
    if id == "" {
      continue
    }
    out = append(out, ModelInfo{
      ID:            id,
      ContextTokens: d.ContextWindow,
      OutputTokens:  d.MaxCompletionTokens,
    })
  }
  return sortByID(out), nil
}

func parseGemini(body []byte) ([]ModelInfo, error) {
  var parsed struct {
    Models []struct {
      Name             string `json:"name"`
      InputTokenLimit  int    `json:"inputTokenLimit"`
      OutputTokenLimit int    `json:"outputTokenLimit"`
    } `json:"models"`
  }
  if err := json.Unmarshal(body, &parsed); err != nil {
    return nil, err
  }
  out := make([]ModelInfo, 0, len(parsed.Models))
  for _, m := range parsed.Models {
    id := strings.TrimSpace(strings.TrimPrefix(m.Name, "models/"))
    if id == "" {
      continue
    }
    out = append(out, ModelInfo{
      ID:            id,
      ContextTokens: m.InputTokenLimit,
      OutputTokens:  m.OutputTokenLimit,
    })
  }
  return sortByID(out), nil
}

func parseAnthropic(body []byte) ([]ModelInfo, error) {
  var parsed struct {
    Data []struct {
      ID             string `json:"id"`
      MaxInputTokens int    `json:"max_input_tokens"`
      MaxTokens      int    `json:"max_tokens"`
    } `json:"data"`
  }
  if err := json.Unmarshal(body, &parsed); err != nil {
    return nil, err
  }
  out := make([]ModelInfo, 0, len(parsed.Data))
  for _, d := range parsed.Data {
    id := strings.TrimSpace(d.ID)
    if id == "" {
      continue
    }
    out = append(out, ModelInfo{
      ID:            id,
      ContextTokens: d.MaxInputTokens,
      OutputTokens:  d.MaxTokens,
    })
  }
  return sortByID(out), nil
}

func parseMistral(body []byte) ([]ModelInfo, error) {
  var parsed struct {
    Data []struct {
      ID               string `json:"id"`
      MaxContextLength int    `json:"max_context_length"`
      Capabilities     struct {
        FunctionCalling bool `json:"function_calling"`
      } `json:"capabilities"`
    } `json:"data"`
  }
  if err := json.Unmarshal(body, &parsed); err != nil {
    return nil, err
  }
  out := make([]ModelInfo, 0, len(parsed.Data))
  for _, d := range parsed.Data {
    id := strings.TrimSpace(d.ID)
    if id == "" {
      continue
    }
    tool := TriNo
    if d.Capabilities.FunctionCalling {
      tool = TriYes
    }
    out = append(out, ModelInfo{
      ID:            id,
      ContextTokens: d.MaxContextLength,
      ToolUse:       tool,
    })
  }
  return sortByID(out), nil
}

func parsePriceUSDPerMTok(s string) float64 {
  s = strings.TrimSpace(s)
  if s == "" {
    return 0
  }
  v, err := strconv.ParseFloat(s, 64)
  if err != nil {
    return 0
  }
  return v * 1e6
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
