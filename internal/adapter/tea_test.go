package adapter

import (
  "path/filepath"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func adapterWithFakeTea(t *testing.T, cfg *cli.Config) *TeaAdapter {
  t.Helper()
  addToPath(t, filepath.Dir(compileFake(t, "tea")))
  return NewTeaAdapter(cfg, nil)
}

func testTeaConfig() *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = "gitea"
  cfg.Host = "gitea.com"
  cfg.CLI = "tea"
  cfg.Artifact = "issue"
  cfg.Repo = "OWNER/REPO"
  cfg.Label = "rincon"
  return &cfg
}

func TestNewAdapterTea(t *testing.T) {
  cfg := testTeaConfig()
  a, err := NewAdapter(cfg, nil)
  if err != nil {
    t.Fatal(err)
  }
  if _, ok := a.(*TeaAdapter); !ok {
    t.Fatalf("adapter = %T, want *TeaAdapter", a)
  }
}

func TestTeaReadIssue(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  a.Config.ID = "42"
  m, err := a.Read()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil || m.Title != "Test Issue" {
    t.Errorf("title = %v, want Test Issue", m)
  }
  if m.Kind != cli.ArtifactIssue {
    t.Errorf("kind = %v, want issue", m.Kind)
  }
}

func TestTeaReadPullRequest(t *testing.T) {
  cfg := testTeaConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeTea(t, cfg)
  a.Config.ID = "7"
  m, err := a.Read()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil || m.Title != "Test PR" {
    t.Errorf("title = %v, want Test PR", m)
  }
  if m.Kind != cli.ArtifactPullRequest {
    t.Errorf("kind = %v, want pull_request", m.Kind)
  }
}

func TestTeaListIssues(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  arr, err := a.List()
  if err != nil {
    t.Fatal(err)
  }
  if len(arr) == 0 {
    t.Fatal("empty list")
  }
}

func TestTeaListPullRequests(t *testing.T) {
  cfg := testTeaConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeTea(t, cfg)
  arr, err := a.List()
  if err != nil {
    t.Fatal(err)
  }
  if len(arr) == 0 {
    t.Fatal("empty list")
  }
}

func TestTeaSelectIssue(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  m, err := a.Select()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil {
    t.Fatal("nil result")
  }
  if m.Title != "Test Issue" {
    t.Fatalf("title = %q", m.Title)
  }
}

func TestTeaCreateIssue(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  a.Config.Title = "New Issue"
  a.Config.Body = "Body text"
  url, err := a.Create()
  if err != nil {
    t.Fatal(err)
  }
  if url == "" {
    t.Fatal("empty url")
  }
}

func TestTeaCreatePullRequest(t *testing.T) {
  cfg := testTeaConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeTea(t, cfg)
  a.Config.Title = "New PR"
  a.Config.Body = "PR body"
  a.Config.BaseBranch = "main"
  a.Config.HeadBranch = "feature"
  url, err := a.Create()
  if err != nil {
    t.Fatal(err)
  }
  if url == "" {
    t.Fatal("empty url")
  }
}

func TestTeaComment(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  a.Config.ID = "42"
  a.Config.CommentBody = "A comment"
  url, err := a.Comment()
  if err != nil {
    t.Fatal(err)
  }
  if url == "" {
    t.Fatal("empty url")
  }
}

func TestTeaUpdateLabelCloseReopen(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  a.Config.ID = "42"

  a.Config.Title = "Updated"
  if err := a.Update(); err != nil {
    t.Fatal(err)
  }

  a.Config.Add = "bug"
  a.Config.Remove = "wontfix"
  if err := a.Label(); err != nil {
    t.Fatal(err)
  }

  if err := a.Close(); err != nil {
    t.Fatal(err)
  }

  if err := a.Reopen(); err != nil {
    t.Fatal(err)
  }
}

func TestTeaVerifyAndListRepos(t *testing.T) {
  cfg := testTeaConfig()
  a := adapterWithFakeTea(t, cfg)
  if m := a.VerifyAuth(); !m.OK {
    t.Fatalf("VerifyAuth = %+v", m)
  }
  if m := a.VerifyRepo(); !m.OK {
    t.Fatalf("VerifyRepo = %+v", m)
  }
  if m := a.VerifyLabel(); !m.OK || !m.Exists {
    t.Fatalf("VerifyLabel = %+v", m)
  }
  repos, err := a.ListRepos()
  if err != nil {
    t.Fatal(err)
  }
  if len(repos) != 1 || repos[0] != "OWNER/REPO" {
    t.Fatalf("repos = %+v", repos)
  }
}

func TestTeaCapabilities(t *testing.T) {
  a := NewTeaAdapter(testTeaConfig(), nil)
  c := a.Capabilities()
  if !c.Issues || !c.PullRequests || !c.Labels || !c.Comments || !c.AuthCheck || !c.RepoList {
    t.Fatalf("capabilities = %+v", c)
  }
}
