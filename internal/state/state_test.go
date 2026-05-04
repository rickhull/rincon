package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rickhull/rincon/internal/paths"
)

func TestTryLock(t *testing.T) {
	dir := t.TempDir()
	unlock, err := TryLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	stateDir := filepath.Join(paths.ProjectDataDir(dir), DirName)
	if _, err := os.Stat(filepath.Join(stateDir, LockName)); err != nil {
		t.Fatal(err)
	}
	if _, err := TryLock(dir); err == nil {
		t.Fatal("expected second lock attempt to fail")
	}
	unlock()
	if _, err := os.Stat(filepath.Join(stateDir, LockName)); !os.IsNotExist(err) {
		t.Fatalf("lock still exists or unexpected stat err: %v", err)
	}
}

func TestLoadEmpty(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Processed != nil {
		t.Fatalf("Processed=%v, want nil", s.Processed)
	}
	if s.LastRun != nil {
		t.Fatalf("LastRun=%v, want nil", s.LastRun)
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
	data, err := os.ReadFile(filepath.Join(paths.ProjectDataDir(dir), DirName, FileName))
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

func TestRecordPreservesProcessedAndLastRun(t *testing.T) {
	dir := t.TempDir()
	if err := MarkProcessed(dir, "forge_issue", "7"); err != nil {
		t.Fatal(err)
	}
	if err := MarkRun(dir, "scan_repo"); err != nil {
		t.Fatal(err)
	}
	if err := Record(dir, TickRecord{Status: "success", ID: "42"}); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsProcessed("forge_issue", "7") {
		t.Fatal("Processed[forge_issue:7] lost after Record")
	}
	if _, ok := s.LastRun["scan_repo"]; !ok {
		t.Fatal("LastRun[scan_repo] lost after Record")
	}
}

func TestMarkProcessed(t *testing.T) {
	dir := t.TempDir()
	if err := MarkProcessed(dir, "forge_issue", "42"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsProcessed("forge_issue", "42") {
		t.Fatal("expected forge_issue:42 to be processed")
	}
}

func TestMarkProcessedPreservesExisting(t *testing.T) {
	dir := t.TempDir()
	if err := MarkRun(dir, "triage_issue"); err != nil {
		t.Fatal(err)
	}
	if err := MarkProcessed(dir, "forge_issue", "1"); err != nil {
		t.Fatal(err)
	}
	if err := MarkProcessed(dir, "forge_issue", "2"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsProcessed("forge_issue", "1") {
		t.Fatal("forge_issue:1 lost")
	}
	if !s.IsProcessed("forge_issue", "2") {
		t.Fatal("forge_issue:2 missing")
	}
	if _, ok := s.LastRun["triage_issue"]; !ok {
		t.Fatal("LastRun[triage_issue] lost")
	}
}

func TestMarkRun(t *testing.T) {
	dir := t.TempDir()
	if err := MarkRun(dir, "scan_repo"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.LastRun["scan_repo"]; !ok {
		t.Fatal("LastRun[scan_repo] missing")
	}
}

func TestIsProcessed(t *testing.T) {
	s := &State{Processed: map[string]string{"forge_issue:42": time.Now().Format(time.RFC3339)}}
	if !s.IsProcessed("forge_issue", "42") {
		t.Fatal("expected processed")
	}
	if s.IsProcessed("forge_issue", "99") {
		t.Fatal("expected not processed")
	}
	if s.IsProcessed("other", "42") {
		t.Fatal("expected not processed for different source")
	}
}

func TestIsProcessedNilMap(t *testing.T) {
	s := &State{}
	if s.IsProcessed("forge_issue", "42") {
		t.Fatal("expected not processed with nil map")
	}
}

func TestIsFileProcessed(t *testing.T) {
	s := &State{Processed: map[string]string{
		"file:cmd/main.go": time.Now().Add(-25 * time.Hour).Format(time.RFC3339),
	}}
	if !s.IsFileProcessed("cmd/main.go", "168h") {
		t.Fatal("expected file to be processed within 168h window")
	}
	if s.IsFileProcessed("cmd/main.go", "24h") {
		t.Fatal("expected file to not be processed with 24h window (25h ago)")
	}
}

func TestIsFileProcessedNoEntry(t *testing.T) {
	s := &State{Processed: map[string]string{}}
	if s.IsFileProcessed("cmd/main.go", "168h") {
		t.Fatal("expected not processed with no entry")
	}
}

func TestIsFileProcessedEmptyDuration(t *testing.T) {
	s := &State{Processed: map[string]string{
		"file:cmd/main.go": time.Now().Format(time.RFC3339),
	}}
	if s.IsFileProcessed("cmd/main.go", "") {
		t.Fatal("empty duration means always eligible")
	}
	if s.IsFileProcessed("cmd/main.go", "0") {
		t.Fatal("zero duration means always eligible")
	}
}

func TestIsCapabilityDue(t *testing.T) {
	s := &State{LastRun: map[string]string{
		"scan_repo": time.Now().Add(-25 * time.Hour).Format(time.RFC3339),
	}}
	if !s.IsCapabilityDue("scan_repo", "24h") {
		t.Fatal("expected due after 25h with 24h interval")
	}
	if s.IsCapabilityDue("scan_repo", "48h") {
		t.Fatal("expected not due after 25h with 48h interval")
	}
}

func TestIsCapabilityDueNeverRun(t *testing.T) {
	s := &State{}
	if !s.IsCapabilityDue("scan_repo", "24h") {
		t.Fatal("expected due when never run")
	}
}

func TestIsCapabilityDueEmptyInterval(t *testing.T) {
	s := &State{}
	if !s.IsCapabilityDue("anything", "") {
		t.Fatal("expected due with empty interval")
	}
	if !s.IsCapabilityDue("anything", "0") {
		t.Fatal("expected due with zero interval")
	}
}

func TestResetCapability(t *testing.T) {
	dir := t.TempDir()
	if err := MarkRun(dir, "scan_repo"); err != nil {
		t.Fatal(err)
	}
	if err := ResetCapability(dir, "scan_repo"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.LastRun["scan_repo"]; ok {
		t.Fatal("LastRun[scan_repo] should be cleared")
	}
}

func TestResetAll(t *testing.T) {
	dir := t.TempDir()
	if err := MarkProcessed(dir, "forge_issue", "1"); err != nil {
		t.Fatal(err)
	}
	if err := MarkRun(dir, "scan_repo"); err != nil {
		t.Fatal(err)
	}
	if err := ResetAll(dir); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Processed != nil {
		t.Fatal("Processed should be nil after reset")
	}
	if s.LastRun != nil {
		t.Fatal("LastRun should be nil after reset")
	}
}
