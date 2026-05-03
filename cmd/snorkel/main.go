package main

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "os"
  "regexp"
  "sort"
  "strconv"
  "strings"
  "text/template"
  "time"
)

func main() {
  if len(os.Args) < 2 {
    fmt.Fprintln(os.Stderr, "usage: snorkel <command>")
    fmt.Fprintln(os.Stderr, "commands: inhale, exhale")
    os.Exit(1)
  }
  switch os.Args[1] {
  case "inhale":
    if err := runInhale(); err != nil {
      fmt.Fprintf(os.Stderr, "snorkel inhale: %v\n", err)
      os.Exit(1)
    }
  case "exhale":
    if err := runExhale(); err != nil {
      fmt.Fprintf(os.Stderr, "snorkel exhale: %v\n", err)
      os.Exit(1)
    }
  default:
    fmt.Fprintf(os.Stderr, "snorkel: unknown command %q\n", os.Args[1])
    os.Exit(1)
  }
}

// --- inhale: fetch model catalog and convert to JSON ---

const modelsURL = "https://raw.githubusercontent.com/badlogic/pi-mono/refs/heads/main/packages/ai/src/models.generated.ts"

const (
  minResponseBytes = 10_000
  maxResponseBytes = 2_000_000
  minProviders     = 5
  minModels        = 100
  httpTimeout      = 30 * time.Second
)

func runInhale() error {
  fmt.Fprintln(os.Stderr, "snorkel inhale: fetching", modelsURL)
  ts, err := fetchModelsTS()
  if err != nil {
    return err
  }
  fmt.Fprintf(os.Stderr, "snorkel inhale: downloaded %d bytes\n", len(ts))

  jsonBytes, providerCount, modelCount, err := convertAndValidate(ts)
  if err != nil {
    return err
  }

  dst := "internal/provider/models.json"
  if err := os.WriteFile(dst, jsonBytes, 0o644); err != nil {
    return fmt.Errorf("write %s: %w", dst, err)
  }

  fmt.Fprintf(os.Stderr, "snorkel inhale: wrote %d providers, %d models to %s\n", providerCount, modelCount, dst)
  return nil
}

func fetchModelsTS() ([]byte, error) {
  client := &http.Client{Timeout: httpTimeout}
  req, err := http.NewRequest("GET", modelsURL, nil)
  if err != nil {
    return nil, fmt.Errorf("build request: %w", err)
  }
  req.Header.Set("User-Agent", "snorkel/1.0")
  resp, err := client.Do(req)
  if err != nil {
    return nil, fmt.Errorf("fetch: %w", err)
  }
  defer resp.Body.Close()
  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
  }
  body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
  if err != nil {
    return nil, fmt.Errorf("read body: %w", err)
  }
  if len(body) > maxResponseBytes {
    return nil, fmt.Errorf("response too large: >%d bytes", maxResponseBytes)
  }
  if len(body) < minResponseBytes {
    return nil, fmt.Errorf("response too small: %d bytes (<%d)", len(body), minResponseBytes)
  }
  if !strings.Contains(string(body), "MODELS") {
    return nil, fmt.Errorf("response does not contain MODELS — wrong file?")
  }
  return body, nil
}

// ts-to-JSON conversion regexes.
var (
  reComment       = regexp.MustCompile(`(?m)^//.*\n`)
  reImport        = regexp.MustCompile(`(?m)^import .*\n`)
  reSatisfies     = regexp.MustCompile(`\}\s*satisfies\s+Model<[^>]*>`)
  reAsConst       = regexp.MustCompile(`\s+as\s+const;`)
  reUnquotedKey   = regexp.MustCompile(`(?m)^(\s+)([a-zA-Z_]\w*):`)
  reTrailingComma = regexp.MustCompile(`,\s*([}\]])`)
)

