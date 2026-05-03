package adapter

import (
  "encoding/json"
  "fmt"
  "net/url"
  "strconv"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
)

type TeaAdapter struct {
  baseAdapter
}

func NewTeaAdapter(cfg *cli.Config, runner Runner) *TeaAdapter {
  return &TeaAdapter{baseAdapter: newBaseAdapter(cfg, runner)}
}

func (a *TeaAdapter) RepoSelector() string {
  return a.Config.Repo
}

func (a *TeaAdapter) ArtifactSubcommand() (string, error) {
  switch a.Config.Artifact {
  case cli.ArtifactPullRequest:
    return "pulls", nil
  case cli.ArtifactIssue:
    return "issues", nil
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
  }
}

func (a *TeaAdapter) repoParts() (string, string, error) {
  owner, repo, ok := strings.Cut(a.Config.Repo, "/")
  if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
    return "", "", cli.FatalBadArg.With("repo must be OWNER/REPO")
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

func (a *TeaAdapter) tea(args ...string) (string, error) { return a.runCLI("tea", args...) }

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
  case cli.ArtifactPullRequest:
    return a.pullAPIPath()
  case cli.ArtifactIssue:
    return a.issueAPIPath()
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
  }
}

func (a *TeaAdapter) artifactListPath() (string, error) {
  switch a.Config.Artifact {
  case cli.ArtifactPullRequest:
    return a.repoPath("/pulls")
  case cli.ArtifactIssue:
    return a.repoPath("/issues")
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
  }
}

func (a *TeaAdapter) Read() (*Artifact, error) {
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
  return artifactFromMap(a.Config.Artifact, a.Config.Repo, normalizeTeaItem(result)), err
}

func (a *TeaAdapter) List() ([]Artifact, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  path, err := a.artifactListPath()
  if err != nil {
    return nil, err
  }
  q := url.Values{}
  q.Set("state", a.Config.State.String())
  q.Set("limit", strconv.Itoa(a.Config.Limit))
  if a.Config.Artifact == cli.ArtifactIssue {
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
  items := make([]Artifact, 0, len(result))
  for i := range result {
    items = append(items, *artifactFromMap(a.Config.Artifact, a.Config.Repo, normalizeTeaItem(result[i])))
  }
  return items, nil
}

func (a *TeaAdapter) Select() (*Artifact, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  path, err := a.repoPath("/issues")
  if err != nil {
    return nil, err
  }
  q := url.Values{}
  q.Set("state", a.Config.State.String())
  q.Set("limit", strconv.Itoa(a.Config.Limit))
  q.Set("type", "issues")
  if a.Config.Label != "" {
    q.Set("labels", a.Config.Label)
  }
  var result []map[string]any
  if _, err := a.api("GET", path, q, nil, &result); err != nil {
    return nil, err
  }
  if len(result) == 0 {
    return nil, nil
  }
  for i := range result {
    result[i] = normalizeTeaItem(result[i])
  }
  if a.Config.Marker != "" {
    for _, item := range result {
      body, _ := item["body"].(string)
      if strings.Contains(body, a.Config.Marker) {
        return artifactFromMap(a.Config.Artifact, a.Config.Repo, item), nil
      }
    }
    return nil, nil
  }
  items := artifactSliceFromMaps(a.Config.Artifact, a.Config.Repo, result)
  oldest := items[0]
  for _, item := range items[1:] {
    if c := item.CreatedAt; c != "" {
      if o := oldest.CreatedAt; o != "" && c < o {
        oldest = item
      }
    }
  }
  return &oldest, nil
}

func (a *TeaAdapter) Create() (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  if a.Config.Title == "" {
    return "", cli.FatalMissing.With("title")
  }
  if a.Config.Body == "" {
    return "", cli.FatalMissing.With("body")
  }
  body := map[string]any{"title": a.Config.Title, "body": a.BodyWithMarker()}
  var path string
  var err error
  switch a.Config.Artifact {
  case cli.ArtifactPullRequest:
    if a.Config.HeadBranch == "" {
      return "", cli.FatalMissing.With("head_branch")
    }
    body["base"] = a.Config.BaseBranch
    body["head"] = a.Config.HeadBranch
    path, err = a.repoPath("/pulls")
  case cli.ArtifactIssue:
    path, err = a.repoPath("/issues")
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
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
  if u, ok := firstPresent(result, "url", "html_url").(string); ok {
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
    return "", cli.FatalMissing.With("comment_body")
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
  if u, ok := firstPresent(result, "url", "html_url").(string); ok {
    return u, nil
  }
  return "", nil
}

func (a *TeaAdapter) ListComments(artifactID string) ([]Comment, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  path, err := a.repoPath("/issues/" + url.PathEscape(artifactID) + "/comments")
  if err != nil {
    return nil, err
  }
  var items []map[string]any
  _, err = a.api("GET", path, nil, nil, &items)
  if err != nil {
    return nil, err
  }
  comments := make([]Comment, 0, len(items))
  for _, item := range items {
    id, _ := stringField(item, "id")
    body, _ := stringField(item, "body")
    if id != "" {
      comments = append(comments, Comment{ID: id, Body: body})
    }
  }
  return comments, nil
}

func (a *TeaAdapter) UpdateComment(commentID, body string) (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  path, err := a.repoPath("/issues/comments/" + url.PathEscape(commentID))
  if err != nil {
    return "", err
  }
  var result map[string]any
  _, err = a.api("PATCH", path, nil, map[string]any{"body": body}, &result)
  if err != nil {
    return "", err
  }
  if u, ok := firstPresent(result, "url", "html_url").(string); ok {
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

func (a *TeaAdapter) CreateLabel() error {
  if err := a.requireRepo(); err != nil {
    return err
  }
  label := a.Config.Label
  if label == "" {
    label = "rincon"
  }
  path, err := a.repoPath("/labels")
  if err != nil {
    return err
  }
  _, err = a.api("POST", path, nil, map[string]any{"name": label, "color": "#0075ca"}, nil)
  return err
}

func (a *TeaAdapter) Capabilities() Capabilities {
  return Capabilities{
    Issues:       true,
    PullRequests: true,
    Labels:       true,
    CreateLabel:  true,
    Comments:     true,
    AuthCheck:    true,
    RepoList:     true,
  }
}

func (a *TeaAdapter) DryRunCreate() map[string]any {
  cfg := a.Config
  body := a.BodyWithMarker()
  if cfg.Artifact == cli.ArtifactPullRequest {
    return map[string]any{
      "forge":       cfg.Forge.String(),
      "host":        cfg.Host,
      "cli":         cfg.CLI.String(),
      "artifact":    cfg.Artifact.String(),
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
    "forge":    cfg.Forge.String(),
    "host":     cfg.Host,
    "cli":      cfg.CLI.String(),
    "artifact": cfg.Artifact.String(),
    "action":   "create",
    "dry_run":  true,
    "repo":     cfg.Repo,
    "title":    cfg.Title,
    "body":     body,
    "label":    cfg.Label,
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
  result := make(map[string]any, len(item))
  for k, v := range item {
    result[k] = v
  }
  if v, ok := result["index"]; ok {
    result["number"] = v
  }
  if v, ok := result["url"]; ok {
    if _, has := result["html_url"]; !has {
      result["url"] = v
    } else {
      result["url"] = result["html_url"]
    }
  }
  return result
}

func firstPresent(m map[string]any, keys ...string) any {
  for _, key := range keys {
    if v, ok := m[key]; ok {
      return v
    }
  }
  return nil
}
