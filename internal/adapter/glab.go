package adapter

import (
  "encoding/json"
  "fmt"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
)

type GLabAdapter struct {
  baseAdapter
}

func NewGLabAdapter(cfg *cli.Config, runner Runner) *GLabAdapter {
  return &GLabAdapter{baseAdapter: newBaseAdapter(cfg, runner)}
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
  case cli.ArtifactPullRequest:
    return "mr", nil
  case cli.ArtifactIssue:
    return "issue", nil
  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
  }
}

// glab runs the glab CLI and returns combined output on failure, trimmed stdout on success.
func (a *GLabAdapter) glab(args ...string) (string, error) { return a.runCLI("glab", args...) }

func (a *GLabAdapter) Read() (*Artifact, error) {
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
  return artifactFromMap(a.Config.Artifact, a.Config.Repo, normalizeGLabItem(result)), nil
}

func (a *GLabAdapter) List() ([]Artifact, error) {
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
  case cli.StateClosed:
    args = append(args, "--closed")
  case cli.StateAll:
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
  for i := range result {
    result[i] = normalizeGLabItem(result[i])
  }
  return artifactSliceFromMaps(a.Config.Artifact, a.Config.Repo, result), nil
}

func (a *GLabAdapter) Select() (*Artifact, error) {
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
    limit = 10
  }

  args := []string{"issue", "list", "--repo", repoArg,
    "--per-page", fmt.Sprintf("%d", limit),
    "--label", label,
    "--output", "json"}

  if state == cli.StateClosed {
    args = append(args, "--closed")
  } else if state == cli.StateAll {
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
  for i := range items {
    items[i] = normalizeGLabItem(items[i])
  }
  if len(items) == 0 {
    return nil, nil
  }
  if a.Config.Marker != "" {
    for _, item := range items {
      if body, _ := item["body"].(string); strings.Contains(body, a.Config.Marker) {
        return artifactFromMap(a.Config.Artifact, a.Config.Repo, item), nil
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

func (a *GLabAdapter) Create() (string, error) {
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
    args := []string{"mr", "create", "--repo", repoArg,
      "--target-branch", a.Config.BaseBranch, "--source-branch", a.Config.HeadBranch,
      "--title", a.Config.Title, "--description", effectiveBody, "--yes"}
    if a.Config.Label != "" {
      args = append(args, "--label", a.Config.Label)
    }
    return a.glab(args...)

  case cli.ArtifactIssue:
    args := []string{"issue", "create", "--repo", repoArg,
      "--title", a.Config.Title, "--description", effectiveBody, "--yes"}
    if a.Config.Label != "" {
      args = append(args, "--label", a.Config.Label)
    }
    return a.glab(args...)

  default:
    return "", cli.FatalUnsupported.With("artifact=" + a.Config.Artifact.String())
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
    return "", cli.FatalMissing.With("comment_body")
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
    return "", cli.FatalUnsupported.With("subcommand=" + subcmd)
  }
}

func (a *GLabAdapter) ListComments(artifactID string) ([]Comment, error) {
  if err := a.requireRepo(); err != nil {
    return nil, err
  }
  subcmd, err := a.ArtifactSubcommand()
  if err != nil {
    return nil, err
  }
  repoArg := a.RepoSelector()
  var out string
  switch subcmd {
  case "issue":
    out, err = a.glab("issue", "note", "list", artifactID, "--repo", repoArg)
  case "mr":
    out, err = a.glab("mr", "note", "list", artifactID, "--repo", repoArg)
  default:
    return nil, cli.FatalUnsupported.With("subcommand=" + subcmd)
  }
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

func (a *GLabAdapter) UpdateComment(commentID, body string) (string, error) {
  if err := a.requireRepo(); err != nil {
    return "", err
  }
  subcmd, err := a.ArtifactSubcommand()
  if err != nil {
    return "", err
  }
  repoArg := a.RepoSelector()
  switch subcmd {
  case "issue":
    return a.glab("issue", "note", "update", commentID, "--repo", repoArg, "--message", body)
  case "mr":
    return a.glab("mr", "note", "update", commentID, "--repo", repoArg, "--message", body)
  default:
    return "", cli.FatalUnsupported.With("subcommand=" + subcmd)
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

func (a *GLabAdapter) CreateLabel() error {
  if err := a.requireRepo(); err != nil {
    return err
  }
  label := a.Config.Label
  if label == "" {
    label = "rincon"
  }
  repoArg := a.RepoSelector()
  _, err := a.glab("label", "create", "--name", label, "--repo", repoArg, "--color", "#0075ca")
  return err
}

func (a *GLabAdapter) Capabilities() Capabilities {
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

func (a *GLabAdapter) DryRunCreate() map[string]any {
  cfg := a.Config
  body := a.BodyWithMarker()

  switch cfg.Artifact {
  case cli.ArtifactPullRequest:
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
  default:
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
}
