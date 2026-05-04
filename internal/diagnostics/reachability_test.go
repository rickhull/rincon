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
			Kind:       spec.Kind,
			Name:       spec.Name,
			Source:     spec.Source,
			Forge:      spec.Forge,
			Harness:    spec.Harness,
			Provider:   spec.Provider,
			Model:      spec.Model,
			APIBase:    spec.APIBase,
			TargetHost: nr.Hostname,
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
	t.Setenv("MISTRAL_API_KEY", "test-value-for-reachability")

	spec := reachabilitySpec{
		Kind:     ReachabilityResourceProvider,
		Provider: "mistral",
	}
	stage := authStage(spec)
	if stage.Status != ReachabilityStatusKeyPresent {
		t.Fatalf("status = %q, want key_present", stage.Status)
	}
	if !strings.Contains(stage.Detail, "MISTRAL_API_KEY") {
		t.Fatalf("detail = %q, want MISTRAL_API_KEY mention", stage.Detail)
	}
}

func TestAuthStageKeyMissing(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	spec := reachabilitySpec{
		Kind:     ReachabilityResourceProvider,
		Provider: "anthropic",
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
	spec := reachabilitySpec{Provider: "anthropic"}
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
		Provider: "anthropic",
		Model:    "claude-sonnet-4-6",
	}
	stage := modelStage(spec)
	if stage.Status != ReachabilityStatusModelAccepted {
		t.Fatalf("status = %q, want model_accepted", stage.Status)
	}
	if !strings.Contains(stage.Detail, "known in embedded catalog") {
		t.Fatalf("detail = %q, want embedded catalog mention", stage.Detail)
	}
}

func TestModelStageUnknownModel(t *testing.T) {
	spec := reachabilitySpec{
		Provider: "anthropic",
		Model:    "nonexistent-model",
	}
	stage := modelStage(spec)
	if stage.Status != ReachabilityStatusModelUnknown {
		t.Fatalf("status = %q, want model_unknown", stage.Status)
	}
}

func TestReachabilityAuthLevel(t *testing.T) {
	fakeNetwork(t)
	t.Setenv("ANTHROPIC_API_KEY", "test-value")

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

func TestReachabilityProviderModelPopulated(t *testing.T) {
	fakeNetwork(t)

	cfg := cli.DefaultConfig()
	cfg.ReachabilityLevel = string(ReachabilityLevelNetwork)
	cfg.Forge = "github"
	cfg.Host = "github.com"
	report, err := Reachability(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	var sawModel bool
	for _, item := range report.Resources {
		if item.Kind == ReachabilityResourceProvider && item.Model != "" {
			sawModel = true
			if item.APIBase == "" {
				t.Fatalf("provider %q has model %q but no api_base", item.Provider, item.Model)
			}
		}
	}
	if !sawModel {
		t.Fatal("expected at least one provider resource with a model")
	}
}

func TestReachabilityIncludesCurrentHarnesses(t *testing.T) {
	fakeNetwork(t)

	cfg := cli.DefaultConfig()
	report, err := Reachability(&cfg)
	if err != nil {
		t.Fatal(err)
	}

	harnessProviders := map[string]map[string]bool{}
	for _, item := range report.Resources {
		if item.Harness == "" || item.Provider == "" {
			continue
		}
		if harnessProviders[item.Harness] == nil {
			harnessProviders[item.Harness] = map[string]bool{}
		}
		harnessProviders[item.Harness][item.Provider] = true
	}

	// claude, codex, gemini have fixed providers; pi/pi-ask/pi-nav are
	// multi-provider with no default, so reachability doesn't generate
	// specs for them.
	for _, harness := range []string{"claude", "codex", "gemini"} {
		if len(harnessProviders[harness]) == 0 {
			t.Errorf("reachability missing harness %q: %+v", harness, harnessProviders)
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

	var sawGoogleGemini bool
	for _, item := range report.Resources {
		if item.Harness == "gemini" && item.Provider == "google" {
			sawGoogleGemini = true
		}
	}

	if !sawGoogleGemini {
		t.Fatalf("reachability did not normalize gemini provider alias to google: %+v", report.Resources)
	}
}
