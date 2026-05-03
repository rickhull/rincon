package diagnostics

import (
  "context"
  "encoding/json"
  "fmt"
  "io"
  "maps"
  "net/http"
  "os"
  "os/exec"
  "path/filepath"
  "slices"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/forge"
  "github.com/rickhull/rincon/internal/probe"
  "github.com/rickhull/rincon/internal/provider"
  "github.com/rickhull/rincon/internal/readiness"
  "github.com/rickhull/rincon/internal/route"
  "github.com/rickhull/rincon/internal/secrets"
)

type ReachabilitySuiteReport struct {
  RequestedLevel ReachabilityLevel            `json:"requested_level"`
  Resources      []ReachabilityResourceReport `json:"resources"`
}

type ReachabilityLevel string

const (
  ReachabilityLevelNetwork ReachabilityLevel = "network"
  ReachabilityLevelAuth    ReachabilityLevel = "auth"
  ReachabilityLevelKey     ReachabilityLevel = "key"
  ReachabilityLevelModel   ReachabilityLevel = "model"
)

type ReachabilityResourceKind string

const (
  ReachabilityResourceForge    ReachabilityResourceKind = "forge"
  ReachabilityResourceProvider ReachabilityResourceKind = "provider"
)

type ReachabilitySource string

const (
  ReachabilitySourceStatic        ReachabilitySource = "static"
  ReachabilitySourceCatalog       ReachabilitySource = "catalog"
  ReachabilitySourceConfigDerived ReachabilitySource = "config-derived"
)

type ReachabilityStageName string

const (
  ReachabilityStageAuth  ReachabilityStageName = "auth"
  ReachabilityStageKey   ReachabilityStageName = "key"
  ReachabilityStageModel ReachabilityStageName = "model"
)

type ReachabilityStatus string

const (
  ReachabilityStatusNotRequested   ReachabilityStatus = "not_requested"
  ReachabilityStatusNotApplicable  ReachabilityStatus = "not_applicable"
  ReachabilityStatusNotImplemented ReachabilityStatus = "not_implemented"
  ReachabilityStatusUnknown        ReachabilityStatus = "unknown"
  ReachabilityStatusDeferred       ReachabilityStatus = "deferred"
  ReachabilityStatusError          ReachabilityStatus = "error"
  ReachabilityStatusKeyMissing     ReachabilityStatus = "key_missing"
  ReachabilityStatusKeyPresent     ReachabilityStatus = "key_present"
  ReachabilityStatusKeyValid       ReachabilityStatus = "key_valid"
  ReachabilityStatusKeyInvalid     ReachabilityStatus = "key_invalid"
  ReachabilityStatusToolMissing    ReachabilityStatus = "tool_missing"
  ReachabilityStatusPluginMissing  ReachabilityStatus = "plugin_missing"
  ReachabilityStatusModelAccepted  ReachabilityStatus = "model_accepted"
  ReachabilityStatusModelUnknown   ReachabilityStatus = "model_unknown"
)

func ParseReachabilityLevel(raw string) (ReachabilityLevel, error) {
  if raw == "" {
    return ReachabilityLevelNetwork, nil
  }
  level := ReachabilityLevel(raw)
  switch level {
  case ReachabilityLevelNetwork, ReachabilityLevelAuth, ReachabilityLevelKey, ReachabilityLevelModel:
    return level, nil
  default:
    return "", cli.FatalUnsupported.With("level=" + raw)
  }
}

type ReachabilityResourceReport struct {
  Kind           ReachabilityResourceKind `json:"kind"`
  Name           string                   `json:"name"`
  Source         ReachabilitySource       `json:"source"`
  Forge          string                   `json:"forge,omitempty"`
  Harness        string                   `json:"harness,omitempty"`
  Provider       string                   `json:"provider,omitempty"`
  Model          string                   `json:"model,omitempty"`
  QualifiedModel string                   `json:"qualified_model,omitempty"`
  APIBase        string                   `json:"api_base,omitempty"`
  TargetHost     string                   `json:"target_host,omitempty"`
  Network        ReachabilityProbe        `json:"network"`
  Auth           ReachabilityStage        `json:"auth"`
  KeyCheck       ReachabilityStage        `json:"key_check"`
  ModelCheck     ReachabilityStage        `json:"model_check"`
}

