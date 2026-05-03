package adapter

import (
  "bytes"
  "encoding/json"
  "io"
  "net/http"
  "os"
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
  return f(r)
}

func testFJConfig(host string) *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = "codeberg"
  cfg.Host = host
  cfg.CLI = "fj"
  cfg.Artifact = "issue"
  cfg.Repo = "OWNER/REPO"
  cfg.Label = "rincon"
  return &cfg
}

func newFakeForgejoClient(t *testing.T) *http.Client {
  t.Helper()
  mux := http.NewServeMux()

  writeJSON := func(w http.ResponseWriter, v any) {
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(v); err != nil {
      t.Fatalf("encode response: %v", err)
    }
  }

  mux.HandleFunc("/api/v1/user", func(w http.ResponseWriter, r *http.Request) {
    if got := r.Header.Get("Authorization"); got != "token test-token" {
      t.Fatalf("Authorization = %q, want token test-token", got)
    }
    writeJSON(w, map[string]any{"login": "testuser"})
  })

  mux.HandleFunc("/api/v1/user/repos", func(w http.ResponseWriter, r *http.Request) {
    writeJSON(w, []any{map[string]any{"full_name": "OWNER/REPO"}})
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO", func(w http.ResponseWriter, r *http.Request) {
    writeJSON(w, map[string]any{
      "full_name":      "OWNER/REPO",
      "default_branch": "main",
      "html_url":       "https://codeberg.org/OWNER/REPO",
    })
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO/labels", func(w http.ResponseWriter, r *http.Request) {
    writeJSON(w, []any{
      map[string]any{"id": 1, "name": "rincon"},
      map[string]any{"id": 2, "name": "bug"},
      map[string]any{"id": 3, "name": "wontfix"},
    })
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO/issues", func(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
      writeJSON(w, []any{
        map[string]any{
          "number":     42,
          "title":      "Test Issue",
          "body":       "Issue body",
          "state":      "open",
          "html_url":   "https://codeberg.org/OWNER/REPO/issues/42",
          "created_at": "2024-01-01T00:00:00Z",
          "labels":     []any{map[string]any{"name": "rincon"}},
        },
      })
    case http.MethodPost:
      var payload map[string]any
      if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        t.Fatalf("decode create payload: %v", err)
      }
      if payload["title"] != "New Issue" {
        t.Fatalf("title = %v, want New Issue", payload["title"])
      }
      body, _ := payload["body"].(string)
      if !strings.Contains(body, "<!-- rincon:") {
        t.Fatalf("body missing marker: %q", body)
      }
      writeJSON(w, map[string]any{
        "number":   123,
        "html_url": "https://codeberg.org/OWNER/REPO/issues/123",
      })
    default:
      http.Error(w, "bad method", http.StatusMethodNotAllowed)
    }
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO/issues/42", func(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
      writeJSON(w, map[string]any{
        "number":   42,
        "title":    "Test Issue",
        "body":     "Issue body",
        "state":    "open",
        "html_url": "https://codeberg.org/OWNER/REPO/issues/42",
      })
    case http.MethodPatch:
      writeJSON(w, map[string]any{"number": 42})
    default:
      http.Error(w, "bad method", http.StatusMethodNotAllowed)
    }
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO/issues/42/comments", func(w http.ResponseWriter, r *http.Request) {
    var payload map[string]any
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
      t.Fatalf("decode comment payload: %v", err)
    }
    if payload["body"] != "A comment" {
      t.Fatalf("comment body = %v, want A comment", payload["body"])
    }
    writeJSON(w, map[string]any{"html_url": "https://codeberg.org/OWNER/REPO/issues/42#comment-1"})
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO/issues/42/labels", func(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
      http.Error(w, "bad method", http.StatusMethodNotAllowed)
      return
    }
    writeJSON(w, map[string]any{"ok": true})
  })

  mux.HandleFunc("/api/v1/repos/OWNER/REPO/issues/42/labels/3", func(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodDelete {
      http.Error(w, "bad method", http.StatusMethodNotAllowed)
      return
    }
    writeJSON(w, map[string]any{"ok": true})
  })

  return &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
    rec := &responseRecorder{header: http.Header{}, code: http.StatusOK}
    mux.ServeHTTP(rec, req)
    return &http.Response{
      StatusCode: rec.code,
      Status:     http.StatusText(rec.code),
      Header:     rec.header,
      Body:       io.NopCloser(bytes.NewReader(rec.body.Bytes())),
      Request:    req,
    }, nil
  })}
}

type responseRecorder struct {
  header http.Header
  body   bytes.Buffer
  code   int
}

func (r *responseRecorder) Header() http.Header {
  return r.header
}

func (r *responseRecorder) Write(data []byte) (int, error) {
  return r.body.Write(data)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
  r.code = statusCode
}

