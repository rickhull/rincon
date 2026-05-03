package rincon

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Client struct {
	BinPath string
	Env     []string
	Timeout time.Duration
}

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

func New() *Client {
	root := os.Getenv("RINCON_ROOT")
	if root == "" {
		cwd, _ := os.Getwd()
		for dir := cwd; dir != "/"; dir = filepath.Dir(dir) {
			candidate := filepath.Join(dir, "bin", "rincon")
			if _, err := os.Stat(candidate); err == nil {
				root = dir
				break
			}
		}
	}
	if root == "" {
		return &Client{BinPath: "rincon", Timeout: 30 * time.Second}
	}
	return &Client{BinPath: filepath.Join(root, "bin", "rincon"), Timeout: 30 * time.Second}
}

func (c *Client) WithEnv(env ...string) *Client {
	merged := append([]string{}, c.Env...)
	merged = append(merged, env...)
	return &Client{BinPath: c.BinPath, Env: merged, Timeout: c.Timeout}
}

func (c *Client) Run(args ...string) Result {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.BinPath, args...)
	cmd.Env = append(os.Environ(), c.Env...)

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	exitCode := 0
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	return Result{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
	}
}

func (c *Client) RunJSON(args ...string) (map[string]any, error) {
	r := c.Run(args...)
	if r.ExitCode != 0 {
		return nil, fmt.Errorf("exit %d: %s", r.ExitCode, strings.TrimSpace(r.Stderr))
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Stdout), &m); err != nil {
		return nil, fmt.Errorf("json parse: %w\nstdout: %s", err, r.Stdout)
	}
	return m, nil
}

func (c *Client) RunJSONArray(args ...string) ([]map[string]any, error) {
	r := c.Run(args...)
	if r.ExitCode != 0 {
		return nil, fmt.Errorf("exit %d: %s", r.ExitCode, strings.TrimSpace(r.Stderr))
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(r.Stdout), &arr); err != nil {
		return nil, fmt.Errorf("json parse: %w\nstdout: %s", err, r.Stdout)
	}
	return arr, nil
}
