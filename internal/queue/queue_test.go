package queue

import (
	"os/exec"
	"testing"
	"time"

	"github.com/rickhull/rincon/internal/adapter"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/state"
)

type fakeSelector struct {
	art *adapter.Artifact
	err error
}

func (f fakeSelector) Select() (*adapter.Artifact, error) {
	return f.art, f.err
}

func TestSelectOldestLabeled(t *testing.T) {
	cfg := cli.DefaultConfig()
	item, err := SelectOldestLabeled(fakeSelector{art: &adapter.Artifact{
		Number: "42",
		URL:    "https://example.test/issues/42",
		Title:  "Fix the thing",
		Body:   "body",
		Repo:   "owner/repo",
		Labels: []string{"rincon"},
	}}, &cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if item == nil {
		t.Fatal("item=nil")
	}
	if item.Source != SourceForgeIssue {
		t.Fatalf("Source=%q, want %q", item.Source, SourceForgeIssue)
	}
	if item.Capability != "" {
		t.Fatalf("Capability=%q, want empty (set by caller)", item.Capability)
	}
	if item.ID != "42" {
		t.Fatalf("ID=%q, want 42", item.ID)
	}
	if item.Artifact != cli.ArtifactIssue {
		t.Fatalf("Artifact=%q, want issue", item.Artifact)
	}
}

func TestSelectOldestLabeledNoItem(t *testing.T) {
	cfg := cli.DefaultConfig()
	item, err := SelectOldestLabeled(fakeSelector{}, &cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if item != nil {
		t.Fatalf("item=%+v, want nil", item)
	}
}

func TestSelectOldestLabeledSkipsProcessed(t *testing.T) {
	cfg := cli.DefaultConfig()
	processed := map[string]string{"forge_issue:42": "2026-05-04T12:00:00Z"}
	item, err := SelectOldestLabeled(fakeSelector{art: &adapter.Artifact{
		Number: "42",
		URL:    "https://example.test/issues/42",
		Title:  "Already done",
		Body:   "body",
		Repo:   "owner/repo",
		Labels: []string{"rincon"},
	}}, &cfg, processed)
	if err != nil {
		t.Fatal(err)
	}
	if item != nil {
		t.Fatalf("expected nil for processed item, got %+v", item)
	}
}

func TestSelectRandomFile(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("git", "init")
	run("git", "config", "user.name", "Test")
	run("git", "config", "user.email", "test@test.com")

	exec.Command("sh", "-c", "echo 'package a' > "+dir+"/a.go").Run()
	exec.Command("sh", "-c", "echo 'package b' > "+dir+"/b.go").Run()
	exec.Command("sh", "-c", "echo 'package c' > "+dir+"/c.go").Run()
	run("git", "add", "a.go", "b.go", "c.go")
	run("git", "commit", "-m", "initial")

	st := &state.State{}
	item, err := SelectRandomFile(dir, st, "")
	if err != nil {
		t.Fatal(err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.Source != SourceRandomFile {
		t.Fatalf("Source=%q, want %q", item.Source, SourceRandomFile)
	}
	if item.ID == "" {
		t.Fatal("ID (file path) is empty")
	}
	valid := map[string]bool{"a.go": true, "b.go": true, "c.go": true}
	if !valid[item.ID] {
		t.Fatalf("ID=%q, expected one of a.go/b.go/c.go", item.ID)
	}
}

func TestSelectRandomFileSkipsProcessed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("git", "init")
	run("git", "config", "user.name", "Test")
	run("git", "config", "user.email", "test@test.com")

	exec.Command("sh", "-c", "echo 'package a' > "+dir+"/a.go").Run()
	exec.Command("sh", "-c", "echo 'package b' > "+dir+"/b.go").Run()
	run("git", "add", "a.go", "b.go")
	run("git", "commit", "-m", "initial")

	// Mark a.go as processed within the 168h window
	st := &state.State{
		Processed: map[string]string{
			"file:a.go": time.Now().Add(-1 * time.Hour).Format(time.RFC3339),
		},
	}

	item, err := SelectRandomFile(dir, st, "168h")
	if err != nil {
		t.Fatal(err)
	}
	if item == nil {
		t.Fatal("expected non-nil item (b.go should be available)")
	}
	if item.ID != "b.go" {
		t.Fatalf("ID=%q, want b.go (a.go is filtered)", item.ID)
	}
}

func TestSelectRandomFileAllProcessed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("git", "init")
	run("git", "config", "user.name", "Test")
	run("git", "config", "user.email", "test@test.com")

	exec.Command("sh", "-c", "echo 'package a' > "+dir+"/a.go").Run()
	run("git", "add", "a.go")
	run("git", "commit", "-m", "initial")

	st := &state.State{
		Processed: map[string]string{
			"file:a.go": time.Now().Format(time.RFC3339),
		},
	}

	item, err := SelectRandomFile(dir, st, "168h")
	if err != nil {
		t.Fatal(err)
	}
	if item != nil {
		t.Fatalf("expected nil when all files processed, got %+v", item)
	}
}
