package harness

import (
	"context"
	"os/exec"

	"github.com/rickhull/rincon/internal/cli"
)

// AiderBackend implements Backend for the aider agent.
type AiderBackend struct{}

func (b *AiderBackend) Check() error {
	aiderPath, err := exec.LookPath("aider")
	if err != nil {
		return &cli.FatalError{Code: cli.FatalUnavailable, Message: "aider not found on PATH"}
	}
	cmd := exec.Command(aiderPath, "--version")
	if err := cmd.Run(); err != nil {
		return &cli.FatalError{Code: cli.FatalUnavailable, Message: "aider not responsive"}
	}
	return nil
}

func (b *AiderBackend) Run(ctx context.Context, cfg *cli.Config, fullPrompt string) (int, bool, string, error) {
	args := []string{
		"--message", fullPrompt,
		"--yes-always",
		"--no-auto-commits",
		"--model", cfg.Model,
	}

	cmd := exec.CommandContext(ctx, "aider", args...)
	output, err := cmd.CombinedOutput()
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
