//go:build integration
// +build integration

package diagnostics

import (
  "context"
  "io"
  "net"
  "net/http"
  "strings"
  "testing"
  "time"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/probe"
  "github.com/rickhull/rincon/internal/readiness"
)

type fakeConn struct{}

func (fakeConn) Read(_ []byte) (int, error)         { return 0, io.EOF }
func (fakeConn) Write(b []byte) (int, error)        { return len(b), nil }
func (fakeConn) Close() error                       { return nil }
func (fakeConn) LocalAddr() net.Addr                { return fakeAddr("local") }
func (fakeConn) RemoteAddr() net.Addr               { return fakeAddr("remote") }
func (fakeConn) SetDeadline(_ time.Time) error      { return nil }
func (fakeConn) SetReadDeadline(_ time.Time) error  { return nil }
func (fakeConn) SetWriteDeadline(_ time.Time) error { return nil }

type fakeAddr string

func (a fakeAddr) Network() string { return "tcp" }
func (a fakeAddr) String() string  { return string(a) }

func fakeNetwork(t *testing.T) {
  t.Helper()
  oldDial := probe.TestDialContext
  oldDo := probe.TestHTTPDo
  t.Cleanup(func() {
    probe.TestDialContext = oldDial
    probe.TestHTTPDo = oldDo
  })
  probe.TestDialContext = func(_ context.Context, _, _ string) (net.Conn, error) {
    return fakeConn{}, nil
  }
  probe.TestHTTPDo = func(req *http.Request) (*http.Response, error) {
    return &http.Response{
      StatusCode: http.StatusOK,
      Body:       io.NopCloser(strings.NewReader("ok")),
      Header:     make(http.Header),
      Request:    req,
    }, nil
  }
}

// sampleSpecs returns ~25 evenly-spaced specs from the full cartesian product,
// deterministically (same input always produces same output). This keeps
// integration test time bounded while still sampling harness/provider space.
func sampleSpecs(specs []reachabilitySpec, targetCount int) []reachabilitySpec {
  if len(specs) <= targetCount {
    return specs
  }
  stride := len(specs) / targetCount
  if stride < 1 {
    stride = 1
  }
  var sampled []reachabilitySpec
  for i := 0; i < len(specs); i += stride {
    sampled = append(sampled, specs[i])
  }
  return sampled
}

