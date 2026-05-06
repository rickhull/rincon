package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
	"github.com/rickhull/rincon/internal/state"
)

// tickTestEnv holds the temp directory and config for a tick test.
type tickTestEnv struct {
	Dir string
	Cfg *cli.Config
}

// setupTickTestEnv creates a temp dir with a .rincon.toml, git repo,
// and fake harness script. Returns the env for use in tests.
func setupTickTestEnv(t *testing.T, slots map[string]*config.TickSlotConfig) *tickTestEnv {
	t.Helper()
	dir := t.TempDir()

	// Init a minimal git repo (needed for SelectRandomFile and project discovery)
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@test.com")
	mustWriteFile(t, filepath.Join(dir, "tracked.go"), "package main\n")
	runGit(t, dir, "add", "tracked.go")
	runGit(t, dir, "commit", "-m", "initial")

	// Create a fake harness script that outputs valid structured output
	script := filepath.Join(dir, "fake-harness")
	mustWriteFile(t, script, "#!/bin/sh\nprintf 'Recommendation: no_issue\\nFinding count: 0\\n'\n")
	mustChmod(t, script, 0755)

	// Write .rincon.toml
	rc := &config.RinconConfig{
		Harness: map[string]*config.HarnessConfig{
			"test-harness": {Command: script, Args: []string{}},
		},
		Tick: slots,
		Alias: map[string]*config.AliasConfig{
			"test-alias": {Harness: "test-harness"},
		},
	}
	if err := config.Write(filepath.Join(dir, ".rincon.toml"), rc); err != nil {
		t.Fatal(err)
	}

	cfg := &cli.Config{
		ProjectRoot:  dir,
		RepoPath:     dir,
		OutcomeDir:   filepath.Join(dir, "outcomes"),
		RinconConfig: rc,
	}

	return &tickTestEnv{Dir: dir, Cfg: cfg}
}

// loadState loads the state from the test env.
func (e *tickTestEnv) loadState(t *testing.T) *state.State {
	t.Helper()
	st, err := state.Load(e.Dir)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// runGit runs a git command in the given directory.
func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func mustChmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestRunTickDryRun(t *testing.T) {
	slots := map[string]*config.TickSlotConfig{
		"alpha": {Capability: "scan_repo", Alias: "test-alias", Enabled: true, Order: 1},
		"beta":  {Capability: "review_file", Alias: "test-alias", Enabled: true, Order: 2},
	}
	env := setupTickTestEnv(t, slots)
	env.Cfg.DryRun = 1

	// Dry run should print capabilities and exit 0 without running anything
	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("dry_run tick exited %d, want 0", exitCode)
	}

	// Verify state was NOT written (no lock, no run)
	st := env.loadState(t)
	if st.LastTick.Status != "" {
		t.Fatalf("expected empty last_tick after dry run, got status=%q", st.LastTick.Status)
	}
}

func TestRunTickNoConfig(t *testing.T) {
	// Passing a config with nil RinconConfig should return an error
	cfg := &cli.Config{
		ProjectRoot:  t.TempDir(),
		RinconConfig: nil,
	}
	exitCode := runTick(cfg, json.NewEncoder(os.Stdout))
	if exitCode == 0 {
		t.Fatal("expected non-zero exit for missing config, got 0")
	}
}

func TestRunTickScheduledSuccess(t *testing.T) {
	slots := map[string]*config.TickSlotConfig{
		"scan": {Capability: "scan_repo", Alias: "test-alias", Enabled: true, Order: 1},
	}
	env := setupTickTestEnv(t, slots)

	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("runTick exited %d, want 0", exitCode)
	}

	// Verify state: last_tick records success
	st := env.loadState(t)
	if st.LastTick.Status != "success" {
		t.Fatalf("last_tick status=%q, want success", st.LastTick.Status)
	}
	if st.LastTick.Capability != "scan_repo" {
		t.Fatalf("last_tick capability=%q, want scan_repo", st.LastTick.Capability)
	}
	if st.LastTick.Source != "scheduled" {
		t.Fatalf("last_tick source=%q, want scheduled", st.LastTick.Source)
	}

	// Verify MarkRun was called
	if _, ok := st.LastRun["scan_repo"]; !ok {
		t.Fatal("scan_repo not recorded in LastRun after tick")
	}

	// Outcome file should exist
	entries, err := os.ReadDir(env.Cfg.OutcomeDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 outcome file, got %d", len(entries))
	}
	if !strings.HasPrefix(entries[0].Name(), "outcome-") {
		t.Fatalf("outcome file name=%q, want outcome-*", entries[0].Name())
	}
}

