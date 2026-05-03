package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rickhull/rincon/internal/cli"
)

type GLabAdapter struct {
	Config *cli.Config
	Runner Runner
}

func NewGLabAdapter(cfg *cli.Config, runner Runner) *GLabAdapter {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &GLabAdapter{Config: cfg, Runner: runner}
}

func (a *GLabAdapter) RepoSelector() string {
	host := a.Config.Host
	if host == "" || host == "gitlab.com" {
		return a.Config.Repo
	}
	return host + "/" + a.Config.Repo
}

func (a *GLabAdapter) ArtifactSubcommand() (string, error) {
	switch a.Config.Artifact {
	case "pull_request":
		return "mr", nil
	case "issue":
		return "issue", nil
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *GLabAdapter) MarkerText() string {
	if a.Config.Marker != "" {
		return a.Config.Marker
	}
	return fmt.Sprintf("<!-- rincon: forge=%s host=%s cli=%s artifact=%s -->",
		a.Config.Forge, a.Config.Host, a.Config.CLI, a.Config.Artifact)
}

func (a *GLabAdapter) BodyWithMarker() string {
	marker := a.MarkerText()
	if a.Config.Body != "" {
		return a.Config.Body + "\n\n" + marker
	}
	return marker
}

func (a *GLabAdapter) requireRepo() error {
	if a.Config.Repo == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "repo"}
	}
	return nil
}

func (a *GLabAdapter) requireID() error {
	if a.Config.ID == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "id"}
	}
	return nil
}

// glab runs the glab CLI and returns combined output on failure, trimmed stdout on success.
func (a *GLabAdapter) glab(args ...string) (string, error) {
	res, err := a.Runner.Run(context.Background(), "glab", args...)
	if err != nil {
		return res.Stdout + res.Stderr, err
	}
	if res.ExitCode != 0 {
		return res.Stdout + res.Stderr, fmt.Errorf("glab exited %d", res.ExitCode)
	}
	return strings.TrimRight(res.Stdout, "\n"), nil
}

func (a *GLabAdapter) Read() (map[string]any, error) {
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

	out, err := a.glab(subcmd, "view", a.Config.ID, "--repo", repoArg, "--output", "json")
	if err != nil {
		return nil, fmt.Errorf("glab %s view: %w", subcmd, err)
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return nil, fmt.Errorf("json parse: %w", err)
	}
	return result, nil
}

func (a *GLabAdapter) List() ([]map[string]any, error) {
	if err := a.requireRepo(); err != nil {
		return nil, err
	}
	subcmd, err := a.ArtifactSubcommand()
	if err != nil {
		return nil, err
	}
	repoArg := a.RepoSelector()

	args := []string{subcmd, "list", "--repo", repoArg, "--per-page", fmt.Sprintf("%d", a.Config.Limit), "--output", "json"}

	switch a.Config.State {
	case "closed":
		args = append(args, "--closed")
	case "all":
		args = append(args, "--all")
	}

	if a.Config.Label != "" {
		args = append(args, "--label", a.Config.Label)
	}

	out, err := a.glab(args...)
	if err != nil {
		return nil, fmt.Errorf("glab %s list: %w", subcmd, err)
	}

	var result []map[string]any
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return nil, fmt.Errorf("json parse: %w", err)
	}
	return result, nil
}

