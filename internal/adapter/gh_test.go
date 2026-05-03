package adapter

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rickhull/rincon/internal/cli"
)

func compileFakeGH(t *testing.T) string {
	t.Helper()

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file path")
	}
	// internal/adapter/ -> internal/rincon/testdata/fakegh/
	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	fakeghDir := filepath.Join(projectRoot, "internal", "rincon", "testdata", "fakegh")

	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "gh")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = fakeghDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile fakegh: %v\n%s", err, out)
	}

	return binPath
}

func adapterWithFakeGH(t *testing.T, cfg *cli.Config) *GHAdapter {
	t.Helper()
	fakeGHBbin := compileFakeGH(t)
	fakeGHDir := filepath.Dir(fakeGHBbin)

	// Put fakegh on PATH
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", fakeGHDir+":"+oldPath)

	return NewGHAdapter(cfg, nil)
}

func testConfig() *cli.Config {
	cfg := cli.DefaultConfig()
	cfg.Forge = "github"
	cfg.Host = "github.com"
	cfg.CLI = "gh"
	cfg.Artifact = "issue"
	cfg.Repo = "OWNER/REPO"
	return &cfg
}

func TestReadIssue(t *testing.T) {
	cfg := testConfig()
	cfg.ID = "42"
	a := adapterWithFakeGH(t, cfg)
	m, err := a.Read()
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Test Issue" {
		t.Errorf("title = %v, want Test Issue", m["title"])
	}
	if m["state"] != "OPEN" {
		t.Errorf("state = %v, want OPEN", m["state"])
	}
}

func TestReadPR(t *testing.T) {
	cfg := testConfig()
	cfg.Artifact = "pull_request"
	cfg.ID = "7"
	a := adapterWithFakeGH(t, cfg)
	m, err := a.Read()
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Test PR" {
		t.Errorf("title = %v, want Test PR", m["title"])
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
		t.Fatal("expected at least one issue")
	}
	if arr[0]["title"] != "Test Issue" {
		t.Errorf("title = %v, want Test Issue", arr[0]["title"])
	}
}

func TestSelectIssue(t *testing.T) {
	cfg := testConfig()
	cfg.Label = "rincon"
	a := adapterWithFakeGH(t, cfg)
	m, err := a.Select()
	if err != nil {
		t.Fatal(err)
	}
	if m == nil {
		t.Fatal("expected an issue, got nil")
	}
	if m["title"] != "Test Issue" {
		t.Errorf("title = %v, want Test Issue", m["title"])
	}
	if m["repo"] != "OWNER/REPO" {
		t.Errorf("repo = %v, want OWNER/REPO", m["repo"])
	}
}

func TestCreateIssue(t *testing.T) {
	cfg := testConfig()
	cfg.Title = "New Issue"
	cfg.Body = "Body text"
	a := adapterWithFakeGH(t, cfg)
	url, err := a.Create()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "https://github.com/") {
		t.Errorf("expected URL, got %s", url)
	}
}

func TestCloseIssue(t *testing.T) {
	cfg := testConfig()
	cfg.ID = "42"
	a := adapterWithFakeGH(t, cfg)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReopenIssue(t *testing.T) {
	cfg := testConfig()
	cfg.ID = "42"
	a := adapterWithFakeGH(t, cfg)
	if err := a.Reopen(); err != nil {
		t.Fatal(err)
	}
}

func TestLabelIssue(t *testing.T) {
	cfg := testConfig()
	cfg.ID = "42"
	cfg.Add = "bug,triage"
	cfg.Remove = "wontfix"
	a := adapterWithFakeGH(t, cfg)
	if err := a.Label(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateIssue(t *testing.T) {
	cfg := testConfig()
	cfg.ID = "42"
	cfg.Title = "Updated Title"
	a := adapterWithFakeGH(t, cfg)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
}

func TestComment(t *testing.T) {
	cfg := testConfig()
	cfg.ID = "42"
	cfg.CommentBody = "A comment"
	a := adapterWithFakeGH(t, cfg)
	url, err := a.Comment()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "https://github.com/") {
		t.Errorf("expected URL, got %s", url)
	}
}

func TestMissingRepo(t *testing.T) {
	cfg := &cli.Config{Forge: "github", Host: "github.com", CLI: "gh", Artifact: "issue"}
	a := NewGHAdapter(cfg, nil)
	_, err := a.Read()
	if err == nil {
		t.Fatal("expected error for missing repo")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != cli.FatalMissing {
		t.Errorf("code = %q, want %q", fe.Code, cli.FatalMissing)
	}
}

func TestMissingID(t *testing.T) {
	cfg := testConfig()
	a := adapterWithFakeGH(t, cfg)
	_, err := a.Read()
	if err == nil {
		t.Fatal("expected error for missing id")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != cli.FatalMissing {
		t.Errorf("code = %q, want %q", fe.Code, cli.FatalMissing)
	}
}

func TestRepoSelector(t *testing.T) {
	cfg := testConfig()
	cfg.Host = ""
	a := NewGHAdapter(cfg, nil)
	if sel := a.RepoSelector(); sel != "OWNER/REPO" {
		t.Errorf("RepoSelector() = %q, want OWNER/REPO", sel)
	}

	cfg.Host = "github.myorg.com"
	if sel := a.RepoSelector(); sel != "github.myorg.com/OWNER/REPO" {
		t.Errorf("RepoSelector() = %q, want github.myorg.com/OWNER/REPO", sel)
	}
}

func TestArtifactSubcommand(t *testing.T) {
	cfg := testConfig()
	a := NewGHAdapter(cfg, nil)
	if sub, err := a.ArtifactSubcommand(); err != nil || sub != "issue" {
		t.Errorf("ArtifactSubcommand() = %q, %v; want issue, nil", sub, err)
	}
	cfg.Artifact = "pull_request"
	if sub, err := a.ArtifactSubcommand(); err != nil || sub != "pr" {
		t.Errorf("ArtifactSubcommand() = %q, %v; want pr, nil", sub, err)
	}
	cfg.Artifact = "bogus"
	if _, err := a.ArtifactSubcommand(); err == nil {
		t.Error("expected error for bogus artifact")
	}
}

func TestMarkerText(t *testing.T) {
	cfg := testConfig()
	a := NewGHAdapter(cfg, nil)
	m := a.MarkerText()
	if !strings.Contains(m, "<!-- rincon:") {
		t.Errorf("MarkerText() = %q, want rincon marker", m)
	}
	cfg.Marker = "custom marker"
	if m := a.MarkerText(); m != "custom marker" {
		t.Errorf("MarkerText() = %q, want custom marker", m)
	}
}

func TestBodyWithMarker(t *testing.T) {
	cfg := testConfig()
	cfg.Body = "My body"
	a := NewGHAdapter(cfg, nil)
	b := a.BodyWithMarker()
	if !strings.HasPrefix(b, "My body\n\n") {
		t.Errorf("BodyWithMarker() = %q, want body + marker", b)
	}
	cfg.Body = ""
	b = a.BodyWithMarker()
	if strings.Contains(b, "\n\n") {
		t.Errorf("BodyWithMarker() with empty body should not have double newline: %q", b)
	}
}
