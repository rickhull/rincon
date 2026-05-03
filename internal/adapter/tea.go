package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/rickhull/rincon/internal/cli"
)

type TeaAdapter struct {
	Config *cli.Config
	Runner Runner
}

func NewTeaAdapter(cfg *cli.Config, runner Runner) *TeaAdapter {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &TeaAdapter{Config: cfg, Runner: runner}
}

func (a *TeaAdapter) RepoSelector() string {
	return a.Config.Repo
}

func (a *TeaAdapter) ArtifactSubcommand() (string, error) {
	switch a.Config.Artifact {
	case "pull_request":
		return "pulls", nil
	case "issue":
		return "issues", nil
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *TeaAdapter) MarkerText() string {
	if a.Config.Marker != "" {
		return a.Config.Marker
	}
	return fmt.Sprintf("<!-- rincon: forge=%s host=%s cli=%s artifact=%s -->",
		a.Config.Forge, a.Config.Host, a.Config.CLI, a.Config.Artifact)
}

func (a *TeaAdapter) BodyWithMarker() string {
	marker := a.MarkerText()
	if a.Config.Body != "" {
		return a.Config.Body + "\n\n" + marker
	}
	return marker
}

func (a *TeaAdapter) requireRepo() error {
	if a.Config.Repo == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "repo"}
	}
	return nil
}

func (a *TeaAdapter) requireID() error {
	if a.Config.ID == "" {
		return &cli.FatalError{Code: cli.FatalMissing, Message: "id"}
	}
	return nil
}

func (a *TeaAdapter) repoParts() (string, string, error) {
	owner, repo, ok := strings.Cut(a.Config.Repo, "/")
	if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
		return "", "", &cli.FatalError{Code: cli.FatalBadArg, Message: "repo must be OWNER/REPO"}
	}
	return owner, repo, nil
}

func (a *TeaAdapter) repoPath(suffix string) (string, error) {
	owner, repo, err := a.repoParts()
	if err != nil {
		return "", err
	}
	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + suffix, nil
}

func (a *TeaAdapter) tea(args ...string) (string, error) {
	res, err := a.Runner.Run(context.Background(), "tea", args...)
	if err != nil {
		return res.Stdout + res.Stderr, err
	}
	if res.ExitCode != 0 {
		return res.Stdout + res.Stderr, fmt.Errorf("tea exited %d", res.ExitCode)
	}
	return strings.TrimRight(res.Stdout, "\n"), nil
}

func (a *TeaAdapter) api(method, endpoint string, query url.Values, body any, out any) (string, error) {
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	args := []string{"api", endpoint, "--method", method, "--output", "-"}
	if a.Config.Repo != "" {
		args = append(args, "--repo", a.Config.Repo)
	}
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return "", err
		}
		args = append(args, "--data", string(data))
	}
	raw, err := a.tea(args...)
	if err != nil {
		return raw, err
	}
	if out != nil && raw != "" {
		if err := json.Unmarshal([]byte(raw), out); err != nil {
			return raw, fmt.Errorf("json parse: %w", err)
		}
	}
	return raw, nil
}

func (a *TeaAdapter) issueAPIPath() (string, error) {
	return a.repoPath("/issues/" + url.PathEscape(a.Config.ID))
}

func (a *TeaAdapter) pullAPIPath() (string, error) {
	return a.repoPath("/pulls/" + url.PathEscape(a.Config.ID))
}

