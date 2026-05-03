package adapter

import (
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func verifyConfig() *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = "github"
  cfg.Host = "github.com"
  cfg.CLI = "gh"
  cfg.Artifact = "issue"
  cfg.Repo = "OWNER/REPO"
  cfg.Label = "rincon"
  return &cfg
}

func verifyAdapterWithFakeGH(t *testing.T) *GHAdapter {
  t.Helper()
  addToPath(t, filepath.Dir(compileFake(t, "gh")))
  return NewGHAdapter(verifyConfig(), nil)
}

func TestVerifyAuth(t *testing.T) {
  a := verifyAdapterWithFakeGH(t)
  m := a.VerifyAuth()
  if !m.OK {
    t.Errorf("OK = false, want true")
  }
  if m.Host != "github.com" {
    t.Errorf("Host = %v, want github.com", m.Host)
  }
}

func TestVerifyAuthPrefersTokenPath(t *testing.T) {
  t.Setenv("GH_TOKEN", "ghs_test_token")
  a := verifyAdapterWithFakeGH(t)
  m := a.VerifyAuth()
  if !m.OK {
    t.Fatalf("OK = false, want true: %+v", m)
  }
  if m.Account != "github-app" {
    t.Errorf("Account = %q, want github-app", m.Account)
  }
}

func TestVerifyGit(t *testing.T) {
  cfg := verifyConfig()
  a := NewGHAdapter(cfg, nil)
  m := a.VerifyGit()
  if !m.Found {
    t.Skip("git not found, skipping")
  }
}

func TestVerifyRepo(t *testing.T) {
  a := verifyAdapterWithFakeGH(t)
  m := a.VerifyRepo()
  if !m.RepoPresent {
    t.Errorf("RepoPresent = false, want true")
  }
  if !m.OK {
    t.Errorf("OK = false, want true: %+v", m)
  }
}

func TestVerifyRepoGHMalformedJSON(t *testing.T) {
  cfg := verifyConfig()
  a := NewGHAdapter(cfg, &fakeRunner{
    Stdout: `{bad json`,
    Code:   0,
  })
  m := a.VerifyRepo()
  if m.OK {
    t.Error("VerifyRepo.OK = true, want false for malformed JSON")
  }
  if m.Error == "" {
    t.Error("VerifyRepo.Error is empty, want json parse error")
  }
}

func TestVerifyRepoGLabMalformedJSON(t *testing.T) {
  cfg := verifyConfig()
  cfg.Forge = "gitlab"
  cfg.Host = "gitlab.com"
  cfg.CLI = "glab"
  a := NewGLabAdapter(cfg, &fakeRunner{
    Stdout: `{bad json`,
    Code:   0,
  })
  m := a.VerifyRepo()
  if m.OK {
    t.Error("VerifyRepo.OK = true, want false for malformed JSON")
  }
  if m.Error == "" {
    t.Error("VerifyRepo.Error is empty, want json parse error")
  }
}

func TestVerifyRepoNoRepo(t *testing.T) {
  cfg := verifyConfig()
  cfg.Repo = ""
  a := NewGHAdapter(cfg, nil)
  m := a.VerifyRepo()
  if m.RepoPresent {
    t.Errorf("RepoPresent = true, want false")
  }
}

func TestVerifyLabel(t *testing.T) {
  a := verifyAdapterWithFakeGH(t)
  m := a.VerifyLabel()
  if !m.RepoPresent {
    t.Errorf("RepoPresent = false, want true")
  }
  if !m.OK {
    t.Errorf("OK = false, want true: %+v", m)
  }
  if !m.Exists {
    t.Errorf("Exists = false, want true (fakegh has rincon label)")
  }
}

func TestVerifyLabelNoRepo(t *testing.T) {
  cfg := verifyConfig()
  cfg.Repo = ""
  a := NewGHAdapter(cfg, nil)
  m := a.VerifyLabel()
  if m.RepoPresent {
    t.Errorf("want RepoPresent=false")
  }
}

func TestVerifyAll(t *testing.T) {
  a := verifyAdapterWithFakeGH(t)
  m := a.VerifyAll()
  if !m.Base.RepoPresent || len(m.Tools) == 0 {
    t.Fatalf("VerifyAll = %+v", m)
  }
}

func TestStatusBase(t *testing.T) {
  a := NewGHAdapter(verifyConfig(), nil)
  m := a.StatusBase()
  if m.Forge != "github" {
    t.Errorf("Forge = %v, want github", m.Forge)
  }
  if !m.RepoPresent {
    t.Errorf("RepoPresent = false, want true")
  }
}

func TestStatusTools(t *testing.T) {
  a := NewGHAdapter(verifyConfig(), nil)
  m := a.StatusTools()
  ghInfo, ok := m["gh"]
  if !ok {
    t.Fatal("gh entry missing or wrong type")
  }
  if !ghInfo.Found {
    t.Log("gh not found (expected in test env)")
  }
}

func TestListRepos(t *testing.T) {
  a := verifyAdapterWithFakeGH(t)
  repos, err := a.ListRepos()
  if err != nil {
    t.Fatal(err)
  }
  if len(repos) == 0 {
    t.Fatal("expected at least one repo")
  }
  if !strings.Contains(repos[0], "testorg/testrepo") {
    t.Errorf("first repo = %q, want testorg/testrepo", repos[0])
  }
}
