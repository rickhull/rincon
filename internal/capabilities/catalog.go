// Package capabilities holds the embedded Rincon capability catalog and the
// runtime probe that resolves each capability against the harness binaries
// installed on the local system.
//
// The catalog is the source of truth for what Rincon can do. See
// docs/planning/CAPABILITIES.md for the working spec.
package capabilities

// Tier classifies a capability by the harness power it needs.
//
//  A — pipe-shaped, llm-friendly, no tool use
//  B — tool-using, repo-navigating
//  C — meta / coordination
type Tier string

const (
  TierA Tier = "A"
  TierB Tier = "B"
  TierC Tier = "C"
)

// InputKind is the closed set of input shapes a capability can request.
type InputKind string

const (
  InputNone     InputKind = "none"
  InputFile     InputKind = "file"
  InputFiles    InputKind = "files"
  InputDiff     InputKind = "diff"
  InputArtifact InputKind = "artifact"
)

// OutputKind is the closed set of output channels a capability can produce.
type OutputKind string

const (
  OutputReport      OutputKind = "report"
  OutputIssue       OutputKind = "issue"
  OutputPullRequest OutputKind = "pull_request"
  OutputComment     OutputKind = "comment"
  OutputNone        OutputKind = "none"
)

// Entry is one capability in the catalog.
type Entry struct {
  Name               string
  Tier               Tier
  Input              InputKind
  Output             OutputKind
  Tools              []string // minimum tool set; nil for pipe-shaped Tier A
  Priority           []string // harness names, highest priority first
  TimeoutSeconds     int      // optional per-capability hard timeout override
  StructuredContract bool     // output uses Recommendation/Finding-count headers
  Summary            string
}

// Catalog is the v1 capability slate, mirroring docs/planning/CAPABILITIES.md.
var Catalog = []Entry{
  // Tier A — pipe-shaped
  {
    Name: "review_file", Tier: TierA, Input: InputFile, Output: OutputIssue,
    StructuredContract: true,
    Priority:           []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:            "Review a single file for bugs and clarity.",
  },
  {
    Name: "review_diff", Tier: TierA, Input: InputDiff, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Review a git diff for correctness and risk.",
  },
  {
    Name: "summarize_file", Tier: TierA, Input: InputFile, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Summarize a single file in markdown.",
  },
  {
    Name: "commit_message", Tier: TierA, Input: InputDiff, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Suggest a commit message for the staged diff.",
  },
  {
    Name: "pr_description", Tier: TierA, Input: InputDiff, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Suggest a PR title and body for the current branch.",
  },
  {
    Name: "release_notes", Tier: TierA, Input: InputDiff, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Generate release notes between two refs.",
  },
  {
    Name: "explain_test_failure", Tier: TierA, Input: InputFiles, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Explain a test failure given the test file and log.",
  },
  {
    Name: "spelling_grammar", Tier: TierA, Input: InputFile, Output: OutputIssue,
    StructuredContract: true,
    Priority:           []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:            "List spelling and grammar issues in a doc.",
  },
  {
    Name: "doc_vs_code", Tier: TierA, Input: InputFiles, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "aider-ask", "gemini", "codex", "claude"},
    Summary:  "Find drift between a doc and a referenced code file.",
  },

  // Tier B — tool-using
  {
    Name: "scan_repo", Tier: TierB, Input: InputNone, Output: OutputReport,
    StructuredContract: true,
    Tools:              []string{"read", "grep", "find", "ls"},
    Priority:           []string{"pi-nav", "pi", "opencode", "aider-nav", "gemini", "codex", "claude"},
    Summary:            "Scan the repo for files matching a declared pattern.",
  },
  {
    Name: "trace_config", Tier: TierB, Input: InputFile, Output: OutputReport,
    Tools:    []string{"read", "grep", "find", "ls"},
    Priority: []string{"pi", "opencode", "dirac", "aider-nav", "gemini", "codex", "claude"},
    Summary:  "Trace each entry of a config file back through source.",
  },
  {
    Name: "find_dead_code", Tier: TierB, Input: InputNone, Output: OutputIssue,
    Tools:    []string{"read", "grep", "find", "ls"},
    Priority: []string{"pi", "opencode", "dirac", "aider-nav", "gemini", "codex", "claude"},
    Summary:  "Find unreferenced symbols across the repo.",
  },
  {
    Name: "triage_issue", Tier: TierB, Input: InputArtifact, Output: OutputComment,
    Tools:    []string{"read", "grep", "find", "ls"},
    Priority: []string{"pi", "opencode", "dirac", "aider-nav", "gemini", "codex", "claude"},
    Summary:  "Read an open issue and post a triage comment.",
  },
  {
    Name: "docs_drift", Tier: TierB, Input: InputNone, Output: OutputIssue,
    Tools:    []string{"read", "grep", "find", "ls"},
    Priority: []string{"pi", "opencode", "dirac", "aider-nav", "gemini", "codex", "claude"},
    Summary:  "Find docs referencing removed or renamed symbols.",
  },
  {
    Name: "dependency_audit", Tier: TierB, Input: InputNone, Output: OutputReport,
    Tools:    []string{"read", "grep", "find", "ls"},
    Priority: []string{"codex", "claude", "opencode", "dirac", "aider-nav", "pi", "gemini"},
    Summary:  "Parse manifest, scan usage, report on dependencies.",
  },
  {
    Name: "test_coverage_gaps", Tier: TierB, Input: InputNone, Output: OutputIssue,
    Tools:    []string{"read", "grep", "find", "ls"},
    Priority: []string{"pi", "opencode", "dirac", "aider-nav", "gemini", "codex", "claude"},
    Summary:  "Find functions without test coverage.",
  },
  {
    Name: "propose_fix", Tier: TierB, Input: InputFile, Output: OutputPullRequest,
    Tools:    []string{"read", "grep", "find", "ls", "edit", "write"},
    Priority: []string{"codex", "opencode", "aider-edit", "dirac", "claude", "gemini", "pi"},
    Summary:  "Open a single-file PR fixing one named concern.",
  },
  {
    Name: "housekeeping_pr", Tier: TierB, Input: InputNone, Output: OutputPullRequest,
    Tools:    []string{"read", "grep", "find", "ls", "edit", "write"},
    Priority: []string{"codex", "opencode", "aider-edit", "dirac", "claude", "gemini", "pi"},
    Summary:  "Small mechanical cleanup PR.",
  },

  // Tier C — meta / coordination
  {
    Name: "daily_digest", Tier: TierC, Input: InputDiff, Output: OutputIssue,
    Priority: []string{"llm", "pi", "opencode", "dirac", "gemini", "codex", "claude"},
    Summary:  "Summarize commits since the last digest cutoff.",
  },
  {
    Name: "stale_issue_check", Tier: TierC, Input: InputArtifact, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "gemini", "codex", "claude"},
    Summary:  "Flag issues with no activity in N days.",
  },
  {
    Name: "morning_briefing", Tier: TierC, Input: InputArtifact, Output: OutputReport,
    Priority: []string{"llm", "pi", "opencode", "dirac", "gemini", "codex", "claude"},
    Summary:  "List open issues and PRs assigned to the user.",
  },
}