func (a *TeaAdapter) artifactAPIPath() (string, error) {
	switch a.Config.Artifact {
	case "pull_request":
		return a.pullAPIPath()
	case "issue":
		return a.issueAPIPath()
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *TeaAdapter) artifactListPath() (string, error) {
	switch a.Config.Artifact {
	case "pull_request":
		return a.repoPath("/pulls")
	case "issue":
		return a.repoPath("/issues")
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
}

func (a *TeaAdapter) Read() (map[string]any, error) {
	if err := a.requireRepo(); err != nil {
		return nil, err
	}
	if err := a.requireID(); err != nil {
		return nil, err
	}
	path, err := a.artifactAPIPath()
	if err != nil {
		return nil, err
	}
	var result map[string]any
	_, err = a.api("GET", path, nil, nil, &result)
	return normalizeTeaItem(result), err
}

func (a *TeaAdapter) List() ([]map[string]any, error) {
	if err := a.requireRepo(); err != nil {
		return nil, err
	}
	path, err := a.artifactListPath()
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("state", a.Config.State)
	q.Set("limit", strconv.Itoa(a.Config.Limit))
	if a.Config.Artifact == "issue" {
		q.Set("type", "issues")
		if a.Config.Label != "" {
			q.Set("labels", a.Config.Label)
		}
	}
	var result []map[string]any
	_, err = a.api("GET", path, q, nil, &result)
	if err != nil {
		return nil, err
	}
	for i := range result {
		result[i] = normalizeTeaItem(result[i])
	}
	return result, nil
}

func (a *TeaAdapter) Select() (map[string]any, error) {
	artifact := a.Config.Artifact
	a.Config.Artifact = "issue"
	defer func() { a.Config.Artifact = artifact }()

	items, err := a.List()
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}
	oldest := items[0]
	for _, item := range items[1:] {
		if c, ok := item["created_at"].(string); ok {
			if o, ok := oldest["created_at"].(string); ok && c < o {
				oldest = item
			}
		}
	}
	return map[string]any{
		"id":     firstPresent(oldest, "number", "index"),
		"title":  oldest["title"],
		"body":   oldest["body"],
		"url":    firstPresent(oldest, "html_url", "url"),
		"repo":   a.Config.Repo,
		"labels": labelsFromItem(oldest),
	}, nil
}

func (a *TeaAdapter) Create() (string, error) {
	if err := a.requireRepo(); err != nil {
		return "", err
	}
	if a.Config.Title == "" {
		return "", &cli.FatalError{Code: cli.FatalMissing, Message: "title"}
	}
	if a.Config.Body == "" {
		return "", &cli.FatalError{Code: cli.FatalMissing, Message: "body"}
	}
	body := map[string]any{"title": a.Config.Title, "body": a.BodyWithMarker()}
	var path string
	var err error
	switch a.Config.Artifact {
	case "pull_request":
		if a.Config.HeadBranch == "" {
			return "", &cli.FatalError{Code: cli.FatalMissing, Message: "head_branch"}
		}
		body["base"] = a.Config.BaseBranch
		body["head"] = a.Config.HeadBranch
		path, err = a.repoPath("/pulls")
	case "issue":
		path, err = a.repoPath("/issues")
	default:
		return "", &cli.FatalError{Code: cli.FatalUnsupported, Message: "artifact=" + a.Config.Artifact}
	}
	if err != nil {
		return "", err
	}
	var result map[string]any
	_, err = a.api("POST", path, nil, body, &result)
	if err != nil {
		return "", err
	}
	result = normalizeTeaItem(result)
	if u, ok := firstPresent(result, "html_url", "url").(string); ok {
		return u, nil
	}
	return fmt.Sprint(firstPresent(result, "number", "index")), nil
}

func (a *TeaAdapter) Comment() (string, error) {
	if err := a.requireRepo(); err != nil {
		return "", err
	}
	if err := a.requireID(); err != nil {
		return "", err
	}
	if a.Config.CommentBody == "" {
		return "", &cli.FatalError{Code: cli.FatalMissing, Message: "comment_body"}
	}
	path, err := a.repoPath("/issues/" + url.PathEscape(a.Config.ID) + "/comments")
	if err != nil {
		return "", err
	}
	var result map[string]any
	_, err = a.api("POST", path, nil, map[string]any{"body": a.Config.CommentBody}, &result)
	if err != nil {
		return "", err
	}
	if u, ok := firstPresent(result, "html_url", "url").(string); ok {
		return u, nil
	}
	return "", nil
}

func (a *TeaAdapter) Update() error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	patch := map[string]any{}
	if a.Config.Title != "" {
		patch["title"] = a.Config.Title
	}
	if a.Config.Body != "" {
		patch["body"] = a.Config.Body
	}
	path, err := a.artifactAPIPath()
	if err != nil {
		return err
	}
	_, err = a.api("PATCH", path, nil, patch, nil)
	return err
}

