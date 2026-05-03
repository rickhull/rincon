package harness

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

//go:embed prompts
var promptsFS embed.FS

//go:embed harness.toml
var defaultHarnessTOML []byte

type OutcomeStatus string

const (
	OutcomeSuccess          OutcomeStatus = "success"
	OutcomeTimeout          OutcomeStatus = "timeout"
	OutcomeRetryableFailure OutcomeStatus = "retryable_failure"
)

// Outcome represents the JSON outcome written after a task run.
type Outcome struct {
	Status     string   `json:"status"`
	WorkItemID string   `json:"work_item_id"`
	Command    string   `json:"command"`
	Model      string   `json:"model"`
	Repo       string   `json:"repo"`
	Task       string   `json:"task"`
	Capability string   `json:"capability,omitempty"`
	Summary    string   `json:"summary"`
	ExitCode   int      `json:"exit_code"`
	TimedOut   bool     `json:"timed_out"`
	GitStatus  []string `json:"git_status"`
}

// LoadDefaultHarnesses parses the embedded internal/harness/harness.toml.
func LoadDefaultHarnesses() (map[string]*config.HarnessConfig, error) {
	var rc config.RinconConfig
	if err := toml.Unmarshal(defaultHarnessTOML, &rc); err != nil {
		return nil, fmt.Errorf("parsing embedded harness.toml: %w", err)
	}
	if rc.Harness == nil {
		return map[string]*config.HarnessConfig{}, nil
	}
	return rc.Harness, nil
}

// MergedHarnesses returns the embedded defaults overlaid with per-name
// overrides from .rincon.toml at repoPath. Override is wholesale: any name
// present in .rincon.toml replaces the embedded entry.
func MergedHarnesses(repoPath string) (map[string]*config.HarnessConfig, error) {
	merged, err := LoadDefaultHarnesses()
	if err != nil {
		return nil, err
	}
	rc, err := config.Read(filepath.Join(repoPath, config.Filename))
	if err != nil {
		return nil, cli.FatalBadArg.With(fmt.Sprintf("reading %s: %v", config.Filename, err))
	}
	for name, hc := range rc.Harness {
		merged[name] = hc
	}
	return merged, nil
}

// ResolveHarness returns the named harness invocation, applying .rincon.toml
// overrides on top of the embedded defaults. If name is empty, the only entry
// is returned (or an error if the merged map has zero or multiple entries).
func ResolveHarness(name, repoPath string) (*config.HarnessConfig, error) {
	merged, err := MergedHarnesses(repoPath)
	if err != nil {
		return nil, err
	}
	if name == "" {
		switch len(merged) {
		case 0:
			return nil, cli.FatalNotFound.With("no harness configured")
		case 1:
			for _, hc := range merged {
				return hc, nil
			}
		default:
			names := sortedKeys(merged)
			return nil, cli.FatalBadArg.With(
				fmt.Sprintf("multiple harnesses available, specify one: %s", strings.Join(names, ", ")))
		}
	}
	hc, ok := merged[name]
	if !ok {
		return nil, cli.FatalNotFound.With(fmt.Sprintf("harness=%s", name))
	}
	return hc, nil
}

func sortedKeys(m map[string]*config.HarnessConfig) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// RunCheck verifies the named harness command from the merged catalog is on
// PATH. cfg.Task may carry the harness name; empty defaults to the unique
// entry.
func RunCheck(cfg *cli.Config, out io.Writer) error {
	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}

	hc, err := ResolveHarness(cfg.Harness, repoPath)
	if err != nil {
		return err
	}

	path, err := exec.LookPath(hc.Command)
	if err != nil {
		return cli.FatalNotFound.With(fmt.Sprintf("harness command %q not found on PATH", hc.Command))
	}
	fmt.Fprintf(out, "%s: ready (%s)\n", hc.Command, path)
	return nil
}

