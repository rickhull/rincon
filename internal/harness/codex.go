package harness

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/rickhull/rincon/internal/cli"
)

// CodexBackend implements Backend for the codex agent.
type CodexBackend struct{}

func (b *CodexBackend) Check() error {
	if _, err := exec.LookPath("codex"); err != nil {
		return &cli.FatalError{Code: cli.FatalUnavailable, Message: "codex not found on PATH"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "codex", "exec", "respond with: ok",
		"-s", "read-only",
		"-c", `ask_for_approval="never"`,
		"--ephemeral",
	)
	output, err := cmd.CombinedOutput()
	if err != nil || len(output) == 0 {
		return &cli.FatalError{Code: cli.FatalUnavailable, Message: fmt.Sprintf("codex: not ready (exit=%v)", err)}
	}
	return nil
}

func (b *CodexBackend) Run(ctx context.Context, cfg *cli.Config, fullPrompt string) (int, bool, string, error) {
	var sandbox string
	captureJSON := false

	switch cfg.Mode {
	case "dev":
		sandbox = "danger-full-access"
		captureJSON = true
	case "run", "research":
		sandbox = "workspace-write"
	default:
		return 1, false, "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "mode=" + cfg.Mode}
	}

	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}

	baseArgs := []string{
		"exec", fullPrompt,
		"-C", repoPath,
		"-m", cfg.Model,
		"-c", `ask_for_approval="never"`,
		"-s", sandbox,
		"--ephemeral",
	}

	var output []byte
	var err error

	if captureJSON {
		tmpFile, tmpErr := os.CreateTemp("", "codex-out-*")
		if tmpErr != nil {
			return 1, false, "", tmpErr
		}
		tmpPath := tmpFile.Name()
		tmpFile.Close()
		defer os.Remove(tmpPath)

		args := append(baseArgs, "--json", "-o", tmpPath)
		cmd := exec.CommandContext(ctx, "codex", args...)
		output, err = cmd.CombinedOutput()

		textOut, readErr := os.ReadFile(tmpPath)
		if readErr == nil && len(textOut) > 0 {
			output = textOut
		}
	} else {
		args := append(baseArgs)
		cmd := exec.CommandContext(ctx, "codex", args...)
		output, err = cmd.CombinedOutput()
	}

	exitCode := 0
	timedOut := false

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			timedOut = true
			exitCode = 1
		} else if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
			if exitCode == 124 {
				timedOut = true
			}
		} else {
			return 1, false, string(output), err
		}
	}

	return exitCode, timedOut, string(output), nil
}
