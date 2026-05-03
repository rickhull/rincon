package adapter

import (
  "bytes"
  "context"
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/url"
  "os"
  "path/filepath"
  "strconv"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
)

type FJAdapter struct {
  baseAdapter
  Client *http.Client
}

func NewFJAdapter(cfg *cli.Config, runner Runner) *FJAdapter {
  return &FJAdapter{baseAdapter: newBaseAdapter(cfg, runner), Client: http.DefaultClient}
}

func (a *FJAdapter) RepoSelector() string {
  host := a.Config.Host
  if host == "" || host == "codeberg.org" {
    return a.Config.Repo
  }
  return host + "/" + a.Config.Repo
}

func (a *FJAdapter) ArtifactSubcommand() (string, error) {
  switch a.Config.Artifact {
  case cli.ArtifactIssue:
    return "issue", nil
  case cli.ArtifactPullRequest:
    return "", &UnsupportedError{CLI: "fj", Action: "pull_request"}
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
  }
}

func (a *FJAdapter) requireIssue() error {
  _, err := a.ArtifactSubcommand()
  return err
}

func (a *FJAdapter) baseURL() string {
  host := a.Config.Host
  if host == "" {
    host = "codeberg.org"
  }
  if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
    return strings.TrimRight(host, "/")
  }
  return "https://" + strings.TrimRight(host, "/")
}

func (a *FJAdapter) repoParts() (string, string, error) {
  owner, repo, ok := strings.Cut(a.Config.Repo, "/")
  if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
    return "", "", cli.FatalBadArg.With("repo must be OWNER/REPO")
  }
  return owner, repo, nil
}

func (a *FJAdapter) fj(args ...string) (string, error) { return a.runCLI("fj", args...) }

func (a *FJAdapter) api(method, path string, query url.Values, body any, out any) (int, string, error) {
  u := a.baseURL() + "/api/v1" + path
  if len(query) > 0 {
    u += "?" + query.Encode()
  }

  var r io.Reader
  if body != nil {
    var buf bytes.Buffer
    if err := json.NewEncoder(&buf).Encode(body); err != nil {
      return 0, "", err
    }
    r = &buf
  }

  req, err := http.NewRequestWithContext(context.Background(), method, u, r)
  if err != nil {
    return 0, "", err
  }
  req.Header.Set("Accept", "application/json")
  if body != nil {
    req.Header.Set("Content-Type", "application/json")
  }
  if token := a.authToken(); token != "" {
    req.Header.Set("Authorization", "token "+token)
  }

  client := a.Client
  if client == nil {
    client = http.DefaultClient
  }
  resp, err := client.Do(req)
  if err != nil {
    return 0, "", err
  }
  defer resp.Body.Close()

  data, readErr := io.ReadAll(resp.Body)
  if readErr != nil {
    return resp.StatusCode, "", readErr
  }
  text := strings.TrimRight(string(data), "\n")
  if resp.StatusCode < 200 || resp.StatusCode >= 300 {
    return resp.StatusCode, text, fmt.Errorf("%s %s: status %d", method, path, resp.StatusCode)
  }
  if out != nil && len(data) > 0 {
    if err := json.Unmarshal(data, out); err != nil {
      return resp.StatusCode, text, fmt.Errorf("json parse: %w", err)
    }
  }
  return resp.StatusCode, text, nil
}

func (a *FJAdapter) repoPath(suffix string) (string, error) {
  owner, repo, err := a.repoParts()
  if err != nil {
    return "", err
  }
  return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + suffix, nil
}

func (a *FJAdapter) authToken() string {
  token, _ := fjKeyToken(a.Config.Host)
  return token
}

type fjKeysFile struct {
  Hosts map[string]fjLoginInfo `json:"hosts"`
}

type fjLoginInfo struct {
  Type  string `json:"type"`
  Token string `json:"token"`
  Name  string `json:"name"`
}

