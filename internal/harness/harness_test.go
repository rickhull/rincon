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
		Status:     "success",
		WorkItemID: "WID-1",
		Command:    "codex",
		Model:      "claude-sonnet",
		Repo:       "owner/repo",
		Task:       "task.txt",
		Summary:    "did stuff",
		ExitCode:   0,
		TimedOut:   false,
		GitStatus:  []string{"M file.go"},
	}

	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)

	checks := []string{
		`"status": "success"`,
		`"command": "codex"`,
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
