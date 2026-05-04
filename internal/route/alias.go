package route

import (
	"fmt"
	"sort"
	"strings"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

// AliasResolution holds the result of resolving a model alias to a concrete
// harness invocation.
type AliasResolution struct {
	HarnessName string
	Harness     *config.HarnessConfig
}

// ResolveAlias resolves a named alias from .rincon.toml to a harness name and
// an augmented HarnessConfig. The alias's provider/model overlay onto the
// resolved harness, and passthrough flags are appended as CLI args.
func ResolveAlias(name string, rc *config.RinconConfig, repoPath string) (*AliasResolution, error) {
	if rc == nil || len(rc.Alias) == 0 {
		return nil, cli.FatalNotFound.With("no alias configured")
	}
	ac, ok := rc.Alias[name]
	if !ok {
		return nil, cli.FatalNotFound.With(fmt.Sprintf("alias=%s", name))
	}
	if ac.Harness == "" {
		return nil, cli.FatalMissing.With(fmt.Sprintf("alias=%s missing harness", name))
	}

	hc, err := ResolveHarness(ac.Harness, repoPath)
	if err != nil {
		return nil, err
	}
	hc = CloneHarnessConfig(hc)

	// Overlay provider and model from the alias.
	if ac.Provider != "" {
		hc.Provider = ac.Provider
	}
	if ac.Model != "" {
		hc.Model = ac.Model
	}

	// Append passthrough flags as CLI args.
	for _, arg := range flagsToArgs(ac.Flags) {
		hc.Args = append(hc.Args, arg)
	}

	return &AliasResolution{
		HarnessName: ac.Harness,
		Harness:     hc,
	}, nil
}

// flagsToArgs converts a passthrough flags map to CLI arg tokens. Keys are
// sorted for deterministic output. Boolean true becomes --key; false is
// skipped. Other values become --key value.
func flagsToArgs(flags map[string]any) []string {
	if len(flags) == 0 {
		return nil
	}
	keys := make([]string, 0, len(flags))
	for k := range flags {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var args []string
	for _, k := range keys {
		v := flags[k]
		switch tv := v.(type) {
		case bool:
			if tv {
				args = append(args, "--"+k)
			}
		default:
			args = append(args, "--"+k, fmt.Sprint(v))
		}
	}
	return args
}

// SlotByOrder returns the enabled tick slots sorted by order (ascending).
func SlotByOrder(rc *config.RinconConfig) []*config.TickSlotConfig {
	if rc == nil || len(rc.Tick) == 0 {
		return nil
	}
	var slots []*config.TickSlotConfig
	for _, s := range rc.Tick {
		if s.Enabled {
			slots = append(slots, s)
		}
	}
	sort.Slice(slots, func(i, j int) bool {
		if slots[i].Order != slots[j].Order {
			return slots[i].Order < slots[j].Order
		}
		return slots[i].Capability < slots[j].Capability
	})
	return slots
}

// SlotForCapability returns the first enabled tick slot matching the given
// capability name, or nil if none matches.
func SlotForCapability(rc *config.RinconConfig, capability string) *config.TickSlotConfig {
	for _, s := range SlotByOrder(rc) {
		if s.Capability == capability {
			return s
		}
	}
	return nil
}

// ResolveAliasForSlot resolves the alias referenced by a tick slot.
func ResolveAliasForSlot(slot *config.TickSlotConfig, rc *config.RinconConfig, repoPath string) (*AliasResolution, error) {
	if slot.Alias == "" {
		return nil, cli.FatalMissing.With(fmt.Sprintf("tick slot %q missing alias", slot.Capability))
	}
	return ResolveAlias(slot.Alias, rc, repoPath)
}

// Summary returns a human-readable one-line description of the resolution.
func (ar *AliasResolution) Summary() string {
	route := ResolveRoute(ar.Harness, nil)
	parts := []string{ar.HarnessName}
	if route.Provider != "" {
		parts = append(parts, route.Provider)
	}
	if route.Model != "" {
		parts = append(parts, route.Model)
	}
	return strings.Join(parts, "/")
}
