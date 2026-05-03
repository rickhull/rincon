package adapter

import (
  "context"
  "fmt"
  "os"
  "os/exec"
  "strings"
)

type Result struct {
  Stdout   string
  Stderr   string
  ExitCode int
}

type Runner interface {
  Run(ctx context.Context, name string, args ...string) (Result, error)
}

type ExecRunner struct{}

// ExitError is returned when the command exits nonzero. It carries the
// full Result so callers can inspect stdout/stderr without a separate type
// assertion.
type ExitError struct {
  Result Result
}

func (e *ExitError) Error() string {
  return fmt.Sprintf("%s exited %d", e.Result.Stderr, e.Result.ExitCode)
}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
  cmd := exec.CommandContext(ctx, name, args...)
  cmd.Env = os.Environ()

  var stdout, stderr strings.Builder
  cmd.Stdout = &stdout
  cmd.Stderr = &stderr

  err := cmd.Run()
  res := Result{
    Stdout: stdout.String(),
    Stderr: stderr.String(),
  }
  if err != nil {
    if exitErr, ok := err.(*exec.ExitError); ok {
      res.ExitCode = exitErr.ExitCode()
      return res, &ExitError{Result: res}
    }
    res.ExitCode = -1
    return res, err
  }
  return res, nil
}