type ReachabilityProbe struct {
  DNSReachable  bool   `json:"dns_reachable"`
  TCPReachable  bool   `json:"tcp_reachable"`
  HTTPReachable bool   `json:"http_reachable"`
  StatusCode    int    `json:"status_code,omitempty"`
  Error         string `json:"error,omitempty"`
}

type ReachabilityStage struct {
  Status ReachabilityStatus `json:"status"`
  Detail string             `json:"detail,omitempty"`
}

type reachabilitySpec struct {
  Kind           ReachabilityResourceKind
  Name           string
  Source         ReachabilitySource
  Forge          string
  Harness        string
  Provider       string
  Model          string
  QualifiedModel string
  APIBase        string
}

func Reachability(cfg *cli.Config) (ReachabilitySuiteReport, error) {
  level, err := ParseReachabilityLevel(cfg.ReachabilityLevel)
  if err != nil {
    return ReachabilitySuiteReport{}, err
  }

  specs := reachabilitySpecs(cfg)
  out := ReachabilitySuiteReport{
    RequestedLevel: level,
    Resources:      make([]ReachabilityResourceReport, 0, len(specs)),
  }
  for _, spec := range specs {
    np := probe.NetworkProbe{URL: spec.APIBase}
    nr := np.Run(context.Background())
    item := ReachabilityResourceReport{
      Kind:           spec.Kind,
      Name:           spec.Name,
      Source:         spec.Source,
      Forge:          spec.Forge,
      Harness:        spec.Harness,
      Provider:       spec.Provider,
      Model:          spec.Model,
      QualifiedModel: spec.QualifiedModel,
      APIBase:        spec.APIBase,
      TargetHost:     nr.Hostname,
      Network: ReachabilityProbe{
        DNSReachable:  nr.DNSReachable,
        TCPReachable:  nr.TCPReachable,
        HTTPReachable: nr.HTTPReachable,
        StatusCode:    nr.StatusCode,
        Error:         nr.Detail,
      },
      Auth:       reachabilityStage(level, ReachabilityStageAuth, spec),
      KeyCheck:   reachabilityStage(level, ReachabilityStageKey, spec),
      ModelCheck: reachabilityStage(level, ReachabilityStageModel, spec),
    }
    out.Resources = append(out.Resources, item)
  }
  return out, nil
}

func PrintReachability(w io.Writer, report ReachabilitySuiteReport) {
  fmt.Fprintf(w, "level=%s\n", report.RequestedLevel)
  fmt.Fprintln(w, "kind      name        harness   provider    dns tcp http status auth            key             model           target")
  for _, item := range report.Resources {
    status := "-"
    if item.Network.StatusCode != 0 {
      status = fmt.Sprintf("%d", item.Network.StatusCode)
    }
    fmt.Fprintf(w, "%-9s %-11s %-9s %-11s %-3s %-3s %-4s %-6s %-15s %-15s %-15s %s\n",
      item.Kind,
      item.Name,
      blankDash(item.Harness),
      blankDash(item.Provider),
      yesNoShort(item.Network.DNSReachable),
      yesNoShort(item.Network.TCPReachable),
      yesNoShort(item.Network.HTTPReachable),
      status,
      item.Auth.Status,
      item.KeyCheck.Status,
      item.ModelCheck.Status,
      item.TargetHost,
    )
    if item.Model != "" {
      fmt.Fprintf(w, "  model: %s\n", item.Model)
    }
    if item.QualifiedModel != "" && item.QualifiedModel != item.Model {
      fmt.Fprintf(w, "  qualified_model: %s\n", item.QualifiedModel)
    }
    if item.APIBase != "" {
      fmt.Fprintf(w, "  api:   %s\n", item.APIBase)
    }
    if item.Network.Error != "" {
      fmt.Fprintf(w, "  error: %s\n", item.Network.Error)
    }
    if item.Auth.Detail != "" {
      fmt.Fprintf(w, "  auth:  %s\n", item.Auth.Detail)
    }
    if item.KeyCheck.Detail != "" {
      fmt.Fprintf(w, "  key:   %s\n", item.KeyCheck.Detail)
    }
    if item.ModelCheck.Detail != "" {
      fmt.Fprintf(w, "  model: %s\n", item.ModelCheck.Detail)
    }
  }
}

