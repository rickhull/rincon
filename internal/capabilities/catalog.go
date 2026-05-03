// Package capabilities holds the embedded Rincon capability catalog and the
// runtime probe that resolves each capability against the harness binaries
// installed on the local system.
//
// The catalog is the source of truth for what Rincon can do. See
// docs/planning/CAPABILITIES.md for the working spec.
package capabilities

// Tier classifies a capability by the harness power it needs.
//
//	A — pipe-shaped, llm-friendly, no tool use
//	B — tool-using, repo-navigating
//	C — meta / coordination
type Tier string

const (
	TierA Tier = "A"
	TierB Tier = "B"
	TierC Tier = "C"
)

// Entry is one capability in the catalog.
type Entry struct {
	Name     string
	Tier     Tier
	Input    string   // none | file | files | diff | artifact
	Output   string   // report | issue | pull_request | comment | none
	Tools    []string // minimum tool set; nil for pipe-shaped Tier A
	Priority []string // harness names, highest priority first
	Summary  string
}

// Catalog is the v1 capability slate, mirroring docs/planning/CAPABILITIES.md.
var Catalog = []Entry{
	// Tier A — pipe-shaped
	{
		Name: "review_file", Tier: TierA, Input: "file", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Review a single file for bugs and clarity.",
	},
	{
		Name: "review_diff", Tier: TierA, Input: "diff", Output: "comment",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Review a git diff for correctness and risk.",
	},
	{
		Name: "summarize_file", Tier: TierA, Input: "file", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Summarize a single file in markdown.",
	},
	{
		Name: "commit_message", Tier: TierA, Input: "diff", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Suggest a commit message for the staged diff.",
	},
	{
		Name: "pr_description", Tier: TierA, Input: "diff", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Suggest a PR title and body for the current branch.",
	},
	{
		Name: "release_notes", Tier: TierA, Input: "diff", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Generate release notes between two refs.",
	},
	{
		Name: "explain_test_failure", Tier: TierA, Input: "files", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Explain a test failure given the test file and log.",
	},
	{
		Name: "spelling_grammar", Tier: TierA, Input: "file", Output: "issue",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "List spelling and grammar issues in a doc.",
	},
	{
		Name: "doc_vs_code", Tier: TierA, Input: "files", Output: "report",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Find drift between a doc and a referenced code file.",
	},

	// Tier B — tool-using
	{
		Name: "scan_repo", Tier: TierB, Input: "none", Output: "issue",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Scan the repo for files matching a declared pattern.",
	},
	{
		Name: "trace_config", Tier: TierB, Input: "file", Output: "report",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Trace each entry of a config file back through source.",
	},
	{
		Name: "find_dead_code", Tier: TierB, Input: "none", Output: "issue",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Find unreferenced symbols across the repo.",
	},
	{
		Name: "triage_issue", Tier: TierB, Input: "artifact", Output: "comment",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Read an open issue and post a triage comment.",
	},
	{
		Name: "docs_drift", Tier: TierB, Input: "none", Output: "issue",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Find docs referencing removed or renamed symbols.",
	},
	{
		Name: "dependency_audit", Tier: TierB, Input: "none", Output: "report",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"codex", "claude", "opencode", "pi", "gemini"},
		Summary:  "Parse manifest, scan usage, report on dependencies.",
	},
	{
		Name: "test_coverage_gaps", Tier: TierB, Input: "none", Output: "issue",
		Tools:    []string{"read", "grep", "find", "ls"},
		Priority: []string{"pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Find functions without test coverage.",
	},
	{
		Name: "propose_fix", Tier: TierB, Input: "file", Output: "pull_request",
		Tools:    []string{"read", "grep", "find", "ls", "edit", "write"},
		Priority: []string{"codex", "opencode", "claude", "gemini", "pi"},
		Summary:  "Open a single-file PR fixing one named concern.",
	},
	{
		Name: "housekeeping_pr", Tier: TierB, Input: "none", Output: "pull_request",
		Tools:    []string{"read", "grep", "find", "ls", "edit", "write"},
		Priority: []string{"codex", "opencode", "claude", "gemini", "pi"},
		Summary:  "Small mechanical cleanup PR.",
	},

	// Tier C — meta / coordination
	{
		Name: "daily_digest", Tier: TierC, Input: "diff", Output: "comment",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Summarize commits since the last digest cutoff.",
	},
	{
		Name: "stale_issue_check", Tier: TierC, Input: "artifact", Output: "comment",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "Flag issues with no activity in N days.",
	},
	{
		Name: "morning_briefing", Tier: TierC, Input: "artifact", Output: "comment",
		Priority: []string{"llm", "pi", "opencode", "gemini", "codex", "claude"},
		Summary:  "List open issues and PRs assigned to the user.",
	},
}
