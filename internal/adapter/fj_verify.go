package adapter

import (
  "fmt"
  "net/http"
  "strings"
)

func (a *FJAdapter) StatusBase() StatusBaseReport {
  return a.baseAdapter.StatusBase(a.RepoSelector())
}

func (a *FJAdapter) StatusTools() StatusToolsReport {
  return a.baseAdapter.StatusTools("fj", "git")
}

func (a *FJAdapter) VerifyAuth() AuthReport {
  host := strings.TrimRight(strings.TrimPrefix(strings.TrimPrefix(a.Config.Host, "https://"), "http://"), "/")
  if host == "" {
    host = "codeberg.org"
  }

  if token := a.authToken(); token == "" {
    return AuthReport{
      Host:   host,
      OK:     false,
      Status: 1,
      Error:  "no fj key for host; run fj auth login -H <host> or fj auth add-key -H <host>",
    }
  }

  var user map[string]any
  status, body, err := a.api(http.MethodGet, "/user", nil, nil, &user)
  if err != nil {
    return AuthReport{
      Host:   host,
      OK:     false,
      Status: status,
      Stderr: body,
      Error:  err.Error(),
    }
  }
  return AuthReport{Host: host, OK: true, Status: status, User: user}
}

func (a *FJAdapter) VerifyGit() GitReport {
  return a.baseAdapter.VerifyGit()
}

func (a *FJAdapter) VerifyRepo() RepoReport {
  if a.Config.Repo == "" {
    return RepoReport{RepoPresent: false, OK: false, Error: "repo not provided"}
  }
  path, err := a.repoPath("")
  if err != nil {
    return RepoReport{RepoPresent: true, OK: false, Error: err.Error()}
  }
  var repoJSON map[string]any
  status, body, err := a.api(http.MethodGet, path, nil, nil, &repoJSON)
  if err != nil {
    return RepoReport{
      RepoPresent:  true,
      OK:           false,
      RepoSelector: a.RepoSelector(),
      Status:       status,
      Stderr:       body,
    }
  }
  return RepoReport{RepoPresent: true, OK: true, RepoSelector: a.RepoSelector(), Repo: repoJSON}
}

func (a *FJAdapter) VerifyLabel() LabelReport {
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
  status, body, err := a.api(http.MethodGet, path, nil, nil, &labels)
  if err != nil {
    return LabelReport{
      RepoPresent: true,
      Configured:  true,
      OK:          false,
      Label:       a.Config.Label,
      Status:      status,
      Stderr:      body,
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

func (a *FJAdapter) VerifyAll() VerifyAllReport {
  return assembleVerifyAll(a.StatusBase(), a.StatusTools(), a.VerifyAuth(), a.VerifyGit(), a.VerifyRepo(), a.VerifyLabel())
}

func (a *FJAdapter) ListRepos() ([]string, error) {
  var repos []map[string]any
  _, _, err := a.api(http.MethodGet, "/user/repos", nil, nil, &repos)
  if err != nil {
    return nil, fmt.Errorf("forgejo user repos: %w", err)
  }
  names := make([]string, 0, len(repos))
  for _, repo := range repos {
    if fullName, ok := repo["full_name"].(string); ok {
      names = append(names, fullName)
    }
  }
  return names, nil
}