// ReachabilityRouteFacts converts the reachability report into the shared
// readiness route shape. The existing reachability report remains the
// user-facing wire/output model; this adapter is for schedulers and other
// readiness consumers.
func ReachabilityRouteFacts(report ReachabilitySuiteReport) []readiness.RouteStatus {
  routes := make([]readiness.RouteStatus, 0, len(report.Resources))
  for _, item := range report.Resources {
    routes = append(routes, readiness.RouteStatus{
      Kind:           string(item.Kind),
      Name:           item.Name,
      Source:         string(item.Source),
      Forge:          item.Forge,
      Harness:        item.Harness,
      Provider:       item.Provider,
      Model:          item.Model,
      QualifiedModel: item.QualifiedModel,
      APIBase:        item.APIBase,
      TargetHost:     item.TargetHost,
      Level:          readiness.Level(report.RequestedLevel),
      Network: readiness.NetworkFact{
        DNSReachable:  item.Network.DNSReachable,
        TCPReachable:  item.Network.TCPReachable,
        HTTPReachable: item.Network.HTTPReachable,
        StatusCode:    item.Network.StatusCode,
        Error:         item.Network.Error,
      },
      Auth:       reachabilityStageFact(item.Auth),
      Key:        reachabilityStageFact(item.KeyCheck),
      ModelCheck: reachabilityStageFact(item.ModelCheck),
    })
  }
  return routes
}

func reachabilityStageFact(stage ReachabilityStage) readiness.StageFact {
  return readiness.StageFact{
    Status: string(stage.Status),
    Detail: stage.Detail,
  }
}

func blankDash(s string) string {
  if s == "" {
    return "-"
  }
  return s
}

func yesNoShort(b bool) string {
  if b {
    return "yes"
  }
  return "no"
}

func reachabilityStage(requestedLevel ReachabilityLevel, stage ReachabilityStageName, spec reachabilitySpec) ReachabilityStage {
  order := map[ReachabilityLevel]int{
    ReachabilityLevelNetwork: 1,
    ReachabilityLevelAuth:    2,
    ReachabilityLevelKey:     3,
    ReachabilityLevelModel:   4,
  }
  stageOrder := map[ReachabilityStageName]int{
    ReachabilityStageAuth:  2,
    ReachabilityStageKey:   3,
    ReachabilityStageModel: 4,
  }
  if order[requestedLevel] < stageOrder[stage] {
    return ReachabilityStage{Status: ReachabilityStatusNotRequested}
  }
  switch stage {
  case ReachabilityStageAuth:
    return authStage(spec)
  case ReachabilityStageKey:
    return keyStage(spec)
  case ReachabilityStageModel:
    return modelStage(spec)
  }
  return ReachabilityStage{Status: ReachabilityStatusNotImplemented}
}

func keyStage(spec reachabilitySpec) ReachabilityStage {
  if spec.Kind == ReachabilityResourceForge {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "forge key checked by verify_auth"}
  }
  if spec.Provider == "" {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "no provider for this resource"}
  }
  p, ok := provider.Lookup(spec.Provider)
  if !ok {
    return ReachabilityStage{Status: ReachabilityStatusUnknown, Detail: "provider not in catalog"}
  }
  if p.KeyEnv == "" {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "no key_env defined for provider"}
  }
  keyValue := secrets.ReadForProbe(p.KeyEnv)
  if keyValue == "" {
    return ReachabilityStage{Status: ReachabilityStatusKeyMissing, Detail: p.KeyEnv + " not set"}
  }
  kp, ok := probe.ProbeForProvider(spec.Provider, keyValue)
  if !ok {
    return ReachabilityStage{Status: ReachabilityStatusDeferred, Detail: "no key probe defined for " + spec.Provider}
  }
  result := kp.Run(context.Background())
  switch result.Status {
  case probe.StatusOK:
    return ReachabilityStage{Status: ReachabilityStatusKeyValid, Detail: p.KeyEnv + " accepted"}
  case probe.StatusInvalid:
    return ReachabilityStage{Status: ReachabilityStatusKeyInvalid, Detail: result.Detail}
  default:
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: result.Detail}
  }
}

