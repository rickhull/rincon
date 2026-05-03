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
    fmt.Fprintln(os.Stderr, "fakegh: marshal error:", err)
    os.Exit(1)
  }
  return b
}

func main() {
  args := os.Args[1:]
  if len(args) == 0 {
    fmt.Fprintln(os.Stderr, "fakegh: no args")
    os.Exit(1)
  }

  issueBody := os.Getenv("FAKEGH_ISSUE_BODY")
  if issueBody == "" {
    issueBody = "Issue body"
  }
  labelsMissing := os.Getenv("FAKEGH_LABELS_MISSING") == "1"

  // gh auth status
  if args[0] == "auth" && len(args) >= 2 && args[1] == "status" {
    fmt.Fprintln(os.Stderr, "github.com")
    fmt.Fprintln(os.Stderr, "  Logged in to github.com as testuser")
    fmt.Fprintln(os.Stderr, "  Active account: true")
    os.Exit(0)
  }

  // gh api /user/repos
  if args[0] == "api" && len(args) >= 2 && strings.HasPrefix(args[1], "/user/repos") {
    resp := []map[string]string{
      {"full_name": "testorg/testrepo"},
    }
    fmt.Println(string(mustMarshal(resp)))
    os.Exit(0)
  }

  // Extract --repo value
  repo := ""
  for i, a := range args {
    if a == "--repo" && i+1 < len(args) {
      repo = args[i+1]
    }
  }

  // Extract id (first non-flag arg after subcommand)
  id := ""
  if len(args) >= 3 {
    id = args[2]
  }

  sub := args[0]

  switch sub {
  case "pr":
    if len(args) < 2 {
      os.Exit(1)
    }
    subcmd := args[1]
    switch subcmd {
    case "view":
      resp := map[string]any{
        "number":      json.Number(id),
        "title":       "Test PR",
        "body":        "PR body text",
        "state":       "OPEN",
        "url":         "https://github.com/" + repo + "/pull/" + id,
        "headRefName": "feature-branch",
        "baseRefName": "main",
        "labels":      []any{},
      }
      fmt.Println(string(mustMarshal(resp)))
    case "list":
      items := []any{
        map[string]any{
          "number":      json.Number("1"),
          "title":       "Test PR",
          "state":       "OPEN",
          "headRefName": "feature-branch",
          "url":         "https://github.com/" + repo + "/pull/1",
        },
      }
      fmt.Println(string(mustMarshal(items)))
    case "create":
      fmt.Println("https://github.com/" + repo + "/pull/123")
    case "edit":
      fmt.Println("https://github.com/" + repo + "/pull/" + id)
    case "close":
      fmt.Println("https://github.com/" + repo + "/pull/" + id)
    case "reopen":
      fmt.Println("https://github.com/" + repo + "/pull/" + id)
    case "comment":
      fmt.Println("https://github.com/" + repo + "/pull/" + id + "#issuecomment-1")
    default:
      fmt.Fprintf(os.Stderr, "fakegh: unknown pr subcmd %s\n", subcmd)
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
        "number": json.Number(id),
        "title":  "Test Issue",
        "body":   "Issue body text",
        "state":  "OPEN",
        "url":    "https://github.com/" + repo + "/issues/" + id,
        "labels": []any{},
      }
      fmt.Println(string(mustMarshal(resp)))
    case "list":
      hasSearch := false
      for _, a := range args {
        if a == "--search" {
          hasSearch = true
        }
      }
      if hasSearch {
        searchBody := os.Getenv("FAKEGH_SEARCH_BODY")
        if searchBody == "" {
          searchBody = issueBody
        }
        items := []any{
          map[string]any{
            "number":    json.Number("2"),
            "title":     "Search Result",
            "state":     "OPEN",
            "url":       "https://github.com/" + repo + "/issues/2",
            "createdAt": "2024-01-02T00:00:00Z",
            "body":      searchBody,
            "labels":    []any{map[string]string{"name": "rincon"}},
          },
        }
        fmt.Println(string(mustMarshal(items)))
        os.Exit(0)
      }
      items := []any{
        map[string]any{
          "number":    json.Number("1"),
          "title":     "Test Issue",
          "state":     "OPEN",
          "url":       "https://github.com/" + repo + "/issues/1",
          "createdAt": "2024-01-01T00:00:00Z",
          "body":      issueBody,
          "labels":    []any{map[string]string{"name": "rincon"}},
        },
      }
      fmt.Println(string(mustMarshal(items)))
    case "create":
      fmt.Println("https://github.com/" + repo + "/issues/123")
    case "edit":
      fmt.Println("https://github.com/" + repo + "/issues/" + id)
    case "close":
      fmt.Println("https://github.com/" + repo + "/issues/" + id)
    case "reopen":
      fmt.Println("https://github.com/" + repo + "/issues/" + id)
    case "comment":
      fmt.Println("https://github.com/" + repo + "/issues/" + id + "#issuecomment-1")
    default:
      fmt.Fprintf(os.Stderr, "fakegh: unknown issue subcmd %s\n", subcmd)
      os.Exit(1)
    }

  case "label":
    if len(args) >= 2 && args[1] == "list" {
      if labelsMissing {
        fmt.Println("[]")
        os.Exit(0)
      }
      labels := []any{
        map[string]any{
          "name":        "rincon",
          "color":       "0075ca",
          "description": "Rincon managed",
          "url":         "",
        },
      }
      fmt.Println(string(mustMarshal(labels)))
    }
    if len(args) >= 2 && args[1] == "create" {
      fmt.Println("rincon")
      os.Exit(0)
    }

  case "repo":
    if len(args) >= 2 && args[1] == "view" {
      resp := map[string]any{
        "nameWithOwner":    repo,
        "viewerPermission": "admin",
        "isPrivate":        false,
        "defaultBranchRef": map[string]any{"name": "main"},
        "url":              "https://github.com/" + repo,
      }
      fmt.Println(string(mustMarshal(resp)))
    }

  default:
    fmt.Fprintf(os.Stderr, "fakegh: unknown subcommand %s\n", sub)
    os.Exit(1)
  }
}
