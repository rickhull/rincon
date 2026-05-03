package route

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

// MergedHarnesses returns the built-in defaults overlaid with per-name
// overrides from .rincon.toml at repoPath. Override is wholesale: any name
// present in .rincon.toml replaces the built-in entry.
func MergedHarnesses(repoPath string) (map[string]*config.HarnessConfig, error) {
	merged, err := LoadDefaultHarnesses()
	if err != nil {
		return nil, err
	}
	rc, err := config.Read(filepath.Join(repoPath, config.Filename))
	if err != nil {
		return nil, cli.FatalBadArg.With(fmt.Sprintf("reading %s: %v", config.Filename, err))
	}
	for name, hc := range rc.Harness {
		merged[name] = hc
	}
	return merged, nil
}

// ResolveHarness returns the named harness invocation, applying .rincon.toml
// overrides on top of the embedded defaults. If name is empty, the only entry
// is returned (or an error if the merged map has zero or multiple entries).
func ResolveHarness(name, repoPath string) (*config.HarnessConfig, error) {
	merged, err := MergedHarnesses(repoPath)
	if err != nil {
		return nil, err
	}
	if name == "" {
		switch len(merged) {
		case 0:
			return nil, cli.FatalNotFound.With("no harness configured")
		case 1:
			for _, hc := range merged {
				return hc, nil
			}
		default:
			names := slices.Sorted(maps.Keys(merged))
			return nil, cli.FatalBadArg.With(
				fmt.Sprintf("multiple harnesses available, specify one: %s", strings.Join(names, ", ")))
		}
	}
	hc, ok := merged[name]
	if !ok {
		return nil, cli.FatalNotFound.With(fmt.Sprintf("harness=%s", name))
	}
	return hc, nil
}

// LoadDefaultHarnesses returns the built-in harness invocation catalog.
func LoadDefaultHarnesses() (map[string]*config.HarnessConfig, error) {
	return map[string]*config.HarnessConfig{
		"claude": {
			Command:        "claude",
			Args:           []string{"--print", "--dangerously-skip-permissions", "{prompt_file}"},
			Provider:       "anthropic",
			TimeoutSeconds: 1800,
		},
		"codex": {
			Command: "codex",
			Args: []string{
				"exec", "--ephemeral",
				"--config", `ask_for_approval="never"`,
				"--sandbox", "{codex_sandbox}",
				"{prompt_file}",
			},
			Provider:       "openai",
			TimeoutSeconds: 1800,
		},
		"dirac": {
			Command: "dirac",
			Args: []string{
				"-y",
				"--provider", "{provider_slug}",
				"--model", "{provider_model}",
			},
			Provider:       "openrouter",
			StdinFrom:      "prompt",
			TimeoutSeconds: 1800,
		},
		"gemini": {
			Command:        "gemini",
			Args:           []string{"--approval-mode", "yolo", "-p", ""},
			Provider:       "gemini",
			StdinFrom:      "prompt",
			TimeoutSeconds: 1800,
		},
		"opencode": {
			Command: "opencode",
			Args: []string{
				"run", "--dangerously-skip-permissions",
				"--model", "{model}",
				"{prompt_file}",
			},
			Provider:       "openrouter",
			TimeoutSeconds: 1800,
		},
		"pi": {
			Command: "pi",
			Args: []string{
				"--no-session", "--print",
				"--mode", "json",
				"--tools", "{pi_tools}",
				"--provider", "{provider_slug}",
				"--model", "{provider_model}",
			},
			Provider:       "openrouter",
			StdinFrom:      "prompt",
			TimeoutSeconds: 600,
			OutputMode:     "pi_json",
		},
		"pi-ask": {
			Command: "pi",
			Args: []string{
				"--no-session", "--print",
				"--mode", "json",
				"--no-skills", "--no-extensions", "--no-tools", "--no-context-files",
				"--provider", "{provider_slug}",
				"--model", "{provider_model}",
			},
			Provider:       "openrouter",
			StdinFrom:      "prompt",
			TimeoutSeconds: 600,
			OutputMode:     "pi_json",
		},
		"pi-nav": {
			Command: "pi",
			Args: []string{
				"--no-session", "--print",
				"--mode", "json",
				"--no-skills", "--no-extensions",
				"--tools", "{pi_tools}",
				"--provider", "{provider_slug}",
				"--model", "{provider_model}",
			},
			Provider:       "openrouter",
			StdinFrom:      "prompt",
			TimeoutSeconds: 600,
			OutputMode:     "pi_json",
		},
		"llm": {
			Command:        "llm",
			Args:           []string{"--model", "{provider_model}"},
			Provider:       "openrouter",
			StdinFrom:      "prompt",
			TimeoutSeconds: 300,
		},
		"aider": {
			Command:        "aider",
			Args:           []string{"--yes-always", "--no-auto-commits", "--model", "{model}", "--message-file", "{prompt_file}"},
			Provider:       "openrouter",
			TimeoutSeconds: 1800,
		},
		"aider-ask": {
			Command:        "aider",
			Args:           []string{"--edit-format", "ask", "--map-tokens", "0", "--no-git", "--yes-always", "--no-stream", "--no-pretty", "--model", "{model}", "--message-file", "{prompt_file}"},
			Provider:       "openrouter",
			TimeoutSeconds: 1800,
		},
		"aider-nav": {
			Command:        "aider",
			Args:           []string{"--edit-format", "ask", "--yes-always", "--no-stream", "--no-pretty", "--model", "{model}", "--message-file", "{prompt_file}"},
			Provider:       "openrouter",
			TimeoutSeconds: 1800,
		},
		"aider-edit": {
			Command:        "aider",
			Args:           []string{"--yes-always", "--no-auto-commits", "--model", "{model}", "--message-file", "{prompt_file}"},
			Provider:       "openrouter",
			TimeoutSeconds: 1800,
		},
	}, nil
}

// CloneHarnessConfig returns a deep copy of the harness config.
func CloneHarnessConfig(hc *config.HarnessConfig) *config.HarnessConfig {
	if hc == nil {
		return nil
	}
	clone := *hc
	clone.Args = append([]string(nil), hc.Args...)
	clone.Providers = append([]string(nil), hc.Providers...)
	return &clone
}
