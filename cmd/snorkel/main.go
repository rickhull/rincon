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

const envKeysURL = "https://raw.githubusercontent.com/badlogic/pi-mono/refs/heads/main/packages/ai/src/env-api-keys.ts"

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

	if err := fetchAndParseEnvKeys(); err != nil {
		fmt.Fprintf(os.Stderr, "snorkel inhale: warning: env keys: %v\n", err)
	}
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

// --- env keys: harvest API key env vars from pi's env-api-keys.ts ---

func fetchAndParseEnvKeys() error {
	fmt.Fprintln(os.Stderr, "snorkel inhale: fetching", envKeysURL)
	ts, err := fetchURL(envKeysURL)
	if err != nil {
		return err
	}

	envMap, specials := parseEnvKeysTS(ts)
	fmt.Fprintf(os.Stderr, "snorkel inhale: found %d env keys, %d special cases\n", len(envMap), len(specials))

	dst := "internal/provider/env_keys.json"
	out := make(map[string]interface{}, len(envMap)+1)
	for k, v := range envMap {
		out[k] = v
	}
	if len(specials) > 0 {
		out["_special"] = specials
	}
	jsonBytes, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal env keys: %w", err)
	}
	if err := os.WriteFile(dst, jsonBytes, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	fmt.Fprintf(os.Stderr, "snorkel inhale: wrote %d env keys to %s\n", len(envMap), dst)
	return nil
}

func fetchURL(url string) ([]byte, error) {
	client := &http.Client{Timeout: httpTimeout}
	req, err := http.NewRequest("GET", url, nil)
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
	return body, nil
}

// parseEnvKeysTS extracts the envMap and special-case provider env vars
// from pi's env-api-keys.ts.
func parseEnvKeysTS(src []byte) (envMap map[string]string, specials map[string][]string) {
	envMap = map[string]string{}
	specials = map[string][]string{}

	content := string(src)

	// Extract the envMap object: { key: "VALUE", ... }
	reMap := regexp.MustCompile(`(?s)const envMap[^{]*\{([^}]+)\}`)
	mapMatch := reMap.FindStringSubmatch(content)
	if len(mapMatch) < 2 {
		return
	}

	reEntry := regexp.MustCompile(`(?m)^\s+"?([a-zA-Z0-9_-]+)"?\s*:\s*"([^"]+)"`)
	for _, m := range reEntry.FindAllStringSubmatch(mapMatch[1], -1) {
		envMap[m[1]] = m[2]
	}

	// Extract github-copilot special case: ["COPILOT_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"]
	reGH := regexp.MustCompile(`provider === "github-copilot"[\s\S]*?return\s*\[([^\]]+)\]`)
	if ghMatch := reGH.FindStringSubmatch(content); len(ghMatch) > 1 {
		for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(ghMatch[1], -1) {
			specials["github-copilot"] = append(specials["github-copilot"], m[1])
		}
		envMap["github-copilot"] = specials["github-copilot"][0]
	}

	// Extract anthropic special case: ["ANTHROPIC_OAUTH_TOKEN", "ANTHROPIC_API_KEY"]
	reAnth := regexp.MustCompile(`provider === "anthropic"[\s\S]*?return\s*\[([^\]]+)\]`)
	if anthMatch := reAnth.FindStringSubmatch(content); len(anthMatch) > 1 {
		for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(anthMatch[1], -1) {
			specials["anthropic"] = append(specials["anthropic"], m[1])
		}
		envMap["anthropic"] = specials["anthropic"][len(specials["anthropic"])-1]
	}

	return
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
	ID                      string
	Name                    string
	API                     string
	Provider                string
	Family                  string
	BaseURL                 string
	ContextWindow           int
	MaxOutput               int
	Reasoning               bool
	InputImage              bool
	CostInput               float64
	CostOutput              float64
	CostCacheRead           float64
	CostCacheWrite          float64
	SupportedParameters     []string
	HasCompat               bool
	SupportsReasoningEffort bool
	ThinkingFormat          string
}

