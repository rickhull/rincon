package diagnostics

import (
  "context"
  "fmt"
  "io"
  "os"
  "os/exec"
  "path/filepath"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/forge"
  "github.com/rickhull/rincon/internal/git"
  "github.com/rickhull/rincon/internal/probe"
  "github.com/rickhull/rincon/internal/readiness"
)

// RemoteInfo holds parsed git remote data and any matched forge metadata.
type RemoteInfo struct {
  Remote   string
  URL      string
  Hostname string
  Repo     string
  Forge    forge.Metadata
  Known    bool
}

// remotePriority is the ordered list of remote names used by SelectForge.
// Earlier entries win. Names not in this list rank below all listed names,
// ordered by their natural position in git's output.
//
// Rationale:
//
//  rincon   — explicit rincon-designated remote; unambiguous intent
//  origin   — git's conventional primary remote; overwhelmingly common
//  upstream — standard name for a fork's source (GitHub/GitLab fork workflows)
//  main     — used as a primary remote name in some centralized workflows
//  central  — centralized VCS migration convention
//  master   — rare as a remote name but occasionally appears
var remotePriority = []string{
  "rincon",
  "origin",
  "upstream",
  "main",
  "central",
  "master",
}

// DetectForge scans all git remotes and returns those that match a known forge
// in the order git reports them. Use SelectForge to pick the best candidate
// when multiple are returned.
//
// Callers should inspect the length of the result:
//
//  0  — no known forge detected; manual configuration required
//  1  — unambiguous; use candidates[0]
//  >1 — multiple matches; pass to SelectForge
func DetectForge() ([]RemoteInfo, error) {
  names, err := git.Remotes()
  if err != nil {
    return nil, err
  }
  var candidates []RemoteInfo
  for _, name := range names {
    if info := AnalyzeRemote(name); info.Known {
      candidates = append(candidates, info)
    }
  }
  return candidates, nil
}

// SelectForge picks the best candidate from a non-empty list of known-forge
// remotes using remotePriority. The first remote whose name appears earliest
// in the priority list wins. If no remote name is in the list, the first
// candidate is returned.
//
// Returns nil only when candidates is empty.
func SelectForge(candidates []RemoteInfo) *RemoteInfo {
  if len(candidates) == 0 {
    return nil
  }
  for _, name := range remotePriority {
    for i := range candidates {
      if candidates[i].Remote == name {
        return &candidates[i]
      }
    }
  }
  return &candidates[0]
}

// AnalyzeRemote fetches the URL for the named remote and resolves it against
// known forges.
func AnalyzeRemote(name string) RemoteInfo {
  info := RemoteInfo{Remote: name}
  url, err := git.RemoteURL(name)
  if err != nil {
    return info
  }
  info.URL = url
  info.Hostname, info.Repo = git.ParseRemoteURL(url)
  if info.Hostname == "" {
    return info
  }
  if m, ok, err := forge.LookupHostname(info.Hostname); err == nil && ok {
    info.Forge = m
    info.Known = true
  }
  return info
}

func CmdPath(tool string) string {
  r := probe.BinaryProbe{Name: tool}.Run(context.Background())
  if r.Status == probe.StatusOK {
    return r.Detail
  }
  return ""
}

func PrintTools(w io.Writer) {
  tools := readiness.ProbeTools(readiness.ToolNames)
  for _, name := range readiness.ToolNames {
    t := tools[name]
    if t.Available {
      fmt.Fprintf(w, "%s: %s\n", name, t.Path)
    } else {
      fmt.Fprintf(w, "%s: not found\n", name)
    }
  }
}

