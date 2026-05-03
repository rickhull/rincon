package main

import (
  "encoding/json"
  "fmt"
  "os"
  "strings"
)

func mustMarshal(v any) []byte {
  b, err := json.Marshal(v)
  if err != nil {
    fmt.Fprintln(os.Stderr, "fakeglab: marshal error:", err)
    os.Exit(1)
  }
  return b
}

func extractFlag(args []string, flag string) string {
  for i, a := range args {
    if a == flag && i+1 < len(args) {
      return args[i+1]
    }
  }
  return ""
}

func hasFlag(args []string, flag string) bool {
  for _, a := range args {
    if a == flag {
      return true
    }
  }
  return false
}

func main() {
  args := os.Args[1:]
  if len(args) == 0 {
    fmt.Fprintln(os.Stderr, "fakeglab: no args")
    os.Exit(1)
  }

  // glab auth status
  if args[0] == "auth" && len(args) >= 2 && args[1] == "status" {
    fmt.Fprintln(os.Stderr, "gitlab.com")
    fmt.Fprintln(os.Stderr, "  Logged in to gitlab.com as testuser")
    os.Exit(0)
  }

  // glab api /projects?...
  if args[0] == "api" && len(args) >= 2 && strings.HasPrefix(args[1], "/projects") {
    resp := []map[string]any{
      {"path_with_namespace": "testorg/testrepo"},
    }
    fmt.Println(string(mustMarshal(resp)))
    os.Exit(0)
  }

  repo := extractFlag(args, "--repo")
  id := ""
  if len(args) >= 3 {
    id = args[2]
  }

  sub := args[0]

  switch sub {
  case "mr":
    if len(args) < 2 {
      os.Exit(1)
    }
    subcmd := args[1]
    switch subcmd {
    case "view":
      resp := map[string]any{
        "iid":           json.Number(id),
        "title":         "Test MR",
        "description":   "MR body text",
        "state":         "opened",
        "web_url":       "https://gitlab.com/" + repo + "/-/merge_requests/" + id,
        "source_branch": "feature-branch",
        "target_branch": "main",
        "labels":        []any{},
      }
      fmt.Println(string(mustMarshal(resp)))
    case "list":
      items := []any{
        map[string]any{
          "iid":           json.Number("1"),
          "title":         "Test MR",
          "state":         "opened",
          "source_branch": "feature-branch",
          "web_url":       "https://gitlab.com/" + repo + "/-/merge_requests/1",
        },
      }
      fmt.Println(string(mustMarshal(items)))
    case "create":
      fmt.Println("https://gitlab.com/" + repo + "/-/merge_requests/123")
    case "update":
      fmt.Println("https://gitlab.com/" + repo + "/-/merge_requests/" + id)
    case "close":
      fmt.Println("https://gitlab.com/" + repo + "/-/merge_requests/" + id)
    case "reopen":
      fmt.Println("https://gitlab.com/" + repo + "/-/merge_requests/" + id)
    case "note":
      if len(args) >= 3 && args[2] == "create" {
        fmt.Println("https://gitlab.com/" + repo + "/-/merge_requests/" + id + "#note_1")
      }
    default:
      fmt.Fprintf(os.Stderr, "fakeglab: unknown mr subcmd %s\n", subcmd)
      os.Exit(1)
    }

  case "issue":
    if len(args) < 2 {
      os.Exit(1)
    }
    subcmd := args[1]
    switch subcmd {
    case "view":
      resp := map[string]any{
        "iid":         json.Number(id),
        "title":       "Test Issue",
        "description": "Issue body text",
        "state":       "opened",
        "web_url":     "https://gitlab.com/" + repo + "/-/issues/" + id,
        "labels":      []any{},
      }
      fmt.Println(string(mustMarshal(resp)))
    case "list":
      items := []any{
        map[string]any{
          "iid":         json.Number("1"),
          "title":       "Test Issue",
          "state":       "opened",
          "web_url":     "https://gitlab.com/" + repo + "/-/issues/1",
          "created_at":  "2024-01-01T00:00:00Z",
          "description": "Issue body",
          "labels":      []any{map[string]string{"name": "rincon"}},
        },
      }
      fmt.Println(string(mustMarshal(items)))
    case "create":
      fmt.Println("https://gitlab.com/" + repo + "/-/issues/123")
    case "update":
      fmt.Println("https://gitlab.com/" + repo + "/-/issues/" + id)
    case "close":
      fmt.Println("https://gitlab.com/" + repo + "/-/issues/" + id)
    case "reopen":
      fmt.Println("https://gitlab.com/" + repo + "/-/issues/" + id)
    case "note":
      fmt.Println("https://gitlab.com/" + repo + "/-/issues/" + id + "#note_1")
    default:
      fmt.Fprintf(os.Stderr, "fakeglab: unknown issue subcmd %s\n", subcmd)
      os.Exit(1)
    }

  case "label":
    if len(args) >= 2 && args[1] == "list" {
      labels := []any{
        map[string]any{
          "name":        "rincon",
          "color":       "#0075ca",
          "description": "Rincon managed",
        },
      }
      fmt.Println(string(mustMarshal(labels)))
    }

  case "repo":
    if len(args) >= 2 && args[1] == "view" {
      resp := map[string]any{
        "path_with_namespace": repo,
        "default_branch":      "main",
        "web_url":             "https://gitlab.com/" + repo,
      }
      fmt.Println(string(mustMarshal(resp)))
    }

  default:
    fmt.Fprintf(os.Stderr, "fakeglab: unknown subcommand %s\n", sub)
    os.Exit(1)
  }
}
