package readiness

import (
  "testing"

  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
)

func TestLocalCopiesProjectFields(t *testing.T) {
  cfg := cli.DefaultConfig()
  cfg.ProjectRoot = "/repo"
  cfg.ConfigPath = "/repo/.rincon.toml"
  cfg.ConfigFound = true
  cfg.GitRoot = "/repo"

  snap := Local(&cfg)
  if snap.Project.Root != "/repo" {
    t.Fatalf("Project.Root=%q, want /repo", snap.Project.Root)
  }
  if snap.Project.ConfigPath != "/repo/.rincon.toml" {
    t.Fatalf("Project.ConfigPath=%q", snap.Project.ConfigPath)
  }
  if !snap.Project.ConfigFound {
    t.Fatal("Project.ConfigFound=false, want true")
  }
  if snap.Project.GitRoot != "/repo" {
    t.Fatalf("Project.GitRoot=%q, want /repo", snap.Project.GitRoot)
  }
}

func TestHarnessCountsUsesStableHarnessOrder(t *testing.T) {
  snap := Snapshot{
    Harnesses: map[string]capabilities.HarnessStatus{
      capabilities.HarnessNames[0]: {Available: true},
    },
  }

  ok, missing := snap.HarnessCounts()
  if len(ok) != 1 || ok[0] != capabilities.HarnessNames[0] {
    t.Fatalf("ok=%v, want first harness only", ok)
  }
  if len(missing) != len(capabilities.HarnessNames)-1 {
    t.Fatalf("missing len=%d, want %d", len(missing), len(capabilities.HarnessNames)-1)
  }
}