func authStage(spec reachabilitySpec) ReachabilityStage {
  if spec.Kind == ReachabilityResourceForge {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "forge auth checked by verify_auth"}
  }
  if spec.Provider == "" {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "no provider for this resource"}
  }
  p, ok := provider.Lookup(spec.Provider)
  if !ok {
    return ReachabilityStage{Status: ReachabilityStatusUnknown, Detail: "provider " + spec.Provider + " not in catalog"}
  }
  if p.KeyEnv == "" {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "no key_env defined for provider " + spec.Provider}
  }
  stdOK := (probe.EnvProbe{Name: p.KeyEnv}).Run(context.Background()).Status == probe.StatusOK
  llmVar := provider.LLMKeyEnvForStandard(p.KeyEnv)
  llmOK := false
  if llmVar != "" {
    llmOK = (probe.EnvProbe{Name: llmVar}).Run(context.Background()).Status == probe.StatusOK
  }

  if !stdOK && !llmOK {
    hint := p.KeyEnv + " not set"
    if llmVar != "" {
      hint = p.KeyEnv + " or " + llmVar + " not set"
    }
    return ReachabilityStage{Status: ReachabilityStatusKeyMissing, Detail: hint}
  }

  if spec.Harness == "llm" {
    if plugin := provider.LLMPluginPackage(spec.Provider); plugin != "" {
      plugins, err := llmPluginsList()
      if err != nil {
        return ReachabilityStage{Status: ReachabilityStatusToolMissing, Detail: "llm plugin probe failed: " + err.Error()}
      }
      if !slices.Contains(plugins, plugin) {
        return ReachabilityStage{Status: ReachabilityStatusPluginMissing, Detail: plugin + " not installed for llm"}
      }
      detail := keySourceDetail(p.KeyEnv, stdOK, llmVar, llmOK) + "; " + plugin + " installed"
      if provider.LLMNeedsRefresh(spec.Provider) {
        if n, _ := llmModelCount(spec.Provider); n == 0 {
          detail += "; model cache empty — run: llm " + spec.Provider + " refresh"
        }
      }
      return ReachabilityStage{Status: ReachabilityStatusKeyPresent, Detail: detail}
    }
  }
  return ReachabilityStage{Status: ReachabilityStatusKeyPresent, Detail: keySourceDetail(p.KeyEnv, stdOK, llmVar, llmOK)}
}

func keySourceDetail(stdVar string, stdOK bool, llmVar string, llmOK bool) string {
  if llmOK && llmVar != "" {
    return llmVar + " present (direct)"
  }
  if stdOK && llmVar != "" {
    return stdVar + " present; will bridge to " + llmVar
  }
  return stdVar + " present"
}

var llmModelCount = func(providerKey string) (int, error) {
  bin := probe.BinaryProbe{Name: "llm"}.Run(context.Background())
  if bin.Status != probe.StatusOK {
    return 0, fmt.Errorf("llm not found")
  }
  cmd := exec.Command(bin.Detail, "models")
  out, err := cmd.Output()
  if err != nil {
    return 0, err
  }
  prefix := providerKey + "/"
  count := 0
  for _, line := range strings.Split(string(out), "\n") {
    line = strings.TrimSpace(line)
    if _, after, ok := strings.Cut(line, ": "); ok {
      if strings.HasPrefix(after, prefix) {
        count++
      }
    }
  }
  return count, nil
}

func modelStage(spec reachabilitySpec) ReachabilityStage {
  if spec.Model == "" {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "no model specified for this route"}
  }
  if spec.Provider == "" {
    return ReachabilityStage{Status: ReachabilityStatusNotApplicable, Detail: "no provider for this resource"}
  }

  providerStage := providerModelStage(spec)
  harnessStage := harnessModelStage(spec)
  return combineModelStages(providerStage, harnessStage)
}

func providerModelStage(spec reachabilitySpec) ReachabilityStage {
  native := provider.NativeModelID(spec.Provider, spec.Model)
  if native == "" {
    return ReachabilityStage{Status: ReachabilityStatusDeferred, Detail: "no native model id to check"}
  }
  if m, ok := provider.LookupModel(spec.Provider, native); ok {
    detail := fmt.Sprintf("%s/%s known in embedded catalog", spec.Provider, m.ID)
    if m.ContextWindow > 0 {
      detail += fmt.Sprintf(" ctx=%d", m.ContextWindow)
    }
    return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: detail}
  }
  return ReachabilityStage{Status: ReachabilityStatusModelUnknown, Detail: spec.Provider + "/" + native + " not found in embedded catalog"}
}

func harnessModelStage(spec reachabilitySpec) ReachabilityStage {
  switch spec.Harness {
  case "llm":
    return probeLLMModelVisible(spec)
  case "dirac", "pi", "opencode":
    return probePrefixedModel(spec)
  }
  if spec.Harness == "" {
    return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: "no harness to probe"}
  }
  return ReachabilityStage{Status: ReachabilityStatusDeferred, Detail: "no harness-specific model probe for " + spec.Harness}
}

