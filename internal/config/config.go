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

// AliasConfig holds a named model route: harness + provider + model + flags.
// Core fields are harness, provider, model. Everything else in the TOML table
// is a passthrough CLI flag for the target harness (--thinking → thinking,
// --no-skills → no-skills). Passthrough flags are captured in the Flags map
// during Read, not via a struct tag.
type AliasConfig struct {
	Harness  string         `toml:"harness"`
	Provider string         `toml:"provider,omitempty"`
	Model    string         `toml:"model,omitempty"`
	Flags    map[string]any // passthrough --key value flags
}

// TickSlotConfig holds one capability assignment for the tick loop.
type TickSlotConfig struct {
	Capability     string `toml:"capability"`
	Alias          string `toml:"alias"`
	Enabled        bool   `toml:"enabled"`
	Order          int    `toml:"order,omitempty"`
	Interval       string `toml:"interval,omitempty"`
	ReprocessAfter string `toml:"reprocess_after,omitempty"`
}

// RinconConfig is the top-level structure of .rincon.toml.
//
// Harness is keyed by harness name (e.g. "claude", "llm"). A name present
// here replaces the corresponding embedded default wholesale.
type RinconConfig struct {
	Forge      *ForgeConfig               `toml:"forge,omitempty"`
	Issues     *IssuesConfig              `toml:"issues,omitempty"`
	Guardrails *GuardrailsConfig          `toml:"guardrails,omitempty"`
	Harness    map[string]*HarnessConfig  `toml:"harness,omitempty"`
	Alias      map[string]*AliasConfig    `toml:"alias,omitempty"`
	Tick       map[string]*TickSlotConfig `toml:"tick,omitempty"`
}

// Read decodes .rincon.toml at path. Returns an empty config (not an error)
// when the file does not exist. Alias blocks are decoded with passthrough
// flags captured from the raw TOML map.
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
	// Decode raw map for alias passthrough flags
	if err := decodeAliasFlags(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// decodeAliasFlags re-decodes the [alias.*] tables from raw TOML to capture
// passthrough CLI flags (everything except harness/provider/model).
func decodeAliasFlags(data []byte, cfg *RinconConfig) error {
	if len(cfg.Alias) == 0 {
		return nil
	}
	var raw struct {
		Alias map[string]map[string]any `toml:"alias"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return err
	}
	for name, rawMap := range raw.Alias {
		ac := cfg.Alias[name]
		if ac == nil {
			continue
		}
		ac.Flags = make(map[string]any, len(rawMap))
		for k, v := range rawMap {
			switch k {
			case "harness", "provider", "model":
				// core fields, already decoded
			default:
				ac.Flags[k] = v
			}
		}
	}
	return nil
}

// Write encodes cfg and writes it to path, creating or replacing the file.
func Write(path string, cfg *RinconConfig) error {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0644)
}
