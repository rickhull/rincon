//go:build integration

package rincon

import (
  "os"
  "os/exec"
  "path/filepath"
  "runtime"
  "strings"
  "sync"
  "testing"
)

var (
  rinconBuildOnce sync.Once
  rinconBuildPath string
  rinconRepoRoot  string
  rinconBuildErr  error
)

func repoRootFromCaller(t *testing.T) string {
  t.Helper()
  _, thisFile, _, ok := runtime.Caller(0)
  if !ok {
    t.Fatal("cannot determine test file path")
  }
  return filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
}

func compileRincon(t *testing.T) string {
  t.Helper()

  rinconBuildOnce.Do(func() {
    rinconRepoRoot = repoRootFromCaller(t)
    tmpDir, err := os.MkdirTemp("", "rincon-test-bin-*")
    if err != nil {
      rinconBuildErr = err
      return
    }

    rinconBuildPath = filepath.Join(tmpDir, "rincon")
    cmd := exec.Command("go", "build", "-o", rinconBuildPath, "./cmd/rincon")
    cmd.Dir = rinconRepoRoot
    if out, err := cmd.CombinedOutput(); err != nil {
      rinconBuildErr = &buildError{err: err, output: string(out)}
    }
  })

  if rinconBuildErr != nil {
    t.Fatalf("compile rincon: %v", rinconBuildErr)
  }
  return rinconBuildPath
}

type buildError struct {
  err    error
  output string
}

func (e *buildError) Error() string {
  return e.err.Error() + "\n" + e.output
}

func initClient(t *testing.T) *Client {
  t.Helper()
  c := &Client{BinPath: compileRincon(t)}
  if _, err := os.Stat(c.BinPath); err != nil {
    t.Fatalf("rincon binary not found at %s: %v", c.BinPath, err)
  }
  return c
}

// runInTempDir runs a client command from a temporary directory.
func runInTempDir(t *testing.T, c *Client, args ...string) Result {
  t.Helper()
  tmpDir := t.TempDir()
  oldWd, err := os.Getwd()
  if err != nil {
    t.Fatalf("getwd: %v", err)
  }
  if err := os.Chdir(tmpDir); err != nil {
    t.Fatalf("chdir: %v", err)
  }
  defer os.Chdir(oldWd)
  return c.Run(args...)
}

// --- Local-only tests ---

func TestNoArgsShowsUsage(t *testing.T) {
  c := initClient(t)
  r := c.Run()
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
  if !strings.Contains(r.Stdout, "usage: rincon") {
    t.Fatalf("expected usage text in stdout, got: %s", r.Stdout)
  }
}

func TestBadAction(t *testing.T) {
  c := initClient(t)
  r := c.Run("bad_action")
  if r.ExitCode != 1 {
    t.Fatalf("expected exit 1, got %d", r.ExitCode)
  }
  if !strings.Contains(r.Stderr, "FATAL_ERROR_UNSUPPORTED") {
    t.Fatalf("expected FATAL_ERROR_UNSUPPORTED, got: %s", r.Stderr)
  }
  if !strings.Contains(r.Stderr, "action=bad_action") {
    t.Fatalf("expected action=bad_action in error, got: %s", r.Stderr)
  }
}

func TestBadKey(t *testing.T) {
  c := initClient(t)
  r := c.Run("create", "forge=github", "cli=gh", "badkey=val")
  if r.ExitCode != 1 {
    t.Fatalf("expected exit 1, got %d", r.ExitCode)
  }
  if !strings.Contains(r.Stderr, "FATAL_ERROR_BAD_ARG") {
    t.Fatalf("expected FATAL_ERROR_BAD_ARG, got: %s", r.Stderr)
  }
}

func TestTokenStoresCLIValue(t *testing.T) {
  c := initClient(t)
  cfgDir := t.TempDir()
  envFile := filepath.Join(cfgDir, "rincon.config")
  if err := os.WriteFile(envFile, []byte(""), 0600); err != nil {
    t.Fatalf("seed env file: %v", err)
  }
  r := c.WithEnv("RINCON_ENV_FILE="+envFile).Run("token", "cli=glab", "value=secret-token")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
  data, err := os.ReadFile(envFile)
  if err != nil {
    t.Fatalf("read env file: %v", err)
  }
  if !strings.Contains(string(data), "GITLAB_TOKEN=secret-token") {
    t.Fatalf("expected GITLAB_TOKEN in config, got: %s", data)
  }
}

