package adapter

import (
  "fmt"
  "io"
  "sort"
  "strings"
)

func PrintAuthReport(w io.Writer, report AuthReport) {
  fmt.Fprintf(w, "host:        %s\n", report.Host)
  fmt.Fprintf(w, "ok:          %s\n", yesNo(report.OK))
  fmt.Fprintf(w, "status:      %d\n", report.Status)
  if report.Account != "" {
    fmt.Fprintf(w, "account:     %s\n", report.Account)
  }
  if report.Active || report.Account != "" {
    fmt.Fprintf(w, "active:      %s\n", yesNo(report.Active))
  }
  if report.TokenValid || report.Account != "" {
    fmt.Fprintf(w, "token_valid: %s\n", yesNo(report.TokenValid))
  }
  if report.Error != "" {
    fmt.Fprintf(w, "error:       %s\n", report.Error)
  }
  if report.Stdout != "" {
    fmt.Fprintf(w, "stdout:      %s\n", singleLine(report.Stdout))
  }
  if report.Stderr != "" {
    fmt.Fprintf(w, "stderr:      %s\n", singleLine(report.Stderr))
  }
  if len(report.User) > 0 {
    fmt.Fprintln(w, "user:")
    printMap(w, report.User)
  }
}

func PrintGitReport(w io.Writer, report GitReport) {
  fmt.Fprintf(w, "git_found:         %s\n", yesNo(report.Found))
  fmt.Fprintf(w, "inside_work_tree:  %s\n", yesNo(report.InsideWorkTree))
  fmt.Fprintf(w, "inside_status:     %d\n", report.InsideStatus)
  fmt.Fprintf(w, "branch_status:     %d\n", report.BranchStatus)
  fmt.Fprintf(w, "origin_status:     %d\n", report.OriginStatus)
  if report.Branch != "" {
    fmt.Fprintf(w, "branch:            %s\n", report.Branch)
  }
  if report.Origin != "" {
    fmt.Fprintf(w, "origin:            %s\n", report.Origin)
  }
  if report.Error != "" {
    fmt.Fprintf(w, "error:             %s\n", report.Error)
  }
  for _, key := range []string{"inside", "branch", "origin"} {
    if s := strings.TrimSpace(report.Stderr[key]); s != "" {
      fmt.Fprintf(w, "stderr.%s:       %s\n", key, singleLine(s))
    }
  }
}

func PrintRepoReport(w io.Writer, report RepoReport) {
  fmt.Fprintf(w, "repo_present:   %s\n", yesNo(report.RepoPresent))
  fmt.Fprintf(w, "ok:             %s\n", yesNo(report.OK))
  if report.RepoSelector != "" {
    fmt.Fprintf(w, "repo_selector:  %s\n", report.RepoSelector)
  }
  if report.Status != 0 {
    fmt.Fprintf(w, "status:         %d\n", report.Status)
  }
  if report.Configured {
    fmt.Fprintf(w, "configured:     %s\n", yesNo(report.Configured))
  }
  if report.Error != "" {
    fmt.Fprintf(w, "error:          %s\n", report.Error)
  }
  if report.Stderr != "" {
    fmt.Fprintf(w, "stderr:         %s\n", singleLine(report.Stderr))
  }
  if len(report.Repo) > 0 {
    fmt.Fprintln(w, "repo:")
    printMap(w, report.Repo)
  }
}

func PrintLabelReport(w io.Writer, report LabelReport) {
  fmt.Fprintf(w, "repo_present:  %s\n", yesNo(report.RepoPresent))
  fmt.Fprintf(w, "configured:    %s\n", yesNo(report.Configured))
  fmt.Fprintf(w, "ok:            %s\n", yesNo(report.OK))
  if report.Label != "" {
    fmt.Fprintf(w, "label:         %s\n", report.Label)
  }
  if report.Label != "" || report.Exists {
    fmt.Fprintf(w, "exists:        %s\n", yesNo(report.Exists))
  }
  if report.Status != 0 {
    fmt.Fprintf(w, "status:        %d\n", report.Status)
  }
  if report.Error != "" {
    fmt.Fprintf(w, "error:         %s\n", report.Error)
  }
  if report.Stderr != "" {
    fmt.Fprintf(w, "stderr:        %s\n", singleLine(report.Stderr))
  }
  if len(report.Labels) > 0 {
    names := make([]string, 0, len(report.Labels))
    for _, item := range report.Labels {
      if name, ok := item["name"].(string); ok && name != "" {
        names = append(names, name)
      }
    }
    sort.Strings(names)
    if len(names) > 0 {
      fmt.Fprintf(w, "labels:        %s\n", strings.Join(names, ", "))
    }
  }
}

func PrintVerifyAllReport(w io.Writer, report VerifyAllReport) {
  fmt.Fprintf(w, "forge:         %s\n", report.Base.Forge)
  fmt.Fprintf(w, "host:          %s\n", report.Base.Host)
  fmt.Fprintf(w, "cli:           %s\n", report.Base.CLI)
  if report.Base.RepoSelector != "" {
    fmt.Fprintf(w, "repo:          %s\n", report.Base.RepoSelector)
  }
  fmt.Fprintln(w)
  fmt.Fprintln(w, "tools")
  printToolsReport(w, report.Tools)
  fmt.Fprintln(w)
  fmt.Fprintln(w, "auth")
  PrintAuthReport(w, report.Auth)
  fmt.Fprintln(w)
  fmt.Fprintln(w, "git")
  PrintGitReport(w, report.Git)
  fmt.Fprintln(w)
  fmt.Fprintln(w, "repo")
  PrintRepoReport(w, report.Repo)
  fmt.Fprintln(w)
  fmt.Fprintln(w, "label")
  PrintLabelReport(w, report.Label)
}

func printToolsReport(w io.Writer, report StatusToolsReport) {
  names := make([]string, 0, len(report))
  for name := range report {
    names = append(names, name)
  }
  sort.Strings(names)
  fmt.Fprintln(w, "name   found status path")
  for _, name := range names {
    item := report[name]
    status := "-"
    if item.Found {
      status = fmt.Sprintf("%d", item.Status)
    }
    path := "-"
    if item.Path != "" {
      path = item.Path
    }
    fmt.Fprintf(w, "%-6s %-5s %-6s %s\n", name, yesNo(item.Found), status, path)
    if item.Version != "" {
      fmt.Fprintf(w, "  version: %s\n", item.Version)
    }
    if item.Stderr != "" {
      fmt.Fprintf(w, "  stderr:  %s\n", singleLine(item.Stderr))
    }
  }
}

func printMap(w io.Writer, m map[string]any) {
  keys := make([]string, 0, len(m))
  for k := range m {
    keys = append(keys, k)
  }
  sort.Strings(keys)
  for _, k := range keys {
    fmt.Fprintf(w, "  %s: %v\n", k, m[k])
  }
}

func yesNo(v bool) string {
  if v {
    return "yes"
  }
  return "no"
}

func singleLine(s string) string {
  return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}