func probeLLMModelVisible(spec reachabilitySpec) ReachabilityStage {
  qm := spec.QualifiedModel
  if qm == "" {
    return ReachabilityStage{Status: ReachabilityStatusDeferred, Detail: "no qualified model to check"}
  }
  if !provider.LLMNeedsRefresh(spec.Provider) {
    return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: qm + " (no refresh needed for " + spec.Provider + ")"}
  }
  output, err := llmModelsOutput()
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: "llm models probe failed: " + err.Error()}
  }
  for _, line := range strings.Split(output, "\n") {
    line = strings.TrimSpace(line)
    if _, after, ok := strings.Cut(line, ": "); ok {
      if after == qm {
        return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: qm + " visible in llm models"}
      }
    }
  }
  return ReachabilityStage{Status: ReachabilityStatusModelUnknown, Detail: qm + " not found in llm models"}
}

func probePrefixedModel(spec reachabilitySpec) ReachabilityStage {
  qm := spec.QualifiedModel
  if qm == "" {
    return ReachabilityStage{Status: ReachabilityStatusDeferred, Detail: "no qualified model to check"}
  }
  if provider.HasProviderPrefix(qm) {
    return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: qm + " has required provider prefix"}
  }
  return ReachabilityStage{Status: ReachabilityStatusModelUnknown, Detail: qm + " missing provider prefix"}
}

func combineModelStages(a, b ReachabilityStage) ReachabilityStage {
  worst := map[ReachabilityStatus]int{
    ReachabilityStatusError:         0,
    ReachabilityStatusModelUnknown:  1,
    ReachabilityStatusKeyMissing:    2,
    ReachabilityStatusDeferred:      3,
    ReachabilityStatusModelAccepted: 4,
  }
  aRank, aOK := worst[a.Status]
  bRank, bOK := worst[b.Status]
  if !aOK {
    aRank = 3
  }
  if !bOK {
    bRank = 3
  }
  if aRank <= bRank {
    return a
  }
  return b
}

var llmModelsOutput = func() (string, error) {
  bin := probe.BinaryProbe{Name: "llm"}.Run(context.Background())
  if bin.Status != probe.StatusOK {
    return "", fmt.Errorf("llm not found")
  }
  cmd := exec.Command(bin.Detail, "models")
  out, err := cmd.Output()
  if err != nil {
    return "", err
  }
  return string(out), nil
}

var llmPluginsList = func() ([]string, error) {
  r := probe.BinaryProbe{Name: "llm"}.Run(context.Background())
  if r.Status != probe.StatusOK {
    return nil, fmt.Errorf("llm not found on PATH")
  }
  cmd := exec.Command(r.Detail, "plugins")
  out, err := cmd.Output()
  if err != nil {
    return nil, err
  }
  var raw []struct {
    Name string `json:"name"`
  }
  if err := json.Unmarshal(out, &raw); err != nil {
    return nil, err
  }
  names := make([]string, 0, len(raw))
  for _, item := range raw {
    if item.Name != "" {
      names = append(names, item.Name)
    }
  }
  return names, nil
}

var probeModelDo = func(req *http.Request) (*http.Response, error) {
  client := &http.Client{Timeout: probe.HTTPTimeout}
  return client.Do(req)
}

func probeGroqModel(spec reachabilitySpec) ReachabilityStage {
  p, ok := provider.Lookup("groq")
  if !ok {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: "groq not in catalog"}
  }
  keyValue := secrets.ReadForProbe(p.KeyEnv)
  if keyValue == "" {
    return ReachabilityStage{Status: ReachabilityStatusKeyMissing, Detail: p.KeyEnv + " not set"}
  }
  req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.groq.com/openai/v1/models", nil)
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: err.Error()}
  }
  req.Header.Set("Authorization", "Bearer "+keyValue)
  resp, err := probeModelDo(req)
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: err.Error()}
  }
  defer resp.Body.Close()
  body, err := io.ReadAll(resp.Body)
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: err.Error()}
  }
  if resp.StatusCode != http.StatusOK {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: fmt.Sprintf("HTTP %d from groq models endpoint", resp.StatusCode)}
  }
  if strings.Contains(string(body), spec.Model) {
    return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: spec.Model}
  }
  return ReachabilityStage{Status: ReachabilityStatusModelUnknown, Detail: spec.Model + " not found in groq models list"}
}

