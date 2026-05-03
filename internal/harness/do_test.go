package harness

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
)

func TestRunDoMissingCapability(t *testing.T) {
	cfg := &cli.Config{}
	err := RunDo(cfg, nil)
	if err == nil {
		t.Fatal("expected error when name= missing")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok || fe.Code != cli.FatalMissing {
		t.Errorf("err=%v, want FatalMissing", err)
	}
}

func TestRunDoUnknownCapability(t *testing.T) {
	cfg := &cli.Config{Capability: "no_such_capability"}
	err := RunDo(cfg, nil)
	if err == nil {
		t.Fatal("expected error for unknown capability")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok || fe.Code != cli.FatalNotFound {
		t.Errorf("err=%v, want FatalNotFound", err)
	}
}

func TestRunDoNoHarnessAvailable(t *testing.T) {
	dir := t.TempDir()
	// Override the catalog locally: write a .rincon.toml that has no harness
	// override, and pass cfg.Harness="" so we go through the Probe path.
	// On a system where some harness is installed this would actually run,
	// so we instead pin Harness to a name that doesn't exist in defaults.
	cfg := &cli.Config{
		Capability: "review_file",
		File:       filepath.Join(dir, "missing.go"),
		Harness:    "definitely_not_a_real_harness",
		RepoPath:   dir,
	}
	err := RunDo(cfg, nil)
	if err == nil {
		t.Fatal("expected error when harness name not found")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok || fe.Code != cli.FatalNotFound {
		t.Errorf("err=%v, want FatalNotFound", err)
	}
}

func TestRunDoMissingFileInput(t *testing.T) {
	dir := t.TempDir()
	rc := &config.RinconConfig{
		Harness: map[string]*config.HarnessConfig{
			"claude": {Command: "true", Args: []string{}},
		},
	}
	if err := config.Write(filepath.Join(dir, ".rincon.toml"), rc); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{
		Capability: "review_file",
		Harness:    "claude",
		RepoPath:   dir,
		OutcomeDir: filepath.Join(dir, "outcomes"),
	}
	err := RunDo(cfg, nil)
	if err == nil {
		t.Fatal("expected error when file= missing")
	}
	fe, ok := err.(*cli.FatalError)
	if !ok || fe.Code != cli.FatalMissing {
		t.Errorf("err=%v, want FatalMissing for file=", err)
	}
}

func TestRunDoStdinPipe(t *testing.T) {
	if _, err := exec.LookPath("cat"); err != nil {
		t.Skip("cat not on PATH")
	}
	dir := t.TempDir()
	inputFile := filepath.Join(dir, "input.txt")
	const inputContents = "package main\nfunc main() {}\n"
	if err := writeFile(inputFile, inputContents); err != nil {
		t.Fatal(err)
	}
	rc := &config.RinconConfig{
		Harness: map[string]*config.HarnessConfig{
			"llm": {Command: "cat", Args: []string{}, StdinFrom: "prompt"},
		},
	}
	if err := config.Write(filepath.Join(dir, ".rincon.toml"), rc); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{
		Capability: "review_file",
		File:       inputFile,
		Harness:    "llm",
		RepoPath:   dir,
		OutcomeDir: filepath.Join(dir, "outcomes"),
	}
	var out bytes.Buffer
	if err := RunDo(cfg, &out); err != nil {
		t.Fatalf("RunDo: %v", err)
	}
	// cat echoes the composed prompt back on stdout. The composed prompt is
	// the prompt template + the file contents, so we should see both.
	got := out.String()
	if !strings.Contains(got, inputContents) {
		t.Errorf("output missing input contents; got %q", got)
	}
	if !strings.Contains(got, "review") {
		t.Errorf("output missing prompt template (expected 'review'); got first 200 chars=%q", got[:min(200, len(got))])
	}
}

func TestPrepareInputNone(t *testing.T) {
	got, err := prepareInput("none", &cli.Config{}, "")
	if err != nil || got != "" {
		t.Errorf("prepareInput(none) = (%q, %v)", got, err)
	}
}

func TestPrepareInputFiles(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	_ = writeFile(a, "alpha")
	_ = writeFile(b, "beta")
	cfg := &cli.Config{Files: a + "," + b}
	got, err := prepareInput("files", cfg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "--- file: "+a+" ---") || !strings.Contains(got, "alpha") {
		t.Errorf("missing file a marker or content: %q", got)
	}
	if !strings.Contains(got, "--- file: "+b+" ---") || !strings.Contains(got, "beta") {
		t.Errorf("missing file b marker or content: %q", got)
	}
}

func TestCapabilityTokensPiTools(t *testing.T) {
	entry, _ := capabilities.FindEntry("scan_repo")
	tokens := CapabilityTokens(entry, nil, nil)
	if tokens["pi_tools"] != "read,grep,find,ls" {
		t.Errorf("pi_tools=%q", tokens["pi_tools"])
	}
}

func TestCapabilityTokensCodexSandbox(t *testing.T) {
	readEntry, _ := capabilities.FindEntry("scan_repo")           // read-only
	writeEntry, _ := capabilities.FindEntry("propose_fix")        // edit+write
	if got := CapabilityTokens(readEntry, nil, nil)["codex_sandbox"]; got != "workspace-read" {
		t.Errorf("scan_repo codex_sandbox=%q, want workspace-read", got)
	}
	if got := CapabilityTokens(writeEntry, nil, nil)["codex_sandbox"]; got != "workspace-write" {
		t.Errorf("propose_fix codex_sandbox=%q, want workspace-write", got)
	}
}

func TestLoadDefaultHarnesses(t *testing.T) {
	m, err := LoadDefaultHarnesses()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"claude", "codex", "gemini", "llm", "opencode", "pi"}
	for _, name := range want {
		hc, ok := m[name]
		if !ok {
			t.Errorf("missing harness %q in embedded defaults", name)
			continue
		}
		if hc.Command == "" {
			t.Errorf("harness %q has empty command", name)
		}
	}
	if hc := m["llm"]; hc != nil && hc.StdinFrom != "prompt" {
		t.Errorf("llm.StdinFrom=%q, want prompt", hc.StdinFrom)
	}
}

func TestMergedHarnessesOverride(t *testing.T) {
	dir := t.TempDir()
	rc := &config.RinconConfig{
		Harness: map[string]*config.HarnessConfig{
			"claude": {Command: "fake-claude", Args: []string{"-x"}, TimeoutSeconds: 30},
		},
	}
	if err := config.Write(filepath.Join(dir, ".rincon.toml"), rc); err != nil {
		t.Fatal(err)
	}
	merged, err := MergedHarnesses(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := merged["claude"].Command; got != "fake-claude" {
		t.Errorf("claude.Command=%q, want fake-claude (override)", got)
	}
	// Other entries (e.g. codex) remain from embedded defaults.
	if _, ok := merged["codex"]; !ok {
		t.Error("expected codex to remain from embedded defaults")
	}
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}
