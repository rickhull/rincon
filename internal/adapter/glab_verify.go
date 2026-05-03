package adapter

import (
  "encoding/json"
  "fmt"
  "strings"

  "github.com/rickhull/rincon/internal/diagnostics"
)

func (a *GLabAdapter) StatusBase() StatusBaseReport {
  return a.baseAdapter.StatusBase(a.RepoSelector())
}

func (a *GLabAdapter) StatusTools() StatusToolsReport {
  return a.baseAdapter.StatusTools("glab", "jq", "git")
}

func (a *GLabAdapter) VerifyAuth() AuthReport {
  host := a.Config.Host
  if host == "" {
    host = "gitlab.com"
  }

  glabPath := diagnostics.CmdPath("glab")
  if glabPath == "" {
    return AuthReport{Host: host, OK: false, Status: 127, Error: "glab not found"}
  }

  exitCode, out, errStr := a.capture("glab", "auth", "status")
  return AuthReport{
    Host:   host,
    OK:     exitCode == 0,
    Status: exitCode,
    Stdout: strings.TrimRight(out, "\n"),
    Stderr: strings.TrimRight(errStr, "\n"),
  }
}

func (a *GLabAdapter) VerifyGit() GitReport {
  return a.baseAdapter.VerifyGit()
}

func (a *GLabAdapter) VerifyRepo() RepoReport {
  if a.Config.Repo == "" {
    return RepoReport{RepoPresent: false, OK: false, Error: "repo not provided"}
  }

  if diagnostics.CmdPath("glab") == "" {
    return RepoReport{RepoPresent: true, Repo: map[string]any{"name": a.Config.Repo}, OK: false, Status: 127, Error: "glab not found"}
  }

  repoArg := a.RepoSelector()
  out, err := a.glab("repo", "view", repoArg, "--output", "json")

  if err == nil {
    var repoJSON map[string]any
    jsonErr := json.Unmarshal([]byte(out), &repoJSON)
    if jsonErr == nil {
      return RepoReport{RepoPresent: true, OK: true, RepoSelector: repoArg, Repo: repoJSON}
    }
    return RepoReport{RepoPresent: true, OK: false, RepoSelector: repoArg, Error: jsonErr.Error()}
  }

  return RepoReport{RepoPresent: true, OK: false, RepoSelector: repoArg, Stderr: out}
}

func (a *GLabAdapter) VerifyLabel() LabelReport {
  if a.Config.Repo == "" {
    return LabelReport{RepoPresent: false, Label: a.Config.Label, OK: false, Error: "repo not provided"}
  }

  if a.Config.Label == "" {
    return LabelReport{RepoPresent: true, Configured: false, OK: false, Error: "label not configured"}
  }

  repoArg := a.RepoSelector()
  out, err := a.glab("label", "list", "--repo", repoArg, "--output", "json")

  if err != nil {
    return LabelReport{RepoPresent: true, Configured: true, OK: false, Label: a.Config.Label, Stderr: out}
  }

  if out == "" {
    out = "[]"
  }

  var labels []map[string]any
  if jsonErr := json.Unmarshal([]byte(out), &labels); jsonErr != nil {
    return LabelReport{RepoPresent: true, Configured: true, OK: false, Label: a.Config.Label, Error: jsonErr.Error()}
  }

  exists := false
  for _, l := range labels {
    if name, ok := l["name"].(string); ok && name == a.Config.Label {
      exists = true
    }
  }

  return LabelReport{RepoPresent: true, Configured: true, OK: true, Label: a.Config.Label, Exists: exists, Labels: labels}
}

func (a *GLabAdapter) VerifyAll() VerifyAllReport {
  return assembleVerifyAll(a.StatusBase(), a.StatusTools(), a.VerifyAuth(), a.VerifyGit(), a.VerifyRepo(), a.VerifyLabel())
}

func (a *GLabAdapter) ListRepos() ([]string, error) {
  out, err := a.glab("api", "/projects?membership=true&per_page=100")
  if err != nil {
    return nil, fmt.Errorf("glab api /projects: %w", err)
  }
  if out == "" {
    return nil, nil
  }
  var projects []map[string]any
  if err := json.Unmarshal([]byte(out), &projects); err != nil {
    return nil, fmt.Errorf("json parse: %w", err)
  }
  names := make([]string, 0, len(projects))
  for _, p := range projects {
    if path, ok := p["path_with_namespace"].(string); ok {
      names = append(names, path)
    }
  }
  return names, nil
}