// reachabilityIntegration runs Reachability but samples specs to ~25 deterministically.
func reachabilityIntegration(cfg *cli.Config) (ReachabilitySuiteReport, error) {
  level, err := ParseReachabilityLevel(cfg.ReachabilityLevel)
  if err != nil {
    return ReachabilitySuiteReport{}, err
  }

  specs := reachabilitySpecs(cfg)
  specs = sampleSpecs(specs, 25)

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

func TestAPIBaseForConfigGitHub(t *testing.T) {
  if got := apiBaseForForge("github", "github.com"); got != "https://api.github.com" {
    t.Fatalf("apiBaseForConfig() = %q", got)
  }
}

func TestAPIBaseForConfigGitHubEnterprise(t *testing.T) {
  if got := apiBaseForForge("github", "gh.example.com"); got != "https://gh.example.com/api/v3" {
    t.Fatalf("apiBaseForConfig() = %q", got)
  }
}

func TestAPIBaseForConfigGitLab(t *testing.T) {
  if got := apiBaseForForge("gitlab", "gitlab.com"); got != "https://gitlab.com/api/v4/version" {
    t.Fatalf("apiBaseForConfig() = %q", got)
  }
}

func TestNetworkProbe(t *testing.T) {
  fakeNetwork(t)

  nr := probe.NetworkProbe{URL: "https://api.example.test"}.Run(context.Background())
  if !nr.DNSReachable {
    t.Fatalf("DNSReachable = false: %+v", nr)
  }
  if !nr.TCPReachable {
    t.Fatalf("TCPReachable = false: %+v", nr)
  }
  if !nr.HTTPReachable {
    t.Fatalf("HTTPReachable = false: %+v", nr)
  }
  if nr.StatusCode != http.StatusOK {
    t.Fatalf("StatusCode = %d, want %d", nr.StatusCode, http.StatusOK)
  }
}

func TestParseReachabilityLevel(t *testing.T) {
  got, err := ParseReachabilityLevel("")
  if err != nil {
    t.Fatal(err)
  }
  if got != ReachabilityLevelNetwork {
    t.Fatalf("default level = %q, want network", got)
  }
  got, err = ParseReachabilityLevel("model")
  if err != nil {
    t.Fatal(err)
  }
  if got != ReachabilityLevelModel {
    t.Fatalf("model level = %q", got)
  }
  if _, err := ParseReachabilityLevel("everything"); err == nil {
    t.Fatal("expected unsupported level error")
  }
}

func TestReachabilityIncludesForgeAndHarnessProviders(t *testing.T) {
  fakeNetwork(t)

  cfg := cli.DefaultConfig()
  cfg.Forge = "github"
  cfg.Host = "github.com"
  report, err := Reachability(&cfg)
  if err != nil {
    t.Fatal(err)
  }
  if report.RequestedLevel != ReachabilityLevelNetwork {
    t.Fatalf("RequestedLevel = %q", report.RequestedLevel)
  }
  if len(report.Resources) < 2 {
    t.Fatalf("expected multiple resources, got %+v", report.Resources)
  }
  var sawForge, sawProvider bool
  for _, item := range report.Resources {
    switch item.Kind {
    case ReachabilityResourceForge:
      sawForge = true
    case ReachabilityResourceProvider:
      sawProvider = true
    }
    if item.Auth.Status != ReachabilityStatusNotRequested {
      t.Fatalf("auth status = %q, want not_requested", item.Auth.Status)
    }
    if !item.Network.HTTPReachable {
      t.Fatalf("resource not probed: %+v", item)
    }
  }
  if !sawForge || !sawProvider {
    t.Fatalf("missing forge/provider resources: %+v", report.Resources)
  }
}

func TestReachabilityRouteFacts(t *testing.T) {
  fakeNetwork(t)

  cfg := cli.DefaultConfig()
  cfg.Forge = "github"
  cfg.Host = "github.com"
  cfg.ReachabilityLevel = "auth"
  report, err := reachabilityIntegration(&cfg)
  if err != nil {
    t.Fatal(err)
  }

  routes := ReachabilityRouteFacts(report)
  if len(routes) != len(report.Resources) {
    t.Fatalf("routes len=%d, want %d", len(routes), len(report.Resources))
  }
  if routes[0].Level != readiness.LevelAuth {
    t.Fatalf("route level=%q, want %q", routes[0].Level, readiness.LevelAuth)
  }
  if routes[0].Network.StatusCode != http.StatusOK {
    t.Fatalf("status code=%d, want %d", routes[0].Network.StatusCode, http.StatusOK)
  }
  var sawProvider bool
  for _, route := range routes {
    if route.Kind == string(ReachabilityResourceProvider) {
      sawProvider = true
      if route.Provider == "" {
        t.Fatalf("provider route missing Provider: %+v", route)
      }
      if route.Auth.Status == "" {
        t.Fatalf("provider route missing Auth status: %+v", route)
      }
    }
  }
  if !sawProvider {
    t.Fatalf("no provider route facts: %+v", routes)
  }
}

func TestAuthStageKeyPresent(t *testing.T) {
  t.Setenv("OPENROUTER_API_KEY", "test-value-for-reachability")

  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Provider: "openrouter",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyPresent {
    t.Fatalf("status = %q, want key_present", stage.Status)
  }
  if !strings.Contains(stage.Detail, "OPENROUTER_API_KEY") {
    t.Fatalf("detail = %q, want OPENROUTER_API_KEY mention", stage.Detail)
  }
}

func TestAuthStageLLMPluginMissing(t *testing.T) {
  old := llmPluginsList
  t.Cleanup(func() { llmPluginsList = old })
  llmPluginsList = func() ([]string, error) { return []string{"llm-groq"}, nil }

  t.Setenv("OPENROUTER_API_KEY", "test-value-for-reachability")
  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Harness:  "llm",
    Provider: "openrouter",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusPluginMissing {
    t.Fatalf("status = %q, want plugin_missing", stage.Status)
  }
}

func TestAuthStageLLMPluginPresent(t *testing.T) {
  old := llmPluginsList
  t.Cleanup(func() { llmPluginsList = old })
  llmPluginsList = func() ([]string, error) { return []string{"llm-openrouter"}, nil }

  t.Setenv("OPENROUTER_API_KEY", "test-value-for-reachability")
  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Harness:  "llm",
    Provider: "openrouter",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyPresent {
    t.Fatalf("status = %q, want key_present", stage.Status)
  }
  if !strings.Contains(stage.Detail, "llm-openrouter installed") {
    t.Fatalf("detail = %q", stage.Detail)
  }
  if !strings.Contains(stage.Detail, "will bridge to OPENROUTER_KEY") {
    t.Fatalf("detail = %q, want bridging mention", stage.Detail)
  }
}

func TestAuthStageLLMDirectKey(t *testing.T) {
  old := llmPluginsList
  t.Cleanup(func() { llmPluginsList = old })
  llmPluginsList = func() ([]string, error) { return []string{"llm-groq"}, nil }

  t.Setenv("LLM_GROQ_KEY", "direct-llm-key-value")
  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Harness:  "llm",
    Provider: "groq",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyPresent {
    t.Fatalf("status = %q, want key_present", stage.Status)
  }
  if !strings.Contains(stage.Detail, "LLM_GROQ_KEY present (direct)") {
    t.Fatalf("detail = %q, want direct mention", stage.Detail)
  }
}

func TestAuthStageLLMBothKeysMissing(t *testing.T) {
  t.Setenv("GROQ_API_KEY", "")
  t.Setenv("LLM_GROQ_KEY", "")

  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Harness:  "llm",
    Provider: "groq",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyMissing {
    t.Fatalf("status = %q, want key_missing", stage.Status)
  }
  if !strings.Contains(stage.Detail, "GROQ_API_KEY") || !strings.Contains(stage.Detail, "LLM_GROQ_KEY") {
    t.Fatalf("detail = %q, want both var names", stage.Detail)
  }
}

func TestAuthStageLLMModelCacheStale(t *testing.T) {
  oldPlugins := llmPluginsList
  oldModels := llmModelCount
  t.Cleanup(func() {
    llmPluginsList = oldPlugins
    llmModelCount = oldModels
  })
  llmPluginsList = func() ([]string, error) { return []string{"llm-groq"}, nil }
  llmModelCount = func(_ string) (int, error) { return 0, nil }

  t.Setenv("GROQ_API_KEY", "test-value")
  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Harness:  "llm",
    Provider: "groq",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyPresent {
    t.Fatalf("status = %q, want key_present", stage.Status)
  }
  if !strings.Contains(stage.Detail, "model cache empty") {
    t.Fatalf("detail = %q, want cache hint", stage.Detail)
  }
  if !strings.Contains(stage.Detail, "llm groq refresh") {
    t.Fatalf("detail = %q, want refresh command", stage.Detail)
  }
}

func TestAuthStageLLMModelCachePopulated(t *testing.T) {
  oldPlugins := llmPluginsList
  oldModels := llmModelCount
  t.Cleanup(func() {
    llmPluginsList = oldPlugins
    llmModelCount = oldModels
  })
  llmPluginsList = func() ([]string, error) { return []string{"llm-groq"}, nil }
  llmModelCount = func(_ string) (int, error) { return 5, nil }

  t.Setenv("GROQ_API_KEY", "test-value")
  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Harness:  "llm",
    Provider: "groq",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyPresent {
    t.Fatalf("status = %q, want key_present", stage.Status)
  }
  if strings.Contains(stage.Detail, "cache empty") {
    t.Fatalf("detail = %q, should not mention cache", stage.Detail)
  }
}

func TestAuthStageKeyMissing(t *testing.T) {
  t.Setenv("OPENROUTER_API_KEY", "")

  spec := reachabilitySpec{
    Kind:     ReachabilityResourceProvider,
    Provider: "openrouter",
  }
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusKeyMissing {
    t.Fatalf("status = %q, want key_missing", stage.Status)
  }
}

func TestAuthStageForgeNotApplicable(t *testing.T) {
  spec := reachabilitySpec{Kind: ReachabilityResourceForge}
  stage := authStage(spec)
  if stage.Status != ReachabilityStatusNotApplicable {
    t.Fatalf("status = %q, want not_applicable", stage.Status)
  }
}

func TestModelStageNoModel(t *testing.T) {
  spec := reachabilitySpec{Provider: "openrouter"}
  stage := modelStage(spec)
  if stage.Status != ReachabilityStatusNotApplicable {
    t.Fatalf("status = %q, want not_applicable", stage.Status)
  }
}

func TestModelStageNoProvider(t *testing.T) {
  spec := reachabilitySpec{Model: "some-model"}
  stage := modelStage(spec)
  if stage.Status != ReachabilityStatusNotApplicable {
    t.Fatalf("status = %q, want not_applicable", stage.Status)
  }
}

func TestModelStageCatalogUnknown(t *testing.T) {
  spec := reachabilitySpec{Provider: "anthropic", Model: "claude-3"}
  stage := modelStage(spec)
  if stage.Status != ReachabilityStatusModelUnknown {
    t.Fatalf("status = %q, want model_unknown", stage.Status)
  }
}

func TestModelStageCatalogAccepted(t *testing.T) {
  spec := reachabilitySpec{
    Provider:       "openrouter",
    Model:          "qwen/qwen3-coder:free",
    QualifiedModel: "openrouter/qwen/qwen3-coder:free",
  }
  stage := modelStage(spec)
  if stage.Status != ReachabilityStatusModelAccepted {
    t.Fatalf("status = %q, want model_accepted", stage.Status)
  }
  if !strings.Contains(stage.Detail, "known in embedded catalog") {
    t.Fatalf("detail = %q, want embedded catalog mention", stage.Detail)
  }
}

func TestModelStageOpenRouterUnknown(t *testing.T) {
  spec := reachabilitySpec{
    Provider:       "openrouter",
    Model:          "nonexistent-model",
    QualifiedModel: "openrouter/nonexistent-model",
  }
  stage := modelStage(spec)
  if stage.Status != ReachabilityStatusModelUnknown {
    t.Fatalf("status = %q, want model_unknown", stage.Status)
  }
}

func TestProbePrefixedModelAccepted(t *testing.T) {
  spec := reachabilitySpec{
    Harness:        "pi",
    Provider:       "openrouter",
    Model:          "qwen/qwen3-coder:free",
    QualifiedModel: "openrouter/qwen/qwen3-coder:free",
  }
  stage := probePrefixedModel(spec)
  if stage.Status != ReachabilityStatusModelAccepted {
    t.Fatalf("status = %q, want model_accepted", stage.Status)
  }
}

func TestProbePrefixedModelAcceptedForDirac(t *testing.T) {
  spec := reachabilitySpec{
    Harness:        "dirac",
    Provider:       "openrouter",
    Model:          "qwen/qwen3-coder:free",
    QualifiedModel: "openrouter/qwen/qwen3-coder:free",
  }
  stage := harnessModelStage(spec)
  if stage.Status != ReachabilityStatusModelAccepted {
    t.Fatalf("status = %q, want model_accepted", stage.Status)
  }
}

func TestProbePrefixedModelMissingPrefix(t *testing.T) {
  spec := reachabilitySpec{
    Harness:        "opencode",
    Provider:       "anthropic",
    Model:          "claude-sonnet-4-6",
    QualifiedModel: "claude-sonnet-4-6",
  }
  stage := probePrefixedModel(spec)
  if stage.Status != ReachabilityStatusModelUnknown {
    t.Fatalf("status = %q, want model_unknown", stage.Status)
  }
}

func TestProbePrefixedModelEmpty(t *testing.T) {
  spec := reachabilitySpec{Harness: "pi"}
  stage := probePrefixedModel(spec)
  if stage.Status != ReachabilityStatusDeferred {
    t.Fatalf("status = %q, want deferred", stage.Status)
  }
}

func TestProbeLLMModelVisibleNoRefresh(t *testing.T) {
  spec := reachabilitySpec{
    Harness:        "llm",
    Provider:       "openrouter",
    Model:          "qwen/qwen3-coder:free",
    QualifiedModel: "openrouter/qwen/qwen3-coder:free",
  }
  stage := probeLLMModelVisible(spec)
  if stage.Status != ReachabilityStatusModelAccepted {
    t.Fatalf("status = %q, want model_accepted", stage.Status)
  }
  if !strings.Contains(stage.Detail, "no refresh needed") {
    t.Fatalf("detail = %q, want no refresh mention", stage.Detail)
  }
}

func TestProbeLLMModelVisibleFound(t *testing.T) {
  old := llmModelsOutput
  t.Cleanup(func() { llmModelsOutput = old })
  llmModelsOutput = func() (string, error) {
    return "groq: groq/llama-3.3-70b-versatile\nopenrouter: openrouter/qwen/qwen3-coder:free\n", nil
  }

  spec := reachabilitySpec{
    Harness:        "llm",
    Provider:       "groq",
    Model:          "llama-3.3-70b-versatile",
    QualifiedModel: "groq/llama-3.3-70b-versatile",
  }
  stage := probeLLMModelVisible(spec)
  if stage.Status != ReachabilityStatusModelAccepted {
    t.Fatalf("status = %q, want model_accepted", stage.Status)
  }
}

func TestProbeLLMModelVisibleNotFound(t *testing.T) {
  old := llmModelsOutput
  t.Cleanup(func() { llmModelsOutput = old })
  llmModelsOutput = func() (string, error) {
    return "groq: groq/other-model\n", nil
  }

  spec := reachabilitySpec{
    Harness:        "llm",
    Provider:       "groq",
    Model:          "llama-3.3-70b-versatile",
    QualifiedModel: "groq/llama-3.3-70b-versatile",
  }
  stage := probeLLMModelVisible(spec)
  if stage.Status != ReachabilityStatusModelUnknown {
    t.Fatalf("status = %q, want model_unknown", stage.Status)
  }
}

func TestCombineModelStagesBothAccepted(t *testing.T) {
  a := ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: "provider ok"}
  b := ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: "harness ok"}
  got := combineModelStages(a, b)
  if got.Status != ReachabilityStatusModelAccepted {
    t.Fatalf("status = %q, want model_accepted", got.Status)
  }
}

