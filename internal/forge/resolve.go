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
        return cli.FatalBadArg.With(fmt.Sprintf("forge=%s maps to host=%s, got host=%s", cfg.Forge.String(), item.Hostname, cfg.Host))
      }
    }
  }

  if cfg.CLI == "" {
    return cli.FatalMissing.With("cli (set cli=... or forge=... or host=...)")
  }
  if cfg.Forge == "" {
    return cli.FatalMissing.With("forge (set forge=... or host=...)")
  }

  return nil
}
