package probe

import (
  "context"
  "os"
)

// EnvProbe checks whether an environment variable is present and non-empty.
// The value is never stored or returned — only presence is reported.
type EnvProbe struct {
  Name string
}

func (p EnvProbe) Run(_ context.Context) Result {
  v, ok := os.LookupEnv(p.Name)
  if ok && v != "" {
    return Result{Target: p.Name, Status: StatusOK, Detail: p.Name + " present"}
  }
  if ok {
    return Result{Target: p.Name, Status: StatusMissing, Detail: p.Name + " set but empty"}
  }
  return Result{Target: p.Name, Status: StatusMissing, Detail: p.Name + " not set"}
}