func (a *GLabAdapter) Select() (map[string]any, error) {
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

	args := []string{"issue", "list", "--repo", repoArg,
		"--per-page", fmt.Sprintf("%d", limit),
		"--label", label,
		"--output", "json"}

	if state == "closed" {
		args = append(args, "--closed")
	} else if state == "all" {
		args = append(args, "--all")
	}

	out, err := a.glab(args...)
	if err != nil {
		return nil, fmt.Errorf("glab issue list: %w", err)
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
		"id":    oldest["iid"],
		"title": oldest["title"],
		"body":  oldest["description"],
		"url":   oldest["web_url"],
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

func (a *GLabAdapter) Create() (string, error) {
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
		args := []string{"mr", "create", "--repo", repoArg,
			"--target-branch", a.Config.BaseBranch, "--source-branch", a.Config.HeadBranch,
			"--title", a.Config.Title, "--description", effectiveBody, "--yes"}
		if a.Config.Label != "" {
			args = append(args, "--label", a.Config.Label)
		}
		return a.glab(args...)

	case "issue":
		args := []string{"issue", "create", "--repo", repoArg,
			"--title", a.Config.Title, "--description", effectiveBody, "--yes"}
		if a.Config.Label != "" {
			args = append(args, "--label", a.Config.Label)
		}
		return a.glab(args...)

	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *GLabAdapter) Comment() (string, error) {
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

	switch subcmd {
	case "issue":
		return a.glab("issue", "note", a.Config.ID, "--repo", repoArg, "--message", a.Config.CommentBody)
	case "mr":
		return a.glab("mr", "note", "create", a.Config.ID, "--repo", repoArg, "--message", a.Config.CommentBody)
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "subcommand=" + subcmd}
	}
}

func (a *GLabAdapter) Update() error {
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

	args := []string{subcmd, "update", a.Config.ID, "--repo", repoArg}
	if a.Config.Title != "" {
		args = append(args, "--title", a.Config.Title)
	}
	if a.Config.Body != "" {
		args = append(args, "--description", a.Config.Body)
	}

	_, err = a.glab(args...)
	return err
}

func (a *GLabAdapter) Label() error {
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

	args := []string{subcmd, "update", a.Config.ID, "--repo", repoArg}
	if a.Config.Add != "" {
		args = append(args, "--label", a.Config.Add)
	}
	if a.Config.Remove != "" {
		args = append(args, "--unlabel", a.Config.Remove)
	}

	_, err = a.glab(args...)
	return err
}

func (a *GLabAdapter) Close() error {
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
	_, err = a.glab(subcmd, "close", a.Config.ID, "--repo", repoArg)
	return err
}

func (a *GLabAdapter) Reopen() error {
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
	_, err = a.glab(subcmd, "reopen", a.Config.ID, "--repo", repoArg)
	return err
}

func (a *GLabAdapter) Capabilities() Capabilities {
	return Capabilities{
		Issues:       true,
		PullRequests: true,
		Labels:       true,
		Comments:     true,
		AuthCheck:    true,
		RepoList:     true,
	}
}

func (a *GLabAdapter) DryRunCreate() map[string]any {
	cfg := a.Config
	body := a.BodyWithMarker()

	switch cfg.Artifact {
	case "pull_request":
		return map[string]any{
			"forge":        cfg.Forge,
			"host":         cfg.Host,
			"cli":          cfg.CLI,
			"artifact":     "pull_request",
			"action":       "create",
			"dry_run":      true,
			"repo":         cfg.Repo,
			"base_branch":  cfg.BaseBranch,
			"head_branch":  cfg.HeadBranch,
			"title":        cfg.Title,
			"body":         body,
			"label":        cfg.Label,
		}
	default:
		return map[string]any{
			"forge":    cfg.Forge,
			"host":     cfg.Host,
			"cli":      cfg.CLI,
			"artifact": "issue",
			"action":   "create",
			"dry_run":  true,
			"repo":     cfg.Repo,
			"title":    cfg.Title,
			"body":     body,
			"label":    cfg.Label,
		}
	}
}

func (a *GLabAdapter) DryRunComment() map[string]any {
	cfg := a.Config
	return map[string]any{
		"forge":    cfg.Forge,
		"host":     cfg.Host,
		"cli":      cfg.CLI,
		"artifact": cfg.Artifact,
		"action":   "comment",
		"dry_run":  true,
		"repo":     cfg.Repo,
		"id":       cfg.ID,
		"body":     cfg.CommentBody,
	}
}