type overlayProvider struct {
	Key          string
	DefaultModel string
	AuthStyle    string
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
		Models  []exhaleModel
		BaseURL string
	}
	provEntries := make(map[string]*provEntry, len(raw))
	for provName, models := range raw {
		pe := &provEntry{}
		provEntries[provName] = pe
		for _, rawMsg := range models {
			var m struct {
				ID                  string   `json:"id"`
				Name                string   `json:"name"`
				API                 string   `json:"api"`
				Provider            string   `json:"provider"`
				BaseURL             string   `json:"baseUrl"`
				ContextWindow       int      `json:"contextWindow"`
				MaxTokens           int      `json:"maxTokens"`
				Reasoning           bool     `json:"reasoning"`
				Input               []string `json:"input"`
				SupportedParameters []string `json:"supported_parameters"`
				Compat              *struct {
					SupportsReasoningEffort bool   `json:"supportsReasoningEffort"`
					ThinkingFormat          string `json:"thinkingFormat"`
				} `json:"compat"`
				Cost struct {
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
			family, _ := splitFamily(m.ID)
			pe.Models = append(pe.Models, exhaleModel{
				ID:                      m.ID,
				Name:                    m.Name,
				API:                     m.API,
				Provider:                m.Provider,
				Family:                  family,
				BaseURL:                 m.BaseURL,
				ContextWindow:           m.ContextWindow,
				MaxOutput:               m.MaxTokens,
				Reasoning:               m.Reasoning,
				InputImage:              inputImage,
				CostInput:               m.Cost.Input,
				CostOutput:              m.Cost.Output,
				CostCacheRead:           m.Cost.CacheRead,
				CostCacheWrite:          m.Cost.CacheWrite,
				SupportedParameters:     append([]string(nil), m.SupportedParameters...),
				HasCompat:               m.Compat != nil,
				SupportsReasoningEffort: m.Compat != nil && m.Compat.SupportsReasoningEffort,
				ThinkingFormat: func() string {
					if m.Compat == nil {
						return ""
					}
					return m.Compat.ThinkingFormat
				}(),
			})
		}
	}

	// Parse overlay for hand-maintained fields.
	overlays, err := parseOverlay("internal/provider/providers.overlay")
	if err != nil {
		return fmt.Errorf("overlay: %w", err)
	}

	// Load env keys harvested from pi during inhale.
	envKeys := loadEnvKeys("internal/provider/env_keys.json")

	// Build template data — all 26 providers, flat list.
	var modelProviders []tmplProvider
	var providerEntries []tmplProviderEntry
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
			BaseURL: pe.BaseURL,
			Models:  pe.Models,
		})

		// Env keys from pi catalog; overlay provides default_model, auth_style.
		keyEnv := envKeys[name]
		var defaultModel, authStyle string
		if ov := overlays[name]; ov != nil {
			defaultModel = ov.DefaultModel
			authStyle = ov.AuthStyle
		}
		providerEntries = append(providerEntries, tmplProviderEntry{
			Key:          name,
			APIBase:      pe.BaseURL,
			DefaultModel: defaultModel,
			KeyEnv:       keyEnv,
			Prefix:       name + "/",
			AuthStyle:    authStyle,
		})
	}

	dst := "internal/provider/catalog_generated.go"
	f, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}
	defer f.Close()

	td := exhaleTemplateData{
		ModelProviders: modelProviders,
		Providers:      providerEntries,
	}
	if err := exhaleTmpl.Execute(f, td); err != nil {
		return fmt.Errorf("template: %w", err)
	}

	var modelCount int
	for _, mp := range modelProviders {
		modelCount += len(mp.Models)
	}
	fmt.Fprintf(os.Stderr, "snorkel exhale: wrote %d providers, %d models to %s\n",
		len(providerEntries), modelCount, dst)
	return nil
}

type exhaleTemplateData struct {
	ModelProviders []tmplProvider
	Providers      []tmplProviderEntry
}

type tmplProvider struct {
	Name    string
	BaseURL string
	Models  []exhaleModel
}

type tmplProviderEntry struct {
	Key          string
	APIBase      string
	DefaultModel string
	KeyEnv       string
	Prefix       string
	AuthStyle    string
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
		case "default_model":
			ov.DefaultModel = value
		case "auth_style":
			ov.AuthStyle = value
		}
	}
	return byKey, nil
}

func loadEnvKeys(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if k == "_special" {
			continue
		}
		var s string
		if json.Unmarshal(v, &s) == nil {
			out[k] = s
		}
	}
	return out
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

// splitFamily splits a model ID into family and leaf portions on the last "/".
// For "meta-llama/Llama-3.1-8B" → ("meta-llama", "Llama-3.1-8B").
// For "gpt-4o" → ("", "gpt-4o").
func splitFamily(id string) (family, leaf string) {
	i := strings.LastIndex(id, "/")
	if i < 0 {
		return "", id
	}
	return id[:i], id[i+1:]
}

var exhaleTmpl = template.Must(template.New("exhale").Funcs(template.FuncMap{
	"q": func(s string) string { return fmt.Sprintf("%q", s) },
	"qs": func(v []string) string {
		if len(v) == 0 {
			return "nil"
		}
		parts := make([]string, 0, len(v))
		for _, s := range v {
			parts = append(parts, fmt.Sprintf("%q", s))
		}
		return "[]string{" + strings.Join(parts, ", ") + "}"
	},
}).Parse(`// Code generated by snorkel exhale. DO NOT EDIT.
// Source: internal/provider/models.json
package provider

var models = map[string]map[string]Model{
{{- range .ModelProviders}}
  {{q .Name}}: {
{{- range .Models}}
    {{q .ID}}: {ID: {{q .ID}}, Name: {{q .Name}}, API: {{q .API}}, Provider: {{q .Provider}}, Family: {{q .Family}}, BaseURL: {{q .BaseURL}}, ContextWindow: {{.ContextWindow}}, MaxOutput: {{.MaxOutput}}, Reasoning: {{.Reasoning}}, InputImage: {{.InputImage}}, CostInput: {{.CostInput}}, CostOutput: {{.CostOutput}}, CostCacheRead: {{.CostCacheRead}}, CostCacheWrite: {{.CostCacheWrite}}, SupportedParameters: {{qs .SupportedParameters}}, HasCompat: {{.HasCompat}}, SupportsReasoningEffort: {{.SupportsReasoningEffort}}, ThinkingFormat: {{q .ThinkingFormat}}},
{{- end}}
  },
{{- end}}
}

var providers = map[string]Provider{
{{- range .Providers}}
  {{q .Key}}: {Key: {{q .Key}}, APIBase: {{q .APIBase}}, DefaultModel: {{q .DefaultModel}}, KeyEnv: {{q .KeyEnv}}, Prefix: {{q .Prefix}}, AuthStyle: {{q .AuthStyle}} },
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
