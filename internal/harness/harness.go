package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/auth"
)

// Backend is the interface for agent harness backends.
type Backend interface {
	Check() error
	Run(ctx context.Context, cfg *cli.Config, fullPrompt string) (exitCode int, timedOut bool, output string, err error)
}

// NewBackend returns the appropriate backend for the given harness name.
func NewBackend(name string) (Backend, error) {
	switch name {
	case "aider":
		return &AiderBackend{}, nil
	case "codex":
		return &CodexBackend{}, nil
	default:
		return nil, &cli.FatalError{Code: cli.FatalUnsupported, Message: "harness=" + name}
	}
}

// RunCheck probes the harness backend for readiness.
func RunCheck(cfg *cli.Config, out io.Writer) error {
	backend, err := NewBackend(cfg.Harness)
	if err != nil {
		return err
	}
	if err := backend.Check(); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: ready\n", cfg.Harness)
	return nil
}

// Outcome represents the JSON outcome written after a task run.
type Outcome struct {
	Status     string `json:"status"`
	WorkItemID string `json:"work_item_id"`
	Harness    string `json:"harness"`
	Model      string `json:"model"`
	Mode       string `json:"mode"`
	Repo       string `json:"repo"`
	Task       string `json:"task"`
	Summary    string `json:"summary"`
	ExitCode   int    `json:"exit_code"`
}

// RunTask reads prompts, mints a token, runs the backend, and writes outcome JSON.
func RunTask(cfg *cli.Config) error {
	if cfg.Repo == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "repo=OWNER/REPO"}
	}

	root := os.Getenv("RINCON_ROOT")
	promptsDir := filepath.Join(root, "share", "prompts")

	taskFile := filepath.Join(promptsDir, cfg.Task)
	taskData, err := os.ReadFile(taskFile)
	if err != nil {
		return &cli.FatalError{Code: cli.FatalNotFound, Message: fmt.Sprintf("task=%s", taskFile)}
	}

	preambleFile := filepath.Join(promptsDir, "preamble.txt")
	preambleData, err := os.ReadFile(preambleFile)
	if err != nil {
		return &cli.FatalError{Code: cli.FatalNotFound, Message: fmt.Sprintf("preamble=%s", preambleFile)}
	}
	fullPrompt := string(preambleData) + string(taskData)

	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}
	if _, err := os.Stat(repoPath); err != nil {
		return &cli.FatalError{Code: cli.FatalNotFound, Message: fmt.Sprintf("repo_path=%s", repoPath)}
	}

	token, err := auth.MintToken(cfg.Repo)
	if err != nil {
		return &cli.FatalError{Code: cli.FatalBadResponse, Message: fmt.Sprintf("mint_token failed for repo=%s", cfg.Repo)}
	}
	os.Setenv("GH_TOKEN", token)

	backend, err := NewBackend(cfg.Harness)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Second)
	defer cancel()

	exitCode, timedOut, output, err := backend.Run(ctx, cfg, fullPrompt)
	if err != nil && ctx.Err() == context.DeadlineExceeded {
		timedOut = true
		exitCode = 1
	}

	var status string
	switch {
	case timedOut:
		status = "timeout"
	case exitCode == 0:
		status = "success"
	default:
		status = "retryable_failure"
	}

	outcome := Outcome{
		Status:     status,
		WorkItemID: cfg.WorkItemID,
		Harness:    cfg.Harness,
		Model:      cfg.Model,
		Mode:       cfg.Mode,
		Repo:       cfg.Repo,
		Task:       cfg.Task,
		Summary:    output,
		ExitCode:   exitCode,
	}

	outcomeDir := cfg.OutcomeDir
	if outcomeDir == "" {
		outcomeDir = ".rincon/outcomes"
	}
	if err := os.MkdirAll(outcomeDir, 0755); err != nil {
		return err
	}

	timestamp := time.Now().Format("20060102-150405")
	outcomePath := filepath.Join(outcomeDir, fmt.Sprintf("outcome-%s.json", timestamp))
	outcomeData, _ := json.MarshalIndent(outcome, "", "  ")
	return os.WriteFile(outcomePath, outcomeData, 0644)
}
