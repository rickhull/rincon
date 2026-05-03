package adapter

import (
  "context"
  "fmt"
  "strconv"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/probe"
)

// Package-level helpers shared by all adapters.

func assembleVerifyAll(base StatusBaseReport, tools StatusToolsReport, auth AuthReport, git GitReport, repo RepoReport, label LabelReport) VerifyAllReport {
  return VerifyAllReport{
    Base:  base,
    Tools: tools,
    Auth:  auth,
    Git:   git,
    Repo:  repo,
    Label: label,
  }
}

func (a *baseAdapter) runCLI(cliName string, args ...string) (string, error) {
  res, err := a.Runner.Run(context.Background(), cliName, args...)
  if err != nil {
    if ee, ok := err.(*ExitError); ok {
      errMsg := strings.TrimRight(ee.Result.Stderr, "\n")
      if errMsg != "" {
        return ee.Result.Stdout + ee.Result.Stderr, fmt.Errorf("%s exited %d: %s", cliName, ee.Result.ExitCode, errMsg)
      }
      return ee.Result.Stdout + ee.Result.Stderr, fmt.Errorf("%s exited %d", cliName, ee.Result.ExitCode)
    }
    return res.Stdout + res.Stderr, err
  }
  return strings.TrimRight(res.Stdout, "\n"), nil
}

func (a *baseAdapter) DryRunComment() map[string]any {
  cfg := a.Config
  return map[string]any{
    "forge":    cfg.Forge.String(),
    "host":     cfg.Host,
    "cli":      cfg.CLI.String(),
    "artifact": cfg.Artifact.String(),
    "action":   "comment",
    "dry_run":  true,
    "repo":     cfg.Repo,
    "id":       cfg.ID,
    "body":     cfg.CommentBody,
  }
}

type baseAdapter struct {
  Config *cli.Config
  Runner Runner
}

func newBaseAdapter(cfg *cli.Config, runner Runner) baseAdapter {
  if runner == nil {
    runner = ExecRunner{}
  }
  return baseAdapter{Config: cfg, Runner: runner}
}

func (a *baseAdapter) capture(name string, args ...string) (int, string, string) {
  res, err := a.Runner.Run(context.Background(), name, args...)
  if err != nil {
    if ee, ok := err.(*ExitError); ok {
      return ee.Result.ExitCode, ee.Result.Stdout, ee.Result.Stderr
    }
    return -1, res.Stdout, res.Stderr
  }
  return res.ExitCode, res.Stdout, res.Stderr
}

func (a *baseAdapter) MarkerText() string {
  if a.Config.Marker != "" {
    return a.Config.Marker
  }
  return fmt.Sprintf("<!-- rincon: forge=%s host=%s cli=%s artifact=%s -->",
    a.Config.Forge, a.Config.Host, a.Config.CLI, a.Config.Artifact)
}

func (a *baseAdapter) BodyWithMarker() string {
  marker := a.MarkerText()
  if a.Config.Body != "" {
    return a.Config.Body + "\n\n" + marker
  }
  return marker
}

func (a *baseAdapter) requireRepo() error {
  if a.Config.Repo == "" {
    return cli.FatalMissing.With("repo")
  }
  return nil
}

func (a *baseAdapter) requireID() error {
  if a.Config.ID == "" {
    return cli.FatalMissing.With("id")
  }
  return nil
}

func (a *baseAdapter) StatusBase(repoSelector string) StatusBaseReport {
  return StatusBaseReport{
    Forge:        a.Config.Forge.String(),
    Host:         a.Config.Host,
    CLI:          a.Config.CLI.String(),
    Artifact:     a.Config.Artifact.String(),
    Action:       "",
    Repo:         a.Config.Repo,
    RepoSelector: repoSelector,
    Label:        a.Config.Label,
    Marker:       a.MarkerText(),
    RepoPresent:  a.Config.Repo != "",
  }
}

func (a *baseAdapter) StatusTools(tools ...string) StatusToolsReport {
  result := make(StatusToolsReport, len(tools))
  for _, name := range tools {
    result[name] = toolStatus(a, name)
  }
  return result
}

func toolStatus(a *baseAdapter, name string) ToolStatus {
  p := cmdPath(name)
  found := p != ""
  info := ToolStatus{Found: found, Path: p}
  if !found {
    return info
  }
  exitCode, out, errStr := a.capture(name, "--version")
  info.Status = exitCode
  info.Version = strings.Split(out, "\n")[0]
  info.Stderr = strings.TrimRight(errStr, "\n")
  return info
}