func TestAuthTokenRequiresGitHubConfig(t *testing.T) {
  c := initClient(t)
  cfgDir := t.TempDir()
  envFile := filepath.Join(cfgDir, "rincon.config")
  if err := os.WriteFile(envFile, []byte(""), 0600); err != nil {
    t.Fatalf("seed env file: %v", err)
  }
  r := c.WithEnv("RINCON_ENV_FILE=" + envFile).Run("token")
  if r.ExitCode != 1 {
    t.Fatalf("expected exit 1, got %d", r.ExitCode)
  }
  if !strings.Contains(r.Stderr, "usage:") {
    t.Fatalf("expected usage error, got: %s", r.Stderr)
  }
}

func TestTools(t *testing.T) {
  c := initClient(t)
  r := c.Run("tools")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
  if !strings.Contains(r.Stdout, "gh:") {
    t.Fatalf("expected 'gh:' in output, got: %s", r.Stdout)
  }
}

func TestDiagnostics(t *testing.T) {
  c := initClient(t)
  r := c.Run("diagnostics")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
  if !strings.Contains(r.Stdout, "[paths]") {
    t.Fatalf("expected [paths] section, got: %s", r.Stdout)
  }
  if !strings.Contains(r.Stdout, "[tools]") {
    t.Fatalf("expected [tools] section, got: %s", r.Stdout)
  }
}

func TestForgeCommand(t *testing.T) {
  c := initClient(t)
  r := c.Run("forge", "forge=github")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
  if !strings.Contains(r.Stdout, "github.cli=gh") {
    t.Fatalf("expected github.cli=gh, got: %s", r.Stdout)
  }
}

// --- Dry-run tests ---

func TestDryRunCreateIssue(t *testing.T) {
  c := initClient(t)
  m, err := c.RunJSON("create", "forge=github", "artifact=issue",
    "dry_run=1", "repo=OWNER/REPO", "title=Test", "body=Body text")
  if err != nil {
    t.Fatal(err)
  }
  if m["dry_run"] != true {
    t.Fatalf("expected dry_run=true, got %v", m["dry_run"])
  }
  if m["artifact"] != "issue" {
    t.Fatalf("expected artifact=issue, got %v", m["artifact"])
  }
  if m["title"] != "Test" {
    t.Fatalf("expected title=Test, got %v", m["title"])
  }
  if m["repo"] != "OWNER/REPO" {
    t.Fatalf("expected repo=OWNER/REPO, got %v", m["repo"])
  }
  if m["host"] != "github.com" {
    t.Fatalf("expected host=github.com from forge defaults, got %v", m["host"])
  }
  if m["cli"] != "gh" {
    t.Fatalf("expected cli=gh from forge defaults, got %v", m["cli"])
  }
}

func TestDryRunCreateIssueResolvesForgeFromHost(t *testing.T) {
  c := initClient(t)
  m, err := c.RunJSON("create", "host=github.com", "artifact=issue",
    "dry_run=1", "repo=OWNER/REPO", "title=Test", "body=Body text")
  if err != nil {
    t.Fatal(err)
  }
  if m["forge"] != "github" {
    t.Fatalf("expected forge=github from host defaults, got %v", m["forge"])
  }
  if m["cli"] != "gh" {
    t.Fatalf("expected cli=gh from host defaults, got %v", m["cli"])
  }
}

func TestDryRunCreatePR(t *testing.T) {
  c := initClient(t)
  m, err := c.RunJSON("create", "forge=github", "cli=gh",
    "artifact=pull_request", "dry_run=1", "repo=OWNER/REPO",
    "title=PR Title", "body=PR Body", "head_branch=feature")
  if err != nil {
    t.Fatal(err)
  }
  if m["artifact"] != "pull_request" {
    t.Fatalf("expected artifact=pull_request, got %v", m["artifact"])
  }
  if m["head_branch"] != "feature" {
    t.Fatalf("expected head_branch=feature, got %v", m["head_branch"])
  }
}

func TestDryRunComment(t *testing.T) {
  c := initClient(t)
  m, err := c.RunJSON("comment", "forge=github", "cli=gh",
    "artifact=issue", "dry_run=1", "repo=OWNER/REPO",
    "id=42", "comment_body=Comment text")
  if err != nil {
    t.Fatal(err)
  }
  if m["action"] != "comment" {
    t.Fatalf("expected action=comment, got %v", m["action"])
  }
  if m["id"] != "42" {
    t.Fatalf("expected id=42, got %v", m["id"])
  }
}

func TestDryRunCreateIssueHasMarker(t *testing.T) {
  c := initClient(t)
  m, err := c.RunJSON("create", "forge=github", "cli=gh", "artifact=issue",
    "dry_run=1", "repo=OWNER/REPO", "title=T", "body=B")
  if err != nil {
    t.Fatal(err)
  }
  body, ok := m["body"].(string)
  if !ok {
    t.Fatalf("expected body to be string, got %T", m["body"])
  }
  if !strings.Contains(body, "<!-- rincon:") {
    t.Fatalf("expected rincon marker in body, got: %s", body)
  }
}

