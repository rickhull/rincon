// Package readiness collects setup facts that can be rendered by status,
// tools, diagnostics, capabilities, and reachability views.
package readiness

import (
  "context"

  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/probe"
)

type Level string

const (
  LevelLocal   Level = "local"
  LevelNetwork Level = "network"
  LevelAuth    Level = "auth"
  LevelModel   Level = "model"
)

// ToolNames is the local binary inventory shared by setup views.
var ToolNames = []string{"gh", "glab", "fj", "tea", "jq", "git", "just", "go", "openssl", "curl", "uv"}

// ProjectStatus records the repo control-plane state known after project
// discovery and config application.
type ProjectStatus struct {
  Root        string
  ConfigPath  string
  ConfigFound bool
  GitRoot     string
}

// ToolStatus records local PATH availability for a CLI binary.
type ToolStatus struct {
  Name      string
  Available bool
  Path      string
}

// CapabilityCounts summarizes catalog execution states for one tier.
type CapabilityCounts struct {
  Runnable  int
  NoHarness int
  Planned   int
  Broken    int
}

// NetworkFact records endpoint reachability for a route/resource.
type NetworkFact struct {
  DNSReachable  bool
  TCPReachable  bool
  HTTPReachable bool
  StatusCode    int
  Error         string
}

// StageFact records auth/key/model stage status for route readiness.
type StageFact struct {
  Status string
  Detail string
}

// RouteStatus is the readiness-facing shape for reachability rows.
type RouteStatus struct {
  Kind           string
  Name           string
  Source         string
  Forge          string
  Harness        string
  Provider       string
  Model          string
  QualifiedModel string
  APIBase        string
  TargetHost     string
  Level          Level
  Network        NetworkFact
  Auth           StageFact
  Key            StageFact
  ModelCheck     StageFact
}

// Snapshot is a local-level readiness snapshot. It deliberately avoids
// network/auth/model probes; deeper checks remain in reachability for now.
type Snapshot struct {
  Project          ProjectStatus
  Tools            map[string]ToolStatus
  Harnesses        map[string]capabilities.HarnessStatus
  ProviderKeys     map[string]capabilities.KeyStatus
  CapabilityByTier map[capabilities.Tier]CapabilityCounts
  Routes           []RouteStatus
}

// Local collects cheap local readiness facts: project discovery result,
// PATH probes, provider key presence, harness PATH probes, and catalog rollups.
func Local(cfg *cli.Config) Snapshot {
  harnesses := capabilities.Probe()
  keys := capabilities.ProbeKeys()
  return Snapshot{
    Project:          Project(cfg),
    Tools:            ProbeTools(ToolNames),
    Harnesses:        harnesses,
    ProviderKeys:     keys,
    CapabilityByTier: countCapabilities(harnesses),
  }
}

// Project converts the applied CLI config's discovery fields into readiness
// project status.
func Project(cfg *cli.Config) ProjectStatus {
  return ProjectStatus{
    Root:        cfg.ProjectRoot,
    ConfigPath:  cfg.ConfigPath,
    ConfigFound: cfg.ConfigFound,
    GitRoot:     cfg.GitRoot,
  }
}

// HarnessCounts returns available/missing harness names in stable catalog
// order.
func (s Snapshot) HarnessCounts() (ok, missing []string) {
  for _, name := range capabilities.HarnessNames {
    if h := s.Harnesses[name]; h.Available {
      ok = append(ok, name)
    } else {
      missing = append(missing, name)
    }
  }
  return ok, missing
}

// ProviderKeyCounts returns present/missing provider-key env vars in stable
// report order.
func (s Snapshot) ProviderKeyCounts() (present, missing []string) {
  for _, name := range capabilities.ProviderKeys {
    if k := s.ProviderKeys[name]; k.Present {
      present = append(present, name)
    } else {
      missing = append(missing, name)
    }
  }
  return present, missing
}

// ProbeTools returns local PATH status for the supplied tool names.
func ProbeTools(names []string) map[string]ToolStatus {
  out := make(map[string]ToolStatus, len(names))
  for _, name := range names {
    r := probe.BinaryProbe{Name: name}.Run(context.Background())
    path := ""
    if r.Status == probe.StatusOK {
      path = r.Detail
    }
    out[name] = ToolStatus{
      Name:      name,
      Available: r.Status == probe.StatusOK,
      Path:      path,
    }
  }
  return out
}

func countCapabilities(harnesses map[string]capabilities.HarnessStatus) map[capabilities.Tier]CapabilityCounts {
  counts := map[capabilities.Tier]CapabilityCounts{
    capabilities.TierA: {},
    capabilities.TierB: {},
    capabilities.TierC: {},
  }
  for _, e := range capabilities.Catalog {
    c := counts[e.Tier]
    switch capabilities.ExecutionStateOf(e, harnesses) {
    case capabilities.StateRunnable:
      c.Runnable++
    case capabilities.StateNoHarness:
      c.NoHarness++
    case capabilities.StatePlanned:
      c.Planned++
    case capabilities.StateBroken:
      c.Broken++
    }
    counts[e.Tier] = c
  }
  return counts
}
