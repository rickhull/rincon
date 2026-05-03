package capabilities

import "testing"

func TestExecutionState(t *testing.T) {
  allUp := map[string]HarnessStatus{
    "llm":      {Name: "llm", Available: true},
    "pi":       {Name: "pi", Available: true},
    "opencode": {Name: "opencode", Available: true},
    "dirac":    {Name: "dirac", Available: true},
    "gemini":   {Name: "gemini", Available: true},
    "codex":    {Name: "codex", Available: true},
    "claude":   {Name: "claude", Available: true},
  }
  noneUp := map[string]HarnessStatus{}

  tierA, _ := FindEntry("review_file")
  if got := executionState(tierA, allUp); got != StateRunnable {
    t.Fatalf("review_file state=%q, want %q", got, StateRunnable)
  }
  if got := executionState(tierA, noneUp); got != StateNoHarness {
    t.Fatalf("review_file state=%q, want %q", got, StateNoHarness)
  }

  scanRepo, _ := FindEntry("scan_repo")
  if got := executionState(scanRepo, allUp); got != StateRunnable {
    t.Fatalf("scan_repo state=%q, want %q", got, StateRunnable)
  }

  tierB, _ := FindEntry("trace_config")
  if got := executionState(tierB, allUp); got != StateBroken {
    t.Fatalf("trace_config state=%q, want %q (Tier B executable but no prompt)", got, StateBroken)
  }
}
