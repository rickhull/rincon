package route

import (
	"testing"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

func TestResolveRouteCLIOverride(t *testing.T) {
	hc := &config.HarnessConfig{Provider: "anthropic"}
	cfg := &cli.Config{Provider: "deepseek", Model: "deepseek-v4-flash"}

	rt := ResolveRoute(hc, cfg)
	if rt.Provider != "deepseek" {
		t.Errorf("Provider=%q, want deepseek", rt.Provider)
	}
	if rt.Model != "deepseek-v4-flash" {
		t.Errorf("Model=%q, want deepseek-v4-flash", rt.Model)
	}
}

func TestResolveRouteAlias(t *testing.T) {
	hc := &config.HarnessConfig{Command: "gemini", Provider: "google"}
	cfg := &cli.Config{}

	rt := ResolveRoute(hc, cfg)
	if rt.Provider != "google" {
		t.Errorf("Provider=%q, want google (alias resolved)", rt.Provider)
	}
	if rt.Model != "gemini-2.5-flash" {
		t.Errorf("Model=%q, want gemini-2.5-flash (provider default)", rt.Model)
	}
}

func TestResolveRouteDefaultModel(t *testing.T) {
	hc := &config.HarnessConfig{Provider: "anthropic"}
	cfg := &cli.Config{}

	rt := ResolveRoute(hc, cfg)
	if rt.Provider != "anthropic" {
		t.Errorf("Provider=%q, want anthropic", rt.Provider)
	}
	if rt.Model != "claude-sonnet-4-6" {
		t.Errorf("Model=%q, want claude-sonnet-4-6 (provider default)", rt.Model)
	}
}

func TestResolveRouteHarnessConfig(t *testing.T) {
	hc := &config.HarnessConfig{Provider: "openai", Model: "gpt-4o"}
	cfg := &cli.Config{Model: "gpt-4o-mini"}

	rt := ResolveRoute(hc, cfg)
	if rt.Model != "gpt-4o" {
		t.Errorf("Model=%q, want gpt-4o (harness config takes precedence)", rt.Model)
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
