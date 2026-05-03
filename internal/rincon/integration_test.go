//go:build integration

package rincon

import (
  "os"
  "path/filepath"
  "testing"
)

func TestLoopScriptExists(t *testing.T) {
  script := filepath.Join(rinconRepoRoot, "share", "scripts", "rincon-loop.sh")
  info, err := os.Stat(script)
  if err != nil {
    t.Fatalf("rincon-loop.sh not found at %s: %v", script, err)
  }
  if info.Mode()&0111 == 0 {
    t.Fatalf("rincon-loop.sh is not executable")
  }
}

func TestSystemdUnitsExist(t *testing.T) {
  for _, name := range []string{"rincon.service", "rincon.timer"} {
    path := filepath.Join(rinconRepoRoot, "share", "systemd", name)
    if _, err := os.Stat(path); err != nil {
      t.Fatalf("%s not found at %s: %v", name, path, err)
    }
  }
}
