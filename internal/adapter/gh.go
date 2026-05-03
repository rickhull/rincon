package adapter

import (
  "encoding/json"
  "fmt"
  "os"
  "strings"
  "sync"

  "github.com/rickhull/rincon/internal/auth"
  "github.com/rickhull/rincon/internal/cli"
)

type GHAdapter struct {
  baseAdapter
}

var ghTokenEnvMu sync.Mutex

func NewGHAdapter(cfg *cli.Config, runner Runner) *GHAdapter {
  return &GHAdapter{baseAdapter: newBaseAdapter(cfg, runner)}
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
  case cli.ArtifactPullRequest:
    return "pr", nil
  case cli.ArtifactIssue:
    return "issue", nil
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
  }
}

// gh runs the gh CLI and returns combined output on failure, trimmed stdout on success.
func (a *GHAdapter) gh(args ...string) (string, error) {
  return a.withGitHubToken(func() (string, error) {
    return a.runCLI("gh", args...)
  })
}

func (a *GHAdapter) withGitHubToken(fn func() (string, error)) (string, error) {
  token, err := auth.EnsureToken()
  if err != nil || token == "" {
    return fn()
  }

  ghTokenEnvMu.Lock()
  defer ghTokenEnvMu.Unlock()

  oldGH, hadGH := os.LookupEnv("GH_TOKEN")
  oldGitHub, hadGitHub := os.LookupEnv("GITHUB_TOKEN")

  _ = os.Setenv("GH_TOKEN", token)
  _ = os.Setenv("GITHUB_TOKEN", token)
  defer func() {
    if hadGH {
      _ = os.Setenv("GH_TOKEN", oldGH)
    } else {
      _ = os.Unsetenv("GH_TOKEN")
    }
    if hadGitHub {
      _ = os.Setenv("GITHUB_TOKEN", oldGitHub)
    } else {
      _ = os.Unsetenv("GITHUB_TOKEN")
    }
  }()

  return fn()
}

func (a *GHAdapter) Read() (*Artifact, error) {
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
  case cli.ArtifactPullRequest:
    fields = "number,title,body,state,url,headRefName,baseRefName,labels"
  case cli.ArtifactIssue:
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
  return artifactFromMap(a.Config.Artifact, a.Config.Repo, result), nil
}

func (a *GHAdapter) List() ([]Artifact, error) {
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
  case cli.ArtifactPullRequest:
    fields = "number,title,state,headRefName,url"
  case cli.ArtifactIssue:
    fields = "number,title,state,url"
  }

  args := []string{subcmd, "list", "--repo", repoArg, "--state", a.Config.State.String(),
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
  return artifactSliceFromMaps(a.Config.Artifact, a.Config.Repo, result), nil
}

func (a *GHAdapter) Select() (*Artifact, error) {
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
    state = cli.StateOpen
  }
  limit := a.Config.Limit
  if limit == 0 {
    limit = 100
  }

  out, err := a.gh("issue", "list", "--repo", repoArg,
    "--state", state.String(), "--label", label,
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
  if a.Config.Marker != "" {
    for _, item := range items {
      body, _ := item["body"].(string)
      if strings.Contains(body, a.Config.Marker) {
        return artifactFromMap(a.Config.Artifact, a.Config.Repo, item), nil
      }
    }
    // Fallback: search specifically for the marker when the primary
    // list didn't contain it (e.g. marker issue beyond the page limit).
    searchOut, searchErr := a.gh("issue", "list", "--repo", repoArg,
      "--state", state.String(), "--label", label,
      "--search", a.Config.Marker,
      "--limit", "5",
      "--json", "number,title,body,labels,createdAt,url")
    if searchErr == nil {
      var searchItems []map[string]any
      if json.Unmarshal([]byte(searchOut), &searchItems) == nil {
        for _, item := range searchItems {
          body, _ := item["body"].(string)
          if strings.Contains(body, a.Config.Marker) {
            return artifactFromMap(a.Config.Artifact, a.Config.Repo, item), nil
          }
        }
      }
    }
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

  return artifactFromMap(a.Config.Artifact, a.Config.Repo, oldest), nil
}

func (a *GHAdapter) Create() (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  if a.Config.Title == "" {
    return "", cli.FatalMissing.With("title")
  }
  if a.Config.Body == "" {
    return "", cli.FatalMissing.With("body")
  }

  effectiveBody := a.BodyWithMarker()
  repoArg := a.RepoSelector()

  switch a.Config.Artifact {
  case cli.ArtifactPullRequest:
    if a.Config.HeadBranch == "" {
      return "", cli.FatalMissing.With("head_branch")
    }
    args := []string{"pr", "create", "--repo", repoArg,
      "--base", a.Config.BaseBranch, "--head", a.Config.HeadBranch,
      "--title", a.Config.Title, "--body", effectiveBody}
    if a.Config.Label != "" {
      args = append(args, "--label", a.Config.Label)
    }
    return a.gh(args...)

  case cli.ArtifactIssue:
    args := []string{"issue", "create", "--repo", repoArg,
      "--title", a.Config.Title, "--body", effectiveBody}
    if a.Config.Label != "" {
      args = append(args, "--label", a.Config.Label)
    }
    return a.gh(args...)

  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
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
    return "", cli.FatalMissing.With("comment_body")
  }
  subcmd, err := a.ArtifactSubcommand()
  if err != nil {
    return "", err
  }
  repoArg := a.RepoSelector()
  return a.gh(subcmd, "comment", a.Config.ID, "--repo", repoArg, "--body", a.Config.CommentBody)
}

func (a *GHAdapter) ListComments(artifactID string) ([]Comment, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  subcmd, err := a.ArtifactSubcommand()
  if err != nil {
    return nil, err
  }
  repoArg := a.RepoSelector()
  out, err := a.gh(subcmd, "comment", "list", artifactID, "--repo", repoArg, "--json", "id,body")
  if err != nil {
    return nil, err
  }
  var items []map[string]any
  if err := json.Unmarshal([]byte(out), &items); err != nil {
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

func (a *GHAdapter) UpdateComment(commentID, body string) (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  subcmd, err := a.ArtifactSubcommand()
  if err != nil {
    return "", err
  }
  repoArg := a.RepoSelector()
  return a.gh(subcmd, "comment", "update", commentID, "--repo", repoArg, "--body", body)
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

func (a *GHAdapter) CreateLabel() error {
  if err := a.requireRepo(); err != nil {
    return err
  }
  label := a.Config.Label
  if label == "" {
    label = "rincon"
  }
  repoArg := a.RepoSelector()
  _, err := a.gh("label", "create", label, "--repo", repoArg, "--force")
  return err
}

func (a *GHAdapter) Capabilities() Capabilities {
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