// --- Mock-based adapter tests ---

func TestReadIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  m, err := c.RunJSON("read", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO", "id=42")
  if err != nil {
    t.Fatal(err)
  }
  if m["title"] != "Test Issue" {
    t.Fatalf("expected title=Test Issue, got %v", m["title"])
  }
  if m["state"] != "OPEN" {
    t.Fatalf("expected state=OPEN, got %v", m["state"])
  }
}

func TestReadPR(t *testing.T) {
  c := clientWithFakeGH(t)
  m, err := c.RunJSON("read", "forge=github", "cli=gh",
    "artifact=pull_request", "repo=OWNER/REPO", "id=7")
  if err != nil {
    t.Fatal(err)
  }
  if m["title"] != "Test PR" {
    t.Fatalf("expected title=Test PR, got %v", m["title"])
  }
}

func TestListIssues(t *testing.T) {
  c := clientWithFakeGH(t)
  arr, err := c.RunJSONArray("list", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO")
  if err != nil {
    t.Fatal(err)
  }
  if len(arr) == 0 {
    t.Fatal("expected at least one issue")
  }
  if arr[0]["title"] != "Test Issue" {
    t.Fatalf("expected title=Test Issue, got %v", arr[0]["title"])
  }
}

func TestSelectReturnsIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  m, err := c.RunJSON("select", "forge=github", "cli=gh",
    "repo=OWNER/REPO", "artifact=issue", "label=rincon")
  if err != nil {
    t.Fatal(err)
  }
  if m["title"] != "Test Issue" {
    t.Fatalf("expected title=Test Issue, got %v", m["title"])
  }
  if m["repo"] != "OWNER/REPO" {
    t.Fatalf("expected repo=OWNER/REPO, got %v", m["repo"])
  }
}

func TestCreateIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  r := c.Run("create", "forge=github", "cli=gh", "artifact=issue",
    "repo=OWNER/REPO", "title=New Issue", "body=Body")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
  if !strings.Contains(r.Stdout, "https://github.com/") {
    t.Fatalf("expected URL in output, got: %s", r.Stdout)
  }
}

func TestCloseIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  r := c.Run("close", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO", "id=42")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
}

func TestReopenIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  r := c.Run("reopen", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO", "id=42")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
}

func TestLabelIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  r := c.Run("label", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO", "id=42",
    "add=bug,triage", "remove=wontfix")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
}

func TestUpdateIssue(t *testing.T) {
  c := clientWithFakeGH(t)
  r := c.Run("update", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO", "id=42",
    "title=Updated Title")
  if r.ExitCode != 0 {
    t.Fatalf("expected exit 0, got %d: %s", r.ExitCode, r.Stderr)
  }
}

// --- Missing required params ---

func TestCreateMissingRepo(t *testing.T) {
  c := initClient(t)
  // Run from temp dir to avoid loading .rincon.toml config file.
  r := runInTempDir(t, c, "create", "forge=github", "cli=gh", "artifact=issue",
    "title=T", "body=B")
  if r.ExitCode != 1 {
    t.Fatalf("expected exit 1, got %d", r.ExitCode)
  }
  if !strings.Contains(r.Stderr, "repo") {
    t.Fatalf("expected 'repo' in error, got: %s", r.Stderr)
  }
}

func TestReadMissingID(t *testing.T) {
  c := clientWithFakeGH(t)
  r := c.Run("read", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO")
  if r.ExitCode != 1 {
    t.Fatalf("expected exit 1, got %d", r.ExitCode)
  }
  if !strings.Contains(r.Stderr, "id") {
    t.Fatalf("expected 'id' in error, got: %s", r.Stderr)
  }
}

// --- Error path tests ---

func TestRunJSONArrayGetsObject(t *testing.T) {
  c := clientWithFakeGH(t)
  _, err := c.RunJSONArray("read", "forge=github", "cli=gh",
    "artifact=issue", "repo=OWNER/REPO", "id=42")
  if err == nil {
    t.Fatal("expected error when RunJSONArray gets a JSON object")
  }
  if !strings.Contains(err.Error(), "json parse") {
    t.Fatalf("expected json parse error, got: %v", err)
  }
}

// --- Harness check ---

func TestHarnessCheckNoBackend(t *testing.T) {
  c := initClient(t)
  r := c.Run("run", "check")
  // exit code 0 = backend found; non-zero = not found; either is fine
  if r.ExitCode != 0 && !strings.Contains(r.Stderr, "not ready") && !strings.Contains(r.Stderr, "FATAL_ERROR") {
    t.Fatalf("unexpected error: %s", r.Stderr)
  }
}
