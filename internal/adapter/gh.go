package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rickhull/rincon/internal/cli"
)

type GHAdapter struct {
	Config *cli.Config
	Runner Runner
}

func NewGHAdapter(cfg *cli.Config, runner Runner) *GHAdapter {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &GHAdapter{Config: cfg, Runner: runner}
}

func (a *GHAdapter) RepoSelector() string {
	host := a.Config.Host
	if host == "" || host == "github.com" {
		return a.Config.Repo
	}
	return host + "/" + a.Config.Repo
}

func (a *GHAdapter) ArtifactSubcommand() (string, error) {
	switch a.Config.Artifact {
	case "pull_request":
		return "pr", nil
	case "issue":
		return "issue", nil
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *GHAdapter) MarkerText() string {
	if a.Config.Marker != "" {
		return a.Config.Marker
	}
	return fmt.Sprintf("<!-- rincon: forge=%s host=%s cli=%s artifact=%s -->",
		a.Config.Forge, a.Config.Host, a.Config.CLI, a.Config.Artifact)
}

func (a *GHAdapter) BodyWithMarker() string {
	marker := a.MarkerText()
	if a.Config.Body != "" {
		return a.Config.Body + "\n\n" + marker
	}
	return marker
}

func (a *GHAdapter) requireRepo() error {
	if a.Config.Repo == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "repo"}
	}
	return nil
}

func (a *GHAdapter) requireID() error {
	if a.Config.ID == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "id"}
	}
	return nil
}

// gh runs the gh CLI and returns combined output on failure, trimmed stdout on success.
func (a *GHAdapter) gh(args ...string) (string, error) {
	res, err := a.Runner.Run(context.Background(), "gh", args...)
	if err != nil {
		return res.Stdout + res.Stderr, err
	}
	if res.ExitCode != 0 {
		return res.Stdout + res.Stderr, fmt.Errorf("gh exited %d", res.ExitCode)
	}
	return strings.TrimRight(res.Stdout, "\n"), nil
}

func (a *GHAdapter) Read() (map[string]any, error) {
	if err := a.requireRepo(); err != nil {
		return nil, err
	}
	if err := a.requireID(); err != nil {
		return nil, err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return nil, err
	}
	repoArg := a.RepoSelector()

	var fields string
	switch a.Config.Artifact {
	case "pull_request":
		fields = "number,title,body,state,url,headRefName,baseRefName,labels"
	case "issue":
		fields = "number,title,body,state,url,labels"
	}

	out, err := a.gh(subcmd, "view", a.Config.ID, "--repo", repoArg, "--json", fields)
	if err != nil {
		return nil, fmt.Errorf("gh %s view: %w", subcmd, err)
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return nil, fmt.Errorf("json parse: %w", err)
	}
	return result, nil
}

func (a *GHAdapter) List() ([]map[string]any, error) {
	if err := a.requireRepo(); err != nil {
		return nil, err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return nil, err
	}
	repoArg := a.RepoSelector()

	var fields string
	switch a.Config.Artifact {
	case "pull_request":
		fields = "number,title,state,headRefName,url"
	case "issue":
		fields = "number,title,state,url"
	}

	args := []string{subcmd, "list", "--repo", repoArg, "--state", a.Config.State,
		"--limit", fmt.Sprintf("%d", a.Config.Limit), "--json", fields}
	if a.Config.Label != "" {
		args = append(args, "--label", a.Config.Label)
	}

	out, err := a.gh(args...)
	if err != nil {
		return nil, fmt.Errorf("gh %s list: %w", subcmd, err)
	}

	var result []map[string]any
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return nil, fmt.Errorf("json parse: %w", err)
	}
	return result, nil
}