func artifactFromMap(kind cli.ArtifactKind, repo string, item map[string]any) *Artifact {
  if item == nil {
    return nil
  }
  a := &Artifact{
    Repo: repo,
    Kind: kind,
  }
  if v, ok := stringField(item, "number"); ok {
    a.ID = v
  }
  if v, ok := stringField(item, "number"); ok {
    a.Number = v
  }
  if v, ok := stringField(item, "url"); ok {
    a.URL = v
  }
  if v, ok := stringField(item, "title"); ok {
    a.Title = v
  }
  if v, ok := stringField(item, "body"); ok {
    a.Body = v
  }
  if v, ok := stringField(item, "state"); ok {
    a.State = v
  }
  if v, ok := stringField(item, "created_at"); ok {
    a.CreatedAt = v
  }
  a.Labels = labelsFromAny(item["labels"])
  return a
}

// normalizeGLabItem maps glab-specific JSON fields to canonical names.
func normalizeGLabItem(item map[string]any) map[string]any {
  if item == nil {
    return nil
  }
  result := make(map[string]any, len(item))
  for k, v := range item {
    result[k] = v
  }
  if v, ok := result["iid"]; ok {
    result["number"] = v
  }
  if v, ok := result["web_url"]; ok {
    result["url"] = v
  }
  if v, ok := result["description"]; ok {
    if _, hasBody := result["body"]; !hasBody {
      result["body"] = v
    }
  }
  if v, ok := result["createdAt"]; ok {
    result["created_at"] = v
  }
  return result
}

// normalizeFJItem maps Forgejo API fields to canonical names.
func normalizeFJItem(item map[string]any) map[string]any {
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
  if v, ok := result["html_url"]; ok {
    result["url"] = v
  }
  if v, ok := result["created_at"]; ok {
    result["created_at"] = v
  }
  return result
}

func artifactSliceFromMaps(kind cli.ArtifactKind, repo string, items []map[string]any) []Artifact {
  result := make([]Artifact, 0, len(items))
  for _, item := range items {
    if a := artifactFromMap(kind, repo, item); a != nil {
      result = append(result, *a)
    }
  }
  return result
}

func stringField(m map[string]any, keys ...string) (string, bool) {
  for _, key := range keys {
    if v, ok := m[key]; ok {
      switch t := v.(type) {
      case string:
        return t, true
      case fmt.Stringer:
        return t.String(), true
      case float64:
        return strconv.FormatFloat(t, 'f', -1, 64), true
      case int:
        return strconv.Itoa(t), true
      case int64:
        return strconv.FormatInt(t, 10), true
      }
      return fmt.Sprint(v), true
    }
  }
  return "", false
}

func labelsFromAny(v any) []string {
  arr, ok := v.([]any)
  if !ok {
    return nil
  }
  names := make([]string, 0, len(arr))
  for _, l := range arr {
    if m, ok := l.(map[string]any); ok {
      if n, ok := stringField(m, "name"); ok {
        names = append(names, n)
      }
    }
  }
  return names
}

func (a *baseAdapter) VerifyGit() GitReport {
  gitPath := cmdPath("git")
  if gitPath == "" {
    return GitReport{Found: false, Error: "git not found", InsideStatus: 127}
  }

  insideStatus, insideOut, insideErr := a.capture("git", "rev-parse", "--is-inside-work-tree")
  branchStatus, branchOut, branchErr := a.capture("git", "branch", "--show-current")
  originStatus, originOut, originErr := a.capture("git", "remote", "get-url", "origin")
  insideStr := strings.Split(insideOut, "\n")[0]

  return GitReport{
    Found:          true,
    InsideWorkTree: insideStatus == 0 && insideStr == "true",
    InsideStatus:   insideStatus,
    BranchStatus:   branchStatus,
    OriginStatus:   originStatus,
    Branch:         strings.Split(branchOut, "\n")[0],
    Origin:         strings.Split(originOut, "\n")[0],
    Stderr: map[string]string{
      "inside": strings.TrimRight(insideErr, "\n"),
      "branch": strings.TrimRight(branchErr, "\n"),
      "origin": strings.TrimRight(originErr, "\n"),
    },
  }
}

func cmdPath(tool string) string {
  r := probe.BinaryProbe{Name: tool}.Run(context.Background())
  if r.Status == probe.StatusOK {
    return r.Detail
  }
  return ""
}

// ListComments returns a list of comments on an artifact.
// Default implementation returns unsupported error; adapters should override.
func (a *baseAdapter) ListComments(artifactID string) ([]Comment, error) {
  return nil, &UnsupportedError{CLI: a.Config.CLI.String(), Action: "list_comments"}
}

// UpdateComment updates a specific comment by ID.
// Default implementation returns unsupported error; adapters should override.
func (a *baseAdapter) UpdateComment(commentID, body string) (string, error) {
  return "", &UnsupportedError{CLI: a.Config.CLI.String(), Action: "update_comment"}
}
