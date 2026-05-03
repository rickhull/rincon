package harness

import (
	"strings"

	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

// CapabilityTokens computes the capability-derived tokens consumed by the
// brace-substitution pass in execHarness. The result is keyed by token name
// (no surrounding braces).
//
// Each token is scoped to a single harness — {codex_sandbox} only ever
// appears in [harness.codex].args, and so on. Returning all of them in a
// flat map is harmless because substitute() is a no-op when the token
// string is absent from the args.
func CapabilityTokens(entry capabilities.Entry, hc *config.HarnessConfig, cfg *cli.Config) map[string]string {
	return map[string]string{
		"codex_sandbox": codexSandbox(entry),
		"pi_tools":      piTools(entry),
		"llm_model":     llmModel(hc, cfg),
	}
}

func codexSandbox(entry capabilities.Entry) string {
	if hasTool(entry.Tools, "edit") && hasTool(entry.Tools, "write") {
		return "workspace-write"
	}
	return "workspace-read"
}

func piTools(entry capabilities.Entry) string {
	if len(entry.Tools) == 0 {
		return "read"
	}
	return strings.Join(entry.Tools, ",")
}

func llmModel(hc *config.HarnessConfig, cfg *cli.Config) string {
	if hc != nil && hc.Model != "" {
		return hc.Model
	}
	if cfg != nil && cfg.Model != "" {
		return cfg.Model
	}
	return "claude-sonnet"
}

func hasTool(tools []string, name string) bool {
	for _, t := range tools {
		if t == name {
			return true
		}
	}
	return false
}
