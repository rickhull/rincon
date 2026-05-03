package adapter

import (
  "fmt"
  "net/url"
)

func (a *TeaAdapter) StatusBase() StatusBaseReport {
  return a.baseAdapter.StatusBase(a.RepoSelector())
}

func (a *TeaAdapter) StatusTools() StatusToolsReport {
  return a.baseAdapter.StatusTools("tea", "git")
}

func (a *TeaAdapter) VerifyAuth() AuthReport {
  var user map[string]any
  raw, err := a.api("GET", "/user", nil, nil, &user)
  status := 0
  if err != nil {
    status = 1
  }
  return AuthReport{
    Host:   a.Config.Host,
    OK:     err == nil,
    Status: status,
    User:   user,
    Stderr: raw,
  }
}

func (a *TeaAdapter) VerifyGit() GitReport {
  return a.baseAdapter.VerifyGit()
}

func (a *TeaAdapter) VerifyRepo() RepoReport {
  if a.Config.Repo == "" {
    return RepoReport{RepoPresent: false, OK: false, Error: "repo not provided"}
  }
  path, err := a.repoPath("")
  if err != nil {
    return RepoReport{RepoPresent: true, OK: false, Error: err.Error()}
  }
  var repoJSON map[string]any
  raw, err := a.api("GET", path, nil, nil, &repoJSON)
  if err != nil {
    return RepoReport{
      RepoPresent:  true,
      OK:           false,
      RepoSelector: a.RepoSelector(),
      Stderr:       raw,
    }
  }
  return RepoReport{RepoPresent: true, OK: true, RepoSelector: a.RepoSelector(), Repo: repoJSON}
}

func (a *TeaAdapter) VerifyLabel() LabelReport {
  if a.Config.Repo == "" {
    return LabelReport{RepoPresent: false, Label: a.Config.Label, OK: false, Error: "repo not provided"}
  }
  if a.Config.Label == "" {
    return LabelReport{RepoPresent: true, Configured: false, OK: false, Error: "label not configured"}
  }
  path, err := a.repoPath("/labels")
  if err != nil {
    return LabelReport{RepoPresent: true, Configured: true, OK: false, Error: err.Error()}
  }
  var labels []map[string]any
  raw, err := a.api("GET", path, nil, nil, &labels)
  if err != nil {
    return LabelReport{
      RepoPresent: true,
      Configured:  true,
      OK:          false,
      Label:       a.Config.Label,
      Stderr:      raw,
    }
  }
  exists := false
  for _, l := range labels {
    if name, ok := l["name"].(string); ok && name == a.Config.Label {
      exists = true
    }
  }
  return LabelReport{RepoPresent: true, Configured: true, OK: true, Label: a.Config.Label, Exists: exists, Labels: labels}
}

func (a *TeaAdapter) VerifyAll() VerifyAllReport {
  return assembleVerifyAll(a.StatusBase(), a.StatusTools(), a.VerifyAuth(), a.VerifyGit(), a.VerifyRepo(), a.VerifyLabel())
}

func (a *TeaAdapter) ListRepos() ([]string, error) {
  q := url.Values{}
  q.Set("limit", "100")
  var repos []map[string]any
  if _, err := a.api("GET", "/user/repos", q, nil, &repos); err != nil {
    return nil, fmt.Errorf("tea api /user/repos: %w", err)
  }
  names := make([]string, 0, len(repos))
  for _, repo := range repos {
    if fullName, ok := repo["full_name"].(string); ok {
      names = append(names, fullName)
    }
  }
  return names, nil
}