func (a *TeaAdapter) Label() error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	ids, err := a.labelIDs()
	if err != nil {
		return err
	}
	issuePath, err := a.repoPath("/issues/" + url.PathEscape(a.Config.ID) + "/labels")
	if err != nil {
		return err
	}
	if len(ids.add) > 0 {
		if _, err := a.api("POST", issuePath, nil, map[string]any{"labels": ids.add}, nil); err != nil {
			return err
		}
	}
	for _, id := range ids.remove {
		if _, err := a.api("DELETE", issuePath+"/"+strconv.FormatInt(id, 10), nil, nil, nil); err != nil {
			return err
		}
	}
	return nil
}

func (a *TeaAdapter) Close() error {
	return a.setState("closed")
}

func (a *TeaAdapter) Reopen() error {
	return a.setState("open")
}

func (a *TeaAdapter) setState(state string) error {
	if err := a.requireRepo(); err != nil {
		return err
	}
	if err := a.requireID(); err != nil {
		return err
	}
	path, err := a.artifactAPIPath()
	if err != nil {
		return err
	}
	_, err = a.api("PATCH", path, nil, map[string]any{"state": state}, nil)
	return err
}

func (a *TeaAdapter) Capabilities() Capabilities {
	return Capabilities{
		Issues:       true,
		PullRequests: true,
		Labels:       true,
		Comments:     true,
		AuthCheck:    true,
		RepoList:     true,
	}
}

func (a *TeaAdapter) DryRunCreate() map[string]any {
	cfg := a.Config
	body := a.BodyWithMarker()
	if cfg.Artifact == "pull_request" {
		return map[string]any{
			"forge":       cfg.Forge,
			"host":        cfg.Host,
			"cli":         cfg.CLI,
			"artifact":    "pull_request",
			"action":      "create",
			"dry_run":     true,
			"repo":        cfg.Repo,
			"base_branch": cfg.BaseBranch,
			"head_branch": cfg.HeadBranch,
			"title":       cfg.Title,
			"body":        body,
			"label":       cfg.Label,
		}
	}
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

func (a *TeaAdapter) DryRunComment() map[string]any {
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

func (a *TeaAdapter) labelIDs() (labelChangeIDs, error) {
	path, err := a.repoPath("/labels")
	if err != nil {
		return labelChangeIDs{}, err
	}
	var labels []map[string]any
	if _, err := a.api("GET", path, nil, nil, &labels); err != nil {
		return labelChangeIDs{}, err
	}
	byName := map[string]int64{}
	for _, label := range labels {
		name, _ := label["name"].(string)
		id, ok := numberInt64(label["id"])
		if name != "" && ok {
			byName[name] = id
		}
	}
	resolve := func(csv string) []int64 {
		var ids []int64
		for _, name := range strings.Split(csv, ",") {
			name = strings.TrimSpace(name)
			if id, ok := byName[name]; ok {
				ids = append(ids, id)
			}
		}
		return ids
	}
	return labelChangeIDs{add: resolve(a.Config.Add), remove: resolve(a.Config.Remove)}, nil
}

func normalizeTeaItem(item map[string]any) map[string]any {
	if item == nil {
		return nil
	}
	if _, ok := item["number"]; !ok {
		if v, ok := item["index"]; ok {
			item["number"] = v
		}
	}
	if _, ok := item["html_url"]; !ok {
		if v, ok := item["url"]; ok {
			item["html_url"] = v
		}
	}
	return item
}

func firstPresent(m map[string]any, keys ...string) any {
	for _, key := range keys {
		if v, ok := m[key]; ok {
			return v
		}
	}
	return nil
}

func labelsFromItem(item map[string]any) []string {
	if labels, ok := item["labels"].([]any); ok {
		return labelNames(labels)
	}
	return nil
}
