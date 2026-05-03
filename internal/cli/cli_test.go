package cli

import (
  "strings"
  "testing"
)

func TestDefaultConfig(t *testing.T) {
  cfg := DefaultConfig()
  if cfg.Artifact != ArtifactPullRequest {
    t.Errorf("Artifact = %q, want pull_request", cfg.Artifact)
  }
  if cfg.BaseBranch != "main" {
    t.Errorf("BaseBranch = %q, want main", cfg.BaseBranch)
  }
  if cfg.State != StateOpen {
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
  if cfg.Model != "" {
    t.Errorf("Model = %q, want empty (token resolver supplies default)", cfg.Model)
  }
  if cfg.Mode != ModeDev {
    t.Errorf("Mode = %q, want dev", cfg.Mode)
  }
  if cfg.Timeout != 900 {
    t.Errorf("Timeout = %d, want 900", cfg.Timeout)
  }
  if cfg.OutcomeDir != ".rincon/outcomes" {
    t.Errorf("OutcomeDir = %q, want .rincon/outcomes", cfg.OutcomeDir)
  }
  if cfg.ReachabilityLevel != "network" {
    t.Errorf("ReachabilityLevel = %q, want network", cfg.ReachabilityLevel)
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
    "task=mytask", "model=gpt4", "mode=run",
    "timeout=300", "level=auth", "work_item_id=W1", "repo_path=/tmp/r",
    "outcome_dir=/tmp/out", "selector=oldest-labeled",
  }
  action, cfg, err := ParseArgs(args)
  if err != nil {
    t.Fatal(err)
  }
  if action != "list" {
    t.Errorf("action = %q, want list", action)
  }

  checks := []struct{ got, want string }{
    {cfg.Forge.String(), "github"},
    {cfg.Host, "github.com"},
    {cfg.CLI.String(), "gh"},
    {cfg.Artifact.String(), "issue"},
    {cfg.Repo, "OWNER/REPO"},
    {cfg.Title, "Title"},
    {cfg.Body, "Body"},
    {cfg.CommentBody, "Comment"},
    {cfg.BaseBranch, "develop"},
    {cfg.HeadBranch, "feature"},
    {cfg.State.String(), "closed"},
    {cfg.ID, "42"},
    {cfg.Label, "bug"},
    {cfg.Marker, "m1"},
    {cfg.Add, "a1"},
    {cfg.Remove, "r1"},
    {cfg.Task, "mytask"},
    {cfg.Model, "gpt4"},
    {cfg.Mode.String(), "run"},
    {cfg.ReachabilityLevel, "auth"},
    {cfg.WorkItemID, "W1"},
    {cfg.RepoPath, "/tmp/r"},
    {cfg.OutcomeDir, "/tmp/out"},
    {cfg.QueueSelector, "oldest-labeled"},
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

func TestParseArgsBadNumbers(t *testing.T) {
  cases := []string{"limit=abc", "dry_run=abc", "timeout=abc"}
  for _, arg := range cases {
    _, _, err := ParseArgs([]string{"create", arg})
    if err == nil {
      t.Fatalf("expected error for %s", arg)
    }
    fe, ok := err.(*FatalError)
    if !ok {
      t.Fatalf("expected FatalError for %s, got %T", arg, err)
    }
    if fe.Code != FatalBadArg {
      t.Fatalf("code = %q, want %q for %s", fe.Code, FatalBadArg, arg)
    }
  }
}

func TestParseArgsBadEnums(t *testing.T) {
  cases := []string{"artifact=bogus", "state=bogus", "mode=bogus"}
  for _, arg := range cases {
    _, _, err := ParseArgs([]string{"create", arg})
    if err == nil {
      t.Fatalf("expected error for %s", arg)
    }
    fe, ok := err.(*FatalError)
    if !ok {
      t.Fatalf("expected FatalError for %s, got %T", arg, err)
    }
    if fe.Code != FatalUnsupported {
      t.Fatalf("code = %q, want %q for %s", fe.Code, FatalUnsupported, arg)
    }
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

func TestParseArgsDoAction(t *testing.T) {
  action, cfg, err := ParseArgs([]string{
    "do", "name=review_file", "file=internal/adapter/gh.go",
    "diff_base=main", "diff_head=HEAD", "harness=llm",
  })
  if err != nil {
    t.Fatal(err)
  }
  if action != "do" {
    t.Errorf("action=%q, want do", action)
  }
  if cfg.Capability != "review_file" {
    t.Errorf("Capability=%q, want review_file", cfg.Capability)
  }
  if cfg.File != "internal/adapter/gh.go" {
    t.Errorf("File=%q", cfg.File)
  }
  if cfg.DiffBase != "main" || cfg.DiffHead != "HEAD" {
    t.Errorf("DiffBase=%q DiffHead=%q", cfg.DiffBase, cfg.DiffHead)
  }
  if cfg.Harness != "llm" {
    t.Errorf("Harness=%q, want llm", cfg.Harness)
  }
}

func TestParseArgsDoFiles(t *testing.T) {
  _, cfg, err := ParseArgs([]string{"do", "name=doc_vs_code", "files=a.md,b.go"})
  if err != nil {
    t.Fatal(err)
  }
  if cfg.Files != "a.md,b.go" {
    t.Errorf("Files=%q", cfg.Files)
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
    "verify_label", "verify_all", "reachability",
    "run",
    "run check",
    "do",
    "tick",
  }
  for _, a := range actions {
    if !strings.Contains(u, a) {
      t.Errorf("usage missing action %q", a)
    }
  }
}