func probeOpenRouterModel(spec reachabilitySpec) ReachabilityStage {
  req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://openrouter.ai/api/v1/models", nil)
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: err.Error()}
  }
  resp, err := probeModelDo(req)
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: err.Error()}
  }
  defer resp.Body.Close()
  body, err := io.ReadAll(resp.Body)
  if err != nil {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: err.Error()}
  }
  if resp.StatusCode != 200 {
    return ReachabilityStage{Status: ReachabilityStatusError, Detail: fmt.Sprintf("HTTP %d from models endpoint", resp.StatusCode)}
  }
  if strings.Contains(string(body), spec.Model) {
    return ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: spec.Model}
  }
  return ReachabilityStage{Status: ReachabilityStatusModelUnknown, Detail: spec.Model + " not found in models list"}
}

func reachabilitySpecs(cfg *cli.Config) []reachabilitySpec {
  var specs []reachabilitySpec

  if spec, ok := forgeReachabilitySpec(cfg); ok {
    specs = append(specs, spec)
  }
  specs = append(specs, harnessReachabilitySpecs(cfg)...)
  return dedupeReachabilitySpecs(specs)
}

func forgeReachabilitySpec(cfg *cli.Config) (reachabilitySpec, bool) {
  forgeCfg := *cfg
  if forgeCfg.RepoPath == "" {
    forgeCfg.RepoPath, _ = os.Getwd()
  }
  applyRepoForgeDefaults(&forgeCfg)
  if forgeCfg.Forge == "" && forgeCfg.Host == "" {
    return reachabilitySpec{}, false
  }
  if err := forge.ResolveDefaults(&forgeCfg); err != nil {
    // Keep whatever direct host/forge we can; bare command should still work.
  }
  forgeName := forgeCfg.Forge.String()
  if forgeName == "" {
    forgeName = "forge"
  }
  return reachabilitySpec{
    Kind:    ReachabilityResourceForge,
    Name:    forgeName,
    Source:  ReachabilitySourceConfigDerived,
    Forge:   forgeCfg.Forge.String(),
    APIBase: apiBaseForForge(forgeCfg.Forge, forgeCfg.Host),
  }, true
}

func harnessReachabilitySpecs(cfg *cli.Config) []reachabilitySpec {
  repoPath := cfg.RepoPath
  if repoPath == "" {
    repoPath, _ = os.Getwd()
  }
  rc, err := config.Read(filepath.Join(repoPath, config.Filename))
  if err != nil {
    return harnessSpecsFromConfigs(defaultHarnessConfigs(), cfg, ReachabilitySourceStatic)
  }
  merged := defaultHarnessConfigs()
  for name, hc := range rc.Harness {
    merged[name] = normalizeReachabilityHarness(name, hc)
  }
  return harnessSpecsFromConfigs(merged, cfg, ReachabilitySourceCatalog)
}

func harnessSpecsFromConfigs(configs map[string]*config.HarnessConfig, cfg *cli.Config, source ReachabilitySource) []reachabilitySpec {
  out := make([]reachabilitySpec, 0, len(configs))
  for _, name := range slices.Sorted(maps.Keys(configs)) {
    for _, spec := range harnessSpecs(name, configs[name], cfg) {
      spec.Source = source
      out = append(out, spec)
    }
  }
  return out
}

func defaultHarnessConfigs() map[string]*config.HarnessConfig {
  defaults, err := route.LoadDefaultHarnesses()
  if err != nil {
    return map[string]*config.HarnessConfig{}
  }
  out := make(map[string]*config.HarnessConfig, len(defaults))
  for name, hc := range defaults {
    out[name] = normalizeReachabilityHarness(name, hc)
  }
  return out
}

// harnessSpecs returns one reachabilitySpec per provider the named harness
// supports. For flexible harnesses (e.g. llm), this expands HarnessConfig.Providers
// into individual specs. For single-provider harnesses it returns at most one.
func harnessSpecs(name string, hc *config.HarnessConfig, cfg *cli.Config) []reachabilitySpec {
  providers := []string{}
  if hc != nil && len(hc.Providers) > 0 {
    providers = hc.Providers
  } else if hc != nil && hc.Provider != "" {
    providers = []string{hc.Provider}
  }
  model := ""
  if hc != nil {
    model = hc.Model
  }
  var out []reachabilitySpec
  for _, providerKey := range providers {
    row := route.CloneHarnessConfig(hc)
    if row == nil {
      row = &config.HarnessConfig{}
    }
    row.Provider = providerKey
    row.Providers = nil
    row.Model = model
    if spec, ok := harnessSpec(name, row, cfg); ok {
      out = append(out, spec)
    }
  }
  return out
}

