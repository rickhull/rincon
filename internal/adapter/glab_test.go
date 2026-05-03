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

func compileFakeGLab(t *testing.T) string {
	t.Helper()

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file path")
	}
	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	fakeglabDir := filepath.Join(projectRoot, "internal", "rincon", "testdata", "fakeglab")

	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "glab")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = fakeglabDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile fakeglab: %v\n%s", err, out)
	}

	return binPath
}

func adapterWithFakeGLab(t *testing.T, cfg *cli.Config) *GLabAdapter {
	t.Helper()
	fakeGLabBin := compileFakeGLab(t)
	fakeGLabDir := filepath.Dir(fakeGLabBin)

	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", fakeGLabDir+":"+oldPath)

	return NewGLabAdapter(cfg, nil)
}

func testGLabConfig() *cli.Config {
	cfg := cli.DefaultConfig()
	cfg.Forge = "gitlab"
	cfg.Host = "gitlab.com"
	cfg.CLI = "glab"
	cfg.Artifact = "issue"
	cfg.Repo = "OWNER/REPO"
	return &cfg
}

func TestGLabReadIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	a := adapterWithFakeGLab(t, cfg)
	m, err := a.Read()
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Test Issue" {
		t.Errorf("title = %v, want Test Issue", m["title"])
	}
	if m["state"] != "opened" {
		t.Errorf("state = %v, want opened", m["state"])
	}
}

func TestGLabReadMR(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Artifact = "pull_request"
	cfg.ID = "7"
	a := adapterWithFakeGLab(t, cfg)
	m, err := a.Read()
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Test MR" {
		t.Errorf("title = %v, want Test MR", m["title"])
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
		t.Fatal("expected at least one issue")
	}
	if arr[0]["title"] != "Test Issue" {
		t.Errorf("title = %v, want Test Issue", arr[0]["title"])
	}
}

func TestGLabSelectIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Label = "rincon"
	a := adapterWithFakeGLab(t, cfg)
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

func TestGLabCreateIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Title = "New Issue"
	cfg.Body = "Body text"
	a := adapterWithFakeGLab(t, cfg)
	url, err := a.Create()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "https://gitlab.com/") {
		t.Errorf("expected URL, got %s", url)
	}
}

func TestGLabCreateMR(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Artifact = "pull_request"
	cfg.Title = "New MR"
	cfg.Body = "MR body"
	cfg.HeadBranch = "feature"
	a := adapterWithFakeGLab(t, cfg)
	url, err := a.Create()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "https://gitlab.com/") {
		t.Errorf("expected URL, got %s", url)
	}
}

func TestGLabComment(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	cfg.CommentBody = "A comment"
	a := adapterWithFakeGLab(t, cfg)
	url, err := a.Comment()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "https://gitlab.com/") {
		t.Errorf("expected URL, got %s", url)
	}
}

func TestGLabMRComment(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Artifact = "pull_request"
	cfg.ID = "7"
	cfg.CommentBody = "MR comment"
	a := adapterWithFakeGLab(t, cfg)
	url, err := a.Comment()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "https://gitlab.com/") {
		t.Errorf("expected URL, got %s", url)
	}
}

func TestGLabUpdateIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	cfg.Title = "Updated Title"
	a := adapterWithFakeGLab(t, cfg)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
}

func TestGLabLabelIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	cfg.Add = "bug,triage"
	cfg.Remove = "wontfix"
	a := adapterWithFakeGLab(t, cfg)
	if err := a.Label(); err != nil {
		t.Fatal(err)
	}
}

func TestGLabCloseIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	a := adapterWithFakeGLab(t, cfg)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestGLabReopenIssue(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	a := adapterWithFakeGLab(t, cfg)
	if err := a.Reopen(); err != nil {
		t.Fatal(err)
	}
}

func TestGLabMissingRepo(t *testing.T) {
	cfg := &cli.Config{Forge: "gitlab", Host: "gitlab.com", CLI: "glab", Artifact: "issue"}
	a := NewGLabAdapter(cfg, nil)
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

func TestGLabMissingID(t *testing.T) {
	cfg := testGLabConfig()
	a := adapterWithFakeGLab(t, cfg)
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

func TestGLabRepoSelector(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Host = ""
	a := NewGLabAdapter(cfg, nil)
	if sel := a.RepoSelector(); sel != "OWNER/REPO" {
		t.Errorf("RepoSelector() = %q, want OWNER/REPO", sel)
	}

	cfg.Host = "gitlab.myorg.com"
	if sel := a.RepoSelector(); sel != "gitlab.myorg.com/OWNER/REPO" {
		t.Errorf("RepoSelector() = %q, want gitlab.myorg.com/OWNER/REPO", sel)
	}
}

func TestGLabArtifactSubcommand(t *testing.T) {
	cfg := testGLabConfig()
	a := NewGLabAdapter(cfg, nil)
	if sub, err := a.ArtifactSubcommand(); err != nil || sub != "issue" {
		t.Errorf("ArtifactSubcommand() = %q, %v; want issue, nil", sub, err)
	}
	cfg.Artifact = "pull_request"
	if sub, err := a.ArtifactSubcommand(); err != nil || sub != "mr" {
		t.Errorf("ArtifactSubcommand() = %q, %v; want mr, nil", sub, err)
	}
	cfg.Artifact = "bogus"
	if _, err := a.ArtifactSubcommand(); err == nil {
		t.Error("expected error for bogus artifact")
	}
}

func TestGLabMarkerText(t *testing.T) {
	cfg := testGLabConfig()
	a := NewGLabAdapter(cfg, nil)
	m := a.MarkerText()
	if !strings.Contains(m, "<!-- rincon:") {
		t.Errorf("MarkerText() = %q, want rincon marker", m)
	}
	cfg.Marker = "custom marker"
	if m := a.MarkerText(); m != "custom marker" {
		t.Errorf("MarkerText() = %q, want custom marker", m)
	}
}

func TestGLabBodyWithMarker(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Body = "My body"
	a := NewGLabAdapter(cfg, nil)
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

func TestGLabStateTranslation(t *testing.T) {
	cfg := testGLabConfig()
	cfg.State = "closed"
	a := adapterWithFakeGLab(t, cfg)
	arr, err := a.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(arr) == 0 {
		t.Fatal("expected at least one issue")
	}
}

func TestGLabCapabilities(t *testing.T) {
	cfg := testGLabConfig()
	a := NewGLabAdapter(cfg, nil)
	c := a.Capabilities()
	if !c.Issues || !c.PullRequests {
		t.Errorf("Capabilities() = %+v, want Issues and PullRequests", c)
	}
}

func TestGLabDryRunCreate(t *testing.T) {
	cfg := testGLabConfig()
	cfg.Title = "Test"
	cfg.Body = "Body"
	a := NewGLabAdapter(cfg, nil)
	m := a.DryRunCreate()
	if m["cli"] != "glab" || m["dry_run"] != true {
		t.Errorf("DryRunCreate() = %+v", m)
	}
}

func TestGLabDryRunComment(t *testing.T) {
	cfg := testGLabConfig()
	cfg.ID = "42"
	cfg.CommentBody = "Comment"
	a := NewGLabAdapter(cfg, nil)
	m := a.DryRunComment()
	if m["cli"] != "glab" || m["dry_run"] != true {
		t.Errorf("DryRunComment() = %+v", m)
	}
}
