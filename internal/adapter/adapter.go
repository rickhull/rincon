package adapter

import (
  "fmt"

  "github.com/rickhull/rincon/internal/cli"
)

type Adapter interface {
  Create() (string, error)
  Comment() (string, error)
  Read() (*Artifact, error)
  List() ([]Artifact, error)
  Select() (*Artifact, error)
  Update() error
  Label() error
  CreateLabel() error
  Close() error
  Reopen() error
  Capabilities() Capabilities

  ListComments(artifactID string) ([]Comment, error)
  UpdateComment(commentID, body string) (string, error)

  DryRunCreate() map[string]any
  DryRunComment() map[string]any

  VerifyAuth() AuthReport
  VerifyGit() GitReport
  VerifyRepo() RepoReport
  VerifyLabel() LabelReport
  VerifyAll() VerifyAllReport
  StatusBase() StatusBaseReport
  StatusTools() StatusToolsReport
  ListRepos() ([]string, error)
}

// Comment represents a single comment on an artifact.
type Comment struct {
  ID   string `json:"id"`
  Body string `json:"body"`
}

// NewAdapter returns an adapter matching cfg.CLI. Unknown CLIs return
// *UnsupportedError. Pass nil for runner to use ExecRunner.
func NewAdapter(cfg *cli.Config, runner Runner) (Adapter, error) {
  switch cfg.CLI {
  case cli.CLIGitHub:
    return NewGHAdapter(cfg, runner), nil
  case cli.CLIGLab:
    return NewGLabAdapter(cfg, runner), nil
  case cli.CLIFJ:
    return NewFJAdapter(cfg, runner), nil
  case cli.CLITea:
    return NewTeaAdapter(cfg, runner), nil
  default:
    return nil, &UnsupportedError{CLI: cfg.CLI.String()}
  }
}

type Artifact struct {
  ID        string           `json:"id,omitempty"`
  Number    string           `json:"number,omitempty"`
  URL       string           `json:"url,omitempty"`
  Title     string           `json:"title,omitempty"`
  Body      string           `json:"body,omitempty"`
  State     string           `json:"state,omitempty"`
  Repo      string           `json:"repo,omitempty"`
  Kind      cli.ArtifactKind `json:"kind,omitempty"`
  CreatedAt string           `json:"created_at,omitempty"`
  Labels    []string         `json:"labels,omitempty"`
}

type Capabilities struct {
  Issues       bool
  PullRequests bool
  Labels       bool
  CreateLabel  bool
  Comments     bool
  AuthCheck    bool
  RepoList     bool
}

type StatusBaseReport struct {
  Forge        string `json:"forge"`
  Host         string `json:"host"`
  CLI          string `json:"cli"`
  Artifact     string `json:"artifact"`
  Action       string `json:"action"`
  Repo         string `json:"repo"`
  RepoSelector string `json:"repo_selector"`
  Label        string `json:"label"`
  Marker       string `json:"marker"`
  RepoPresent  bool   `json:"repo_present"`
}

type ToolStatus struct {
  Found   bool   `json:"found"`
  Path    string `json:"path"`
  Status  int    `json:"status"`
  Version string `json:"version,omitempty"`
  Stderr  string `json:"stderr,omitempty"`
}

type StatusToolsReport map[string]ToolStatus

type GitReport struct {
  Found          bool              `json:"found"`
  InsideWorkTree bool              `json:"inside_work_tree"`
  InsideStatus   int               `json:"inside_status"`
  BranchStatus   int               `json:"branch_status"`
  OriginStatus   int               `json:"origin_status"`
  Branch         string            `json:"branch"`
  Origin         string            `json:"origin"`
  Stderr         map[string]string `json:"stderr"`
  Error          string            `json:"error,omitempty"`
}

type AuthReport struct {
  Host       string         `json:"host"`
  OK         bool           `json:"ok"`
  Status     int            `json:"status"`
  Active     bool           `json:"active,omitempty"`
  TokenValid bool           `json:"token_valid,omitempty"`
  Account    string         `json:"account,omitempty"`
  Stdout     string         `json:"stdout,omitempty"`
  Stderr     string         `json:"stderr,omitempty"`
  User       map[string]any `json:"user,omitempty"`
  Error      string         `json:"error,omitempty"`
}

type RepoReport struct {
  RepoPresent  bool           `json:"repo_present"`
  OK           bool           `json:"ok"`
  RepoSelector string         `json:"repo_selector,omitempty"`
  Repo         map[string]any `json:"repo,omitempty"`
  Status       int            `json:"status,omitempty"`
  Stderr       string         `json:"stderr,omitempty"`
  Error        string         `json:"error,omitempty"`
  Configured   bool           `json:"configured,omitempty"`
}

type LabelReport struct {
  RepoPresent bool             `json:"repo_present"`
  Configured  bool             `json:"configured,omitempty"`
  OK          bool             `json:"ok"`
  Label       string           `json:"label,omitempty"`
  Exists      bool             `json:"exists,omitempty"`
  Labels      []map[string]any `json:"labels,omitempty"`
  Status      int              `json:"status,omitempty"`
  Stderr      string           `json:"stderr,omitempty"`
  Error       string           `json:"error,omitempty"`
}

type VerifyAllReport struct {
  Base  StatusBaseReport  `json:"base"`
  Tools StatusToolsReport `json:"tools"`
  Auth  AuthReport        `json:"auth"`
  Git   GitReport         `json:"git"`
  Repo  RepoReport        `json:"repo"`
  Label LabelReport       `json:"label"`
}

type UnsupportedError struct {
  CLI    string
  Action string
}

func (e *UnsupportedError) Error() string {
  if e.Action == "" {
    return fmt.Sprintf("unsupported cli: %s", e.CLI)
  }
  return fmt.Sprintf("cli %s does not support action: %s", e.CLI, e.Action)
}
