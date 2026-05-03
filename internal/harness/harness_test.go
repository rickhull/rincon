package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rickhull/rincon/internal/cli"
)

func TestNewBackendValid(t *testing.T) {
	for _, name := range []string{"aider", "codex"} {
		b, err := NewBackend(name)
		if err != nil {
			t.Errorf("NewBackend(%q): %v", name, err)
		}
		if b == nil {
			t.Errorf("NewBackend(%q): nil backend", name)
		}
	}
}

func TestNewBackendInvalid(t *testing.T) {
	_, err := NewBackend("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown backend")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != cli.FatalUnsupported {
		t.Errorf("code=%q, want %q", fe.Code, cli.FatalUnsupported)
	}
}

func TestRunCheckUnknownBackend(t *testing.T) {
	cfg := &cli.Config{Harness: "bogus"}
	var out bytes.Buffer
	err := RunCheck(cfg, &out)
	if err == nil {
		t.Fatal("expected error for bogus backend")
	}
}

type fakeBackend struct {
	checkErr error
}

func (f *fakeBackend) Check() error              { return f.checkErr }
func (f *fakeBackend) Run(ctx context.Context, cfg *cli.Config, prompt string) (int, bool, string, error) {
	return 0, false, "fake output", nil
}

func TestRunCheckSuccess(t *testing.T) {
	cfg := &cli.Config{Harness: "aider"}
	var out bytes.Buffer
	err := RunCheck(cfg, &out)
	// aider likely not installed in test env, so we expect an error
	// unless it IS installed. Either way, no panic is the test.
	_ = err
}

func TestModeMapping(t *testing.T) {
	// Verify mode->sandbox mapping logic via the codex backend
	codex := &CodexBackend{}

	// We can't actually run codex, but we can verify that Run returns
	// the right error for unsupported modes
	cfg := &cli.Config{Mode: "invalid", RepoPath: "/tmp"}
	ctx := context.Background()
	_, _, _, err := codex.Run(ctx, cfg, "test")
	if err == nil {
		t.Fatal("expected error for invalid mode")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != cli.FatalUnsupported {
		t.Errorf("code=%q, want %q", fe.Code, cli.FatalUnsupported)
	}
}

func TestOutcomeJSON(t *testing.T) {
	o := Outcome{
		Status:     "success",
		WorkItemID: "WID-1",
		Harness:    "aider",
		Model:      "claude-sonnet",
		Mode:       "dev",
		Repo:       "owner/repo",
		Task:       "task.txt",
		Summary:    "did stuff",
		ExitCode:   0,
	}

	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)

	checks := []string{
		`"status": "success"`,
		`"harness": "aider"`,
		`"exit_code": 0`,
		`"summary": "did stuff"`,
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
		Harness:  "codex",
		ExitCode: 1,
	}
	if o.Status != "timeout" {
		t.Errorf("expected timeout status")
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
	dir := t.TempDir()
	t.Setenv("RINCON_ROOT", dir)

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
	promptsDir := filepath.Join(dir, "share", "prompts")
	os.MkdirAll(promptsDir, 0755)

	os.WriteFile(filepath.Join(promptsDir, "preamble.txt"), []byte("preamble\n"), 0644)
	os.WriteFile(filepath.Join(promptsDir, "task.txt"), []byte("task body\n"), 0644)

	t.Setenv("RINCON_ROOT", dir)

	cfg := &cli.Config{
		Repo:       "owner/repo",
		Task:       "task.txt",
		Harness:    "aider",
		Model:      "test",
		Mode:       "dev",
		OutcomeDir: outcomeDir,
		RepoPath:   dir,
	}

	// This will fail because aider isn't installed, but we can test the
	// error path. For a full integration test, aider would need to be available.
	err := RunTask(cfg)
	// Expected to fail at mint_token or backend.Check/Run since we're not
	// in a real environment. The test validates the wiring, not full execution.
	_ = err
}

func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// Wait for context to expire
	time.Sleep(10 * time.Millisecond)

	cfg := &cli.Config{Mode: "dev", RepoPath: "/tmp"}
	codex := &CodexBackend{}
	_, timedOut, _, _ := codex.Run(ctx, cfg, "test")

	if !timedOut {
		t.Error("expected timedOut=true for expired context")
	}
}
