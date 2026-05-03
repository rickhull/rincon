package adapter

import (
  "context"
  "os"
  "os/exec"
  "path/filepath"
  "runtime"
  "sync"
  "testing"
)

// fakeRunner returns a fixed Result for testing adapters without real CLIs.
type fakeRunner struct {
  Stdout string
  Stderr string
  Code   int
  Err    error
}

func (r *fakeRunner) Run(_ context.Context, _ string, _ ...string) (Result, error) {
  return Result{Stdout: r.Stdout, Stderr: r.Stderr, ExitCode: r.Code}, r.Err
}

// captureRunner captures CLI args for verifying what commands an adapter invokes.
type captureRunner struct {
  RunFn func(ctx context.Context, name string, args ...string) (Result, error)
}

func (r *captureRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
  return r.RunFn(ctx, name, args...)
}

var (
  fakeRootOnce sync.Once
  fakeRootDir  string
  fakeRootErr  error

  fakeBuildsMu sync.Mutex
  fakeBuilds   map[string]bool // set of built binary names
)

func ensureFakeRoot() (string, error) {
  fakeRootOnce.Do(func() {
    _, thisFile, _, ok := runtime.Caller(0)
    if !ok {
      fakeRootErr = &fakeBuildError{msg: "cannot determine test file path"}
      return
    }
    projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
    fakeRootDir = filepath.Join(projectRoot, "internal", "rincon", "testdata")
    fakeBuilds = make(map[string]bool)
  })
  return fakeRootDir, fakeRootErr
}

var (
  fakeTmpOnce sync.Once
  fakeTmpDir  string
  fakeTmpErr  error
)

func ensureFakeTmpDir() (string, error) {
  fakeTmpOnce.Do(func() {
    fakeTmpDir, fakeTmpErr = os.MkdirTemp("", "rincon-fake-bin-*")
  })
  return fakeTmpDir, fakeTmpErr
}

// compileFake builds a fake CLI binary from internal/rincon/testdata/fake<name>/.
// Binaries are cached in a shared temp dir so each is built once per test suite run.
func compileFake(t *testing.T, name string) string {
  t.Helper()

  root, err := ensureFakeRoot()
  if err != nil {
    t.Fatalf("resolve testdata root: %v", err)
  }
  tmpDir, err := ensureFakeTmpDir()
  if err != nil {
    t.Fatalf("create temp dir: %v", err)
  }

  fakeBuildsMu.Lock()
  built := fakeBuilds[name]
  fakeBuildsMu.Unlock()

  if !built {
    fakeDir := filepath.Join(root, "fake"+name)
    binPath := filepath.Join(tmpDir, name)
    cmd := exec.Command("go", "build", "-o", binPath, ".")
    cmd.Dir = fakeDir
    if out, err := cmd.CombinedOutput(); err != nil {
      t.Fatalf("compile fake%s: %v\n%s", name, err, out)
    }
    fakeBuildsMu.Lock()
    fakeBuilds[name] = true
    fakeBuildsMu.Unlock()
  }
  return filepath.Join(tmpDir, name)
}

type fakeBuildError struct {
  msg    string
  output string
}

func (e *fakeBuildError) Error() string {
  return e.msg + "\n" + e.output
}

// addToPath prepends dir to PATH for the duration of the test.
func addToPath(t *testing.T, dir string) {
  t.Helper()
  oldPath := os.Getenv("PATH")
  t.Setenv("PATH", dir+":"+oldPath)
}
