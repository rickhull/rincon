package harness

import (
  "bytes"
  "os"
  "os/exec"
  "path/filepath"
  "reflect"
  "runtime"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/harness/input"
  "github.com/rickhull/rincon/internal/harness/output"
  "github.com/rickhull/rincon/internal/harness/validate"
)

func compileFakeGH(t *testing.T) string {
  t.Helper()
  _, thisFile, _, ok := runtime.Caller(0)
  if !ok {
    t.Fatal("cannot determine test file path")
  }
  projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
  fakeDir := filepath.Join(projectRoot, "internal", "rincon", "testdata", "fakegh")
  binPath := filepath.Join(t.TempDir(), "gh")
  cmd := exec.Command("go", "build", "-o", binPath, ".")
  cmd.Dir = fakeDir
  if out, err := cmd.CombinedOutput(); err != nil {
    t.Fatalf("compile fakegh: %v\n%s", err, out)
  }
  return binPath
}

func addDirToPath(t *testing.T, dir string) {
  t.Helper()
  t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

func writeForgeConfig(t *testing.T, dir string) {
  t.Helper()
  rc := &config.RinconConfig{
    Forge: &config.ForgeConfig{
      Forge: "github",
      Repo:  "OWNER/REPO",
      Label: "rincon",
      CLI:   "gh",
    },
  }
  if err := config.Write(filepath.Join(dir, ".rincon.toml"), rc); err != nil {
    t.Fatal(err)
  }
}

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

func TestRunDoRejectsMissingPrompt(t *testing.T) {
  cfg := &cli.Config{Capability: "trace_config"}
  err := RunDo(cfg, nil)
  if err == nil {
    t.Fatal("expected error for capability with missing prompt")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok || fe.Code != cli.FatalNotFound {
    t.Fatalf("err=%v, want FatalNotFound", err)
  }
}

func TestRunDoScanRepoUsesPromptOnlyInput(t *testing.T) {
  dir := t.TempDir()
  script := filepath.Join(dir, "fake-scan")
  body := "#!/bin/sh\nif ! grep -q 'Scan this repository' \"$1\"; then exit 2; fi\nprintf '%s\\n' 'Recommendation: no_issue'\nprintf '%s\\n' 'Finding count: 0'\n"
  if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
    t.Fatal(err)
  }
  rc := &config.RinconConfig{
    Harness: map[string]*config.HarnessConfig{
      "aider-nav": {Command: script, Args: []string{"{prompt_file}"}},
    },
  }
  if err := config.Write(filepath.Join(dir, ".rincon.toml"), rc); err != nil {
    t.Fatal(err)
  }
  cfg := &cli.Config{
    Capability: "scan_repo",
    Harness:    "aider-nav",
    RepoPath:   dir,
    OutcomeDir: filepath.Join(dir, "outcomes"),
  }
  var out bytes.Buffer
  if err := RunDo(cfg, &out); err != nil {
    t.Fatalf("RunDo: %v", err)
  }
  got := out.String()
  if !strings.Contains(got, "Recommendation: no_issue") || !strings.Contains(got, "Finding count: 0") {
    t.Fatalf("scan_repo output missing structured result: %q", got)
  }
}

func TestResolveExecTimeoutPrecedence(t *testing.T) {
  hc := &config.HarnessConfig{TimeoutSeconds: 30}
  if got := input.ResolveTimeout(5, hc, 10); got != 5 {
    t.Fatalf("capability timeout precedence = %d, want 5", got)
  }
  if got := input.ResolveTimeout(0, hc, 10); got != 30 {
    t.Fatalf("harness timeout precedence = %d, want 30", got)
  }
  if got := input.ResolveTimeout(0, &config.HarnessConfig{}, 10); got != 10 {
    t.Fatalf("cfg timeout precedence = %d, want 10", got)
  }
  if got := input.ResolveTimeout(0, nil, 0); got != 900 {
    t.Fatalf("fallback timeout = %d, want 900", got)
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
    Capability: "summarize_file",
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
  if !strings.Contains(got, "Summarize") {
    t.Errorf("output missing prompt template (expected 'Summarize'); got first 200 chars=%q", got[:min(200, len(got))])
  }
}

func TestPrepareInputNone(t *testing.T) {
  got, err := input.Prepare(capabilities.InputNone, &cli.Config{}, "")
  if err != nil || got.Body != "" || got.Kind != capabilities.InputNone || got.Hash == "" {
    t.Errorf("prepareInput(none) = (%+v, %v)", got, err)
  }
}

func TestPrepareInputFiles(t *testing.T) {
  dir := t.TempDir()
  a := filepath.Join(dir, "a.txt")
  b := filepath.Join(dir, "b.txt")
  _ = writeFile(a, "alpha")
  _ = writeFile(b, "beta")
  cfg := &cli.Config{Files: a + "," + b}
  got, err := input.Prepare(capabilities.InputFiles, cfg, dir)
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(got.Body, "--- file: "+a+" ---") || !strings.Contains(got.Body, "alpha") {
    t.Errorf("missing file a marker or content: %q", got.Body)
  }
  if !strings.Contains(got.Body, "--- file: "+b+" ---") || !strings.Contains(got.Body, "beta") {
    t.Errorf("missing file b marker or content: %q", got.Body)
  }
  if got.Kind != capabilities.InputFiles || got.Ref != a+","+b || got.Hash == "" {
    t.Errorf("prepared input metadata = %+v", got)
  }
}

func TestPrepareInputDiffDefaultBranchFallsBackToMaster(t *testing.T) {
  if _, err := exec.LookPath("git"); err != nil {
    t.Skip("git not on PATH")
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

  run("git", "init", "-b", "master")
  run("git", "config", "user.name", "Test User")
  run("git", "config", "user.email", "test@example.com")
  if err := writeFile(filepath.Join(dir, "a.txt"), "base\n"); err != nil {
    t.Fatal(err)
  }
  run("git", "add", "a.txt")
  run("git", "commit", "-m", "base")
  run("git", "switch", "-c", "feature")
  if err := writeFile(filepath.Join(dir, "a.txt"), "base\nfeature\n"); err != nil {
    t.Fatal(err)
  }
  run("git", "commit", "-am", "feature")

  got, err := input.Prepare(capabilities.InputDiff, &cli.Config{}, dir)
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(got.Body, "+feature") {
    t.Fatalf("default diff missing feature change:\n%s", got.Body)
  }
  if got.Kind != capabilities.InputDiff || got.Ref != "master...HEAD" || got.Hash == "" {
    t.Fatalf("prepared diff metadata = %+v", got)
  }
}

func TestForgeIssueBody(t *testing.T) {
  body := output.IssueBody(output.Body{
    Capability: "spelling_grammar",
    InputRef:   "docs/RINCON_WALKTHRU.md",
    InputHash:  "sha256:abc",
    Harness:    "llm",
    Summary:    "typo list",
  }, true)
  if !strings.Contains(body, "Capability: spelling_grammar") {
    t.Fatalf("body missing capability: %q", body)
  }
  if !strings.Contains(body, "<!-- rincon: capability=spelling_grammar input_hash=sha256:abc output=issue -->") {
    t.Fatalf("body missing marker: %q", body)
  }
}

func TestManagedForgeIssueBodyLeavesMarkerForAdapter(t *testing.T) {
  body := output.ManagedIssueBody(output.Body{
    Capability: "spelling_grammar",
    InputRef:   "docs/RINCON_WALKTHRU.md",
    InputHash:  "sha256:abc",
    Harness:    "llm",
    Summary:    "typo list",
  })
  if !strings.Contains(body, output.ManagedIssueStart) || !strings.Contains(body, output.ManagedIssueEnd) {
    t.Fatalf("body missing managed block: %q", body)
  }
  if strings.Contains(body, output.IssueMarker(output.Body{
    Capability: "spelling_grammar",
    InputHash:  "sha256:abc",
  })) {
    t.Fatalf("managed body should not include dedup marker before adapter append: %q", body)
  }
}

func TestUpdateForgeIssueBodyReplacesManagedBlockAndPreservesHumanText(t *testing.T) {
  oldBody := output.Body{
    Capability: "spelling_grammar",
    InputRef:   "docs/OLD.md",
    InputHash:  "sha256:abc",
    Summary:    "old typo list",
  }
  newBody := output.Body{
    Capability: "spelling_grammar",
    InputRef:   "docs/OLD.md",
    InputHash:  "sha256:abc",
    Summary:    "new typo list",
  }
  marker := output.IssueMarker(newBody)
  existing := "human note\n\n" + output.ManagedIssueBody(oldBody) + "\n\n" + marker

  body := output.UpdateIssueBody(existing, newBody, marker)
  if !strings.Contains(body, "human note") {
    t.Fatalf("human text not preserved: %q", body)
  }
  if strings.Contains(body, "old typo list") {
    t.Fatalf("old managed body not replaced: %q", body)
  }
  if strings.Contains(body, marker) {
    t.Fatalf("dedup marker should be left for adapter append: %q", body)
  }
}

func TestIssueTitleNormalizesRepoRelativePath(t *testing.T) {
  dir := t.TempDir()
  input := filepath.Join(dir, "docs", "RINCON_WALKTHRU.md")

  got := output.IssueTitle("spelling_grammar", input, dir)
  want := "rincon: spelling_grammar findings in docs/RINCON_WALKTHRU.md"
  if got != want {
    t.Fatalf("issueTitle = %q, want %q", got, want)
  }
}

func TestMaybeWriteForgeOutputCreatesIssue(t *testing.T) {
  fake := compileFakeGH(t)
  addDirToPath(t, filepath.Dir(fake))

  dir := t.TempDir()
  writeForgeConfig(t, dir)
  cfg := &cli.Config{OutcomeDir: filepath.Join(dir, "outcomes")}
  entry, _ := capabilities.FindEntry("spelling_grammar")
  outcome := Outcome{
    Status:     "success",
    Capability: "spelling_grammar",
    Output:     "issue",
    InputRef:   "docs/RINCON_WALKTHRU.md",
    InputHash:  "sha256:create",
    Harness:    "llm",
    Summary:    "typo list",
  }
  var out bytes.Buffer
  if err := maybeWriteForgeOutput(cfg, dir, entry, &outcome, &out); err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(out.String(), "created issue: https://github.com/OWNER/REPO/issues/123") {
    t.Fatalf("stdout = %q", out.String())
  }
  if outcome.ArtifactURL != "https://github.com/OWNER/REPO/issues/123" {
    t.Fatalf("artifact url = %q", outcome.ArtifactURL)
  }
  if outcome.ArtifactID != "123" {
    t.Fatalf("artifact id = %q", outcome.ArtifactID)
  }
}

func TestMaybeWriteForgeOutputUpdatesIssueByMarker(t *testing.T) {
  fake := compileFakeGH(t)
  addDirToPath(t, filepath.Dir(fake))

  dir := t.TempDir()
  writeForgeConfig(t, dir)
  cfg := &cli.Config{OutcomeDir: filepath.Join(dir, "outcomes")}
  entry, _ := capabilities.FindEntry("spelling_grammar")
  outcome := Outcome{
    Status:     "success",
    Capability: "spelling_grammar",
    Output:     "issue",
    InputRef:   "docs/RINCON_WALKTHRU.md",
    InputHash:  "sha256:update",
    Harness:    "llm",
    Summary:    "typo list",
  }
  t.Setenv("FAKEGH_ISSUE_BODY", output.IssueMarker(output.Body{
    Capability: outcome.Capability,
    InputHash:  outcome.InputHash,
  }))
  var out bytes.Buffer
  if err := maybeWriteForgeOutput(cfg, dir, entry, &outcome, &out); err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(out.String(), "updated issue #1 (matched rincon marker; replaced managed body): https://github.com/OWNER/REPO/issues/1") {
    t.Fatalf("stdout = %q", out.String())
  }
  if outcome.ArtifactURL != "https://github.com/OWNER/REPO/issues/1" {
    t.Fatalf("artifact url = %q", outcome.ArtifactURL)
  }
  if outcome.ArtifactID != "1" {
    t.Fatalf("artifact id = %q", outcome.ArtifactID)
  }
}

func TestMaybeWriteForgeOutputCreatesMissingLabel(t *testing.T) {
  fake := compileFakeGH(t)
  addDirToPath(t, filepath.Dir(fake))
  t.Setenv("FAKEGH_LABELS_MISSING", "1")

  dir := t.TempDir()
  writeForgeConfig(t, dir)
  cfg := &cli.Config{OutcomeDir: filepath.Join(dir, "outcomes")}
  entry, _ := capabilities.FindEntry("spelling_grammar")
  outcome := Outcome{
    Status:     "success",
    Capability: "spelling_grammar",
    Output:     "issue",
    InputRef:   "docs/RINCON_WALKTHRU.md",
    InputHash:  "sha256:label",
    Harness:    "llm",
    Summary:    "typo list",
  }
  if err := maybeWriteForgeOutput(cfg, dir, entry, &outcome, nil); err != nil {
    t.Fatal(err)
  }
  if outcome.ArtifactURL == "" {
    t.Fatal("expected issue creation after label ensure")
  }
}

func TestMaybeWriteForgeOutputSkipsNoFindings(t *testing.T) {
  fake := compileFakeGH(t)
  addDirToPath(t, filepath.Dir(fake))

  dir := t.TempDir()
  writeForgeConfig(t, dir)
  cfg := &cli.Config{OutcomeDir: filepath.Join(dir, "outcomes")}
  entry, _ := capabilities.FindEntry("spelling_grammar")
  outcome := Outcome{
    Status:     "success",
    Capability: "spelling_grammar",
    Output:     "issue",
    InputRef:   "docs/CLI.md",
    InputHash:  "sha256:none",
    Harness:    "claude",
    Summary:    "Recommendation: no_issue\nFinding count: 0\n",
  }

  var out bytes.Buffer
  if err := maybeWriteForgeOutput(cfg, dir, entry, &outcome, &out); err != nil {
    t.Fatal(err)
  }
  if outcome.ArtifactURL != "" {
    t.Fatalf("artifact url = %q, want empty", outcome.ArtifactURL)
  }
  if outcome.ArtifactID != "" {
    t.Fatalf("artifact id = %q, want empty", outcome.ArtifactID)
  }
  if !strings.Contains(out.String(), "no issue created: no findings") {
    t.Fatalf("stdout = %q", out.String())
  }
}

func TestShouldSkipIssue(t *testing.T) {
  if !validate.ShouldSkipIssue("Recommendation: no_issue\nFinding count: 0\n") {
    t.Fatal("expected explicit no_issue recommendation to skip issue creation")
  }
  if validate.ShouldSkipIssue("Recommendation: no_issue\nFinding count: 2\n") {
    t.Fatal("expected inconsistent no_issue with findings to create issue")
  }
  if validate.ShouldSkipIssue("Recommendation: no_issue\nFinding count: 0\n\n| lines | exact text | suggested correction | note |") {
    t.Fatal("expected inconsistent no_issue with body to create issue")
  }
  if validate.ShouldSkipIssue("Recommendation: create_issue\nFinding count: 2\n\n| lines | exact text | suggested correction | note |") {
    t.Fatal("expected create_issue recommendation to allow issue creation")
  }
}

func TestFindingRecommendationFromSummary(t *testing.T) {
  rec, count, ok := validate.FindingRecommendationFromSummary("Recommendation: create_issue\nFinding count: 2\n\n| lines | exact text | suggested correction | note |\n")
  if !ok {
    t.Fatal("expected finding recommendation")
  }
  if rec != validate.RecommendationCreateIssue || count != 2 || !validate.HasBodyAfterFindingCountLine("Recommendation: create_issue\nFinding count: 2\n\n| lines | exact text | suggested correction | note |\n") {
    t.Fatalf("findingRecommendationFromSummary = %q, %d", rec, count)
  }
  rec, count, ok = validate.FindingRecommendationFromSummary("Recommendation: no_issue\nFinding count: 0\n")
  if !ok {
    t.Fatal("expected no_issue recommendation")
  }
  if rec != validate.RecommendationNoIssue || count != 0 || validate.HasBodyAfterFindingCountLine("Recommendation: no_issue\nFinding count: 0\n") {
    t.Fatalf("findingRecommendationFromSummary = %q, %d", rec, count)
  }
  rec, count, ok = validate.FindingRecommendationFromSummary("Aider v0.86.2\nModel: test\n\nRecommendation: create_issue\nFinding count: 1\n\n| file | area | finding | recommended follow-up |\n")
  if !ok {
    t.Fatal("expected recommendation after harness banner")
  }
  if rec != validate.RecommendationCreateIssue || count != 1 || !validate.HasBodyAfterFindingCountLine("Aider v0.86.2\nModel: test\n\nRecommendation: create_issue\nFinding count: 1\n\n| file | area | finding | recommended follow-up |\n") {
    t.Fatalf("banner findingRecommendationFromSummary = %q, %d", rec, count)
  }
  if _, _, ok := validate.FindingRecommendationFromSummary("Recommendation: no_issue\n"); ok {
    t.Fatal("expected missing finding count to fail parsing")
  }
}

func TestValidateCapabilityOutput(t *testing.T) {
  scanRepo, _ := capabilities.FindEntry("scan_repo")
  if got := validate.CapabilityOutput(scanRepo, "Recommendation: create_issue\nFinding count: 1\n\n| file | area | finding | recommended follow-up |\n|---|---|---|---|\n| docs/A.md | section | stale command | update it |\n"); got != "" {
    t.Fatalf("valid scan_repo output failure_class=%q", got)
  }
  if got := validate.CapabilityOutput(scanRepo, "Recommendation: no_issue\nFinding count: 0\n"); got != "" {
    t.Fatalf("valid no_issue scan_repo output failure_class=%q", got)
  }
  if got := validate.CapabilityOutput(scanRepo, "## Findings\n1. vague finding\n"); got != "invocation" {
    t.Fatalf("malformed scan_repo output failure_class=%q, want %q", got, "invocation")
  }
  if got := validate.CapabilityOutput(scanRepo, "Recommendation: no_issue\nFinding count: 0\n\n| file | area | finding | recommended follow-up |\n"); got != "invocation" {
    t.Fatalf("inconsistent no_issue scan_repo output failure_class=%q, want %q", got, "invocation")
  }
  multi := "Recommendation: create_issue\nFinding count: 1\n\n| file | area | finding | recommended follow-up |\n|---|---|---|---|\n| docs/A.md | section | stale command | update it |\n\nRecommendation: create_issue\nFinding count: 1\n\n| file | area | finding | recommended follow-up |\n|---|---|---|---|\n| docs/B.md | section | stale command | update it |\n"
  if got := validate.CapabilityOutput(scanRepo, multi); got != "invocation" {
    t.Fatalf("multi-response scan_repo output failure_class=%q, want %q", got, "invocation")
  }
}

func TestRecommendationFromSummary(t *testing.T) {
  rec, ok := validate.RecommendationFromSummary("Recommendation: create_issue\nFinding count: 2\n")
  if !ok || rec != validate.RecommendationCreateIssue {
    t.Fatalf("recommendationFromSummary(create_issue) = %q, %v", rec, ok)
  }
  rec, ok = validate.RecommendationFromSummary("Recommendation: no_issue\nFinding count: 0\n")
  if !ok || rec != validate.RecommendationNoIssue {
    t.Fatalf("recommendationFromSummary(no_issue) = %q, %v", rec, ok)
  }
  if _, ok := validate.RecommendationFromSummary("Finding count: 0\n"); ok {
    t.Fatal("expected missing recommendation to return ok=false")
  }
}

func TestNoFindingsSummary(t *testing.T) {
  cases := []string{
    "",
    "No issues found.\n",
    "No actionable findings.",
    "Issue count: 0",
    "Finding count: 0",
  }
  for _, tc := range cases {
    if !validate.NoFindingsSummary(tc) {
      t.Fatalf("NoFindingsSummary(%q) = false, want true", tc)
    }
  }
  if validate.NoFindingsSummary("Issue count: 2\n\n| lines | exact text | suggested correction | note |") {
    t.Fatal("expected non-zero issue count to be treated as findings")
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
  readEntry, _ := capabilities.FindEntry("scan_repo")    // read-only
  writeEntry, _ := capabilities.FindEntry("propose_fix") // edit+write
  if got := CapabilityTokens(readEntry, nil, nil)["codex_sandbox"]; got != "read-only" {
    t.Errorf("scan_repo codex_sandbox=%q, want read-only", got)
  }
  if got := CapabilityTokens(writeEntry, nil, nil)["codex_sandbox"]; got != "workspace-write" {
    t.Errorf("propose_fix codex_sandbox=%q, want workspace-write", got)
  }
}

func TestCapabilityTokensModel(t *testing.T) {
  entry, _ := capabilities.FindEntry("review_file")

  openrouter := &config.HarnessConfig{Provider: "openrouter", Model: "qwen/qwen3-coder:free"}
  openrouterTokens := CapabilityTokens(entry, openrouter, nil)
  if got := openrouterTokens["model"]; got != "openrouter/qwen/qwen3-coder:free" {
    t.Errorf("openrouter model=%q", got)
  }
  if got := openrouterTokens["provider_model"]; got != "qwen/qwen3-coder:free" {
    t.Errorf("openrouter provider_model=%q", got)
  }
  if got := openrouterTokens["provider_slug"]; got != "openrouter" {
    t.Errorf("openrouter provider_slug=%q", got)
  }

  qualified := &config.HarnessConfig{Provider: "openrouter", Model: "openrouter/qwen/qwen3-coder:free"}
  if got := CapabilityTokens(entry, qualified, nil)["provider_model"]; got != "qwen/qwen3-coder:free" {
    t.Errorf("qualified provider_model=%q", got)
  }

  groq := &config.HarnessConfig{Provider: "groq", Model: "llama-3.3-70b-versatile"}
  if got := CapabilityTokens(entry, groq, nil)["model"]; got != "groq/llama-3.3-70b-versatile" {
    t.Errorf("groq model=%q", got)
  }

  anthropic := &config.HarnessConfig{Provider: "anthropic", Model: "claude-sonnet-4-6"}
  if got := CapabilityTokens(entry, anthropic, nil)["model"]; got != "anthropic/claude-sonnet-4-6" {
    t.Errorf("anthropic model=%q", got)
  }
  if got := CapabilityTokens(entry, anthropic, nil)["provider_model"]; got != "claude-sonnet-4-6" {
    t.Errorf("anthropic provider_model=%q", got)
  }
}

func TestCapabilityTokensCrossProviderModel(t *testing.T) {
  entry, _ := capabilities.FindEntry("review_file")
  hc := &config.HarnessConfig{Provider: "openrouter"}
  cfg := &cli.Config{Model: "deepseek/deepseek-v4-flash"}

  tokens := CapabilityTokens(entry, hc, cfg)
  if got := tokens["model"]; got != "deepseek/deepseek-v4-flash" {
    t.Errorf("model=%q, want deepseek/deepseek-v4-flash", got)
  }
  if got := tokens["provider_model"]; got != "deepseek-v4-flash" {
    t.Errorf("provider_model=%q, want deepseek-v4-flash", got)
  }
  if got := tokens["provider_slug"]; got != "deepseek" {
    t.Errorf("provider_slug=%q, want deepseek", got)
  }
}

func TestCapabilityTokensSameProviderQualified(t *testing.T) {
  entry, _ := capabilities.FindEntry("review_file")
  hc := &config.HarnessConfig{Provider: "openrouter"}
  cfg := &cli.Config{Model: "openrouter/qwen/qwen3-coder:free"}

  tokens := CapabilityTokens(entry, hc, cfg)
  if got := tokens["model"]; got != "openrouter/qwen/qwen3-coder:free" {
    t.Errorf("model=%q, want openrouter/qwen/qwen3-coder:free", got)
  }
  if got := tokens["provider_model"]; got != "qwen/qwen3-coder:free" {
    t.Errorf("provider_model=%q, want qwen/qwen3-coder:free", got)
  }
  if got := tokens["provider_slug"]; got != "openrouter" {
    t.Errorf("provider_slug=%q, want openrouter", got)
  }
}

func TestCapabilityTokensUnqualifiedFallsBackToHarnessProvider(t *testing.T) {
  entry, _ := capabilities.FindEntry("review_file")
  hc := &config.HarnessConfig{Provider: "groq"}
  cfg := &cli.Config{Model: "llama-3.3-70b-versatile"}

  tokens := CapabilityTokens(entry, hc, cfg)
  if got := tokens["model"]; got != "groq/llama-3.3-70b-versatile" {
    t.Errorf("model=%q, want groq/llama-3.3-70b-versatile", got)
  }
  if got := tokens["provider_model"]; got != "llama-3.3-70b-versatile" {
    t.Errorf("provider_model=%q, want llama-3.3-70b-versatile", got)
  }
  if got := tokens["provider_slug"]; got != "groq" {
    t.Errorf("provider_slug=%q, want groq", got)
  }
}

func TestCapabilityTokensDiracCrossProvider(t *testing.T) {
  entry, _ := capabilities.FindEntry("review_file")
  hc := &config.HarnessConfig{Command: "dirac", Provider: "openrouter"}
  cfg := &cli.Config{Model: "deepseek/deepseek-v4-flash"}

  tokens := CapabilityTokens(entry, hc, cfg)
  if got := tokens["provider_slug"]; got != "deepseek" {
    t.Errorf("provider_slug=%q, want deepseek", got)
  }
  if got := tokens["provider_model"]; got != "deepseek-v4-flash" {
    t.Errorf("provider_model=%q, want deepseek-v4-flash", got)
  }
}

func TestCapabilityTokensDiracOpenAI(t *testing.T) {
  entry, _ := capabilities.FindEntry("review_file")
  hc := &config.HarnessConfig{Command: "dirac", Provider: "openrouter"}
  cfg := &cli.Config{Model: "openai/gpt-4o-mini"}

  tokens := CapabilityTokens(entry, hc, cfg)
  if got := tokens["provider_slug"]; got != "openai-native" {
    t.Errorf("provider_slug=%q, want openai-native", got)
  }
  if got := tokens["provider_model"]; got != "gpt-4o-mini" {
    t.Errorf("provider_model=%q, want gpt-4o-mini", got)
  }
}

func TestRouteResolutionCrossProvider(t *testing.T) {
  hc := &config.HarnessConfig{Provider: "openrouter"}
  cfg := &cli.Config{Model: "deepseek/deepseek-v4-flash"}

  route := ResolveRoute(hc, cfg)
  if route.RequestedProvider != "deepseek" {
    t.Errorf("RequestedProvider=%q, want deepseek", route.RequestedProvider)
  }
  if route.RequestedModel != "deepseek/deepseek-v4-flash" {
    t.Errorf("RequestedModel=%q, want deepseek/deepseek-v4-flash", route.RequestedModel)
  }
}

func TestRouteResolutionNormalizesHarnessProviderAlias(t *testing.T) {
  hc := &config.HarnessConfig{Command: "gemini", Provider: "gemini"}
  cfg := &cli.Config{}

  route := ResolveRoute(hc, cfg)
  if route.RequestedProvider != "google" {
    t.Errorf("RequestedProvider=%q, want google", route.RequestedProvider)
  }
  if route.RequestedModel != "gemini-2.5-flash" {
    t.Errorf("RequestedModel=%q, want gemini-2.5-flash", route.RequestedModel)
  }
  if route.ProviderSlug() != "google" {
    t.Errorf("ProviderSlug=%q, want google", route.ProviderSlug())
  }
}

func TestOutcomeModelUsesResolvedRouteDefault(t *testing.T) {
  hc := &config.HarnessConfig{Provider: "openrouter"}
  cfg := &cli.Config{}

  route := ResolveRoute(hc, cfg)
  model := route.QualifiedModel()
  if model == "" {
    model = route.RequestedModel
  }
  if model != "openrouter/free" {
    t.Errorf("outcome model = %q, want openrouter/free", model)
  }
}

func TestOutcomeModelUsesQualifiedRoute(t *testing.T) {
  hc := &config.HarnessConfig{Provider: "openrouter"}
  cfg := &cli.Config{Model: "deepseek/deepseek-v4-flash"}

  route := ResolveRoute(hc, cfg)
  model := route.QualifiedModel()
  if model == "" {
    model = route.RequestedModel
  }
  if model != "deepseek/deepseek-v4-flash" {
    t.Errorf("outcome model = %q, want deepseek/deepseek-v4-flash", model)
  }
}

func TestLoadDefaultHarnesses(t *testing.T) {
  m, err := LoadDefaultHarnesses()
  if err != nil {
    t.Fatal(err)
  }
  want := []string{"claude", "codex", "dirac", "gemini", "llm", "aider", "opencode", "pi"}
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
  if hc := m["dirac"]; hc != nil && hc.StdinFrom != "prompt" {
    t.Errorf("dirac.StdinFrom=%q, want prompt", hc.StdinFrom)
  }
  if hc := m["dirac"]; hc != nil {
    wantArgs := []string{"-y", "--provider", "{provider_slug}", "--model", "{provider_model}"}
    if !reflect.DeepEqual(hc.Args, wantArgs) {
      t.Errorf("dirac args=%q, want %q", hc.Args, wantArgs)
    }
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
  // Other entries (e.g. codex) remain from built-in defaults.
  if _, ok := merged["codex"]; !ok {
    t.Error("expected codex to remain from embedded defaults")
  }
}

func writeFile(path, content string) error {
  return os.WriteFile(path, []byte(content), 0644)
}
