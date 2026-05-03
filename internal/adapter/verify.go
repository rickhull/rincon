package adapter

import (
  "encoding/json"
  "strings"

  "github.com/rickhull/rincon/internal/auth"
  "github.com/rickhull/rincon/internal/diagnostics"
)

func (a *GHAdapter) StatusBase() StatusBaseReport {
  return a.baseAdapter.StatusBase(a.RepoSelector())
}

func (a *GHAdapter) StatusTools() StatusToolsReport {
  return a.baseAdapter.StatusTools("gh", "jq", "git")
}

func (a *GHAdapter) VerifyAuth() AuthReport {
  host := a.Config.Host
  if host == "" {
    host = "github.com"
  }

  ghPath := diagnostics.CmdPath("gh")
  if ghPath == "" {
    return AuthReport{Host: host, OK: false, Status: 127, Error: "gh not found"}
  }

  if token, err := auth.EnsureToken(); err == nil && token != "" {
    return AuthReport{
      Host:       host,
      OK:         true,
      Status:     0,
      Active:     true,
      TokenValid: true,
      Account:    "github-app",
      Stdout:     "GH_TOKEN available via environment or Rincon GitHub App minting",
    }
  }

  exitCode, _, errStr := a.capture("gh", "auth", "status", "--hostname", host)

  account := ""
  active := false
  tokenValid := true

  for _, line := range strings.Split(errStr, "\n") {
    line = strings.TrimSpace(line)
    if idx := strings.Index(line, "account "); idx >= 0 {
      after := line[idx+8:]
      if spIdx := strings.IndexByte(after, ' '); spIdx >= 0 {
        account = after[:spIdx]
      } else {
        account = strings.TrimRight(after, "\n")
      }
    }
    if strings.Contains(line, "Active account: true") {
      active = true
    }
    lower := strings.ToLower(line)
    if strings.Contains(lower, "token") && strings.Contains(lower, "invalid") ||
      strings.Contains(lower, "failed to log in") {
      tokenValid = false
    }
  }

  return AuthReport{
    Host:       host,
    OK:         exitCode == 0,
    Status:     exitCode,
    Active:     active,
    TokenValid: tokenValid,
    Account:    account,
    Stderr:     strings.TrimRight(errStr, "\n"),
  }
}

func (a *GHAdapter) VerifyGit() GitReport {
  return a.baseAdapter.VerifyGit()
}

func (a *GHAdapter) VerifyRepo() RepoReport {
  if a.Config.Repo == "" {
    return RepoReport{RepoPresent: false, OK: false, Error: "repo not provided"}
  }

  if diagnostics.CmdPath("gh") == "" {
    return RepoReport{RepoPresent: true, RepoSelector: a.RepoSelector(), OK: false, Status: 127, Error: "gh not found"}
  }

  repoArg := a.RepoSelector()
  out, err := a.gh("repo", "view", repoArg,
    "--json", "nameWithOwner,viewerPermission,isPrivate,defaultBranchRef,url")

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

func (a *GHAdapter) VerifyLabel() LabelReport {
  if a.Config.Repo == "" {
    return LabelReport{RepoPresent: false, Label: a.Config.Label, OK: false, Error: "repo not provided"}
  }

  if a.Config.Label == "" {
    return LabelReport{RepoPresent: true, Configured: false, OK: false, Error: "label not configured"}
  }

  if diagnostics.CmdPath("gh") == "" {
    return LabelReport{RepoPresent: true, Configured: true, OK: false, Status: 127, Error: "gh not found"}
  }

  repoArg := a.RepoSelector()
  out, err := a.gh("label", "list", "--repo", repoArg, "--json", "name", "-L", "100")
  if err != nil {
    // gh label list exits 0 if no labels, but may error on older gh
    // If no output, assume 0 labels
  }

  var labels []map[string]any
  if jsonErr := json.Unmarshal([]byte(out), &labels); jsonErr != nil {
    return LabelReport{RepoPresent: true, Configured: true, OK: false, Label: a.Config.Label, Exists: false, Error: jsonErr.Error()}
  }

  for _, l := range labels {
    if name, ok := l["name"].(string); ok && name == a.Config.Label {
      return LabelReport{RepoPresent: true, Configured: true, OK: true, Label: a.Config.Label, Exists: true, Labels: labels}
    }
  }
  return LabelReport{RepoPresent: true, Configured: true, OK: false, Label: a.Config.Label, Exists: false, Labels: labels}
}

func (a *GHAdapter) VerifyAll() VerifyAllReport {
  return assembleVerifyAll(a.StatusBase(), a.StatusTools(), a.VerifyAuth(), a.VerifyGit(), a.VerifyRepo(), a.VerifyLabel())
}

func (a *GHAdapter) ListRepos() ([]string, error) {
  out, err := a.gh("api", "/user/repos", "--jq", ".[].full_name")
  if err != nil {
    return nil, err
  }
  if out == "" {
    return nil, nil
  }
  return strings.Split(out, "\n"), nil
}