func convertAndValidate(ts []byte) ([]byte, int, int, error) {
  src := string(ts)

  // Strip TS wrapper.
  src = reComment.ReplaceAllString(src, "")
  src = reImport.ReplaceAllString(src, "")
  src = strings.Replace(src, "export const MODELS = ", "", 1)
  src = reSatisfies.ReplaceAllString(src, "}")
  src = reAsConst.ReplaceAllString(src, "")

  // Quote unquoted object keys (only at line start after whitespace).
  src = reUnquotedKey.ReplaceAllString(src, `$1"$2":`)

  // Remove trailing commas.
  src = reTrailingComma.ReplaceAllString(src, "$1")

  // Parse and validate.
  var catalog map[string]map[string]json.RawMessage
  if err := json.Unmarshal([]byte(src), &catalog); err != nil {
    // Write failed conversion to temp file for debugging.
    tmpPath := "/tmp/snorkel_inhale_failed.json"
    _ = os.WriteFile(tmpPath, []byte(src), 0o644)
    return nil, 0, 0, fmt.Errorf("JSON parse failed (wrote bad output to %s): %w", tmpPath, err)
  }

  providerCount := len(catalog)
  if providerCount < minProviders {
    return nil, 0, 0, fmt.Errorf("only %d providers (expected >=%d) — catalog may be truncated", providerCount, minProviders)
  }

  var modelCount int
  for prov, models := range catalog {
    modelCount += len(models)
    if len(models) == 0 {
      return nil, 0, 0, fmt.Errorf("provider %q has zero models", prov)
    }
    // Spot-check the first model for required fields.
    for _, raw := range models {
      if err := validateModelFields(raw); err != nil {
        return nil, 0, 0, fmt.Errorf("provider %q: %w", prov, err)
      }
      break
    }
  }

  if modelCount < minModels {
    return nil, 0, 0, fmt.Errorf("only %d models (expected >=%d) — catalog may be truncated", modelCount, minModels)
  }

  // Pretty-print.
  out, err := json.MarshalIndent(catalog, "", "  ")
  if err != nil {
    return nil, 0, 0, fmt.Errorf("re-marshal: %w", err)
  }
  return out, providerCount, modelCount, nil
}

func validateModelFields(raw json.RawMessage) error {
  var m struct {
    ID            string `json:"id"`
    Provider      string `json:"provider"`
    BaseURL       string `json:"baseUrl"`
    ContextWindow int    `json:"contextWindow"`
    MaxTokens     int    `json:"maxTokens"`
    Cost          *struct {
      Input      float64 `json:"input"`
      Output     float64 `json:"output"`
      CacheRead  float64 `json:"cacheRead"`
      CacheWrite float64 `json:"cacheWrite"`
    } `json:"cost"`
  }
  if err := json.Unmarshal(raw, &m); err != nil {
    return fmt.Errorf("unmarshal sample model: %w", err)
  }
  if m.ID == "" {
    return fmt.Errorf("missing id")
  }
  if m.Provider == "" {
    return fmt.Errorf("missing provider")
  }
  if m.BaseURL == "" {
    // Empty baseUrl is valid for providers where the endpoint is user-configured (e.g. azure).
  }
  if m.ContextWindow <= 0 {
    return fmt.Errorf("missing or zero contextWindow")
  }
  if m.MaxTokens <= 0 {
    return fmt.Errorf("missing or zero maxTokens")
  }
  if m.Cost == nil {
    return fmt.Errorf("missing cost block")
  }
  return nil
}

// --- exhale: generate Go code from model catalog JSON ---

type exhaleModel struct {
  ID             string
  Name           string
  API            string
  Provider       string
  BaseURL        string
  ContextWindow  int
  MaxOutput      int
  Reasoning      bool
  InputImage     bool
  CostInput      float64
  CostOutput     float64
  CostCacheRead  float64
  CostCacheWrite float64
}

type overlayProvider struct {
  Key          string
  Alias        string
  KeyEnv       string
  DefaultModel string
  Harnesses    []string
  Aliases      map[string]string
  LLMPlugin    string
  LLMKeyEnv    string
  LLMRefresh   bool
  ModelsPath   string
  AuthStyle    string
  FreeTier     string
}