func TestCombineModelStagesWorstWins(t *testing.T) {
  a := ReachabilityStage{Status: ReachabilityStatusModelAccepted, Detail: "provider ok"}
  b := ReachabilityStage{Status: ReachabilityStatusModelUnknown, Detail: "harness bad"}
  got := combineModelStages(a, b)
  if got.Status != ReachabilityStatusModelUnknown {
    t.Fatalf("status = %q, want model_unknown", got.Status)
  }
}

func TestReachabilityAuthLevel(t *testing.T) {
  fakeNetwork(t)
  t.Setenv("OPENROUTER_API_KEY", "test-value")

  cfg := cli.DefaultConfig()
  cfg.ReachabilityLevel = string(ReachabilityLevelAuth)
  cfg.Forge = "github"
  cfg.Host = "github.com"
  report, err := reachabilityIntegration(&cfg)
  if err != nil {
    t.Fatal(err)
  }
  for _, item := range report.Resources {
    switch item.Kind {
    case ReachabilityResourceProvider:
      if item.Auth.Status != ReachabilityStatusKeyPresent && item.Auth.Status != ReachabilityStatusKeyMissing && item.Auth.Status != ReachabilityStatusNotApplicable {
        t.Fatalf("provider auth status = %q, want key_present/key_missing/not_applicable", item.Auth.Status)
      }
    case ReachabilityResourceForge:
      if item.Auth.Status != ReachabilityStatusNotApplicable {
        t.Fatalf("forge auth status = %q, want not_applicable", item.Auth.Status)
      }
    }
    if item.KeyCheck.Status != ReachabilityStatusNotRequested {
      t.Fatalf("key check at auth level should be not_requested, got %q", item.KeyCheck.Status)
    }
    if item.ModelCheck.Status != ReachabilityStatusNotRequested {
      t.Fatalf("model check at auth level should be not_requested, got %q", item.ModelCheck.Status)
    }
  }
}

