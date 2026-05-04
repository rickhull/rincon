// Package config manages .rincon.toml — the per-repository rincon configuration.
package config

import (
	"bytes"
	"os"

	"github.com/BurntSushi/toml"
)

// Filename is the conventional name for the per-repository config file.
const Filename = ".rincon.toml"

// ForgeConfig holds the forge routing block from .rincon.toml.
// Only Forge and Repo are required; Hostname, CLI, and Label are overrides.
type ForgeConfig struct {
	Forge    string `toml:"forge"`
	Repo     string `toml:"repo"`
	Label    string `toml:"label,omitempty"`
	Hostname string `toml:"hostname,omitempty"`
	CLI      string `toml:"cli,omitempty"`
}

// HarnessConfig holds one harness invocation block. In .rincon.toml these
// appear as [harness.<name>] tables.
type HarnessConfig struct {
	Command        string   `toml:"command"`
	Args           []string `toml:"args"`
	Provider       string   `toml:"provider,omitempty"`
	Providers      []string `toml:"providers,omitempty"`
	TimeoutSeconds int      `toml:"timeout_seconds,omitempty"`
	StdinFrom      string   `toml:"stdin_from,omitempty"`
	Model          string   `toml:"model,omitempty"`
	OutputMode     string   `toml:"output_mode,omitempty"`
}

// IssuesConfig holds repo-local defaults for selecting issue work items.
type IssuesConfig struct {
	Selector string `toml:"selector,omitempty"`
	State    string `toml:"state,omitempty"`
	Limit    int    `toml:"limit,omitempty"`
	Label    string `toml:"label,omitempty"`
}

// GuardrailsConfig holds coarse repo-local safety policy.
type GuardrailsConfig struct {
	RequireCleanWorktree bool     `toml:"require_clean_worktree,omitempty"`
	AllowPush            bool     `toml:"allow_push,omitempty"`
	AllowedPaths         []string `toml:"allowed_paths,omitempty"`
	BlockedPaths         []string `toml:"blocked_paths,omitempty"`
}

// RinconConfig is the top-level structure of .rincon.toml.
//
// Harness is keyed by harness name (e.g. "claude", "llm"). A name present
// here replaces the corresponding embedded default wholesale.
type RinconConfig struct {
	Forge      *ForgeConfig              `toml:"forge,omitempty"`
	Issues     *IssuesConfig             `toml:"issues,omitempty"`
	Guardrails *GuardrailsConfig         `toml:"guardrails,omitempty"`
	Harness    map[string]*HarnessConfig `toml:"harness,omitempty"`
}

// Read decodes .rincon.toml at path. Returns an empty config (not an error)
// when the file does not exist.
func Read(path string) (*RinconConfig, error) {
	cfg := &RinconConfig{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Write encodes cfg and writes it to path, creating or replacing the file.
func Write(path string, cfg *RinconConfig) error {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0644)
}