func runExhale() error {
  src := "internal/provider/models.json"
  data, err := os.ReadFile(src)
  if err != nil {
    return fmt.Errorf("read %s: %w", src, err)
  }

  var raw map[string]map[string]json.RawMessage
  if err := json.Unmarshal(data, &raw); err != nil {
    return fmt.Errorf("parse %s: %w", src, err)
  }

  // Parse all models and derive per-provider auto fields.
  type provEntry struct {
    Models   []exhaleModel
    BaseURL  string
    HasSlash bool
  }
  provEntries := make(map[string]*provEntry, len(raw))
  var totalCount int
  for provName, models := range raw {
    pe := &provEntry{}
    provEntries[provName] = pe
    for _, rawMsg := range models {
      totalCount++
      var m struct {
        ID            string   `json:"id"`
        Name          string   `json:"name"`
        API           string   `json:"api"`
        Provider      string   `json:"provider"`
        BaseURL       string   `json:"baseUrl"`
        ContextWindow int      `json:"contextWindow"`
        MaxTokens     int      `json:"maxTokens"`
        Reasoning     bool     `json:"reasoning"`
        Input         []string `json:"input"`
        Cost          struct {
          Input      float64 `json:"input"`
          Output     float64 `json:"output"`
          CacheRead  float64 `json:"cacheRead"`
          CacheWrite float64 `json:"cacheWrite"`
        } `json:"cost"`
      }
      if err := json.Unmarshal(rawMsg, &m); err != nil {
        return fmt.Errorf("parse model under %s: %w", provName, err)
      }
      inputImage := false
      for _, v := range m.Input {
        if v == "image" {
          inputImage = true
        }
      }
      if pe.BaseURL == "" && m.BaseURL != "" {
        pe.BaseURL = m.BaseURL
      }
      if strings.Contains(m.ID, "/") {
        pe.HasSlash = true
      }
      pe.Models = append(pe.Models, exhaleModel{
        ID:             m.ID,
        Name:           m.Name,
        API:            m.API,
        Provider:       m.Provider,
        BaseURL:        m.BaseURL,
        ContextWindow:  m.ContextWindow,
        MaxOutput:      m.MaxTokens,
        Reasoning:      m.Reasoning,
        InputImage:     inputImage,
        CostInput:      m.Cost.Input,
        CostOutput:     m.Cost.Output,
        CostCacheRead:  m.Cost.CacheRead,
        CostCacheWrite: m.Cost.CacheWrite,
      })
    }
  }

  // Parse overlay for hand-maintained fields.
  overlays, err := parseOverlay("internal/provider/providers.overlay")
  if err != nil {
    return fmt.Errorf("overlay: %w", err)
  }

  // Build model table template data (all providers from models.json).
  var modelProviders []tmplProvider
  provNames := make([]string, 0, len(provEntries))
  for k := range provEntries {
    provNames = append(provNames, k)
  }
  sort.Strings(provNames)
  for _, name := range provNames {
    pe := provEntries[name]
    sort.Slice(pe.Models, func(i, j int) bool {
      return pe.Models[i].ID < pe.Models[j].ID
    })
    modelProviders = append(modelProviders, tmplProvider{
      Name:    name,
      Direct:  !pe.HasSlash,
      BaseURL: pe.BaseURL,
      Models:  pe.Models,
    })
  }

  // Build provider table template data (only providers with overlay entries).
  var overlayProviders []tmplOverlayProvider
  overlayKeys := make([]string, 0, len(overlays))
  for k := range overlays {
    overlayKeys = append(overlayKeys, k)
  }
  sort.Strings(overlayKeys)
  for _, key := range overlayKeys {
    ov := overlays[key]
    pe := provEntries[key]
    kind := "direct"
    apiBase := ""
    if pe != nil {
      if pe.HasSlash {
        kind = "gateway"
      }
      apiBase = pe.BaseURL
    }
    harnesses := strings.Join(ov.Harnesses, ", ")
    hasAliases := len(ov.Aliases) > 0
    hasLLM := ov.LLMPlugin != "" || ov.LLMKeyEnv != "" || ov.LLMRefresh
    overlayProviders = append(overlayProviders, tmplOverlayProvider{
      Key:          key,
      Alias:        ov.Alias,
      Kind:         kind,
      APIBase:      apiBase,
      DefaultModel: ov.DefaultModel,
      KeyEnv:       ov.KeyEnv,
      Prefix:       key + "/",
      Harnesses:    harnesses,
      HasAliases:   hasAliases,
      Aliases:      ov.Aliases,
      HasLLM:       hasLLM,
      LLMPlugin:    ov.LLMPlugin,
      LLMKeyEnv:    ov.LLMKeyEnv,
      LLMRefresh:   ov.LLMRefresh,
      ModelsPath:   ov.ModelsPath,
      AuthStyle:    ov.AuthStyle,
      FreeTier:     ov.FreeTier,
    })
  }

  dst := "internal/provider/catalog_generated.go"
  f, err := os.Create(dst)
  if err != nil {
    return fmt.Errorf("create %s: %w", dst, err)
  }
  defer f.Close()

  td := exhaleTemplateData{
    ModelProviders:   modelProviders,
    OverlayProviders: overlayProviders,
  }
  if err := exhaleTmpl.Execute(f, td); err != nil {
    return fmt.Errorf("template: %w", err)
  }

  fmt.Fprintf(os.Stderr, "snorkel exhale: wrote %d model providers, %d overlay providers, %d models to %s\n",
    len(modelProviders), len(overlayProviders), totalCount, dst)
  return nil
}

type exhaleTemplateData struct {
  ModelProviders   []tmplProvider
  OverlayProviders []tmplOverlayProvider
}

type tmplProvider struct {
  Name    string
  Direct  bool
  BaseURL string
  Models  []exhaleModel
}

