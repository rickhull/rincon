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

func compileFakeTea(t *testing.T) string {
	t.Helper()

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file path")
	}
	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	faketeaDir := filepath.Join(projectRoot, "internal", "rincon", "testdata", "faketea")

	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "tea")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = faketeaDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile faketea: %v\n%s", err, out)
	}

	return binPath
}

func adapterWithFakeTea(t *testing.T, cfg *cli.Config) *TeaAdapter {
	t.Helper()
	fakeTeaBin := compileFakeTea(t)
	fakeTeaDir := filepath.Dir(fakeTeaBin)
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", fakeTeaDir+":"+oldPath)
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
	cfg.ID = "42"
	a := adapterWithFakeTea(t, cfg)
	m, err := a.Read()
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Test Issue" {
		t.Errorf("title = %v, want Test Issue", m["title"])
	}
}

func TestTeaReadPullRequest(t *testing.T) {
	cfg := testTeaConfig()
	cfg.Artifact = "pull_request"
	cfg.ID = "7"
	a := adapterWithFakeTea(t, cfg)
	m, err := a.Read()
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Test PR" {
		t.Errorf("title = %v, want Test PR", m["title"])
	}
}

func TestTeaListIssues(t *testing.T) {
	cfg := testTeaConfig()
	a := adapterWithFakeTea(t, cfg)
	items, err := a.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0]["title"] != "Test Issue" {
		t.Fatalf("items = %+v", items)
	}
}

func TestTeaListPullRequests(t *testing.T) {
	cfg := testTeaConfig()
	cfg.Artifact = "pull_request"
	a := adapterWithFakeTea(t, cfg)
	items, err := a.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0]["title"] != "Test PR" {
		t.Fatalf("items = %+v", items)
	}
}

func TestTeaSelectIssue(t *testing.T) {
	cfg := testTeaConfig()
	a := adapterWithFakeTea(t, cfg)
	m, err := a.Select()
	if err != nil {
		t.Fatal(err)
	}
	if m == nil || m["title"] != "Test Issue" || m["repo"] != "OWNER/REPO" {
		t.Fatalf("selected = %+v", m)
	}
}

func TestTeaCreateIssue(t *testing.T) {
	cfg := testTeaConfig()
	cfg.Title = "New Issue"
	cfg.Body = "Body text"
	a := adapterWithFakeTea(t, cfg)
	u, err := a.Create()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(u, "gitea.com") {
		t.Fatalf("url = %q", u)
	}
}

func TestTeaCreatePullRequest(t *testing.T) {
	cfg := testTeaConfig()
	cfg.Artifact = "pull_request"
	cfg.Title = "New PR"
	cfg.Body = "PR body"
	cfg.HeadBranch = "feature"
	a := adapterWithFakeTea(t, cfg)
	u, err := a.Create()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(u, "/pulls/") {
		t.Fatalf("url = %q", u)
	}
}

func TestTeaComment(t *testing.T) {
	cfg := testTeaConfig()
	cfg.ID = "42"
	cfg.CommentBody = "A comment"
	a := adapterWithFakeTea(t, cfg)
	u, err := a.Comment()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(u, "#comment-1") {
		t.Fatalf("url = %q", u)
	}
}

func TestTeaUpdateLabelCloseReopen(t *testing.T) {
	cfg := testTeaConfig()
	cfg.ID = "42"
	cfg.Title = "Updated"
	cfg.Add = "bug"
	cfg.Remove = "wontfix"
	a := adapterWithFakeTea(t, cfg)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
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
	if m := a.VerifyAuth(); m["ok"] != true {
		t.Fatalf("VerifyAuth = %+v", m)
	}
	if m := a.VerifyRepo(); m["ok"] != true {
		t.Fatalf("VerifyRepo = %+v", m)
	}
	if m := a.VerifyLabel(); m["ok"] != true || m["exists"] != true {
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
	cfg := testTeaConfig()
	a := NewTeaAdapter(cfg, nil)
	c := a.Capabilities()
	if !c.Issues || !c.PullRequests || !c.Labels {
		t.Fatalf("Capabilities() = %+v", c)
	}
}
