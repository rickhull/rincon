package forge

import (
	"fmt"

	"github.com/rickhull/rincon/internal/cli"
)

// ResolveDefaults fills in missing forge/host/cli values from embedded forge metadata.
func ResolveDefaults(cfg *cli.Config) error {
	if cfg.Forge == "" && cfg.Host != "" {
		if item, ok, err := LookupHostname(cfg.Host); err != nil {
			return err
		} else if ok {
			cfg.Forge = item.Key
		}
	}

	if cfg.Forge != "" {
		item, ok, err := Lookup(cfg.Forge)
		if err != nil {
			return err
		}
		if ok {
			if cfg.Host == "" {
				cfg.Host = item.Hostname
			}
			if cfg.CLI == "" {
				cfg.CLI = item.CLI
			}
			if cfg.Host != "" && item.Hostname != "" && cfg.Host != item.Hostname {
				return &cli.FatalError{
					Code:    cli.FatalBadArg,
					Message: fmt.Sprintf("forge=%s maps to host=%s, got host=%s", cfg.Forge, item.Hostname, cfg.Host),
				}
			}
		}
	}

	if cfg.CLI == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "cli (set cli=... or forge=... or host=...)"}
	}
	if cfg.Forge == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "forge (set forge=... or host=...)"}
	}

	return nil
}