type tmplOverlayProvider struct {
  Key          string
  Alias        string
  Kind         string
  APIBase      string
  DefaultModel string
  KeyEnv       string
  Prefix       string
  Harnesses    string
  HasAliases   bool
  Aliases      map[string]string
  HasLLM       bool
  LLMPlugin    string
  LLMKeyEnv    string
  LLMRefresh   bool
  ModelsPath   string
  AuthStyle    string
  FreeTier     string
}

func parseOverlay(path string) (map[string]*overlayProvider, error) {
  data, err := os.ReadFile(path)
  if err != nil {
    return nil, fmt.Errorf("read %s: %w", path, err)
  }
  byKey := map[string]*overlayProvider{}
  for _, line := range strings.Split(string(data), "\n") {
    line = strings.TrimSpace(line)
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
    ov := byKey[key]
    if ov == nil {
      ov = &overlayProvider{Key: key}
      byKey[key] = ov
    }
    switch field {
    case "alias":
      ov.Alias = value
    case "key_env":
      ov.KeyEnv = value
    case "default_model":
      ov.DefaultModel = value
    case "harnesses":
      ov.Harnesses = splitCSV(value)
    case "models_path":
      ov.ModelsPath = value
    case "auth_style":
      ov.AuthStyle = value
    case "free_tier":
      ov.FreeTier = value
    }
    if sub, name, ok := strings.Cut(field, "."); ok {
      switch sub {
      case "aliases":
        if ov.Aliases == nil {
          ov.Aliases = map[string]string{}
        }
        ov.Aliases[name] = value
      case "llm":
        switch name {
        case "plugin":
          ov.LLMPlugin = value
        case "key_env":
          ov.LLMKeyEnv = value
        case "needs_refresh":
          ov.LLMRefresh = value == "true"
        }
      }
    }
  }
  return byKey, nil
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

var exhaleTmpl = template.Must(template.New("exhale").Funcs(template.FuncMap{
  "q":        func(s string) string { return fmt.Sprintf("%q", s) },
  "splitCSV": splitCSV,
}).Parse(`// Code generated by snorkel exhale. DO NOT EDIT.
// Source: internal/provider/models.json
package provider

var models = map[string]map[string]Model{
{{- range .ModelProviders}}
  {{q .Name}}: {
{{- range .Models}}
    {{q .ID}}: {ID: {{q .ID}}, Name: {{q .Name}}, API: {{q .API}}, Provider: {{q .Provider}}, BaseURL: {{q .BaseURL}}, ContextWindow: {{.ContextWindow}}, MaxOutput: {{.MaxOutput}}, Reasoning: {{.Reasoning}}, InputImage: {{.InputImage}}, CostInput: {{.CostInput}}, CostOutput: {{.CostOutput}}, CostCacheRead: {{.CostCacheRead}}, CostCacheWrite: {{.CostCacheWrite}}},
{{- end}}
  },
{{- end}}
}

var providers = map[string]Provider{
{{- range .OverlayProviders}}
  {{q .Key}}: {Key: {{q .Key}}, Alias: {{q .Alias}}, Kind: {{q .Kind}}, APIBase: {{q .APIBase}}, DefaultModel: {{q .DefaultModel}}, KeyEnv: {{q .KeyEnv}}, Prefix: {{q .Prefix}}, Harnesses: []string{ {{- if .Harnesses}}{{range $i, $h := splitCSV .Harnesses}}{{if $i}}, {{end}}{{q $h}}{{end}}{{end}} }, Aliases: {{if .HasAliases}}map[string]string{ {{- range $k, $v := .Aliases}}{{q $k}}: {{q $v}}, {{end}} }{{else}}nil{{end}}, LLM: {{if .HasLLM}}&LLMHints{Plugin: {{q .LLMPlugin}}, KeyEnv: {{q .LLMKeyEnv}}, NeedsRefresh: {{.LLMRefresh}} }{{else}}nil{{end}}, ModelsPath: {{q .ModelsPath}}, AuthStyle: {{q .AuthStyle}}, FreeTier: {{q .FreeTier}} },
{{- end}}
}
`))

// parseTokenCount parses "200K", "1M", "131.1K", "8.2K" into tokens.
func parseTokenCount(s string) int {
  s = strings.TrimSpace(s)
  if s == "" {
    return 0
  }
  mult := 1.0
  upper := strings.ToUpper(s)
  if strings.HasSuffix(upper, "K") {
    mult = 1000
    s = s[:len(s)-1]
  } else if strings.HasSuffix(upper, "M") {
    mult = 1_000_000
    s = s[:len(s)-1]
  }
  v, err := strconv.ParseFloat(s, 64)
  if err != nil {
    return 0
  }
  return int(v * mult)
}
