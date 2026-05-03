package adapter

import (
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func adapterWithFakeGLab(t *testing.T, cfg *cli.Config) *GLabAdapter {
  t.Helper()
  addToPath(t, filepath.Dir(compileFake(t, "glab")))
  return NewGLabAdapter(cfg, nil)
}

func testGLabConfig() *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = "gitlab"
  cfg.Host = "gitlab.com"
  cfg.CLI = "glab"
  cfg.Artifact = "issue"
  cfg.Repo = "OWNER/REPO"
  cfg.Label = "rincon"
  return &cfg
}

func TestGLabReadIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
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

func TestGLabReadMR(t *testing.T) {
  cfg := testGLabConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  m, err := a.Read()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil || m.Title != "Test MR" {
    t.Errorf("title = %v, want Test MR", m)
  }
  if m.Kind != cli.ArtifactPullRequest {
    t.Errorf("kind = %v, want pull_request", m.Kind)
  }
}

func TestGLabListIssues(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  arr, err := a.List()
  if err != nil {
    t.Fatal(err)
  }
  if len(arr) == 0 {
    t.Fatal("empty list")
  }
}

func TestGLabSelectIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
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

func TestGLabCreateIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  a.Config.Title = "New Issue"
  a.Config.Body = "Body text"
  url, err := a.Create()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "gitlab.com") {
    t.Fatalf("url = %q", url)
  }
}

func TestGLabCreateMR(t *testing.T) {
  cfg := testGLabConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeGLab(t, cfg)
  a.Config.Title = "New MR"
  a.Config.Body = "MR body"
  a.Config.HeadBranch = "feature"
  a.Config.BaseBranch = "main"
  url, err := a.Create()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "gitlab.com") {
    t.Fatalf("url = %q", url)
  }
}

func TestGLabComment(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  a.Config.CommentBody = "A comment"
  url, err := a.Comment()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "#note") {
    t.Fatalf("url = %q", url)
  }
}

func TestGLabMRComment(t *testing.T) {
  cfg := testGLabConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  a.Config.CommentBody = "A comment"
  url, err := a.Comment()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "#note") {
    t.Fatalf("url = %q", url)
  }
}

func TestGLabUpdateIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  a.Config.Title = "Updated"
  if err := a.Update(); err != nil {
    t.Fatal(err)
  }
}

func TestGLabLabelIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  a.Config.Add = "bug"
  if err := a.Label(); err != nil {
    t.Fatal(err)
  }
}

func TestGLabCloseIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  if err := a.Close(); err != nil {
    t.Fatal(err)
  }
}

func TestGLabReopenIssue(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  if err := a.Reopen(); err != nil {
    t.Fatal(err)
  }
}

func TestGLabMissingRepo(t *testing.T) {
  cfg := testGLabConfig()
  cfg.Repo = ""
  a := NewGLabAdapter(cfg, nil)
  if _, err := a.Read(); err == nil {
    t.Fatal("expected error for missing repo")
  }
}

func TestGLabMissingID(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  if _, err := a.Read(); err == nil {
    t.Fatal("expected error for missing id")
  }
}

func TestGLabRepoSelector(t *testing.T) {
  cfg := cli.DefaultConfig()
  cfg.Repo = "OWNER/REPO"

  a := NewGLabAdapter(&cfg, nil)

  // Default host (gitlab.com) -> just repo
  if s := a.RepoSelector(); s != "OWNER/REPO" {
    t.Errorf("RepoSelector() = %q", s)
  }

  // Custom host -> host/repo
  a.Config.Host = "git.example.com"
  if s := a.RepoSelector(); s != "git.example.com/OWNER/REPO" {
    t.Errorf("RepoSelector() = %q", s)
  }
}

func TestGLabArtifactSubcommand(t *testing.T) {
  cfg := cli.DefaultConfig()
  a := NewGLabAdapter(&cfg, nil)

  a.Config.Artifact = cli.ArtifactIssue
  if s, err := a.ArtifactSubcommand(); err != nil {
    t.Fatal(err)
  } else if s != "issue" {
    t.Errorf("ArtifactSubcommand() = %q", s)
  }

  a.Config.Artifact = cli.ArtifactPullRequest
  if s, err := a.ArtifactSubcommand(); err != nil {
    t.Fatal(err)
  } else if s != "mr" {
    t.Errorf("ArtifactSubcommand() = %q", s)
  }
}

func TestGLabVerifyAuthRepoLabel(t *testing.T) {
  cfg := testGLabConfig()
  a := adapterWithFakeGLab(t, cfg)
  if m := a.VerifyAuth(); !m.OK && m.Status == 127 && m.Error == "glab not found" {
    t.Skip("glab not on PATH from compile")
  }
  if m := a.VerifyRepo(); !m.OK {
    t.Fatalf("VerifyRepo = %+v", m)
  }
  if m := a.VerifyLabel(); !m.OK || !m.Exists {
    t.Fatalf("VerifyLabel = %+v", m)
  }
}

func TestGLabMarkerText(t *testing.T) {
  cfg := testGLabConfig()
  a := NewGLabAdapter(cfg, nil)
  m := a.MarkerText()
  if !strings.Contains(m, "forge=gitlab") {
    t.Errorf("MarkerText = %q", m)
  }
}

func TestGLabBodyWithMarker(t *testing.T) {
  cfg := testGLabConfig()
  a := NewGLabAdapter(cfg, nil)
  body := a.BodyWithMarker()
  if !strings.Contains(body, "forge=gitlab") {
    t.Errorf("BodyWithMarker = %q", body)
  }
}

func TestGLabStateTranslation(t *testing.T) {
  cfg := testGLabConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeGLab(t, cfg)
  a.Config.ID = "42"
  if err := a.Close(); err != nil {
    t.Fatal(err)
  }
  if err := a.Reopen(); err != nil {
    t.Fatal(err)
  }
}

func TestGLabCapabilities(t *testing.T) {
  cfg := testGLabConfig()
  a := NewGLabAdapter(cfg, nil)
  c := a.Capabilities()
  if !c.Issues || !c.PullRequests {
    t.Fatalf("capabilities = %+v", c)
  }
}

func TestGLabDryRunCreate(t *testing.T) {
  cfg := testGLabConfig()
  a := NewGLabAdapter(cfg, nil)
  dry := a.DryRunCreate()
  if dry["artifact"] != "issue" {
    t.Errorf("artifact = %v", dry["artifact"])
  }
}

func TestGLabDryRunComment(t *testing.T) {
  cfg := testGLabConfig()
  a := NewGLabAdapter(cfg, nil)
  dry := a.DryRunComment()
  if dry["artifact"] != "issue" {
    t.Errorf("artifact = %v", dry["artifact"])
  }
}