func fjKeyToken(host string) (string, string) {
  if host == "" {
    host = "codeberg.org"
  }
  host = strings.TrimRight(strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://"), "/")
  for _, path := range fjKeyPaths() {
    data, err := os.ReadFile(path)
    if err != nil {
      continue // silent: file may not exist (multiple paths are probed)
    }
    var keys fjKeysFile
    if err := json.Unmarshal(data, &keys); err != nil {
      continue // silent: file may contain keys for other hosts
    }
    if login, ok := keys.Hosts[host]; ok {
      return login.Token, login.Name
    }
  }
  return "", ""
}

func fjKeyPaths() []string {
  var paths []string
  if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
    paths = append(paths, filepath.Join(xdg, "forgejo-cli", "keys.json"))
  }
  if home, err := os.UserHomeDir(); err == nil && home != "" {
    paths = append(paths,
      filepath.Join(home, ".local", "share", "forgejo-cli", "keys.json"),
      filepath.Join(home, ".local", "share", "Cyborus", "forgejo-cli", "keys.json"),
    )
  }
  return paths
}

func (a *FJAdapter) Read() (*Artifact, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  if err := a.requireID(); err != nil {
    return nil, err
  }
  if err := a.requireIssue(); err != nil {
    return nil, err
  }
  path, err := a.repoPath("/issues/" + url.PathEscape(a.Config.ID))
  if err != nil {
    return nil, err
  }
  var result map[string]any
  _, _, err = a.api(http.MethodGet, path, nil, nil, &result)
  return artifactFromMap(a.Config.Artifact, a.Config.Repo, normalizeFJItem(result)), err
}

func (a *FJAdapter) List() ([]Artifact, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  if err := a.requireIssue(); err != nil {
    return nil, err
  }
  path, err := a.repoPath("/issues")
  if err != nil {
    return nil, err
  }
  q := url.Values{}
  q.Set("type", "issues")
  q.Set("state", a.Config.State.String())
  q.Set("limit", strconv.Itoa(a.Config.Limit))
  if a.Config.Label != "" {
    q.Set("labels", a.Config.Label)
  }
  var result []map[string]any
  _, _, err = a.api(http.MethodGet, path, q, nil, &result)
  for i := range result {
    result[i] = normalizeFJItem(result[i])
  }
  return artifactSliceFromMaps(a.Config.Artifact, a.Config.Repo, result), err
}

