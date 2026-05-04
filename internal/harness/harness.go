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
	"strings"
	"time"

	"github.com/rickhull/rincon/internal/calibration"
	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
	"github.com/rickhull/rincon/internal/harness/input"
	"github.com/rickhull/rincon/internal/paths"
	"github.com/rickhull/rincon/internal/probe"
	"github.com/rickhull/rincon/internal/route"
)

//go:embed prompts
var promptsFS embed.FS

type OutcomeStatus string

const (
	OutcomeSuccess          OutcomeStatus = "success"
	OutcomeTimeout          OutcomeStatus = "timeout"
	OutcomeRetryableFailure OutcomeStatus = "retryable_failure"
)

// RouteResolution is a re-export from the route package for backward compatibility.
type RouteResolution = route.RouteResolution

type FailureClass string

const (
	FailureNone       FailureClass = ""
	FailureCapacity   FailureClass = "capacity"
	FailureQuota      FailureClass = "quota"
	FailureTimeout    FailureClass = "timeout"
	FailureInvocation FailureClass = "invocation"
)

// Outcome represents the JSON outcome written after a task run.
type Outcome struct {
	Status          OutcomeStatus               `json:"status"`
	WorkItemID      string                      `json:"work_item_id"`
	Harness         string                      `json:"harness,omitempty"`
	Command         string                      `json:"command"`
	Model           string                      `json:"model"`
	Repo            string                      `json:"repo"`
	Task            string                      `json:"task"`
	Capability      string                      `json:"capability,omitempty"`
	Output          capabilities.OutputKind     `json:"output,omitempty"`
	Summary         string                      `json:"summary"`
	Stderr          string                      `json:"stderr,omitempty"`
	InputKind       capabilities.InputKind      `json:"input_kind,omitempty"`
	InputRef        string                      `json:"input_ref,omitempty"`
	InputHash       string                      `json:"input_hash,omitempty"`
	ArtifactID      string                      `json:"artifact_id,omitempty"`
	ArtifactURL     string                      `json:"artifact_url,omitempty"`
	DurationSeconds float64                     `json:"duration_seconds"`
	StdoutBytes     int                         `json:"stdout_bytes"`
	ExitCode        int                         `json:"exit_code"`
	TimedOut        bool                        `json:"timed_out"`
	GitStatus       []string                    `json:"git_status"`
	FailureClass    FailureClass                `json:"failure_class,omitempty"`
	Route           RouteResolution             `json:"route,omitempty"`
	Prediction      *calibration.Prediction     `json:"prediction,omitempty"`
	OutcomeSummary  *calibration.OutcomeSummary `json:"outcome_summary,omitempty"`
}

// Re-exports from route package for backward compatibility.
var (
	LoadDefaultHarnesses = route.LoadDefaultHarnesses
	MergedHarnesses      = route.MergedHarnesses
	ResolveHarness       = route.ResolveHarness
)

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

	r := probe.BinaryProbe{Name: hc.Command}.Run(context.Background())
	if r.Status != probe.StatusOK {
		return cli.FatalNotFound.With(fmt.Sprintf("harness command %q not found on PATH", hc.Command))
	}
	fmt.Fprintf(out, "%s: ready (%s)\n", hc.Command, r.Detail)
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

	res, err := execHarness(hc, fullPrompt, repoPath, nil, input.ResolveTimeout(0, hc, cfg.Timeout))
	if err != nil {
		return err
	}

	route := ResolveRoute(hc, cfg)
	outcome := Outcome{
		Status:          res.Status,
		WorkItemID:      cfg.WorkItemID,
		Harness:         cfg.Harness,
		Command:         hc.Command,
		Model:           route.Model,
		Repo:            cfg.Repo,
		Task:            cfg.Task,
		Summary:         res.Stdout,
		Stderr:          res.Stderr,
		DurationSeconds: res.DurationSeconds,
		StdoutBytes:     res.StdoutBytes,
		ExitCode:        res.ExitCode,
		TimedOut:        res.TimedOut,
		GitStatus:       res.GitStatus,
		FailureClass:    res.FailureClass,
		Route:           route,
	}

	_, err = WriteOutcome(cfg.OutcomeDir, outcome)
	return err
}

// ExecResult bundles the post-exec state used to build an Outcome.
type ExecResult struct {
	Status          OutcomeStatus
	Stdout          string
	Stderr          string
	StdoutBytes     int
	DurationSeconds float64
	ExitCode        int
	TimedOut        bool
	GitStatus       []string
	FailureClass    FailureClass
	Usage           *PiUsage
}

