// Package state stores per-repository Rincon runtime state.
package state

import (
  "encoding/json"
  "fmt"
  "os"
  "path/filepath"
  "time"

  "github.com/rickhull/rincon/internal/cli"
)

const (
  DirName  = ".rincon"
  FileName = "state.json"
  LockName = "run.lock"
)

type State struct {
  LastTick TickRecord `json:"last_tick"`
}

type TickRecord struct {
  CheckedAt  string `json:"checked_at"`
  Status     string `json:"status"`
  Source     string `json:"source,omitempty"`
  Capability string `json:"capability,omitempty"`
  Artifact   string `json:"artifact,omitempty"`
  ID         string `json:"id,omitempty"`
  URL        string `json:"url,omitempty"`
  Title      string `json:"title,omitempty"`
  Error      string `json:"error,omitempty"`
}

func TryLock(root string) (func(), error) {
  dir, err := ensureDir(root)
  if err != nil {
    return nil, err
  }
  path := filepath.Join(dir, LockName)
  f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
  if os.IsExist(err) {
    return nil, cli.FatalUnavailable.With("rincon run lock exists: " + path)
  }
  if err != nil {
    return nil, err
  }
  fmt.Fprintf(f, "pid=%d\ncreated_at=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
  if err := f.Close(); err != nil {
    _ = os.Remove(path)
    return nil, err
  }
  return func() { _ = os.Remove(path) }, nil
}

func Record(root string, rec TickRecord) error {
  dir, err := ensureDir(root)
  if err != nil {
    return err
  }
  if rec.CheckedAt == "" {
    rec.CheckedAt = time.Now().UTC().Format(time.RFC3339)
  }
  st := State{LastTick: rec}
  data, err := json.MarshalIndent(st, "", "  ")
  if err != nil {
    return err
  }
  data = append(data, '\n')
  finalPath := filepath.Join(dir, FileName)
  tmp, err := os.CreateTemp(dir, FileName+".tmp-*")
  if err != nil {
    return err
  }
  tmpPath := tmp.Name()
  if _, err := tmp.Write(data); err != nil {
    _ = tmp.Close()
    _ = os.Remove(tmpPath)
    return err
  }
  if err := tmp.Close(); err != nil {
    _ = os.Remove(tmpPath)
    return err
  }
  return os.Rename(tmpPath, finalPath)
}

func ensureDir(root string) (string, error) {
  if root == "" {
    var err error
    root, err = os.Getwd()
    if err != nil {
      return "", err
    }
  }
  dir := filepath.Join(root, DirName)
  if err := os.MkdirAll(dir, 0755); err != nil {
    return "", err
  }
  return dir, nil
}
