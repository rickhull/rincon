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

  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/probe"
  "github.com/rickhull/rincon/internal/provider"
)

//go:embed prompts
var promptsFS embed.FS

type OutcomeStatus string

const (
  OutcomeSuccess          OutcomeStatus = "success"
  OutcomeTimeout          OutcomeStatus = "timeout"
  OutcomeRetryableFailure OutcomeStatus = "retryable_failure"
)

// RouteResolution tracks what Rincon requested versus what the gateway/provider
// actually resolved. For non-gateway routes the Resolved fields stay empty.
type RouteResolution struct {
  RequestedProvider string `json:"requested_provider,omitempty"`
  ResolvedProvider  string `json:"resolved_provider,omitempty"`
  RequestedModel    string `json:"requested_model,omitempty"`
  ResolvedModel     string `json:"resolved_model,omitempty"`

  providerSlug string // internal: harness-native provider id, not serialized
}

type FailureClass string

const (
  FailureNone       FailureClass = ""
  FailureCapacity   FailureClass = "capacity"
  FailureQuota      FailureClass = "quota"
  FailureInvocation FailureClass = "invocation"
)

// Outcome represents the JSON outcome written after a task run.
type Outcome struct {
  Status          OutcomeStatus           `json:"status"`
  WorkItemID      string                  `json:"work_item_id"`
  Harness         string                  `json:"harness,omitempty"`
  Command         string                  `json:"command"`
  Model           string                  `json:"model"`
  Repo            string                  `json:"repo"`
  Task            string                  `json:"task"`
  Capability      string                  `json:"capability,omitempty"`
  Output          capabilities.OutputKind `json:"output,omitempty"`
  Summary         string                  `json:"summary"`
  InputKind       capabilities.InputKind  `json:"input_kind,omitempty"`
  InputRef        string                  `json:"input_ref,omitempty"`
  InputHash       string                  `json:"input_hash,omitempty"`
  ArtifactID      string                  `json:"artifact_id,omitempty"`
  ArtifactURL     string                  `json:"artifact_url,omitempty"`
  DurationSeconds float64                 `json:"duration_seconds"`
  StdoutBytes     int                     `json:"stdout_bytes"`
  ExitCode        int                     `json:"exit_code"`
  TimedOut        bool                    `json:"timed_out"`
  GitStatus       []string                `json:"git_status"`
  FailureClass    FailureClass            `json:"failure_class,omitempty"`
  Route           RouteResolution         `json:"route,omitempty"`
}

// LoadDefaultHarnesses returns the built-in harness invocation catalog.
func LoadDefaultHarnesses() (map[string]*config.HarnessConfig, error) {
  return map[string]*config.HarnessConfig{
    "claude": {
      Command:        "claude",
      Args:           []string{"--print", "--dangerously-skip-permissions", "{prompt_file}"},
      Provider:       "anthropic",
      TimeoutSeconds: 1800,
    },
    "codex": {
      Command: "codex",
      Args: []string{
        "exec", "--ephemeral",
        "--config", `ask_for_approval="never"`,
        "--sandbox", "{codex_sandbox}",
        "{prompt_file}",
      },
      Provider:       "openai",
      TimeoutSeconds: 1800,
    },
    "dirac": {
      Command: "dirac",
      Args: []string{
        "-y",
        "--provider", "{provider_slug}",
        "--model", "{provider_model}",
      },
      Provider:       "openrouter",
      StdinFrom:      "prompt",
      TimeoutSeconds: 1800,
    },
    "gemini": {
      Command:        "gemini",
      Args:           []string{"--approval-mode", "yolo", "-p", ""},
      Provider:       "gemini",
      StdinFrom:      "prompt",
      TimeoutSeconds: 1800,
    },
    "opencode": {
      Command: "opencode",
      Args: []string{
        "run", "--dangerously-skip-permissions",
        "--model", "{model}",
        "{prompt_file}",
      },
      Provider:       "openrouter",
      TimeoutSeconds: 1800,
    },
    "pi": {
      Command: "pi",
      Args: []string{
        "--no-session", "--print",
        "--tools", "{pi_tools}",
        "--provider", "{provider_slug}",
        "--model", "{provider_model}",
      },
      Provider:       "openrouter",
      StdinFrom:      "prompt",
      TimeoutSeconds: 600,
    },
    "pi-ask": {
      Command: "pi",
      Args: []string{
        "--no-session", "--print",
        "--no-skills", "--no-extensions", "--no-tools",
        "--provider", "{provider_slug}",
        "--model", "{provider_model}",
      },
      Provider:       "openrouter",
      StdinFrom:      "prompt",
      TimeoutSeconds: 600,
    },
    "pi-nav": {
      Command: "pi",
      Args: []string{
        "--no-session", "--print",
        "--no-skills", "--no-extensions",
        "--tools", "{pi_tools}",
        "--provider", "{provider_slug}",
        "--model", "{provider_model}",
      },
      Provider:       "openrouter",
      StdinFrom:      "prompt",
      TimeoutSeconds: 600,
    },
    "llm": {
      Command:        "llm",
      Args:           []string{"--model", "{provider_model}"},
      Provider:       "openrouter",
      StdinFrom:      "prompt",
      TimeoutSeconds: 300,
    },
    "aider": {
      Command:        "aider",
      Args:           []string{"--yes-always", "--no-auto-commits", "--model", "{model}", "--message-file", "{prompt_file}"},
      Provider:       "openrouter",
      TimeoutSeconds: 1800,
    },
    "aider-ask": {
      Command:        "aider",
      Args:           []string{"--edit-format", "ask", "--map-tokens", "0", "--no-git", "--yes-always", "--no-stream", "--no-pretty", "--model", "{model}", "--message-file", "{prompt_file}"},
      Provider:       "openrouter",
      TimeoutSeconds: 1800,
    },
    "aider-nav": {
      Command:        "aider",
      Args:           []string{"--edit-format", "ask", "--yes-always", "--no-stream", "--no-pretty", "--model", "{model}", "--message-file", "{prompt_file}"},
      Provider:       "openrouter",
      TimeoutSeconds: 1800,
    },
    "aider-edit": {
      Command:        "aider",
      Args:           []string{"--yes-always", "--no-auto-commits", "--model", "{model}", "--message-file", "{prompt_file}"},
      Provider:       "openrouter",
      TimeoutSeconds: 1800,
    },
  }, nil
}

