//go:build integration

package rincon

import (
  "os"
  "os/exec"
  "path/filepath"
  "runtime"
  "testing"
)

func compileFakeGH(t *testing.T) string {
  t.Helper()

  _, thisFile, _, ok := runtime.Caller(0)
  if !ok {
    t.Fatal("cannot determine test file path")
  }
  fakeghDir := filepath.Join(filepath.Dir(thisFile), "testdata", "fakegh")

  tmpDir := t.TempDir()
  binPath := filepath.Join(tmpDir, "gh")

  cmd := exec.Command("go", "build", "-o", binPath, ".")
  cmd.Dir = fakeghDir
  if out, err := cmd.CombinedOutput(); err != nil {
    t.Fatalf("compile fakegh: %v\n%s", err, out)
  }

  return binPath
}

func clientWithFakeGH(t *testing.T) *Client {
  t.Helper()
  fakeGHBin := compileFakeGH(t)
  fakeGHDir := filepath.Dir(fakeGHBin)

  c := &Client{BinPath: compileRincon(t)}
  if _, err := os.Stat(c.BinPath); err != nil {
    t.Fatalf("rincon binary not found at %s: %v", c.BinPath, err)
  }
  return c.WithEnv(
    "PATH=" + fakeGHDir + ":" + os.Getenv("PATH"),
  )
}
