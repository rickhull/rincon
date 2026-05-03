package cli

import (
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Artifact != "pull_request" {
		t.Errorf("Artifact = %q, want pull_request", cfg.Artifact)
	}
	if cfg.BaseBranch != "main" {
		t.Errorf("BaseBranch = %q, want main", cfg.BaseBranch)
	}
	if cfg.State != "open" {
		t.Errorf("State = %q, want open", cfg.State)
	}
	if cfg.Limit != 20 {
		t.Errorf("Limit = %d, want 20", cfg.Limit)
	}
	if cfg.DryRun != 0 {
		t.Errorf("DryRun = %d, want 0", cfg.DryRun)
	}
	if cfg.Label != "rincon" {
		t.Errorf("Label = %q, want rincon", cfg.Label)
	}
	if cfg.Task != "task_cwd_list.txt" {
		t.Errorf("Task = %q, want task_cwd_list.txt", cfg.Task)
	}
	if cfg.Model != "claude-sonnet" {
		t.Errorf("Model = %q, want claude-sonnet", cfg.Model)
	}
	if cfg.Mode != "dev" {
		t.Errorf("Mode = %q, want dev", cfg.Mode)
	}
	if cfg.Harness != "aider" {
		t.Errorf("Harness = %q, want aider", cfg.Harness)
	}
	if cfg.Timeout != 900 {
		t.Errorf("Timeout = %d, want 900", cfg.Timeout)
	}
	if cfg.OutcomeDir != ".rincon/outcomes" {
		t.Errorf("OutcomeDir = %q, want .rincon/outcomes", cfg.OutcomeDir)
	}
}

func TestParseArgsBasic(t *testing.T) {
	action, cfg, err := ParseArgs([]string{"create", "forge=github", "repo=X/Y"})
	if err != nil {
		t.Fatal(err)
	}
	if action != "create" {
		t.Errorf("action = %q, want create", action)
	}
	if cfg.Forge != "github" {
		t.Errorf("Forge = %q, want github", cfg.Forge)
	}
	if cfg.Repo != "X/Y" {
		t.Errorf("Repo = %q, want X/Y", cfg.Repo)
	}
}

func TestParseArgsAllKeys(t *testing.T) {
	args := []string{
		"list", "forge=github", "host=github.com", "cli=gh",
		"artifact=issue", "repo=OWNER/REPO", "title=Title", "body=Body",
		"comment_body=Comment", "base_branch=develop", "head_branch=feature",
		"state=closed", "limit=10", "id=42", "dry_run=1", "label=bug",
		"marker=m1", "add=a1", "remove=r1",
		"task=mytask", "model=gpt4", "mode=run", "harness=claude",
		"timeout=300", "work_item_id=W1", "repo_path=/tmp/r",
		"outcome_dir=/tmp/out",
	}
	action, cfg, err := ParseArgs(args)
	if err != nil {
		t.Fatal(err)
	}
	if action != "list" {
		t.Errorf("action = %q, want list", action)
	}

	checks := []struct{ got, want string }{
		{cfg.Forge, "github"},
		{cfg.Host, "github.com"},
		{cfg.CLI, "gh"},
		{cfg.Artifact, "issue"},
		{cfg.Repo, "OWNER/REPO"},
		{cfg.Title, "Title"},
		{cfg.Body, "Body"},
		{cfg.CommentBody, "Comment"},
		{cfg.BaseBranch, "develop"},
		{cfg.HeadBranch, "feature"},
		{cfg.State, "closed"},
		{cfg.ID, "42"},
		{cfg.Label, "bug"},
		{cfg.Marker, "m1"},
		{cfg.Add, "a1"},
		{cfg.Remove, "r1"},
		{cfg.Task, "mytask"},
		{cfg.Model, "gpt4"},
		{cfg.Mode, "run"},
		{cfg.Harness, "claude"},
		{cfg.WorkItemID, "W1"},
		{cfg.RepoPath, "/tmp/r"},
		{cfg.OutcomeDir, "/tmp/out"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	if cfg.Limit != 10 {
		t.Errorf("Limit = %d, want 10", cfg.Limit)
	}
	if cfg.DryRun != 1 {
		t.Errorf("DryRun = %d, want 1", cfg.DryRun)
	}
	if cfg.Timeout != 300 {
		t.Errorf("Timeout = %d, want 300", cfg.Timeout)
	}
}

func TestParseArgsBadKey(t *testing.T) {
	_, _, err := ParseArgs([]string{"create", "badkey=val"})
	if err == nil {
		t.Fatal("expected error for bad key")
	}
	fe, ok := err.(*FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != FatalBadArg {
		t.Errorf("code = %q, want %q", fe.Code, FatalBadArg)
	}
	if !strings.Contains(fe.Message, "badkey") {
		t.Errorf("message should mention badkey: %s", fe.Message)
	}
}

func TestParseArgsNonKeyValueBreaks(t *testing.T) {
	// Non-key=value token stops parsing, matching shell 'break' behavior
	action, cfg, err := ParseArgs([]string{"create", "forge=github", "plainarg", "repo=X/Y"})
	if err != nil {
		t.Fatal(err)
	}
	if action != "create" {
		t.Errorf("action = %q, want create", action)
	}
	if cfg.Forge != "github" {
		t.Errorf("Forge = %q, want github", cfg.Forge)
	}
	// repo=X/Y should NOT be set because plainarg stopped parsing
	if cfg.Repo != "" {
		t.Errorf("Repo = %q, want empty (past break)", cfg.Repo)
	}
}

func TestParseArgsNoArgs(t *testing.T) {
	action, _, err := ParseArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if action != "" {
		t.Errorf("action = %q, want empty", action)
	}
}

func TestUsageContainsActions(t *testing.T) {
	u := Usage()
	actions := []string{
		"tools", "diagnostics", "start_over", "setup_wizard",
		"ensure_setup", "mint_token", "verify", "shell",
		"list_repos", "list", "create", "comment", "read",
		"update", "label", "close", "reopen", "select",
		"verify_auth", "verify_git", "verify_repo",
		"verify_label", "verify_all",
		"run",
		"run check",
	}
	for _, a := range actions {
		if !strings.Contains(u, a) {
			t.Errorf("usage missing action %q", a)
		}
	}
}
