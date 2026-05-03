package route

import (
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
	"github.com/rickhull/rincon/internal/provider"
)

// RouteResolution tracks what Rincon requested versus what the gateway/provider
// actually resolved. For non-gateway routes the Resolved fields stay empty.
type RouteResolution struct {
	RequestedProvider string `json:"requested_provider,omitempty"`
	ResolvedProvider  string `json:"resolved_provider,omitempty"`
	RequestedModel    string `json:"requested_model,omitempty"`
	ResolvedModel     string `json:"resolved_model,omitempty"`

	providerSlug string // internal: harness-native provider id, not serialized
}

// QualifiedModel returns the model with its provider prefix ensured.
func (r RouteResolution) QualifiedModel() string {
	if r.RequestedModel == "" {
		return ""
	}
	return provider.QualifyModel(r.RequestedProvider, r.RequestedModel)
}

// NativeModelID returns the provider-native model ID (prefix stripped).
func (r RouteResolution) NativeModelID() string {
	if r.RequestedModel == "" {
		return ""
	}
	return provider.NativeModelID(r.RequestedProvider, r.RequestedModel)
}

// ProviderSlug returns the harness-native provider id.
func (r RouteResolution) ProviderSlug() string {
	return r.providerSlug
}

// ResolveRoute is the single authority for resolving the effective
// provider and model from a harness config and CLI config. It replaces the
// former resolveProvider/resolveModel/resolveProviderSlug chain, which had
// cross-call dependencies that were fragile under refactoring.
//
// Resolution order for model:
//  1. harness config model
//  2. CLI config model
//  3. provider default model (from catalog)
//
// Resolution order for provider:
//  1. inferred from the qualified model string
//  2. harness config provider
func ResolveRoute(hc *config.HarnessConfig, cfg *cli.Config) RouteResolution {
	if hc == nil {
		return RouteResolution{}
	}

	// CLI provider override (resolved via key or alias).
	var cliProv string
	if cfg != nil && cfg.Provider != "" {
		cliProv = resolveProviderKey(cfg.Provider)
	}
	harnessProv := resolveProviderKey(hc.Provider)

	// Resolve model first — provider inference depends on it.
	var model string
	if hc.Model != "" {
		model = hc.Model
	} else if cfg != nil && cfg.Model != "" {
		model = cfg.Model
	} else {
		fallback := cliProv
		if fallback == "" {
			fallback = harnessProv
		}
		if fallback != "" {
			if p, ok := provider.Lookup(fallback); ok && p.DefaultModel != "" {
				model = p.DefaultModel
			}
		}
	}

	// Resolve provider: explicit CLI override wins, then inference from the
	// qualified model, then harness config.
	var prov string
	if cliProv != "" {
		prov = cliProv
	}
	if prov == "" && model != "" {
		prov = provider.InferProvider(model)
	}
	if prov == "" && harnessProv != "" {
		prov = harnessProv
	}

	return RouteResolution{
		RequestedProvider: prov,
		RequestedModel:    model,
		providerSlug:      provider.HarnessSlug(hc.Command, prov),
	}
}

func resolveProviderKey(input string) string {
	if p, ok := provider.ResolveKey(input); ok {
		return p.Key
	}
	return input
}
