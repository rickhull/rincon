// Package project discovers a target repository's Rincon control plane.
package project

import (
  "errors"
  "os"
  "os/exec"
  "path/filepath"
  "strings"

  "github.com/rickhull/rincon/internal/config"
)

// Project describes the target repository discovered from a starting path.
type Project struct {
  Root        string
  ConfigPath  string
  ConfigFound bool
  GitRoot     string
}

// Discover walks upward from start looking for .rincon.toml. If no config is
// found, it falls back to the git worktree root when available.
func Discover(start string) (*Project, error) {
  if start == "" {
    start = "."
  }
  abs, err := filepath.Abs(start)
  if err != nil {
    return nil, err
  }
  info, err := os.Stat(abs)
  if err != nil {
    return nil, err
  }
  if !info.IsDir() {
    abs = filepath.Dir(abs)
  }

  if cfgPath, ok := findConfig(abs); ok {
    root := filepath.Dir(cfgPath)
    gitRoot, _ := gitRootFor(root)
    return &Project{
      Root:        root,
      ConfigPath:  cfgPath,
      ConfigFound: true,
      GitRoot:     gitRoot,
    }, nil
  }

  gitRoot, err := gitRootFor(abs)
  if err == nil && gitRoot != "" {
    return &Project{
      Root:       gitRoot,
      ConfigPath: filepath.Join(gitRoot, config.Filename),
      GitRoot:    gitRoot,
    }, nil
  }
  if errors.Is(err, exec.ErrNotFound) {
    return nil, err
  }

  return &Project{
    Root:       abs,
    ConfigPath: filepath.Join(abs, config.Filename),
  }, nil
}

func findConfig(start string) (string, bool) {
  dir := start
  for {
    path := filepath.Join(dir, config.Filename)
    if info, err := os.Stat(path); err == nil && !info.IsDir() {
      return path, true
    }
    parent := filepath.Dir(dir)
    if parent == dir {
      return "", false
    }
    dir = parent
  }
}

func gitRootFor(dir string) (string, error) {
  out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
  if err != nil {
    return "", err
  }
  return strings.TrimSpace(string(out)), nil
}