func harnessSpec(name string, hc *config.HarnessConfig, cfg *cli.Config) (reachabilitySpec, bool) {
  providerKey := ""
  if hc != nil && hc.Provider != "" {
    providerKey = hc.Provider
  }
  if providerKey == "" {
    return reachabilitySpec{}, false
  }

  p, ok := provider.ResolveKey(providerKey)
  if !ok {
    return reachabilitySpec{}, false
  }
  providerKey = p.Key

  rt := route.ResolveRoute(hc, cfg)
  if rt.RequestedProvider == "" {
    rt.RequestedProvider = providerKey
  } else if routeProvider, ok := provider.ResolveKey(rt.RequestedProvider); ok {
    rt.RequestedProvider = routeProvider.Key
    p = routeProvider
  }

  return reachabilitySpec{
    Kind:           ReachabilityResourceProvider,
    Name:           rt.RequestedProvider,
    Source:         ReachabilitySourceCatalog,
    Harness:        name,
    Provider:       rt.RequestedProvider,
    Model:          rt.RequestedModel,
    QualifiedModel: rt.QualifiedModel(),
    APIBase:        p.APIBase,
  }, true
}

func normalizeReachabilityHarness(name string, hc *config.HarnessConfig) *config.HarnessConfig {
  clone := route.CloneHarnessConfig(hc)
  if clone == nil {
    return nil
  }
  if p, ok := provider.ResolveKey(clone.Provider); ok {
    clone.Provider = p.Key
  }
  for i, providerKey := range clone.Providers {
    if p, ok := provider.ResolveKey(providerKey); ok {
      clone.Providers[i] = p.Key
    }
  }
  if len(clone.Providers) == 0 {
    if supported := provider.SupportedBy(reachabilityHarnessCatalogKey(name, clone)); len(supported) > 0 {
      clone.Providers = supported
    }
  }
  return clone
}

func reachabilityHarnessCatalogKey(name string, hc *config.HarnessConfig) string {
  if hc != nil && hc.Command != "" {
    return hc.Command
  }
  return name
}

func dedupeReachabilitySpecs(specs []reachabilitySpec) []reachabilitySpec {
  seen := map[string]bool{}
  out := make([]reachabilitySpec, 0, len(specs))
  for _, spec := range specs {
    key := string(spec.Kind) + "|" + spec.Name + "|" + spec.Harness + "|" + spec.APIBase
    if seen[key] {
      continue
    }
    seen[key] = true
    out = append(out, spec)
  }
  return out
}

func applyRepoForgeDefaults(cfg *cli.Config) {
  repoPath := cfg.RepoPath
  if repoPath == "" {
    repoPath, _ = os.Getwd()
  }
  rc, err := config.Read(filepath.Join(repoPath, config.Filename))
  if err != nil || rc.Forge == nil {
    return
  }
  if cfg.Forge == "" {
    cfg.Forge = cli.ForgeKey(rc.Forge.Forge)
  }
  if cfg.Host == "" {
    cfg.Host = rc.Forge.Hostname
  }
  if cfg.CLI == "" && rc.Forge.CLI != "" {
    cfg.CLI = cli.CLIName(rc.Forge.CLI)
  }
}

func apiBaseForForge(forgeKey cli.ForgeKey, host string) string {
  switch forgeKey {
  case "github":
    if host == "" || host == "github.com" {
      return "https://api.github.com"
    }
    return "https://" + host + "/api/v3"
  case "gitlab":
    if host == "" {
      host = "gitlab.com"
    }
    return "https://" + host + "/api/v4/version"
  case "gitea", "codeberg":
    if host == "" {
      host = defaultHostForForge(forgeKey)
    }
    return "https://" + host + "/api/v1/version"
  default:
    if host == "" {
      return ""
    }
    return "https://" + host
  }
}

func defaultHostForForge(forgeKey cli.ForgeKey) string {
  switch forgeKey {
  case "codeberg":
    return "codeberg.org"
  case "gitea":
    return "gitea.com"
  default:
    return ""
  }
}
