package route

import (
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
	"github.com/rickhull/rincon/internal/provider"
)

// RouteResolution tracks the resolved provider and model for a harness invocation.
type RouteResolution struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

// ResolveRoute resolves the effective provider and model from a harness config
// and CLI config.
//
// Resolution order for model:
//  1. harness config model
//  2. CLI config model
//  3. provider default model (from catalog)
//
// Resolution order for provider:
//  1. CLI config provider
//  2. harness config provider
func ResolveRoute(hc *config.HarnessConfig, cfg *cli.Config) RouteResolution {
	if hc == nil {
		return RouteResolution{}
	}

	var prov string
	if cfg != nil && cfg.Provider != "" {
		if p, ok := provider.ResolveKey(cfg.Provider); ok {
			prov = p.Key
		} else {
			prov = cfg.Provider
		}
	}
	if prov == "" && hc.Provider != "" {
		if p, ok := provider.ResolveKey(hc.Provider); ok {
			prov = p.Key
		} else {
			prov = hc.Provider
		}
	}

	var model string
	if hc.Model != "" {
		model = hc.Model
	} else if cfg != nil && cfg.Model != "" {
		model = cfg.Model
	} else if prov != "" {
		if p, ok := provider.Lookup(prov); ok && p.DefaultModel != "" {
			model = p.DefaultModel
		}
	}

	return RouteResolution{
		Provider: prov,
		Model:    model,
	}
}
