//go:build provider

package provider

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ProbeResult records the outcome of a single provider probe.
type ProbeResult struct {
	Provider string
	Model    string
	Harness  string
	ExitCode int
	Duration time.Duration
	Output   string
	Skipped  string
}

// probeLLM sends a trivial prompt through the llm harness to a specific
// provider+model and returns the result. It skips if llm is not on PATH or
// if the provider's API key is absent.
//
// The model argument is the llm-native model ID (e.g. "gemini/gemini-2.0-flash-lite"),
// not the Rincon-qualified form. Each test hardcodes the right one.
func probeLLM(t *testing.T, providerKey, llmModel string) ProbeResult {
	t.Helper()

	p, ok := Lookup(providerKey)
	if !ok {
		t.Fatalf("unknown provider: %s", providerKey)
	}

	keyEnv := p.KeyEnv
	if keyEnv == "" {
		t.Fatalf("provider %s has no key_env", providerKey)
	}

	if os.Getenv(keyEnv) == "" {
		return ProbeResult{
			Provider: providerKey,
			Model:    llmModel,
			Harness:  "llm",
			Skipped:  keyEnv + " not set",
		}
	}

	if _, err := exec.LookPath("llm"); err != nil {
		return ProbeResult{
			Provider: providerKey,
			Model:    llmModel,
			Harness:  "llm",
			Skipped:  "llm not on PATH",
		}
	}

	// Build env: inherit current env, then bridge the standard key to the
	// llm-specific key var if the provider has one configured.
	env := os.Environ()
	if p.LLM != nil && p.LLM.KeyEnv != "" {
		if val := os.Getenv(keyEnv); val != "" {
			env = append(env, p.LLM.KeyEnv+"="+val)
		}
	}

	start := time.Now()
	cmd := exec.Command("llm", "--model", llmModel)
	cmd.Stdin = strings.NewReader("Say hello in one word.")
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	duration := time.Since(start)

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	trimmed := strings.TrimSpace(string(out))

	// Treat "Unknown model" as a skip — the llm plugin for this provider
	// isn't installed, so the route isn't configured in this environment.
	if exitCode != 0 && strings.HasPrefix(trimmed, "Error: 'Unknown model:") {
		return ProbeResult{
			Provider: providerKey,
			Model:    llmModel,
			Harness:  "llm",
			Skipped:  "llm model not found: " + llmModel,
		}
	}

	return ProbeResult{
		Provider: providerKey,
		Model:    llmModel,
		Harness:  "llm",
		ExitCode: exitCode,
		Duration: duration,
		Output:   trimmed,
	}
}

func (r ProbeResult) Log(t *testing.T) {
	t.Helper()
	if r.Skipped != "" {
		t.Logf("%s/%s via %s: skipped (%s)", r.Provider, r.Model, r.Harness, r.Skipped)
		return
	}
	t.Logf("%s/%s via %s: exit=%d duration=%s output=%q",
		r.Provider, r.Model, r.Harness, r.ExitCode, r.Duration.Round(time.Millisecond), r.Output)
}

func TestProbeGoogle(t *testing.T) {
	r := probeLLM(t, "google", "gemini/gemini-2.0-flash-lite")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}

func TestProbeDeepSeek(t *testing.T) {
	r := probeLLM(t, "deepseek", "deepseek-v4-flash")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}

func TestProbeMistral(t *testing.T) {
	r := probeLLM(t, "mistral", "mistral/mistral-large-latest")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}

func TestProbeXai(t *testing.T) {
	r := probeLLM(t, "xai", "grok-4-latest")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}

func TestProbeAnthropic(t *testing.T) {
	r := probeLLM(t, "anthropic", "anthropic/claude-sonnet-4-6")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}

func TestProbeOpenAI(t *testing.T) {
	r := probeLLM(t, "openai", "gpt-4o-mini")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}

func TestProbeZaiViaOpenrouter(t *testing.T) {
	r := probeLLM(t, "zai", "openrouter/z-ai/glm-5.1")
	r.Log(t)
	if r.Skipped != "" {
		t.Skip(r.Skipped)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit %d: %s", r.ExitCode, r.Output)
	}
	if r.Output == "" {
		t.Fatal("empty output")
	}
}
