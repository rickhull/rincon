package adapter

import (
	"os"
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
	fakeGHBbin := compileFakeGH(t)
	fakeGHDir := filepath.Dir(fakeGHBbin)
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", fakeGHDir+":"+oldPath)
	return NewGHAdapter(verifyConfig(), nil)
}

func TestVerifyAuth(t *testing.T) {
	a := verifyAdapterWithFakeGH(t)
	m := a.VerifyAuth()
	if m["ok"] != true {
		t.Errorf("ok = %v, want true", m["ok"])
	}
	if m["host"] != "github.com" {
		t.Errorf("host = %v, want github.com", m["host"])
	}
}

func TestVerifyGit(t *testing.T) {
	cfg := verifyConfig()
	a := NewGHAdapter(cfg, nil)
	m := a.VerifyGit()
	found, ok := m["found"].(bool)
	if !ok || !found {
		t.Skip("git not found, skipping")
	}
}

func TestVerifyRepo(t *testing.T) {
	a := verifyAdapterWithFakeGH(t)
	m := a.VerifyRepo()
	if m["repo_present"] != true {
		t.Errorf("repo_present = %v, want true", m["repo_present"])
	}
	if m["ok"] != true {
		t.Errorf("ok = %v, want true: %v", m["ok"], m)
	}
}

func TestVerifyRepoNoRepo(t *testing.T) {
	cfg := verifyConfig()
	cfg.Repo = ""
	a := NewGHAdapter(cfg, nil)
	m := a.VerifyRepo()
	if m["repo_present"] != false {
		t.Errorf("repo_present = %v, want false", m["repo_present"])
	}
}

func TestVerifyLabel(t *testing.T) {
	a := verifyAdapterWithFakeGH(t)
	m := a.VerifyLabel()
	if m["repo_present"] != true {
		t.Errorf("repo_present = %v, want true", m["repo_present"])
	}
	if m["ok"] != true {
		t.Errorf("ok = %v, want true: %v", m["ok"], m)
	}
	if m["exists"] != true {
		t.Errorf("exists = %v, want true (fakegh has rincon label)", m["exists"])
	}
}

func TestVerifyLabelNoRepo(t *testing.T) {
	cfg := verifyConfig()
	cfg.Repo = ""
	a := NewGHAdapter(cfg, nil)
	m := a.VerifyLabel()
	if m["repo_present"] != false {
		t.Errorf("want repo_present=false")
	}
}

func TestVerifyAll(t *testing.T) {
	a := verifyAdapterWithFakeGH(t)
	m := a.VerifyAll()
	for _, key := range []string{"base", "tools", "auth", "git", "repo", "label"} {
		if _, ok := m[key]; !ok {
			t.Errorf("VerifyAll missing key: %s", key)
		}
	}
}

func TestStatusBase(t *testing.T) {
	a := NewGHAdapter(verifyConfig(), nil)
	m := a.StatusBase()
	if m["forge"] != "github" {
		t.Errorf("forge = %v, want github", m["forge"])
	}
	if m["repo_present"] != true {
		t.Errorf("repo_present = %v, want true", m["repo_present"])
	}
}

func TestStatusTools(t *testing.T) {
	a := NewGHAdapter(verifyConfig(), nil)
	m := a.StatusTools()
	ghInfo, ok := m["gh"].(map[string]any)
	if !ok {
		t.Fatal("gh entry missing or wrong type")
	}
	if ghInfo["found"] == false {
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