// MergedHarnesses returns the built-in defaults overlaid with per-name
// overrides from .rincon.toml at repoPath. Override is wholesale: any name
// present in .rincon.toml replaces the built-in entry.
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

  res, err := execHarness(hc, fullPrompt, repoPath, nil, resolveExecTimeout(0, hc, cfg.Timeout))
  if err != nil {
    return err
  }

  outcome := Outcome{
    Status:          res.Status,
    WorkItemID:      cfg.WorkItemID,
    Harness:         cfg.Harness,
    Command:         hc.Command,
    Model:           cfg.Model,
    Repo:            cfg.Repo,
    Task:            cfg.Task,
    Summary:         res.Stdout,
    DurationSeconds: res.DurationSeconds,
    StdoutBytes:     res.StdoutBytes,
    ExitCode:        res.ExitCode,
    TimedOut:        res.TimedOut,
    GitStatus:       res.GitStatus,
    FailureClass:    res.FailureClass,
    Route:           routeResolution(hc, cfg),
  }

  return WriteOutcome(cfg.OutcomeDir, outcome)
}

// ExecResult bundles the post-exec state used to build an Outcome.
type ExecResult struct {
  Status          OutcomeStatus
  Stdout          string
  StdoutBytes     int
  DurationSeconds float64
  ExitCode        int
  TimedOut        bool
  GitStatus       []string
  FailureClass    FailureClass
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
  if hc.Command == "llm" {
    cmd.Env = applyLLMKeyEnv(os.Environ())
  }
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

  // Classify on stdout only — harness stderr often contains noise
  // (env-var warnings, banner lines) that triggers false positives on
  // otherwise-successful runs.  Fall back to stderr only when the exit
  // code is nonzero and stdout gave no signal.
  fc := classifyFailure(stdoutStr, exitCode)
  if fc == FailureNone && exitCode != 0 && stderrStr != "" {
    fc = classifyFailure(stderrStr, exitCode)
  }

  if status == OutcomeSuccess && fc != FailureNone {
    status = OutcomeRetryableFailure
  }

  return &ExecResult{
    Status:          status,
    Stdout:          stdoutStr,
    StdoutBytes:     len(stdoutStr),
    DurationSeconds: durationSeconds,
    ExitCode:        exitCode,
    TimedOut:        timedOut,
    GitStatus:       gitLines,
    FailureClass:    fc,
  }, nil
}

func classifyFailure(transcript string, exitCode int) FailureClass {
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
    strings.Contains(lower, "capacity") ||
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
  data, err := json.MarshalIndent(outcome, "", "  ")
  if err != nil {
    return fmt.Errorf("marshal outcome: %w", err)
  }
  return os.WriteFile(path, data, 0644)
}

func substitute(s string, vars map[string]string) string {
  for k, v := range vars {
    s = strings.ReplaceAll(s, "{"+k+"}", v)
  }
  return s
}

// routeResolution builds a RouteResolution from the harness config and the
// effective model string.
func routeResolution(hc *config.HarnessConfig, cfg *cli.Config) RouteResolution {
  return ResolveRoute(hc, cfg)
}

// applyLLMKeyEnv returns env with llm-plugin-specific key env vars populated
// from the corresponding standard API key vars, without overriding any that
// are already set.
func applyLLMKeyEnv(env []string) []string {
  set := make(map[string]bool, len(env))
  for _, e := range env {
    if i := strings.IndexByte(e, '='); i > 0 {
      set[e[:i]] = true
    }
  }
  for std, llmVar := range provider.LLMKeyEnvMapping() {
    if set[llmVar] {
      continue
    }
    for _, e := range env {
      if strings.HasPrefix(e, std+"=") {
        env = append(env, llmVar+"="+e[len(std)+1:])
        break
      }
    }
  }
  return env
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
