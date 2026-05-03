package probe

import (
  "context"
  "os"
)

type FileCheck string

const (
  CheckExists     FileCheck = "exists"     // file or dir present
  CheckDir        FileCheck = "dir"        // directory present
  CheckReadable   FileCheck = "readable"   // stat succeeds
  CheckWritable   FileCheck = "writable"   // owner write bit set
  CheckExecutable FileCheck = "executable" // any exec bit set
)

// FileProbe checks a filesystem path for a specific property.
type FileProbe struct {
  Path  string
  Check FileCheck
}

func (p FileProbe) Run(_ context.Context) Result {
  r := Result{Target: p.Path}
  fi, err := os.Stat(p.Path)
  if err != nil {
    r.Status = StatusMissing
    r.Detail = p.Path + " not found"
    return r
  }
  switch p.Check {
  case CheckDir:
    if fi.IsDir() {
      r.Status = StatusOK
    } else {
      r.Status = StatusInvalid
      r.Detail = "not a directory"
    }
  case CheckWritable:
    if fi.Mode().Perm()&0200 != 0 {
      r.Status = StatusOK
    } else {
      r.Status = StatusInvalid
      r.Detail = "not writable"
    }
  case CheckExecutable:
    if fi.Mode().Perm()&0111 != 0 {
      r.Status = StatusOK
    } else {
      r.Status = StatusInvalid
      r.Detail = "not executable"
    }
  default: // CheckExists, CheckReadable
    r.Status = StatusOK
  }
  return r
}