func (a *GHAdapter) Select() (map[string]any, error) {
	if err := a.requireRepo(); err != nil {
		return nil, err
	}
	repoArg := a.RepoSelector()
	label := a.Config.Label
	if label == "" {
		label = "rincon"
	}
	state := a.Config.State
	if state == "" {
		state = "open"
	}
	limit := a.Config.Limit
	if limit == 0 {
		limit = 10
	}

	out, err := a.gh("issue", "list", "--repo", repoArg,
		"--state", state, "--label", label,
		"--limit", fmt.Sprintf("%d", limit),
		"--json", "number,title,body,labels,createdAt,url")
	if err != nil {
		return nil, fmt.Errorf("gh issue list: %w", err)
	}

	var items []map[string]any
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		return nil, fmt.Errorf("json parse: %w", err)
	}
	if len(items) == 0 {
		return nil, nil
	}

	oldest := items[0]
	for _, item := range items[1:] {
		if c, ok := item["createdAt"].(string); ok {
			if o, ok := oldest["createdAt"].(string); ok && c < o {
				oldest = item
			}
		}
	}

	result := map[string]any{
		"id":    oldest["number"],
		"title": oldest["title"],
		"body":  oldest["body"],
		"url":   oldest["url"],
		"repo":  a.Config.Repo,
	}
	if labels, ok := oldest["labels"].([]any); ok {
		names := make([]string, 0, len(labels))
		for _, l := range labels {
			if m, ok := l.(map[string]any); ok {
				if n, ok := m["name"].(string); ok {
					names = append(names, n)
				}
			}
		}
		result["labels"] = names
	}
	return result, nil
}

func (a *GHAdapter) Create() (string, error) {
	if err := a.requireRepo(); err != nil {
		return "", err
	}
	if a.Config.Title == "" {
		return "", &cli.FatalError{Code: cli.FatalMissing, Message: "title"}
	}
	if a.Config.Body == "" {
		return "", &cli.FatalError{Code: cli.FatalMissing, Message: "body"}
	}

	effectiveBody := a.BodyWithMarker()
	repoArg := a.RepoSelector()

	switch a.Config.Artifact {
	case "pull_request":
		if a.Config.HeadBranch == "" {
			return "", &cli.FatalError{Code: cli.FatalMissing, Message: "head_branch"}
		}
		args := []string{"pr", "create", "--repo", repoArg,
			"--base", a.Config.BaseBranch, "--head", a.Config.HeadBranch,
			"--title", a.Config.Title, "--body", effectiveBody}
		if a.Config.Label != "" {
			args = append(args, "--label", a.Config.Label)
		}
		return a.gh(args...)

	case "issue":
		args := []string{"issue", "create", "--repo", repoArg,
			"--title", a.Config.Title, "--body", effectiveBody}
		if a.Config.Label != "" {
			args = append(args, "--label", a.Config.Label)
		}
		return a.gh(args...)

	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *GHAdapter) Comment() (string, error) {
	if err := a.requireRepo(); err != nil {
		return "", err
	}
	if err := a.requireID(); err != nil {
		return "", err
	}
	if a.Config.CommentBody == "" {
		return "", &cli.FatalError{Code: cli.FatalMissing, Message: "comment_body"}
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return "", err
	}
	repoArg := a.RepoSelector()
	return a.gh(subcmd, "comment", a.Config.ID, "--repo", repoArg, "--body", a.Config.CommentBody)
}

func (a *GHAdapter) Update() error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return err
	}
	repoArg := a.RepoSelector()

	args := []string{subcmd, "edit", a.Config.ID, "--repo", repoArg}
	if a.Config.Title != "" {
		args = append(args, "--title", a.Config.Title)
	}
	if a.Config.Body != "" {
		args = append(args, "--body", a.Config.Body)
	}

	_, err = a.gh(args...)
	return err
}

func (a *GHAdapter) Label() error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return err
	}
	repoArg := a.RepoSelector()

	args := []string{subcmd, "edit", a.Config.ID, "--repo", repoArg}
	if a.Config.Add != "" {
		args = append(args, "--add-label", a.Config.Add)
	}
	if a.Config.Remove != "" {
		args = append(args, "--remove-label", a.Config.Remove)
	}

	_, err = a.gh(args...)
	return err
}

func (a *GHAdapter) Close() error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return err
	}
	repoArg := a.RepoSelector()
	_, err = a.gh(subcmd, "close", a.Config.ID, "--repo", repoArg)
	return err
}

func (a *GHAdapter) Reopen() error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return err
	}
	repoArg := a.RepoSelector()
	_, err = a.gh(subcmd, "reopen", a.Config.ID, "--repo", repoArg)
	return err
}

func (a *GHAdapter) Capabilities() Capabilities {
	return Capabilities{
		Issues:       true,
		PullRequests: true,
		Labels:       true,
		Comments:     true,
		AuthCheck:    true,
		RepoList:     true,
	}
}