func TestReachabilityQualifiedModel(t *testing.T) {
  fakeNetwork(t)

  cfg := cli.DefaultConfig()
  cfg.ReachabilityLevel = string(ReachabilityLevelNetwork)
  cfg.Forge = "github"
  cfg.Host = "github.com"
  report, err := Reachability(&cfg)
  if err != nil {
    t.Fatal(err)
  }
  var sawQualified bool
  for _, item := range report.Resources {
    if item.Kind == ReachabilityResourceProvider && item.Model != "" {
      if item.QualifiedModel == "" {
        t.Fatalf("provider %q has model %q but no qualified_model", item.Provider, item.Model)
      }
      sawQualified = true
    }
  }
  if !sawQualified {
    t.Fatal("expected at least one provider resource with a qualified model")
  }
}

func TestReachabilityIncludesDirac(t *testing.T) {
  fakeNetwork(t)

  cfg := cli.DefaultConfig()
  report, err := Reachability(&cfg)
  if err != nil {
    t.Fatal(err)
  }
  var sawOpenRouter bool
  providers := map[string]bool{}
  for _, item := range report.Resources {
    if item.Harness != "dirac" {
      continue
    }
    providers[item.Provider] = true
    if item.QualifiedModel == "" {
      t.Fatalf("dirac resource missing qualified model: %+v", item)
    }
    if item.Provider == "openrouter" {
      sawOpenRouter = true
    }
  }
  if len(providers) == 0 {
    t.Fatalf("dirac resource not found: %+v", report.Resources)
  }
  if !sawOpenRouter {
    t.Fatalf("dirac providers missing openrouter: %v", providers)
  }
  for _, want := range []string{"groq", "anthropic", "google", "mistral", "deepseek", "xai", "zai"} {
    if !providers[want] {
      t.Errorf("dirac providers missing %q: %v", want, providers)
    }
  }
}

func TestReachabilityUsesRealHarnessDefaults(t *testing.T) {
  fakeNetwork(t)

  cfg := cli.DefaultConfig()
  report, err := Reachability(&cfg)
  if err != nil {
    t.Fatal(err)
  }

  var sawAiderAsk, sawPiAsk, sawGoogleGemini bool
  for _, item := range report.Resources {
    if item.Harness == "aider-ask" && item.Provider == "openrouter" {
      sawAiderAsk = true
    }
    if item.Harness == "pi-ask" && item.Provider == "openrouter" {
      sawPiAsk = true
    }
    if item.Harness == "gemini" && item.Provider == "google" {
      sawGoogleGemini = true
    }
  }

  if !sawAiderAsk {
    t.Fatalf("reachability missing aider-ask default harness: %+v", report.Resources)
  }
  if !sawPiAsk {
    t.Fatalf("reachability missing pi-ask default harness: %+v", report.Resources)
  }
  if !sawGoogleGemini {
    t.Fatalf("reachability did not normalize gemini provider alias to google: %+v", report.Resources)
  }
}
