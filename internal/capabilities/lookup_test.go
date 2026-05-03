package capabilities

import (
  "strings"
  "testing"
)

func TestFindEntryHit(t *testing.T) {
  e, ok := FindEntry("review_file")
  if !ok {
    t.Fatal("FindEntry(review_file) returned !ok")
  }
  if e.Name != "review_file" {
    t.Errorf("Name=%q, want review_file", e.Name)
  }
  if e.Tier != TierA {
    t.Errorf("Tier=%q, want A", e.Tier)
  }
  if e.Input != InputFile {
    t.Errorf("Input=%q, want file", e.Input)
  }
  if e.Output != OutputIssue {
    t.Errorf("Output=%q, want issue", e.Output)
  }
}

func TestFindEntryMiss(t *testing.T) {
  if _, ok := FindEntry("does_not_exist"); ok {
    t.Error("FindEntry(does_not_exist) returned ok")
  }
}

func TestLoadPromptTierA(t *testing.T) {
  tierA := []string{
    "review_file", "review_diff", "summarize_file", "commit_message",
    "pr_description", "release_notes", "explain_test_failure",
    "spelling_grammar", "doc_vs_code", "scan_repo", "triage_issue",
  }
  for _, name := range tierA {
    t.Run(name, func(t *testing.T) {
      p, err := LoadPrompt(name)
      if err != nil {
        t.Fatalf("LoadPrompt(%s): %v", name, err)
      }
      if strings.TrimSpace(p) == "" {
        t.Errorf("LoadPrompt(%s) returned empty", name)
      }
    })
  }
}

func TestLoadPromptMissing(t *testing.T) {
  _, err := LoadPrompt("nonexistent_capability")
  if err == nil {
    t.Fatal("expected error for missing prompt")
  }
}