func TestRunTickTwoSlotsFirstWins(t *testing.T) {
	// Two scheduled slots: the first should run and exit; the second should
	// never execute.
	slots := map[string]*config.TickSlotConfig{
		"first":  {Capability: "scan_repo", Alias: "test-alias", Enabled: true, Order: 1},
		"second": {Capability: "summarize_file", Alias: "test-alias", Enabled: true, Order: 2},
	}
	env := setupTickTestEnv(t, slots)

	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("runTick exited %d, want 0", exitCode)
	}

	st := env.loadState(t)

	// First slot ran
	if st.LastTick.Capability != "scan_repo" {
		t.Fatalf("last_tick capability=%q, want scan_repo", st.LastTick.Capability)
	}
	if _, ok := st.LastRun["scan_repo"]; !ok {
		t.Fatal("scan_repo should be in LastRun (first slot)")
	}

	// Second slot did NOT run (tick exited after first success)
	if _, ok := st.LastRun["summarize_file"]; ok {
		t.Fatal("summarize_file should NOT be in LastRun (tick should stop after first slot)")
	}
}

func TestRunTickSkipsNilSlotThenRunsNext(t *testing.T) {
	// First slot references a capability not in the catalog (returns nil).
	// Second slot is valid and should run.
	slots := map[string]*config.TickSlotConfig{
		"nonexistent": {Capability: "no_such_capability", Alias: "test-alias", Enabled: true, Order: 1},
		"valid":       {Capability: "scan_repo", Alias: "test-alias", Enabled: true, Order: 2},
	}
	env := setupTickTestEnv(t, slots)

	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("runTick exited %d, want 0", exitCode)
	}

	st := env.loadState(t)

	// First slot was skipped (nil work item)
	if st.LastTick.Capability != "scan_repo" {
		t.Fatalf("last_tick capability=%q, want scan_repo (second slot)", st.LastTick.Capability)
	}
	if _, ok := st.LastRun["scan_repo"]; !ok {
		t.Fatal("scan_repo should be in LastRun (second slot)")
	}
}

func TestRunTickNoWork(t *testing.T) {
	// No slots configured → no work
	env := setupTickTestEnv(t, nil)

	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("runTick exited %d, want 0", exitCode)
	}

	st := env.loadState(t)
	if st.LastTick.Status != "no_work" {
		t.Fatalf("last_tick status=%q, want no_work", st.LastTick.Status)
	}
}

func TestRunTickSlotOrdering(t *testing.T) {
	// Two slots with reversed order values: the lower order should run first.
	slots := map[string]*config.TickSlotConfig{
		"high": {Capability: "summarize_file", Alias: "test-alias", Enabled: true, Order: 10},
		"low":  {Capability: "scan_repo", Alias: "test-alias", Enabled: true, Order: 1},
	}
	env := setupTickTestEnv(t, slots)

	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("runTick exited %d, want 0", exitCode)
	}

	st := env.loadState(t)
	if st.LastTick.Capability != "scan_repo" {
		t.Fatalf("expected scan_repo (order=1) to run first, got %q", st.LastTick.Capability)
	}
}

func TestRunTickDisabledSlots(t *testing.T) {
	// Only the enabled slot should run; disabled slots are skipped.
	slots := map[string]*config.TickSlotConfig{
		"disabled": {Capability: "scan_repo", Alias: "test-alias", Enabled: false, Order: 1},
		"enabled":  {Capability: "summarize_file", Alias: "test-alias", Enabled: true, Order: 2},
	}
	env := setupTickTestEnv(t, slots)

	exitCode := runTick(env.Cfg, json.NewEncoder(os.Stdout))
	if exitCode != 0 {
		t.Fatalf("runTick exited %d, want 0", exitCode)
	}

	st := env.loadState(t)
	if st.LastTick.Capability != "summarize_file" {
		t.Fatalf("expected summarize_file (enabled) to run, got %q", st.LastTick.Capability)
	}
	if _, ok := st.LastRun["scan_repo"]; ok {
		t.Fatal("disabled scan_repo should not be in LastRun")
	}
}