// execHarness runs the configured command, substituting brace tokens in argv,
// and returns the captured output. extraVars overlays/extends the standard
// run-time tokens ({prompt_file}, {repo_path}). timeoutSeconds is the already
// resolved hard timeout for this invocation.
func execHarness(hc *config.HarnessConfig, prompt, repoPath string, extraVars map[string]string, timeoutSeconds int) (*ExecResult, error) {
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
		// Deprecated: {task_file} is a backwards-compat alias for .rincon.toml
		// files predating the rename. Remove after 2026-07-01 if no consumers
		// remain.
		vars["task_file"] = tmpPath
	}

	args := make([]string, len(hc.Args))
	for i, a := range hc.Args {
		args[i] = substitute(a, vars)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()
	started := time.Now()

	cmd := exec.CommandContext(ctx, hc.Command, args...)
	cmd.Dir = repoPath
	if stdinPipe {
		cmd.Stdin = strings.NewReader(prompt)
	}

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	durationSeconds := time.Since(started).Seconds()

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

	stdoutStr := stdout.String()
	stderrStr := stderr.String()

	var usage *PiUsage
	rawStdout := stdoutStr
	var piStopReason string
	var piErrorMessage string
	if hc.OutputMode == "pi_json" && stdoutStr != "" {
		parsed := parsePiJSONL(stdoutStr)
		usage = &parsed.Usage
		piStopReason = parsed.StopReason
		piErrorMessage = parsed.ErrorMessage
		stdoutStr = parsed.Text
	}

	// For successful pi_json runs, classify on parsed assistant text to avoid
	// false positives from raw event metadata. For failures/timeouts, keep raw
	// transcript classification so transport/provider errors are detected.
	classifyInput := stdoutStr
	if hc.OutputMode == "pi_json" && piErrorMessage != "" {
		classifyInput = piErrorMessage
	}
	if hc.OutputMode == "pi_json" && exitCode != 0 {
		classifyInput = rawStdout
	}
	fc := classifyFailure(classifyInput, exitCode, timedOut)
	if fc == FailureNone && exitCode != 0 && stderrStr != "" {
		fc = classifyFailure(stderrStr, exitCode, timedOut)
	}

	if status == OutcomeSuccess && fc != FailureNone {
		status = OutcomeRetryableFailure
	}
	if status == OutcomeSuccess && hc.OutputMode == "pi_json" && piStopReason == "error" {
		status = OutcomeRetryableFailure
		if fc == FailureNone {
			if piErrorMessage != "" {
				fc = classifyFailure(piErrorMessage, 1, false)
			} else {
				fc = FailureInvocation
			}
		}
	}
	if hc.OutputMode == "pi_json" && piErrorMessage != "" {
		if stderrStr != "" && !strings.HasSuffix(stderrStr, "\n") {
			stderrStr += "\n"
		}
		if stderrStr != "" {
			stderrStr += "pi error: " + piErrorMessage
		} else {
			stderrStr = "pi error: " + piErrorMessage
		}
	}

	return &ExecResult{
		Status:          status,
		Stdout:          stdoutStr,
		Stderr:          stderrStr,
		StdoutBytes:     len(stdoutStr),
		DurationSeconds: durationSeconds,
		ExitCode:        exitCode,
		TimedOut:        timedOut,
		GitStatus:       gitLines,
		FailureClass:    fc,
		Usage:           usage,
	}, nil
}

func classifyFailure(transcript string, exitCode int, timedOut bool) FailureClass {
	if timedOut {
		return FailureTimeout
	}
	lower := strings.ToLower(transcript)
	if strings.Contains(lower, "daily limit") ||
		strings.Contains(lower, "monthly limit") ||
		strings.Contains(lower, "usage limit") ||
		strings.Contains(lower, "plan limit") ||
		strings.Contains(lower, "quota exceeded") ||
		strings.Contains(lower, "billing") {
		return FailureQuota
	}
	if strings.Contains(lower, "rate limit") ||
		strings.Contains(lower, "ratelimiterror") ||
		strings.Contains(lower, "rate_limit_exceeded") ||
		strings.Contains(lower, "too many requests") ||
		strings.Contains(lower, "429") ||
		strings.Contains(lower, "overloaded") ||
		strings.Contains(lower, "temporarily unavailable") ||
		strings.Contains(lower, "temporary failure in name resolution") {
		return FailureCapacity
	}
	if exitCode != 0 {
		return FailureInvocation
	}
	return FailureNone
}

// WriteOutcome serializes outcome to <dir>/outcome-<ts>.json, creating dir
// if needed. dir defaults to the project XDG outcomes directory when empty.
func WriteOutcome(dir string, outcome Outcome) (string, error) {
	if dir == "" {
		dir = paths.ProjectOutcomeDir("")
	}
	if err := paths.EnsureDir(dir, 0755); err != nil {
		return "", err
	}
	timestamp := time.Now().Format("20060102-150405")
	path := filepath.Join(dir, fmt.Sprintf("outcome-%s.json", timestamp))
	data, err := json.MarshalIndent(outcome, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal outcome: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return path, nil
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
