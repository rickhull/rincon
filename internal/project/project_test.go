package project

import (
  "os"
  "os/exec"
  "path/filepath"
  "testing"

  "github.com/rickhull/rincon/internal/config"
)

func TestDiscoverFindsConfigFromNestedDirectory(t *testing.T) {
  dir := t.TempDir()
  nested := filepath.Join(dir, "a", "b")
  if err := os.MkdirAll(nested, 0755); err != nil {
    t.Fatal(err)
  }
  cfgPath := filepath.Join(dir, config.Filename)
  if err := os.WriteFile(cfgPath, []byte("[forge]\nrepo = \"O/R\"\n"), 0644); err != nil {
    t.Fatal(err)
  }

  p, err := Discover(nested)
  if err != nil {
    t.Fatal(err)
  }
  if !p.ConfigFound {
    t.Fatal("ConfigFound=false, want true")
  }
  if p.Root != dir {
    t.Fatalf("Root=%q, want %q", p.Root, dir)
  }
  if p.ConfigPath != cfgPath {
    t.Fatalf("ConfigPath=%q, want %q", p.ConfigPath, cfgPath)
  }
}

func TestDiscoverFallsBackToGitRoot(t *testing.T) {
  if _, err := exec.LookPath("git"); err != nil {
    t.Skip("git not on PATH")
  }
  dir := t.TempDir()
  if err := exec.Command("git", "-C", dir, "init").Run(); err != nil {
    t.Fatal(err)
  }
  nested := filepath.Join(dir, "a", "b")
  if err := os.MkdirAll(nested, 0755); err != nil {
    t.Fatal(err)
  }

  p, err := Discover(nested)
  if err != nil {
    t.Fatal(err)
  }
  if p.ConfigFound {
    t.Fatal("ConfigFound=true, want false")
  }
  if p.Root != dir {
    t.Fatalf("Root=%q, want %q", p.Root, dir)
  }
  if p.GitRoot != dir {
    t.Fatalf("GitRoot=%q, want %q", p.GitRoot, dir)
  }
}
