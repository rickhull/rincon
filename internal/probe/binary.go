package probe

import (
  "context"
  "os/exec"
)

type BinaryProbe struct {
  Name string
}

func (p BinaryProbe) Run(_ context.Context) Result {
  path, err := exec.LookPath(p.Name)
  if err != nil {
    return Result{Target: p.Name, Status: StatusMissing, Detail: p.Name + " not found on PATH"}
  }
  return Result{Target: p.Name, Status: StatusOK, Detail: path}
}
