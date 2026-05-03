package diagnostics

import (
  "os"
  "os/exec"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/forge"
)

func testConfig() *cli.Config {
  cfg := cli.DefaultConfig()
  cfg.Forge = "github"
  cfg.Host = "github.com"
  cfg.CLI = "gh"
  return &cfg
}

func TestCmdPath(t *testing.T) {
  p := CmdPath("go")
  if p == "" {
    t.Error("CmdPath(go) should not be empty")
  }
  p = CmdPath("nonexistent_tool_xyz")
  if p != "" {
    t.Errorf("CmdPath(nonexistent) = %q, want empty", p)
  }
}

func TestPrintTools(t *testing.T) {
  var buf strings.Builder
  PrintTools(&buf)
  output := buf.String()
  if !strings.Contains(output, "gh:") {
    t.Errorf("expected 'gh:' in tools output, got: %s", output)
  }
  if !strings.Contains(output, "go:") {
    t.Errorf("expected 'go:' in tools output, got: %s", output)
  }
}

func TestPrintDiagnostics(t *testing.T) {
  cfg := testConfig()
  var buf strings.Builder
  PrintDiagnostics(&buf, cfg)
  output := buf.String()

  for _, section := range []string{"[project]", "[paths]", "[tools]", "[systemd-user]", "[adapter]"} {
    if !strings.Contains(output, section) {
      t.Errorf("expected %s in diagnostics output", section)
    }
  }
  if !strings.Contains(output, "Rincon Diagnostics") {
    t.Error("expected header in diagnostics output")
  }
  if !strings.Contains(output, "forge: github") {
    t.Error("expected forge: github in diagnostics output")
  }
}

// initTestRepo creates a temp git repo, adds the given remotes, and chdirs
// into it for the duration of the test.
func initTestRepo(t *testing.T, remotes map[string]string) {
  t.Helper()
  if _, err := exec.LookPath("git"); err != nil {
    t.Skip("git not in PATH")
  }
  dir := t.TempDir()
  run := func(args ...string) {
    t.Helper()
    cmd := exec.Command(args[0], args[1:]...)
    cmd.Dir = dir
    if out, err := cmd.CombinedOutput(); err != nil {
      t.Fatalf("%v: %v\n%s", args, err, out)
    }
  }
  run("git", "init")
  for name, url := range remotes {
    run("git", "remote", "add", name, url)
  }
  orig, _ := os.Getwd()
  os.Chdir(dir)
  t.Cleanup(func() { os.Chdir(orig) })
}

func TestDetectForgeNone(t *testing.T) {
  initTestRepo(t, map[string]string{
    "origin": "https://unknown.example.com/owner/repo.git",
  })
  candidates, err := DetectForge()
  if err != nil {
    t.Fatal(err)
  }
  if len(candidates) != 0 {
    t.Errorf("expected 0 candidates, got %d: %v", len(candidates), candidates)
  }
}

func TestDetectForgeOne(t *testing.T) {
  initTestRepo(t, map[string]string{
    "origin": "https://github.com/owner/repo.git",
  })
  candidates, err := DetectForge()
  if err != nil {
    t.Fatal(err)
  }
  if len(candidates) != 1 {
    t.Fatalf("expected 1 candidate, got %d", len(candidates))
  }
  if candidates[0].Forge.Key != "github" {
    t.Errorf("forge = %q, want github", candidates[0].Forge.Key)
  }
  if candidates[0].Repo != "owner/repo" {
    t.Errorf("repo = %q, want owner/repo", candidates[0].Repo)
  }
}

func TestDetectForgeMultiple(t *testing.T) {
  initTestRepo(t, map[string]string{
    "origin":   "https://github.com/owner/repo.git",
    "upstream": "https://gitlab.com/upstream/repo.git",
  })
  candidates, err := DetectForge()
  if err != nil {
    t.Fatal(err)
  }
  if len(candidates) != 2 {
    t.Fatalf("expected 2 candidates, got %d", len(candidates))
  }
}

func TestSelectForgeEmpty(t *testing.T) {
  if got := SelectForge(nil); got != nil {
    t.Errorf("SelectForge(nil) = %v, want nil", got)
  }
  if got := SelectForge([]RemoteInfo{}); got != nil {
    t.Errorf("SelectForge([]) = %v, want nil", got)
  }
}

func TestSelectForgeSingle(t *testing.T) {
  candidates := []RemoteInfo{{Remote: "origin", Known: true}}
  got := SelectForge(candidates)
  if got == nil {
    t.Fatal("expected non-nil result")
  }
  if got.Remote != "origin" {
    t.Errorf("Remote = %q, want origin", got.Remote)
  }
}

func TestSelectForgePriority(t *testing.T) {
  gh := forge.Metadata{Key: "github"}
  gl := forge.Metadata{Key: "gitlab"}

  tests := []struct {
    desc       string
    candidates []RemoteInfo
    wantRemote string
  }{
    {
      desc: "rincon beats origin",
      candidates: []RemoteInfo{
        {Remote: "origin", Forge: gh, Known: true},
        {Remote: "rincon", Forge: gh, Known: true},
      },
      wantRemote: "rincon",
    },
    {
      desc: "origin beats upstream",
      candidates: []RemoteInfo{
        {Remote: "upstream", Forge: gl, Known: true},
        {Remote: "origin", Forge: gh, Known: true},
      },
      wantRemote: "origin",
    },
    {
      desc: "upstream beats unlisted",
      candidates: []RemoteInfo{
        {Remote: "myfork", Forge: gh, Known: true},
        {Remote: "upstream", Forge: gl, Known: true},
      },
      wantRemote: "upstream",
    },
    {
      desc: "unlisted falls back to first",
      candidates: []RemoteInfo{
        {Remote: "myfork", Forge: gh, Known: true},
        {Remote: "backup", Forge: gl, Known: true},
      },
      wantRemote: "myfork",
    },
  }

  for _, tc := range tests {
    t.Run(tc.desc, func(t *testing.T) {
      got := SelectForge(tc.candidates)
      if got == nil {
        t.Fatal("expected non-nil result")
      }
      if got.Remote != tc.wantRemote {
        t.Errorf("Remote = %q, want %q", got.Remote, tc.wantRemote)
      }
    })
  }
}

func TestYesNo(t *testing.T) {
  if yesNo(true) != "yes" {
    t.Error("yesNo(true) should be yes")
  }
  if yesNo(false) != "no" {
    t.Error("yesNo(false) should be no")
  }
}