func PrintDiagnostics(w io.Writer, cfg *cli.Config) {
  userName := os.Getenv("USER")
  if userName == "" {
    if out, err := exec.Command("id", "-un").Output(); err == nil {
      userName = strings.TrimSpace(string(out))
    }
  }
  if userName == "" {
    userName = "unknown"
  }

  homeDir, _ := os.UserHomeDir()
  xdgHome := os.Getenv("XDG_CONFIG_HOME")
  if xdgHome == "" {
    xdgHome = filepath.Join(homeDir, ".config")
  }
  rinconConfigDir := filepath.Join(xdgHome, "rincon")
  pemPath := os.Getenv("RINCON_GH_APP_PEM_FILE")
  if pemPath == "" {
    pemPath = filepath.Join(rinconConfigDir, "rincon.pem")
  }
  envPath := os.Getenv("RINCON_ENV_FILE")
  if envPath == "" {
    envPath = filepath.Join(rinconConfigDir, "rincon.config")
  }
  unitDir := filepath.Join(xdgHome, "systemd", "user")
  adapterPath := ""
  if cfg.CLI != "" {
    adapterPath = "bin/" + cfg.CLI.String() + ".sh"
  }

  fmt.Fprintln(w, "Rincon Diagnostics")
  fmt.Fprintln(w, "")
  fmt.Fprintf(w, "user: %s\n", userName)
  fmt.Fprintf(w, "forge: %s\n", cfg.Forge.String())
  fmt.Fprintf(w, "host: %s\n", cfg.Host)
  fmt.Fprintf(w, "cli: %s\n", cfg.CLI.String())
  fmt.Fprintln(w, "")

  project := readiness.Project(cfg)
  fmt.Fprintln(w, "[project]")
  if project.Root == "" {
    fmt.Fprintln(w, "root: not discovered")
  } else {
    fmt.Fprintf(w, "root: %s\n", project.Root)
    fmt.Fprintf(w, "config_path: %s\n", project.ConfigPath)
    fmt.Fprintf(w, "config_found: %s\n", yesNo(project.ConfigFound))
    if project.GitRoot != "" {
      fmt.Fprintf(w, "git_root: %s\n", project.GitRoot)
    } else {
      fmt.Fprintln(w, "git_root: not found")
    }
  }
  fmt.Fprintln(w, "")

  fp := func(path string, check probe.FileCheck) string {
    return yesNo(probe.FileProbe{Path: path, Check: check}.Run(context.Background()).Status == probe.StatusOK)
  }

  fmt.Fprintln(w, "[paths]")
  fmt.Fprintf(w, "xdg_config_home: %s\n", xdgHome)
  fmt.Fprintf(w, "rincon_config_dir: %s\n", rinconConfigDir)
  fmt.Fprintf(w, "gh_app_pem_file: %s\n", pemPath)
  fmt.Fprintf(w, "rincon_env_file: %s\n", envPath)
  fmt.Fprintf(w, "user_unit_dir: %s\n", unitDir)
  fmt.Fprintf(w, "rincon_config_dir_exists: %s\n", fp(rinconConfigDir, probe.CheckDir))
  fmt.Fprintf(w, "rincon_config_dir_writable: %s\n", fp(rinconConfigDir, probe.CheckWritable))
  fmt.Fprintf(w, "gh_app_pem_readable: %s\n", fp(pemPath, probe.CheckReadable))
  fmt.Fprintf(w, "gh_app_pem_exists: %s\n", fp(pemPath, probe.CheckExists))
  fmt.Fprintf(w, "rincon_env_readable: %s\n", fp(envPath, probe.CheckReadable))
  fmt.Fprintf(w, "rincon_env_exists: %s\n", fp(envPath, probe.CheckExists))
  fmt.Fprintf(w, "gh_token_present: %s\n", yesNo(probe.EnvProbe{Name: "GH_TOKEN"}.Run(context.Background()).Status == probe.StatusOK))
  fmt.Fprintf(w, "user_unit_dir_exists: %s\n", fp(unitDir, probe.CheckDir))
  fmt.Fprintln(w, "")

  fmt.Fprintln(w, "[tools]")
  diagnosticTools := []string{"gh", "jq", "just", "openssl", "curl", "systemctl", "loginctl"}
  tools := readiness.ProbeTools(diagnosticTools)
  for _, name := range diagnosticTools {
    t := tools[name]
    if t.Available {
      fmt.Fprintf(w, "%s: %s\n", name, t.Path)
    } else {
      fmt.Fprintf(w, "%s: missing\n", name)
    }
  }
  fmt.Fprintln(w, "")

  fmt.Fprintln(w, "[systemd-user]")
  systemctlP := CmdPath("systemctl")
  if systemctlP != "" {
    if out, err := exec.Command("systemctl", "--user", "is-system-running").Output(); err == nil {
      fmt.Fprintf(w, "user_manager_state: %s\n", strings.TrimSpace(string(out)))
    } else {
      fmt.Fprintln(w, "user_manager_state: unavailable")
    }
  } else {
    fmt.Fprintln(w, "user_manager_state: systemctl-missing")
  }
  loginctlP := CmdPath("loginctl")
  if loginctlP != "" {
    if out, err := exec.Command("loginctl", "show-user", userName, "-p", "Linger", "--value").Output(); err == nil {
      linger := strings.TrimSpace(string(out))
      if linger != "" {
        fmt.Fprintf(w, "linger_enabled: %s\n", linger)
      } else {
        fmt.Fprintln(w, "linger_enabled: unknown")
      }
    } else {
      fmt.Fprintln(w, "linger_enabled: unknown")
    }
  } else {
    fmt.Fprintln(w, "linger_enabled: loginctl-missing")
  }
  fmt.Fprintln(w, "")

  fmt.Fprintln(w, "[git]")
  remote := AnalyzeRemote("origin")
  if remote.URL == "" {
    fmt.Fprintln(w, "origin: not found")
  } else {
    fmt.Fprintf(w, "origin: %s\n", remote.URL)
    fmt.Fprintf(w, "origin.hostname: %s\n", remote.Hostname)
    fmt.Fprintf(w, "origin.repo: %s\n", remote.Repo)
    if remote.Known {
      fmt.Fprintf(w, "origin.forge: %s\n", remote.Forge.Key)
      fmt.Fprintf(w, "origin.cli: %s\n", remote.Forge.CLI)
    } else {
      fmt.Fprintln(w, "origin.forge: unknown")
    }
  }
  fmt.Fprintln(w, "")

  fmt.Fprintln(w, "[adapter]")
  fmt.Fprintf(w, "expected_adapter: %s\n", adapterPath)
  if adapterPath != "" {
    fmt.Fprintf(w, "adapter_available: %s\n", fp(adapterPath, probe.CheckExecutable))
  } else {
    fmt.Fprintln(w, "adapter_available: no")
  }
}

func yesNo(b bool) string {
  if b {
    return "yes"
  }
  return "no"
}
