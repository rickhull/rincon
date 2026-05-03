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

func TestByTier(t *testing.T) {
  tierA := ByTier(TierA)
  if len(tierA) == 0 {
    t.Error("ByTier(TierA) returned empty")
  }
  for _, e := range tierA {
    if e.Tier != TierA {
      t.Errorf("ByTier(TierA) returned entry with Tier=%q", e.Tier)
    }
  }

  tierB := ByTier(TierB)
  if len(tierB) == 0 {
    t.Error("ByTier(TierB) returned empty")
  }
}

func TestByInput(t *testing.T) {
  fileInput := ByInput(InputFile)
  if len(fileInput) == 0 {
    t.Error("ByInput(InputFile) returned empty")
  }
  for _, e := range fileInput {
    if e.Input != InputFile {
      t.Errorf("ByInput(InputFile) returned entry with Input=%q", e.Input)
    }
  }
}

func TestByOutput(t *testing.T) {
  issueOutput := ByOutput(OutputIssue)
  if len(issueOutput) == 0 {
    t.Error("ByOutput(OutputIssue) returned empty")
  }
  for _, e := range issueOutput {
    if e.Output != OutputIssue {
      t.Errorf("ByOutput(OutputIssue) returned entry with Output=%q", e.Output)
    }
  }
}

func TestExecutable(t *testing.T) {
  exe := Executable()
  if len(exe) == 0 {
    t.Error("Executable() returned empty")
  }
  for _, e := range exe {
    if e.Tier != TierA && e.Tier != TierB {
      t.Errorf("Executable() returned TierC entry: %q", e.Name)
    }
  }
}

func TestNamed(t *testing.T) {
  tests := []struct {
    pattern string
    want    []string
  }{
    {"triage_issue", []string{"triage_issue"}},
    {"*_pr", []string{"housekeeping_pr"}},
    {"*_issue*", []string{"stale_issue_check", "triage_issue"}},
    {"*", nil}, // all entries
  }

  for _, tt := range tests {
    t.Run(tt.pattern, func(t *testing.T) {
      results := Named(tt.pattern)
      if tt.want == nil {
        if len(results) != len(Catalog) {
          t.Errorf("Named(%q) returned %d entries, want all %d", tt.pattern, len(results), len(Catalog))
        }
      } else {
        if len(results) != len(tt.want) {
          t.Errorf("Named(%q) returned %d entries, want %d", tt.pattern, len(results), len(tt.want))
        }
        for _, name := range tt.want {
          found := false
          for _, e := range results {
            if e.Name == name {
              found = true
              break
            }
          }
          if !found {
            t.Errorf("Named(%q) missing expected entry: %s", tt.pattern, name)
          }
        }
      }
    })
  }
}

func TestQuery(t *testing.T) {
  // Query: Tier B capabilities that accept file input
  results := NewQuery().WithTier(TierB).WithInput(InputFile).Results()
  if len(results) == 0 {
    t.Error("Query (TierB + InputFile) returned empty")
  }
  for _, e := range results {
    if e.Tier != TierB {
      t.Errorf("Query returned TierB entry: %q", e.Name)
    }
    if e.Input != InputFile {
      t.Errorf("Query returned InputFile entry: %q", e.Name)
    }
  }

  // Query: executable entries with artifact input
  results2 := NewQuery().WithExecutable().WithInput(InputArtifact).Results()
  for _, e := range results2 {
    if !IsExecutable(e) {
      t.Errorf("Query returned non-executable entry: %q", e.Name)
    }
    if e.Input != InputArtifact {
      t.Errorf("Query returned InputArtifact entry: %q", e.Name)
    }
  }

  // Query: PR-generating capabilities
  results3 := NewQuery().WithOutput(OutputPullRequest).Results()
  if len(results3) == 0 {
    t.Error("Query (OutputPullRequest) returned empty")
  }
  for _, e := range results3 {
    if e.Output != OutputPullRequest {
      t.Errorf("Query returned PR entry: %q", e.Name)
    }
  }
}
