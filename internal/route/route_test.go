package route

import (
	"testing"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

func TestResolveRouteCrossProvider(t *testing.T) {
	hc := &config.HarnessConfig{Provider: "openrouter"}
	cfg := &cli.Config{Model: "deepseek/deepseek-v4-flash"}

	route := ResolveRoute(hc, cfg)
	if route.RequestedProvider != "deepseek" {
		t.Errorf("RequestedProvider=%q, want deepseek", route.RequestedProvider)
	}
	if route.RequestedModel != "deepseek/deepseek-v4-flash" {
		t.Errorf("RequestedModel=%q, want deepseek/deepseek-v4-flash", route.RequestedModel)
	}
}

func TestResolveRouteNormalizesHarnessProviderAlias(t *testing.T) {
	hc := &config.HarnessConfig{Command: "gemini", Provider: "gemini"}
	cfg := &cli.Config{}

	route := ResolveRoute(hc, cfg)
	if route.RequestedProvider != "google" {
		t.Errorf("RequestedProvider=%q, want google", route.RequestedProvider)
	}
	if route.RequestedModel != "gemini-2.5-flash" {
		t.Errorf("RequestedModel=%q, want gemini-2.5-flash", route.RequestedModel)
	}
	if route.ProviderSlug() != "google" {
		t.Errorf("ProviderSlug=%q, want google", route.ProviderSlug())
	}
}

func TestResolveRouteQualifiedModel(t *testing.T) {
	hc := &config.HarnessConfig{Provider: "openrouter"}
	cfg := &cli.Config{Model: "deepseek/deepseek-v4-flash"}

	route := ResolveRoute(hc, cfg)
	model := route.QualifiedModel()
	if model != "deepseek/deepseek-v4-flash" {
		t.Errorf("QualifiedModel=%q, want deepseek/deepseek-v4-flash", model)
	}
}

func TestResolveRouteDefaultModel(t *testing.T) {
	hc := &config.HarnessConfig{Provider: "openrouter"}
	cfg := &cli.Config{}

	route := ResolveRoute(hc, cfg)
	model := route.QualifiedModel()
	if model == "" {
		model = route.RequestedModel
	}
	if model != "openrouter/free" {
		t.Errorf("default model = %q, want openrouter/free", model)
	}
}

func TestLoadDefaultHarnesses(t *testing.T) {
	m, err := LoadDefaultHarnesses()
	if err != nil {
		t.Fatalf("LoadDefaultHarnesses: %v", err)
	}
	if m == nil {
		t.Fatal("LoadDefaultHarnesses returned nil")
	}
	if len(m) == 0 {
		t.Fatal("LoadDefaultHarnesses returned empty map")
	}
	if _, ok := m["claude"]; !ok {
		t.Fatal("claude harness not in defaults")
	}
}
