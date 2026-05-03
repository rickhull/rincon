package adapter

import (
	"fmt"

	"github.com/rickhull/rincon/internal/cli"
)

type Adapter interface {
	Create() (string, error)
	Comment() (string, error)
	Read() (map[string]any, error)
	List() ([]map[string]any, error)
	Select() (map[string]any, error)
	Update() error
	Label() error
	Close() error
	Reopen() error
	Capabilities() Capabilities

	DryRunCreate() map[string]any
	DryRunComment() map[string]any

	VerifyAuth() map[string]any
	VerifyGit() map[string]any
	VerifyRepo() map[string]any
	VerifyLabel() map[string]any
	VerifyAll() map[string]any
	StatusBase() map[string]any
	StatusTools() map[string]any
	ListRepos() ([]string, error)
}

// NewAdapter returns an adapter matching cfg.CLI. Unknown CLIs return
// *UnsupportedError. Pass nil for runner to use ExecRunner.
func NewAdapter(cfg *cli.Config, runner Runner) (Adapter, error) {
	switch cfg.CLI {
	case "gh":
		return NewGHAdapter(cfg, runner), nil
	case "glab":
		return NewGLabAdapter(cfg, runner), nil
	case "fj":
		return NewFJAdapter(cfg, runner), nil
	case "tea":
		return NewTeaAdapter(cfg, runner), nil
	default:
		return nil, &UnsupportedError{CLI: cfg.CLI}
	}
}

type ArtifactKind string

const (
	ArtifactIssue       ArtifactKind = "issue"
	ArtifactPullRequest ArtifactKind = "pull_request"
)

type Artifact struct {
	ID     string
	Number string
	URL    string
	Title  string
	State  string
	Kind   ArtifactKind
}

type Capabilities struct {
	Issues       bool
	PullRequests bool
	Labels       bool
	Comments     bool
	AuthCheck    bool
	RepoList     bool
}

type VerifyCheck struct {
	Name   string
	OK     bool
	Status int
	Detail string
}

type VerifyReport struct {
	Host   string
	CLI    string
	Forge  string
	OK     bool
	Checks []VerifyCheck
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
