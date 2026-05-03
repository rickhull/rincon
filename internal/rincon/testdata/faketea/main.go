package main

import (
  "encoding/json"
  "fmt"
  "net/url"
  "os"
  "strings"
)

func mustMarshal(v any) []byte {
  b, err := json.Marshal(v)
  if err != nil {
    fmt.Fprintln(os.Stderr, "faketea: marshal error:", err)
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

func main() {
  args := os.Args[1:]
  if len(args) == 0 {
    fmt.Fprintln(os.Stderr, "faketea: no args")
    os.Exit(1)
  }
  if args[0] == "--version" {
    fmt.Println("tea version 0.10.1")
    return
  }
  if args[0] != "api" || len(args) < 2 {
    fmt.Fprintf(os.Stderr, "faketea: unsupported args %v\n", args)
    os.Exit(1)
  }

  endpoint := args[1]
  method := extractFlag(args, "--method")
  if method == "" {
    method = "GET"
  }
  data := extractFlag(args, "--data")

  path, query := splitEndpoint(endpoint)
  repo := "OWNER/REPO"

  switch {
  case method == "GET" && path == "/user":
    fmt.Println(string(mustMarshal(map[string]any{"login": "testuser"})))

  case method == "GET" && path == "/user/repos":
    fmt.Println(string(mustMarshal([]any{map[string]any{"full_name": repo}})))

  case method == "GET" && path == "/repos/"+repo:
    fmt.Println(string(mustMarshal(map[string]any{
      "full_name":      repo,
      "default_branch": "main",
      "html_url":       "https://gitea.com/" + repo,
    })))

  case method == "GET" && path == "/repos/"+repo+"/labels":
    fmt.Println(string(mustMarshal([]any{
      map[string]any{"id": 1, "name": "rincon"},
      map[string]any{"id": 2, "name": "bug"},
      map[string]any{"id": 3, "name": "wontfix"},
    })))

  case method == "GET" && path == "/repos/"+repo+"/issues":
    if query.Get("type") != "issues" {
      fmt.Fprintf(os.Stderr, "faketea: issue list missing type=issues in %q\n", endpoint)
      os.Exit(1)
    }
    fmt.Println(string(mustMarshal([]any{issue(repo, "42")})))

  case method == "GET" && path == "/repos/"+repo+"/issues/42":
    fmt.Println(string(mustMarshal(issue(repo, "42"))))

  case method == "POST" && path == "/repos/"+repo+"/issues":
    requireDataContains(data, "New Issue")
    requireDataContains(data, "rincon:")
    fmt.Println(string(mustMarshal(issue(repo, "123"))))

  case method == "PATCH" && path == "/repos/"+repo+"/issues/42":
    fmt.Println(string(mustMarshal(issue(repo, "42"))))

  case method == "POST" && path == "/repos/"+repo+"/issues/42/comments":
    requireDataContains(data, "A comment")
    fmt.Println(string(mustMarshal(map[string]any{
      "html_url": "https://gitea.com/" + repo + "/issues/42#comment-1",
      "body":     "A comment",
    })))

  case method == "POST" && path == "/repos/"+repo+"/issues/42/labels":
    fmt.Println(string(mustMarshal(map[string]any{"ok": true})))

  case method == "DELETE" && path == "/repos/"+repo+"/issues/42/labels/3":
    fmt.Println(string(mustMarshal(map[string]any{"ok": true})))

  case method == "GET" && path == "/repos/"+repo+"/pulls":
    fmt.Println(string(mustMarshal([]any{pull(repo, "7")})))

  case method == "GET" && path == "/repos/"+repo+"/pulls/7":
    fmt.Println(string(mustMarshal(pull(repo, "7"))))

  case method == "POST" && path == "/repos/"+repo+"/pulls":
    requireDataContains(data, "New PR")
    requireDataContains(data, "feature")
    fmt.Println(string(mustMarshal(pull(repo, "9"))))

  case method == "PATCH" && path == "/repos/"+repo+"/pulls/7":
    fmt.Println(string(mustMarshal(pull(repo, "7"))))

  default:
    fmt.Fprintf(os.Stderr, "faketea: unhandled %s %s args=%v\n", method, endpoint, args)
    os.Exit(1)
  }
}

func splitEndpoint(endpoint string) (string, url.Values) {
  path, rawQuery, _ := strings.Cut(endpoint, "?")
  query, _ := url.ParseQuery(rawQuery)
  return path, query
}

func requireDataContains(data, needle string) {
  if !strings.Contains(data, needle) {
    fmt.Fprintf(os.Stderr, "faketea: data %q missing %q\n", data, needle)
    os.Exit(1)
  }
}

func issue(repo, id string) map[string]any {
  return map[string]any{
    "id":         json.Number(id),
    "number":     json.Number(id),
    "title":      "Test Issue",
    "body":       "Issue body",
    "state":      "open",
    "html_url":   "https://gitea.com/" + repo + "/issues/" + id,
    "created_at": "2024-01-01T00:00:00Z",
    "labels":     []any{map[string]any{"name": "rincon"}},
  }
}

func pull(repo, id string) map[string]any {
  return map[string]any{
    "id":         json.Number(id),
    "number":     json.Number(id),
    "title":      "Test PR",
    "body":       "PR body",
    "state":      "open",
    "html_url":   "https://gitea.com/" + repo + "/pulls/" + id,
    "created_at": "2024-01-02T00:00:00Z",
    "base":       map[string]any{"ref": "main"},
    "head":       map[string]any{"ref": "feature"},
    "labels":     []any{},
  }
}