func (a *FJAdapter) Select() (*Artifact, error) {
  items, err := a.List()
  if err != nil {
    return nil, err
  }
  if len(items) == 0 {
    return nil, nil
  }
  if a.Config.Marker != "" {
    path, err := a.repoPath("/issues")
    if err != nil {
      return nil, err
    }
    q := url.Values{}
    q.Set("type", "issues")
    q.Set("state", a.Config.State.String())
    q.Set("limit", strconv.Itoa(a.Config.Limit))
    if a.Config.Label != "" {
      q.Set("labels", a.Config.Label)
    }
    var result []map[string]any
    if _, _, err := a.api(http.MethodGet, path, q, nil, &result); err != nil {
      return nil, err
    }
    for i := range result {
      result[i] = normalizeFJItem(result[i])
    }
    for _, item := range result {
      if body, _ := item["body"].(string); strings.Contains(body, a.Config.Marker) {
        return artifactFromMap(a.Config.Artifact, a.Config.Repo, item), nil
      }
    }
    return nil, nil
  }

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

func (a *FJAdapter) Create() (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  if err := a.requireIssue(); err != nil {
    return "", err
  }
  if a.Config.Title == "" {
    return "", cli.FatalMissing.With("title")
  }
  if a.Config.Body == "" {
    return "", cli.FatalMissing.With("body")
  }
  path, err := a.repoPath("/issues")
  if err != nil {
    return "", err
  }
  body := map[string]any{"title": a.Config.Title, "body": a.BodyWithMarker()}
  var result map[string]any
  _, _, err = a.api(http.MethodPost, path, nil, body, &result)
  if err != nil {
    return "", err
  }
  if u, ok := result["html_url"].(string); ok {
    return u, nil
  }
  return fmt.Sprint(result["number"]), nil
}

func (a *FJAdapter) Comment() (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  if err := a.requireID(); err != nil {
    return "", err
  }
  if err := a.requireIssue(); err != nil {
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
  _, _, err = a.api(http.MethodPost, path, nil, map[string]any{"body": a.Config.CommentBody}, &result)
  if err != nil {
    return "", err
  }
  if u, ok := result["html_url"].(string); ok {
    return u, nil
  }
  return "", nil
}

func (a *FJAdapter) ListComments(artifactID string) ([]Comment, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  path, err := a.repoPath("/issues/" + url.PathEscape(artifactID) + "/comments")
  if err != nil {
    return nil, err
  }
  var items []map[string]any
  _, _, err = a.api(http.MethodGet, path, nil, nil, &items)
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

func (a *FJAdapter) UpdateComment(commentID, body string) (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  if err := a.requireIssue(); err != nil {
    return "", err
  }
  path, err := a.repoPath("/issues/comments/" + url.PathEscape(commentID))
  if err != nil {
    return "", err
  }
  var result map[string]any
  _, _, err = a.api(http.MethodPatch, path, nil, map[string]any{"body": body}, &result)
  if err != nil {
    return "", err
  }
  if u, ok := result["html_url"].(string); ok {
    return u, nil
  }
  return "", nil
}

func (a *FJAdapter) Update() error {
  if err := a.requireRepo(); err != nil {
    return err
  }
  if err := a.requireID(); err != nil {
    return err
  }
  if err := a.requireIssue(); err != nil {
    return err
  }
  patch := map[string]any{}
  if a.Config.Title != "" {
    patch["title"] = a.Config.Title
  }
  if a.Config.Body != "" {
    patch["body"] = a.Config.Body
  }
  path, err := a.repoPath("/issues/" + url.PathEscape(a.Config.ID))
  if err != nil {
    return err
  }
  _, _, err = a.api(http.MethodPatch, path, nil, patch, nil)
  return err
}

func (a *FJAdapter) Label() error {
  if err := a.requireRepo(); err != nil {
    return err
  }
  if err := a.requireID(); err != nil {
    return err
  }
  if err := a.requireIssue(); err != nil {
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
    if _, _, err := a.api(http.MethodPost, issuePath, nil, map[string]any{"labels": ids.add}, nil); err != nil {
      return err
    }
  }
  for _, id := range ids.remove {
    if _, _, err := a.api(http.MethodDelete, issuePath+"/"+strconv.FormatInt(id, 10), nil, nil, nil); err != nil {
      return err
    }
  }
  return nil
}

func (a *FJAdapter) Close() error {
  return a.setIssueState("closed")
}

func (a *FJAdapter) Reopen() error {
  return a.setIssueState("open")
}

func (a *FJAdapter) setIssueState(state string) error {
  if err := a.requireRepo(); err != nil {
    return err
  }
  if err := a.requireID(); err != nil {
    return err
  }
  if err := a.requireIssue(); err != nil {
    return err
  }
  path, err := a.repoPath("/issues/" + url.PathEscape(a.Config.ID))
  if err != nil {
    return err
  }
  _, _, err = a.api(http.MethodPatch, path, nil, map[string]any{"state": state}, nil)
  return err
}

func (a *FJAdapter) CreateLabel() error {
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
  _, _, err = a.api(http.MethodPost, path, nil, map[string]any{"name": label, "color": "#0075ca"}, nil)
  return err
}

func (a *FJAdapter) Capabilities() Capabilities {
  return Capabilities{
    Issues:       true,
    PullRequests: false,
    Labels:       true,
    CreateLabel:  true,
    Comments:     true,
    AuthCheck:    true,
    RepoList:     true,
  }
}

func (a *FJAdapter) DryRunCreate() map[string]any {
  cfg := a.Config
  return map[string]any{
    "forge":    cfg.Forge.String(),
    "host":     cfg.Host,
    "cli":      cfg.CLI.String(),
    "artifact": cfg.Artifact.String(),
    "action":   "create",
    "dry_run":  true,
    "repo":     cfg.Repo,
    "title":    cfg.Title,
    "body":     a.BodyWithMarker(),
    "label":    cfg.Label,
  }
}

type labelChangeIDs struct {
  add    []int64
  remove []int64
}

func (a *FJAdapter) labelIDs() (labelChangeIDs, error) {
  path, err := a.repoPath("/labels")
  if err != nil {
    return labelChangeIDs{}, err
  }
  var labels []map[string]any
  if _, _, err := a.api(http.MethodGet, path, nil, nil, &labels); err != nil {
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

func numberInt64(v any) (int64, bool) {
  switch n := v.(type) {
  case float64:
    return int64(n), true
  case json.Number:
    i, err := n.Int64()
    return i, err == nil
  case int64:
    return n, true
  case int:
    return int64(n), true
  default:
    return 0, false
  }
}