// RunTask reads prompts, resolves harness config, execs the generic runner,
// and writes outcome JSON. Legacy entry point for `rincon run`.
func RunTask(cfg *cli.Config) error {
	if cfg.Repo == "" {
		return cli.FatalMissing.With("repo=OWNER/REPO")
	}

	taskData, err := promptsFS.ReadFile("prompts/" + cfg.Task)
	if err != nil {
		return cli.FatalNotFound.With(fmt.Sprintf("task=%s", cfg.Task))
	}

	preambleData, err := promptsFS.ReadFile("prompts/preamble.txt")
	if err != nil {
		return cli.FatalNotFound.With("preamble")
	}
	fullPrompt := string(preambleData) + string(taskData)

	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}
	if _, err := os.Stat(repoPath); err != nil {
		return cli.FatalNotFound.With(fmt.Sprintf("repo_path=%s", repoPath))
	}

	hc, err := ResolveHarness(cfg.Harness, repoPath)
	if err != nil {
		return err
	}

	res, err := execHarness(hc, fullPrompt, repoPath, nil, cfg.Timeout)
	if err != nil {
		return err
	}

	outcome := Outcome{
		Status:     string(res.Status),
		WorkItemID: cfg.WorkItemID,
		Command:    hc.Command,
		Model:      cfg.Model,
		Repo:       cfg.Repo,
		Task:       cfg.Task,
		Summary:    res.Output,
		ExitCode:   res.ExitCode,
		TimedOut:   res.TimedOut,
		GitStatus:  res.GitStatus,
	}

	return WriteOutcome(cfg.OutcomeDir, outcome)
}

// ExecResult bundles the post-exec state used to build an Outcome.
type ExecResult struct {
	Status    OutcomeStatus
	Output    string
	ExitCode  int
	TimedOut  bool
	GitStatus []string
}

// execHarness runs the configured command, substituting brace tokens in argv,
// and returns the captured output. extraVars overlays/extends the standard
// run-time tokens ({prompt_file}, {repo_path}). cfgTimeout (seconds) is used
// only when the harness entry does not specify timeout_seconds.
func execHarness(hc *config.HarnessConfig, prompt, repoPath string, extraVars map[string]string, cfgTimeout int) (*ExecResult, error) {
	vars := map[string]string{
		"repo_path": repoPath,
	}
	for k, v := range extraVars {
		vars[k] = v
	}

	var tmpPath string
	stdinPipe := hc.StdinFrom == "prompt"
	if !stdinPipe {
		tmpFile, err := os.CreateTemp("", "rincon-prompt-*.txt")
		if err != nil {
			return nil, err
		}
		tmpPath = tmpFile.Name()
		defer os.Remove(tmpPath)
		if _, err := tmpFile.WriteString(prompt); err != nil {
			tmpFile.Close()
			return nil, err
		}
		tmpFile.Close()
		vars["prompt_file"] = tmpPath
		// legacy alias for any user-supplied .rincon.toml that still uses
		// {task_file}; new code paths always use {prompt_file}.
		vars["task_file"] = tmpPath
	}

	args := make([]string, len(hc.Args))
	for i, a := range hc.Args {
		args[i] = substitute(a, vars)
	}

	timeout := cfgTimeout
	if hc.TimeoutSeconds > 0 {
		timeout = hc.TimeoutSeconds
	}
	if timeout <= 0 {
		timeout = 900
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, hc.Command, args...)
	cmd.Dir = repoPath
	if stdinPipe {
		cmd.Stdin = strings.NewReader(prompt)
	}

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	timedOut := ctx.Err() == context.DeadlineExceeded
	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else if !timedOut {
			exitCode = 1
		}
	}

	gitLines, _ := gitStatus(repoPath)

	var status OutcomeStatus
	switch {
	case timedOut:
		status = OutcomeTimeout
		exitCode = 1
	case exitCode == 0:
		status = OutcomeSuccess
	default:
		status = OutcomeRetryableFailure
	}

	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\n--- stderr ---\n" + stderr.String()
	}

	return &ExecResult{
		Status:    status,
		Output:    output,
		ExitCode:  exitCode,
		TimedOut:  timedOut,
		GitStatus: gitLines,
	}, nil
}

// WriteOutcome serializes outcome to <dir>/outcome-<ts>.json, creating dir
// if needed. dir defaults to .rincon/outcomes when empty.
func WriteOutcome(dir string, outcome Outcome) error {
	if dir == "" {
		dir = ".rincon/outcomes"
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	timestamp := time.Now().Format("20060102-150405")
	path := filepath.Join(dir, fmt.Sprintf("outcome-%s.json", timestamp))
	data, _ := json.MarshalIndent(outcome, "", "  ")
	return os.WriteFile(path, data, 0644)
}

func substitute(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

func gitStatus(repoPath string) ([]string, error) {
	out, err := exec.Command("git", "-C", repoPath, "status", "--porcelain").Output()
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}
