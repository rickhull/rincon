package harness

import (
  "encoding/json"
  "os"
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
)

func TestSubstitute(t *testing.T) {
  vars := map[string]string{
    "prompt_file": "/tmp/task-123.txt",
    "repo_path":   "/home/user/repo",
  }
  got := substitute("{prompt_file}", vars)
  if got != "/tmp/task-123.txt" {
    t.Errorf("substitute({prompt_file}) = %q, want %q", got, "/tmp/task-123.txt")
  }
  got = substitute("--message-file={prompt_file}", vars)
  if got != "--message-file=/tmp/task-123.txt" {
    t.Errorf("substitute(--message-file={prompt_file}) = %q", got)
  }
  got = substitute("{repo_path}/src", vars)
  if got != "/home/user/repo/src" {
    t.Errorf("substitute({repo_path}/src) = %q", got)
  }
  got = substitute("no substitution", vars)
  if got != "no substitution" {
    t.Errorf("substitute(no substitution) = %q", got)
  }
}

func TestRunCheckNoHarness(t *testing.T) {
  dir := t.TempDir()
  // No .rincon.toml in dir → ResolveHarness("missing", dir) falls back to
  // the embedded defaults, which has 6 entries; "missing" is not one.
  cfg := &cli.Config{RepoPath: dir, Harness: "missing"}
  var out strings.Builder
  err := RunCheck(cfg, &out)
  if err == nil {
    t.Fatal("expected error when harness name not found in catalog")
  }
}

func TestRunCheckCommandFound(t *testing.T) {
  dir := t.TempDir()
  rc := &config.RinconConfig{
    Harness: map[string]*config.HarnessConfig{
      "test": {Command: "true", Args: []string{}},
    },
  }
  tomlPath := filepath.Join(dir, ".rincon.toml")
  if err := config.Write(tomlPath, rc); err != nil {
    t.Fatal(err)
  }

  cfg := &cli.Config{RepoPath: dir, Harness: "test"}
  var out strings.Builder
  err := RunCheck(cfg, &out)
  if err != nil {
    t.Fatalf("RunCheck with command=true: %v", err)
  }
  if !strings.Contains(out.String(), "true: ready") {
    t.Errorf("output = %q, want 'true: ready'", out.String())
  }
}

func TestRunCheckCommandNotFound(t *testing.T) {
  dir := t.TempDir()
  rc := &config.RinconConfig{
    Harness: map[string]*config.HarnessConfig{
      "test": {Command: "nonexistent_binary_12345", Args: []string{}},
    },
  }
  tomlPath := filepath.Join(dir, ".rincon.toml")
  if err := config.Write(tomlPath, rc); err != nil {
    t.Fatal(err)
  }

  cfg := &cli.Config{RepoPath: dir, Harness: "test"}
  var out strings.Builder
  err := RunCheck(cfg, &out)
  if err == nil {
    t.Fatal("expected error for missing binary")
  }
}

func TestOutcomeJSON(t *testing.T) {
  o := Outcome{
    Status:          "success",
    WorkItemID:      "WID-1",
    Harness:         "codex",
    Command:         "codex",
    Model:           "claude-sonnet",
    Repo:            "owner/repo",
    Task:            "task.txt",
    Output:          "issue",
    InputKind:       "file",
    InputRef:        "README.md",
    InputHash:       "sha256:abc",
    ArtifactID:      "123",
    ArtifactURL:     "https://example.test/issues/123",
    Summary:         "did stuff",
    DurationSeconds: 1.5,
    StdoutBytes:     9,
    ExitCode:        0,
    TimedOut:        false,
    GitStatus:       []string{"M file.go"},
  }

  data, err := json.MarshalIndent(o, "", "  ")
  if err != nil {
    t.Fatal(err)
  }
  content := string(data)

  checks := []string{
    `"status": "success"`,
    `"harness": "codex"`,
    `"command": "codex"`,
    `"output": "issue"`,
    `"input_kind": "file"`,
    `"input_ref": "README.md"`,
    `"input_hash": "sha256:abc"`,
    `"artifact_id": "123"`,
    `"artifact_url": "https://example.test/issues/123"`,
    `"duration_seconds": 1.5`,
    `"stdout_bytes": 9`,
    `"exit_code": 0`,
    `"summary": "did stuff"`,
    `"timed_out": false`,
    `"M file.go"`,
  }
  for _, want := range checks {
    if !strings.Contains(content, want) {
      t.Errorf("outcome JSON missing %q in:\n%s", want, content)
    }
  }
}

func TestOutcomeTimeout(t *testing.T) {
  o := Outcome{
    Status:   "timeout",
    Command:  "codex",
    ExitCode: 1,
    TimedOut: true,
  }
  if o.Status != "timeout" {
    t.Errorf("expected timeout status")
  }
  if !o.TimedOut {
    t.Errorf("expected TimedOut=true")
  }
}

