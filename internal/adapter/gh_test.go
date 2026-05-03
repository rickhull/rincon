package adapter

import (
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func adapterWithFakeGH(t *testing.T, cfg *cli.Config) *GHAdapter {
  t.Helper()
  addToPath(t, filepath.Dir(compileFake(t, "gh")))
  return NewGHAdapter(cfg, nil)
}

func testConfig() *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = "github"
  cfg.Host = "github.com"
  cfg.CLI = "gh"
  cfg.Artifact = "issue"
  cfg.Repo = "OWNER/REPO"
  cfg.Label = "rincon"
  return &cfg
}

func TestReadIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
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

func TestReadPR(t *testing.T) {
  cfg := testConfig()
  cfg.Artifact = cli.ArtifactPullRequest
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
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

func TestListIssues(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  arr, err := a.List()
  if err != nil {
    t.Fatal(err)
  }
  if len(arr) == 0 {
    t.Fatal("empty list")
  }
  if arr[0].Title != "Test Issue" {
    t.Fatalf("title = %q, want Test Issue", arr[0].Title)
  }
}

func TestSelectIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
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

func TestSelectIssueByMarker(t *testing.T) {
  cfg := testConfig()
  cfg.Marker = "Issue body"
  a := adapterWithFakeGH(t, cfg)
  m, err := a.Select()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil || m.Title != "Test Issue" {
    t.Fatalf("select by marker = %+v", m)
  }

  cfg = testConfig()
  cfg.Marker = "no-such-marker"
  a = adapterWithFakeGH(t, cfg)
  m, err = a.Select()
  if err != nil {
    t.Fatal(err)
  }
  if m != nil {
    t.Fatalf("expected nil for unmatched marker, got %+v", m)
  }
}

func TestSelectIssueByMarkerSearchFallback(t *testing.T) {
  // The primary list returns an issue without the marker.
  // The search fallback (triggered by --search) returns one with it.
  t.Setenv("FAKEGH_ISSUE_BODY", "no marker here")
  t.Setenv("FAKEGH_SEARCH_BODY", "the secret <!-- rincon: marker=xyz --> is here")

  cfg := testConfig()
  cfg.Marker = "<!-- rincon: marker=xyz -->"
  a := adapterWithFakeGH(t, cfg)
  m, err := a.Select()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil {
    t.Fatal("expected non-nil result from search fallback")
  }
  if m.Title != "Search Result" {
    t.Fatalf("title = %q, want Search Result (from search fallback)", m.Title)
  }
}

func TestCreateIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.Title = "New Issue"
  a.Config.Body = "Body text"
  url, err := a.Create()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "github.com") {
    t.Fatalf("url = %q", url)
  }
}

func TestCloseIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
  if err := a.Close(); err != nil {
    t.Fatal(err)
  }
}

func TestReopenIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
  if err := a.Reopen(); err != nil {
    t.Fatal(err)
  }
}

func TestLabelIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
  a.Config.Add = "bug"
  if err := a.Label(); err != nil {
    t.Fatal(err)
  }
}

func TestUpdateIssue(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
  a.Config.Title = "Updated"
  if err := a.Update(); err != nil {
    t.Fatal(err)
  }
}

func TestComment(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  a.Config.ID = "1"
  a.Config.CommentBody = "A comment"
  url, err := a.Comment()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "#issuecomment") {
    t.Fatalf("url = %q", url)
  }
}

func TestMissingRepo(t *testing.T) {
  cfg := testConfig()
  cfg.Repo = ""
  a := NewGHAdapter(cfg, nil)
  if _, err := a.Read(); err == nil {
    t.Fatal("expected error for missing repo")
  }
}

func TestMissingID(t *testing.T) {
  cfg := testConfig()
  a := adapterWithFakeGH(t, cfg)
  if _, err := a.Read(); err == nil {
    t.Fatal("expected error for missing id")
  }
}

func TestRepoSelector(t *testing.T) {
  cfg := cli.DefaultConfig()
  cfg.Repo = "OWNER/REPO"

  a := NewGHAdapter(&cfg, nil)

  // Default host (github.com) -> just repo
  if s := a.RepoSelector(); s != "OWNER/REPO" {
    t.Errorf("RepoSelector() = %q", s)
  }

  // Custom host -> host/repo
  a.Config.Host = "git.example.com"
  if s := a.RepoSelector(); s != "git.example.com/OWNER/REPO" {
    t.Errorf("RepoSelector() = %q", s)
  }
}

func TestArtifactSubcommand(t *testing.T) {
  cfg := cli.DefaultConfig()
  a := NewGHAdapter(&cfg, nil)

  a.Config.Artifact = cli.ArtifactIssue
  if s, err := a.ArtifactSubcommand(); err != nil {
    t.Fatal(err)
  } else if s != "issue" {
    t.Errorf("ArtifactSubcommand() = %q", s)
  }

  a.Config.Artifact = cli.ArtifactPullRequest
  if s, err := a.ArtifactSubcommand(); err != nil {
    t.Fatal(err)
  } else if s != "pr" {
    t.Errorf("ArtifactSubcommand() = %q", s)
  }
}

func TestMarkerText(t *testing.T) {
  cfg := testConfig()
  a := NewGHAdapter(cfg, nil)
  m := a.MarkerText()
  if !strings.Contains(m, "forge=github") {
    t.Errorf("MarkerText = %q", m)
  }
}

func TestBodyWithMarker(t *testing.T) {
  cfg := testConfig()
  a := NewGHAdapter(cfg, nil)
  body := a.BodyWithMarker()
  if !strings.Contains(body, "forge=github") {
    t.Errorf("BodyWithMarker = %q", body)
  }
}
