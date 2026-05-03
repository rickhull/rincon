package state

import (
  "os"
  "path/filepath"
  "strings"
  "testing"
)

func TestTryLock(t *testing.T) {
  dir := t.TempDir()
  unlock, err := TryLock(dir)
  if err != nil {
    t.Fatal(err)
  }
  if _, err := os.Stat(filepath.Join(dir, DirName, LockName)); err != nil {
    t.Fatal(err)
  }
  if _, err := TryLock(dir); err == nil {
    t.Fatal("expected second lock attempt to fail")
  }
  unlock()
  if _, err := os.Stat(filepath.Join(dir, DirName, LockName)); !os.IsNotExist(err) {
    t.Fatalf("lock still exists or unexpected stat err: %v", err)
  }
}

func TestRecord(t *testing.T) {
  dir := t.TempDir()
  err := Record(dir, TickRecord{
    Status:     "success",
    Source:     "forge_issue",
    Capability: "triage_issue",
    ID:         "42",
  })
  if err != nil {
    t.Fatal(err)
  }
  data, err := os.ReadFile(filepath.Join(dir, DirName, FileName))
  if err != nil {
    t.Fatal(err)
  }
  text := string(data)
  for _, want := range []string{`"status": "success"`, `"source": "forge_issue"`, `"id": "42"`} {
    if !strings.Contains(text, want) {
      t.Fatalf("state missing %s: %s", want, text)
    }
  }
}
