package forge

import (
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func testForgeConfig(forge, host, cliName string) *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = cli.ForgeKey(forge)
  cfg.Host = host
  cfg.CLI = cli.CLIName(cliName)
  return &cfg
}

func TestResolveDefaultsExplicit(t *testing.T) {
  cfg := testForgeConfig("github", "github.com", "gh")
  err := ResolveDefaults(cfg)
  if err != nil {
    t.Fatal(err)
  }
}

func TestResolveDefaultsMissingCLI(t *testing.T) {
  cfg := testForgeConfig("unknown", "", "")
  err := ResolveDefaults(cfg)
  if err == nil {
    t.Fatal("expected error for missing cli")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok {
    t.Fatalf("expected FatalError, got %T", err)
  }
  if fe.Code != cli.FatalMissing {
    t.Errorf("code = %q, want %q", fe.Code, cli.FatalMissing)
  }
}

func TestResolveDefaultsMissingForge(t *testing.T) {
  cfg := testForgeConfig("", "", "gh")
  err := ResolveDefaults(cfg)
  if err == nil {
    t.Fatal("expected error for missing forge")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok {
    t.Fatalf("expected FatalError, got %T", err)
  }
  if fe.Code != cli.FatalMissing {
    t.Errorf("code = %q, want %q", fe.Code, cli.FatalMissing)
  }
}

func TestResolveDefaultsForgeResolution(t *testing.T) {
  cfg := testForgeConfig("github", "", "")
  err := ResolveDefaults(cfg)
  if err != nil {
    t.Fatalf("ResolveDefaults: %v", err)
  }
  if cfg.Host != "github.com" {
    t.Errorf("Host = %q, want github.com", cfg.Host)
  }
  if cfg.CLI != "gh" {
    t.Errorf("CLI = %q, want gh", cfg.CLI)
  }
}

func TestResolveDefaultsHostResolution(t *testing.T) {
  cfg := testForgeConfig("", "github.com", "")
  err := ResolveDefaults(cfg)
  if err != nil {
    t.Fatalf("ResolveDefaults: %v", err)
  }
  if cfg.Forge != "github" {
    t.Errorf("Forge = %q, want github", cfg.Forge)
  }
  if cfg.CLI != "gh" {
    t.Errorf("CLI = %q, want gh", cfg.CLI)
  }
}

func TestResolveDefaultsMismatch(t *testing.T) {
  cfg := testForgeConfig("github", "gitea.example.com", "gh")
  err := ResolveDefaults(cfg)
  if err == nil {
    t.Fatal("expected error for host mismatch")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok {
    t.Fatalf("expected FatalError, got %T", err)
  }
  if fe.Code != cli.FatalBadArg {
    t.Errorf("code = %q, want %q", fe.Code, cli.FatalBadArg)
  }
}