func TestRunTaskMissingRepo(t *testing.T) {
  cfg := &cli.Config{Repo: ""}
  err := RunTask(cfg)
  if err == nil {
    t.Fatal("expected error for missing repo")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok {
    t.Fatalf("expected FatalError, got %T", err)
  }
  if fe.Code != cli.FatalMissing {
    t.Errorf("code=%q, want %q", fe.Code, cli.FatalMissing)
  }
}

func TestRunTaskMissingPromptFile(t *testing.T) {
  cfg := &cli.Config{Repo: "owner/repo", Task: "nonexistent.txt"}
  err := RunTask(cfg)
  if err == nil {
    t.Fatal("expected error for missing task file")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok {
    t.Fatalf("expected FatalError, got %T", err)
  }
  if fe.Code != cli.FatalNotFound {
    t.Errorf("code=%q, want %q", fe.Code, cli.FatalNotFound)
  }
}

func TestRunTaskOutcomeFile(t *testing.T) {
  dir := t.TempDir()
  outcomeDir := filepath.Join(dir, "outcomes")

  // Write a .rincon.toml with "true" as the harness command
  rc := &config.RinconConfig{
    Harness: map[string]*config.HarnessConfig{
      "test": {Command: "true", Args: []string{}},
    },
  }
  tomlPath := filepath.Join(dir, ".rincon.toml")
  if err := config.Write(tomlPath, rc); err != nil {
    t.Fatal(err)
  }

  cfg := &cli.Config{
    Repo:       "owner/repo",
    Task:       "task_cwd_list.txt",
    Harness:    "test",
    Model:      "test",
    OutcomeDir: outcomeDir,
    RepoPath:   dir,
  }

  err := RunTask(cfg)
  if err != nil {
    t.Fatalf("RunTask: %v", err)
  }

  // Verify outcome file was written
  entries, err := os.ReadDir(outcomeDir)
  if err != nil {
    t.Fatal(err)
  }
  if len(entries) != 1 {
    t.Fatalf("expected 1 outcome file, got %d", len(entries))
  }
  if !strings.HasPrefix(entries[0].Name(), "outcome-") {
    t.Errorf("outcome file = %q, want outcome-*", entries[0].Name())
  }
}

func TestClassifyFailure(t *testing.T) {
  tests := []struct {
    name     string
    stderr   string
    exitCode int
    want     FailureClass
  }{
    {"capacity rate limit", "Error: rate limit exceeded", 1, FailureCapacity},
    {"capacity litellm stdout", "litellm.RateLimitError: GroqException rate_limit_exceeded", 0, FailureCapacity},
    {"capacity dns stdout", "Temporary failure in name resolution", 0, FailureCapacity},
    {"capacity 429", "HTTP 429 Too Many Requests", 1, FailureCapacity},
    {"capacity too many requests", "too many requests, please retry", 1, FailureCapacity},
    {"capacity overloaded", "server is overloaded", 1, FailureCapacity},
    {"quota daily limit", "daily limit exceeded for this API", 1, FailureQuota},
    {"quota monthly", "monthly limit reached", 1, FailureQuota},
    {"quota billing", "billing hard limit has been exceeded", 1, FailureQuota},
    {"invocation generic", "something went wrong", 1, FailureInvocation},
    {"none success", "", 0, FailureNone},
  }
  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got := classifyFailure(tt.stderr, tt.exitCode)
      if got != tt.want {
        t.Errorf("classifyFailure(%q, %d) = %q, want %q", tt.stderr, tt.exitCode, got, tt.want)
      }
    })
  }
}

func TestExecHarnessClassifiesStdoutProviderError(t *testing.T) {
  dir := t.TempDir()
  script := filepath.Join(dir, "fake-harness")
  body := "#!/bin/sh\nprintf '%s\\n' 'partial answer'\nprintf '%s\\n' 'litellm.RateLimitError: rate_limit_exceeded'\nexit 0\n"
  if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
    t.Fatal(err)
  }
  hc := &config.HarnessConfig{Command: script, Args: []string{}}
  res, err := execHarness(hc, "prompt", dir, nil, 10)
  if err != nil {
    t.Fatal(err)
  }
  if res.Status != OutcomeRetryableFailure {
    t.Fatalf("status=%q, want %q", res.Status, OutcomeRetryableFailure)
  }
  if res.FailureClass != FailureCapacity {
    t.Fatalf("failure_class=%q, want %q", res.FailureClass, FailureCapacity)
  }
  if res.ExitCode != 0 {
    t.Fatalf("exit_code=%d, want 0", res.ExitCode)
  }
}