func adapterWithFakeForgejo(t *testing.T) *FJAdapter {
  t.Helper()
  dataHome := t.TempDir()
  t.Setenv("XDG_DATA_HOME", dataHome)
  keyDir := filepath.Join(dataHome, "forgejo-cli")
  if err := os.MkdirAll(keyDir, 0700); err != nil {
    t.Fatal(err)
  }
  keyFile := filepath.Join(keyDir, "keys.json")
  keys := `{"hosts":{"codeberg.test":{"type":"Application","name":"testuser","token":"test-token"}}}`
  if err := os.WriteFile(keyFile, []byte(keys), 0600); err != nil {
    t.Fatal(err)
  }
  a := NewFJAdapter(testFJConfig("https://codeberg.test"), nil)
  a.Client = newFakeForgejoClient(t)
  return a
}

func TestNewAdapterFJ(t *testing.T) {
  cfg := testFJConfig("codeberg.org")
  a, err := NewAdapter(cfg, nil)
  if err != nil {
    t.Fatal(err)
  }
  if _, ok := a.(*FJAdapter); !ok {
    t.Fatalf("adapter = %T, want *FJAdapter", a)
  }
}

func TestFJReadIssue(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  a.Config.ID = "42"
  m, err := a.Read()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil || m.Title != "Test Issue" {
    t.Errorf("title = %v, want Test Issue", m)
  }
}

func TestFJListIssues(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  arr, err := a.List()
  if err != nil {
    t.Fatal(err)
  }
  if len(arr) != 1 || arr[0].Title != "Test Issue" {
    t.Fatalf("issues = %+v", arr)
  }
}

func TestFJSelectIssue(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  m, err := a.Select()
  if err != nil {
    t.Fatal(err)
  }
  if m == nil || m.Repo != "OWNER/REPO" || m.Title != "Test Issue" {
    t.Fatalf("selected = %+v", m)
  }
}

func TestFJCreateIssue(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  a.Config.Title = "New Issue"
  a.Config.Body = "Body text"
  url, err := a.Create()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "codeberg.org") {
    t.Fatalf("url = %q", url)
  }
}

func TestFJComment(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  a.Config.ID = "42"
  a.Config.CommentBody = "A comment"
  url, err := a.Comment()
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(url, "#comment-1") {
    t.Fatalf("url = %q", url)
  }
}

func TestFJUpdateIssue(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  a.Config.ID = "42"
  a.Config.Title = "Updated"
  if err := a.Update(); err != nil {
    t.Fatal(err)
  }
}

func TestFJLabelIssue(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  a.Config.ID = "42"
  a.Config.Add = "bug"
  a.Config.Remove = "wontfix"
  if err := a.Label(); err != nil {
    t.Fatal(err)
  }
}

func TestFJCloseReopenIssue(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  a.Config.ID = "42"
  if err := a.Close(); err != nil {
    t.Fatal(err)
  }
  if err := a.Reopen(); err != nil {
    t.Fatal(err)
  }
}

func TestFJVerifyAuth(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  m := a.VerifyAuth()
  if !m.OK {
    t.Fatalf("VerifyAuth = %+v", m)
  }
}

func TestFJVerifyRepoLabelAndListRepos(t *testing.T) {
  a := adapterWithFakeForgejo(t)
  if m := a.VerifyRepo(); !m.OK {
    t.Fatalf("VerifyRepo = %+v", m)
  }
  if m := a.VerifyLabel(); !m.OK || !m.Exists {
    t.Fatalf("VerifyLabel = %+v", m)
  }
  repos, err := a.ListRepos()
  if err != nil {
    t.Fatal(err)
  }
  if len(repos) != 1 || repos[0] != "OWNER/REPO" {
    t.Fatalf("repos = %+v", repos)
  }
}

func TestFJDryRunCreateArtifact(t *testing.T) {
  cfg := testFJConfig("codeberg.org")
  a := NewFJAdapter(cfg, nil)

  // Default artifact = issue
  dry := a.DryRunCreate()
  if art, ok := dry["artifact"].(string); !ok || art != "issue" {
    t.Errorf(`DryRunCreate artifact = %q, want "issue"`, art)
  }
  if forge, ok := dry["forge"].(string); !ok || forge != "codeberg" {
    t.Errorf(`DryRunCreate forge = %q, want "codeberg"`, forge)
  }
  if cli, ok := dry["cli"].(string); !ok || cli != "fj" {
    t.Errorf(`DryRunCreate cli = %q, want "fj"`, cli)
  }
}

func TestFJPullRequestUnsupported(t *testing.T) {
  cfg := testFJConfig("codeberg.org")
  cfg.Artifact = "pull_request"
  a := NewFJAdapter(cfg, nil)
  if _, err := a.ArtifactSubcommand(); err == nil {
    t.Fatal("expected unsupported pull_request")
  }
  if c := a.Capabilities(); c.PullRequests {
    t.Fatalf("Capabilities() = %+v, want PullRequests=false", c)
  }
}
