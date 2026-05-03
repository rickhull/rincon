package harness

import (
  "crypto/sha256"
  "encoding/hex"
  "fmt"
  "io"
  "os"
  "os/exec"
  "path/filepath"
  "strings"

  "github.com/rickhull/rincon/internal/adapter"
  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/forge"
  iringit "github.com/rickhull/rincon/internal/git"
)

type PreparedInput struct {
  Body string
  Kind capabilities.InputKind
  Ref  string
  Hash string
}

// RunDo executes a single capability end-to-end: catalog lookup → harness
// resolution → input preparation → prompt composition → exec → outcome.json.
// Output is written to outWriter and an outcome.json is dropped in
// cfg.OutcomeDir.
func RunDo(cfg *cli.Config, outWriter io.Writer) error {
  if cfg.Capability == "" {
    return cli.FatalMissing.With("name=CAPABILITY")
  }

  entry, ok := capabilities.FindEntry(cfg.Capability)
  if !ok {
    return cli.FatalNotFound.With(fmt.Sprintf("capability=%s", cfg.Capability))
  }
  if !capabilities.IsExecutable(entry) {
    return cli.FatalUnsupported.With(
      fmt.Sprintf("capability=%s is %s and not executable yet", entry.Name, entry.Tier))
  }

  repoPath := cfg.RepoPath
  if repoPath == "" {
    repoPath, _ = os.Getwd()
  }

  preferred := cfg.Harness
  if preferred == "" {
    status := capabilities.Probe()
    _, _, preferred = capabilities.ResolveEntry(entry, status)
    if preferred == "" {
      return cli.FatalUnavailable.With(
        fmt.Sprintf("no harness available for %s; install one of %s",
          entry.Name, strings.Join(entry.Priority, ", ")))
    }
  }

  hc, err := ResolveHarness(preferred, repoPath)
  if err != nil {
    return err
  }

  prompt, err := capabilities.LoadPrompt(entry.Name)
  if err != nil {
    return err
  }

  input, err := prepareInput(entry.Input, cfg, repoPath)
  if err != nil {
    return err
  }

  composed := prompt
  if input.Body != "" {
    composed += input.Body
  }

  tokens := CapabilityTokens(entry, hc, cfg)

  res, err := execHarness(hc, composed, repoPath, tokens, resolveExecTimeout(entry.TimeoutSeconds, hc, cfg.Timeout))
  if err != nil {
    return err
  }

  if outWriter != nil && res.Stdout != "" {
    fmt.Fprint(outWriter, res.Stdout)
    if !strings.HasSuffix(res.Stdout, "\n") {
      fmt.Fprintln(outWriter)
    }
  }

  outcome := Outcome{
    Status:          res.Status,
    WorkItemID:      cfg.WorkItemID,
    Harness:         preferred,
    Command:         hc.Command,
    Model:           cfg.Model,
    Repo:            cfg.Repo,
    Task:            entry.Name,
    Capability:      entry.Name,
    Output:          entry.Output,
    Summary:         res.Stdout,
    InputKind:       input.Kind,
    InputRef:        input.Ref,
    InputHash:       input.Hash,
    DurationSeconds: res.DurationSeconds,
    StdoutBytes:     res.StdoutBytes,
    ExitCode:        res.ExitCode,
    TimedOut:        res.TimedOut,
    GitStatus:       res.GitStatus,
    FailureClass:    res.FailureClass,
    Route:           routeResolution(hc, cfg),
  }

  if res.Status == OutcomeSuccess {
    if fc := validateCapabilityOutput(entry, outcome.Summary); fc != FailureNone {
      outcome.Status = OutcomeRetryableFailure
      outcome.FailureClass = fc
      if err := WriteOutcome(cfg.OutcomeDir, outcome); err != nil {
        return err
      }
      return cli.FatalUnavailable.With(
        fmt.Sprintf("harness %s output failed %s contract", hc.Command, entry.Name))
    }
  }

  if res.Status != OutcomeSuccess {
    if err := WriteOutcome(cfg.OutcomeDir, outcome); err != nil {
      return err
    }
    return cli.FatalUnavailable.With(
      fmt.Sprintf("harness %s exited %d (status=%s)", hc.Command, res.ExitCode, res.Status))
  }
  if err := maybeWriteForgeOutput(cfg, repoPath, entry, &outcome, outWriter); err != nil {
    return err
  }
  if err := WriteOutcome(cfg.OutcomeDir, outcome); err != nil {
    return err
  }
  return nil
}

// prepareInput dispatches on the capability's declared input shape.
func prepareInput(kind capabilities.InputKind, cfg *cli.Config, repoPath string) (PreparedInput, error) {
  switch kind {
  case capabilities.InputNone:
    return PreparedInput{Kind: capabilities.InputNone, Ref: "-", Hash: hashInput(nil)}, nil
  case capabilities.InputFile:
    if cfg.File == "" {
      return PreparedInput{}, cli.FatalMissing.With("file=PATH")
    }
    data, err := os.ReadFile(cfg.File)
    if err != nil {
      return PreparedInput{}, cli.FatalNotFound.With(fmt.Sprintf("file=%s: %v", cfg.File, err))
    }
    return PreparedInput{Body: string(data), Kind: capabilities.InputFile, Ref: cfg.File, Hash: hashInput(data)}, nil
  case capabilities.InputFiles:
    if cfg.Files == "" {
      return PreparedInput{}, cli.FatalMissing.With("files=PATH,PATH")
    }
    paths := strings.Split(cfg.Files, ",")
    var b strings.Builder
    var refs []string
    for _, p := range paths {
      p = strings.TrimSpace(p)
      if p == "" {
        continue
      }
      data, err := os.ReadFile(p)
      if err != nil {
        return PreparedInput{}, cli.FatalNotFound.With(fmt.Sprintf("file=%s: %v", p, err))
      }
      refs = append(refs, p)
      fmt.Fprintf(&b, "--- file: %s ---\n", p)
      b.Write(data)
      if len(data) > 0 && data[len(data)-1] != '\n' {
        b.WriteByte('\n')
      }
    }
    body := b.String()
    return PreparedInput{Body: body, Kind: capabilities.InputFiles, Ref: strings.Join(refs, ","), Hash: hashInput([]byte(body))}, nil
  case capabilities.InputDiff:
    base := cfg.DiffBase
    if base == "" {
      defaultBranch, err := iringit.DefaultBranch(repoPath)
      if err != nil {
        return PreparedInput{}, cli.FatalBadArg.With(fmt.Sprintf("default branch: %v", err))
      }
      base = defaultBranch
    }
    head := cfg.DiffHead
    if head == "" {
      head = "HEAD"
    }
    out, err := exec.Command("git", "-C", repoPath, "diff", base+"..."+head).Output()
    if err != nil {
      return PreparedInput{}, cli.FatalBadArg.With(fmt.Sprintf("git diff %s...%s: %v", base, head, err))
    }
    return PreparedInput{Body: string(out), Kind: capabilities.InputDiff, Ref: base + "..." + head, Hash: hashInput(out)}, nil
  case capabilities.InputArtifact:
    return prepareArtifactInput(cfg, repoPath)
  default:
    return PreparedInput{}, cli.FatalUnsupported.With(fmt.Sprintf("input=%s", kind))
  }
}

// prepareArtifactInput fetches a forge artifact (currently an issue) and
// formats its title, state, labels, and body as the prompt input. The
// artifact reference is supplied via cfg.ID; the rest of the forge
// coordinates are read from .rincon.toml just like the issue-output path.
func prepareArtifactInput(cfg *cli.Config, repoPath string) (PreparedInput, error) {
  if cfg.ID == "" {
    return PreparedInput{}, cli.FatalMissing.With("id=NUMBER")
  }
  if err := applyRepoForgeConfig(cfg, repoPath); err != nil {
    return PreparedInput{}, err
  }
  if err := forge.ResolveDefaults(cfg); err != nil {
    return PreparedInput{}, err
  }
  if cfg.Artifact == "" || cfg.Artifact == cli.ArtifactPullRequest {
    cfg.Artifact = cli.ArtifactIssue
  }
  a, err := adapter.NewAdapter(cfg, nil)
  if err != nil {
    return PreparedInput{}, err
  }
  art, err := a.Read()
  if err != nil {
    return PreparedInput{}, cli.FatalUnavailable.With(fmt.Sprintf("read artifact %s#%s: %v", cfg.Repo, cfg.ID, err))
  }
  body := formatArtifactInput(art)
  ref := cfg.Repo + "#" + cfg.ID
  return PreparedInput{
    Body: body,
    Kind: capabilities.InputArtifact,
    Ref:  ref,
    Hash: hashInput([]byte(body)),
  }, nil
}

func formatArtifactInput(a *adapter.Artifact) string {
  var b strings.Builder
  if a.Title != "" {
    fmt.Fprintf(&b, "Title: %s\n", a.Title)
  }
  if a.State != "" {
    fmt.Fprintf(&b, "State: %s\n", a.State)
  }
  if len(a.Labels) > 0 {
    fmt.Fprintf(&b, "Labels: %s\n", strings.Join(a.Labels, ", "))
  }
  if a.URL != "" {
    fmt.Fprintf(&b, "URL: %s\n", a.URL)
  }
  b.WriteString("\n")
  b.WriteString(a.Body)
  if a.Body != "" && !strings.HasSuffix(a.Body, "\n") {
    b.WriteByte('\n')
  }
  return b.String()
}

func resolveExecTimeout(capabilityTimeout int, hc *config.HarnessConfig, cfgTimeout int) int {
  if capabilityTimeout > 0 {
    return capabilityTimeout
  }
  if hc != nil && hc.TimeoutSeconds > 0 {
    return hc.TimeoutSeconds
  }
  if cfgTimeout > 0 {
    return cfgTimeout
  }
  return 900
}

func hashInput(data []byte) string {
  sum := sha256.Sum256(data)
  return "sha256:" + hex.EncodeToString(sum[:])
}

func maybeWriteForgeOutput(cfg *cli.Config, repoPath string, entry capabilities.Entry, outcome *Outcome, outWriter io.Writer) error {
  if outcome.Status != OutcomeSuccess {
    return nil
  }
  switch entry.Output {
  case capabilities.OutputIssue:
    return writeForgeIssue(cfg, repoPath, entry, outcome, outWriter)
  case capabilities.OutputComment:
    return writeForgeComment(cfg, repoPath, entry, outcome, outWriter)
  default:
    return nil
  }
}

func writeForgeIssue(cfg *cli.Config, repoPath string, entry capabilities.Entry, outcome *Outcome, outWriter io.Writer) error {
  if shouldSkipIssue(outcome.Summary) {
    if outWriter != nil {
      fmt.Fprintln(outWriter, "\n[rincon] no issue created: no findings")
    }
    return nil
  }
  if err := applyRepoForgeConfig(cfg, repoPath); err != nil {
    return err
  }
  if err := forge.ResolveDefaults(cfg); err != nil {
    return err
  }

  cfg.Artifact = cli.ArtifactIssue
  cfg.State = cli.StateOpen
  if cfg.Limit <= 0 {
    cfg.Limit = 100
  }
  cfg.Title = issueTitle(entry, *outcome, repoPath)
  cfg.Marker = issueMarker(*outcome)

  a, err := adapter.NewAdapter(cfg, nil)
  if err != nil {
    return err
  }
  if err := ensureForgeLabel(a); err != nil {
    return err
  }
  if existing, err := a.Select(); err != nil {
    return err
  } else if existing != nil {
    cfg.ID = firstNonEmpty(existing.Number, existing.ID)
    if cfg.ID == "" {
      return cli.FatalUnavailable.With("matched issue missing number/id")
    }
    cfg.Body = updateForgeIssueBody(existing.Body, *outcome, cfg.Marker)
    if err := a.Update(); err != nil {
      return err
    }
    outcome.ArtifactID = cfg.ID
    outcome.ArtifactURL = existing.URL
    if outWriter != nil {
      fmt.Fprintf(outWriter, "\n[rincon] updated issue #%s (matched rincon marker; replaced managed body)", cfg.ID)
      if existing.URL != "" {
        fmt.Fprintf(outWriter, ": %s", existing.URL)
      }
      fmt.Fprintln(outWriter)
    }
    return nil
  }

  cfg.Body = managedForgeIssueBody(*outcome)
  url, err := a.Create()
  if err != nil {
    return err
  }
  outcome.ArtifactURL = url
  outcome.ArtifactID = lastPathSegment(url)
  if outWriter != nil && url != "" {
    fmt.Fprintf(outWriter, "\n[rincon] created issue: %s\n", url)
  }
  return nil
}

// writeForgeComment posts the harness summary as a comment on the artifact
// identified by cfg.ID. For capabilities with InputArtifact, prepareInput
// has already populated cfg.ID and cfg.Artifact. For others (review_diff
// and Tier C), the user must supply id= and the artifact kind defaults
// from cfg.Artifact (ArtifactPullRequest by default; override with
// artifact=issue|pull_request).
//
// v1 has no dedup: every successful run appends a new comment. The body
// includes a hidden marker so a future stair can implement update-in-place
// once adapters grow ListComments / UpdateComment.
func writeForgeComment(cfg *cli.Config, repoPath string, entry capabilities.Entry, outcome *Outcome, outWriter io.Writer) error {
  if cfg.ID == "" {
    return cli.FatalMissing.With("id=NUMBER (target artifact for comment output)")
  }
  if err := applyRepoForgeConfig(cfg, repoPath); err != nil {
    return err
  }
  if err := forge.ResolveDefaults(cfg); err != nil {
    return err
  }
  if cfg.Artifact == "" {
    cfg.Artifact = cli.ArtifactPullRequest
  }
  cfg.CommentBody = managedForgeCommentBody(*outcome)
  cfg.Marker = issueMarker(*outcome)

  a, err := adapter.NewAdapter(cfg, nil)
  if err != nil {
    return err
  }
  url, err := a.Comment()
  if err != nil {
    return err
  }
  outcome.ArtifactID = cfg.ID
  if url != "" {
    outcome.ArtifactURL = url
  }
  if outWriter != nil {
    fmt.Fprintf(outWriter, "\n[rincon] posted comment on %s #%s", cfg.Artifact, cfg.ID)
    if url != "" {
      fmt.Fprintf(outWriter, ": %s", url)
    }
    fmt.Fprintln(outWriter)
  }
  return nil
}

func managedForgeCommentBody(outcome Outcome) string {
  var b strings.Builder
  fmt.Fprintf(&b, "Capability: %s\n", outcome.Capability)
  if outcome.InputRef != "" && outcome.InputRef != "-" {
    fmt.Fprintf(&b, "Input: %s\n", outcome.InputRef)
  }
  if outcome.Harness != "" {
    fmt.Fprintf(&b, "Harness: %s\n", outcome.Harness)
  }
  b.WriteString("\n")
  b.WriteString(outcome.Summary)
  if outcome.Summary != "" && !strings.HasSuffix(outcome.Summary, "\n") {
    b.WriteString("\n")
  }
  b.WriteString("\n")
  b.WriteString(issueMarker(outcome))
  return b.String()
}

func applyRepoForgeConfig(cfg *cli.Config, repoPath string) error {
  rc, err := config.Read(filepath.Join(repoPath, config.Filename))
  if err != nil {
    return cli.FatalBadArg.With(fmt.Sprintf("reading %s: %v", config.Filename, err))
  }
  if rc.Forge == nil {
    return cli.FatalMissing.With("[forge] in .rincon.toml")
  }
  if cfg.Repo == "" {
    cfg.Repo = rc.Forge.Repo
  }
  if cfg.Label == "" {
    cfg.Label = rc.Forge.Label
  }
  if cfg.Host == "" {
    cfg.Host = rc.Forge.Hostname
  }
  if cfg.CLI == "" && rc.Forge.CLI != "" {
    cfg.CLI = cli.CLIName(rc.Forge.CLI)
  }
  if cfg.Forge == "" && rc.Forge.Forge != "" {
    cfg.Forge = cli.ForgeKey(rc.Forge.Forge)
  }
  return nil
}

func issueMarker(outcome Outcome) string {
  return fmt.Sprintf("<!-- rincon: capability=%s input_hash=%s output=%s -->",
    outcome.Capability, outcome.InputHash, outcome.Output)
}

func issueTitle(entry capabilities.Entry, outcome Outcome, repoPath string) string {
  ref := issueTitleRef(outcome.InputRef, repoPath)
  title := fmt.Sprintf("rincon: %s findings in %s", entry.Name, ref)
  const maxTitleLen = 100
  if len(title) <= maxTitleLen {
    return title
  }
  prefix := fmt.Sprintf("rincon: %s findings in ", entry.Name)
  keep := maxTitleLen - len(prefix) - len("...")
  if keep <= 0 {
    return title[:maxTitleLen]
  }
  if keep > len(ref) {
    keep = len(ref)
  }
  return prefix + "..." + ref[len(ref)-keep:]
}

func issueTitleRef(ref string, repoPath string) string {
  ref = strings.TrimSpace(ref)
  if ref == "" || ref == "-" {
    return "input"
  }
  parts := strings.Split(ref, ",")
  for i, part := range parts {
    part = strings.TrimSpace(part)
    part = strings.ReplaceAll(part, "\n", " ")
    if filepath.IsAbs(part) && repoPath != "" {
      if rel, err := filepath.Rel(repoPath, part); err == nil && rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." {
        part = rel
      }
    }
    parts[i] = filepath.ToSlash(filepath.Clean(part))
  }
  return strings.Join(parts, ",")
}

const (
  managedIssueStart = "<!-- rincon-managed:start -->"
  managedIssueEnd   = "<!-- rincon-managed:end -->"
)

func managedForgeIssueBody(outcome Outcome) string {
  return managedIssueStart + "\n" + forgeIssueBody(outcome, false) + managedIssueEnd
}

func updateForgeIssueBody(existingBody string, outcome Outcome, marker string) string {
  next := managedForgeIssueBody(outcome)
  existingBody = strings.ReplaceAll(existingBody, marker, "")
  start := strings.Index(existingBody, managedIssueStart)
  end := strings.Index(existingBody, managedIssueEnd)
  if start >= 0 && end >= start {
    end += len(managedIssueEnd)
    body := existingBody[:start] + next + existingBody[end:]
    return strings.TrimSpace(body)
  }
  return next
}

func forgeIssueBody(outcome Outcome, includeMarker bool) string {
  var b strings.Builder
  fmt.Fprintf(&b, "Capability: %s\n", outcome.Capability)
  fmt.Fprintf(&b, "Input: %s\n", outcome.InputRef)
  if outcome.Harness != "" {
    fmt.Fprintf(&b, "Harness: %s\n", outcome.Harness)
  }
  b.WriteString("\n")
  b.WriteString(outcome.Summary)
  if outcome.Summary != "" && !strings.HasSuffix(outcome.Summary, "\n") {
    b.WriteString("\n")
  }
  if includeMarker {
    b.WriteString("\n")
    b.WriteString(issueMarker(outcome))
  }
  return b.String()
}

func firstNonEmpty(values ...string) string {
  for _, v := range values {
    if v != "" {
      return v
    }
  }
  return ""
}

func shouldSkipIssue(s string) bool {
  if rec, ok := findingRecommendationFromSummary(s); ok {
    return rec.Recommendation == FindingRecommendationNoIssue && rec.FindingCount == 0 && !rec.HasBody
  }
  return noFindingsSummary(s)
}

func validateCapabilityOutput(entry capabilities.Entry, summary string) FailureClass {
  if !entry.StructuredContract {
    return FailureNone
  }
  recHeaders, countHeaders := structuredHeaderCounts(summary)
  if recHeaders != 1 || countHeaders != 1 {
    return FailureInvocation
  }
  rec, ok := findingRecommendationFromSummary(summary)
  if !ok {
    return FailureInvocation
  }
  switch rec.Recommendation {
  case FindingRecommendationNoIssue:
    if rec.FindingCount != 0 || rec.HasBody {
      return FailureInvocation
    }
  case FindingRecommendationCreateIssue:
    if rec.FindingCount <= 0 || !rec.HasBody {
      return FailureInvocation
    }
  default:
    return FailureInvocation
  }
  return FailureNone
}

func structuredHeaderCounts(s string) (int, int) {
  recHeaders := 0
  countHeaders := 0
  for _, line := range strings.Split(s, "\n") {
    line = strings.ToLower(strings.TrimSpace(line))
    switch {
    case strings.HasPrefix(line, "recommendation:"):
      recHeaders++
    case strings.HasPrefix(line, "finding count:"):
      countHeaders++
    }
  }
  return recHeaders, countHeaders
}

type FindingRecommendation string

const (
  FindingRecommendationCreateIssue FindingRecommendation = "create_issue"
  FindingRecommendationNoIssue     FindingRecommendation = "no_issue"
)

type findingRecommendation struct {
  Recommendation FindingRecommendation
  FindingCount   int
  HasBody        bool
}

func findingRecommendationFromSummary(s string) (findingRecommendation, bool) {
  lines := strings.Split(s, "\n")
  rec, recIndex, ok := recommendationLine(lines)
  if !ok {
    return findingRecommendation{}, false
  }
  count, countIndex, ok := findingCountLine(lines, recIndex)
  if !ok {
    return findingRecommendation{}, false
  }
  return findingRecommendation{
    Recommendation: rec,
    FindingCount:   count,
    HasBody:        hasBodyAfterIndex(lines, countIndex),
  }, true
}

func recommendationFromSummary(s string) (FindingRecommendation, bool) {
  rec, _, ok := recommendationLine(strings.Split(s, "\n"))
  return rec, ok
}

func recommendationLine(lines []string) (FindingRecommendation, int, bool) {
  for i, line := range lines {
    line = strings.TrimSpace(line)
    if line == "" {
      continue
    }
    const prefix = "recommendation:"
    lower := strings.ToLower(line)
    if !strings.HasPrefix(lower, prefix) {
      continue
    }
    value := strings.TrimSpace(line[len(prefix):])
    value = strings.ToLower(strings.TrimSpace(value))
    switch FindingRecommendation(value) {
    case FindingRecommendationCreateIssue, FindingRecommendationNoIssue:
      return FindingRecommendation(value), i, true
    default:
      return "", 0, false
    }
  }
  return "", 0, false
}

func findingCountLine(lines []string, recIndex int) (int, int, bool) {
  for i := recIndex + 1; i < len(lines); i++ {
    line := lines[i]
    line = strings.TrimSpace(line)
    if line == "" {
      continue
    }
    const prefix = "finding count:"
    lower := strings.ToLower(line)
    if !strings.HasPrefix(lower, prefix) {
      return 0, 0, false
    }
    var count int
    if _, err := fmt.Sscanf(strings.TrimSpace(line[len(prefix):]), "%d", &count); err != nil || count < 0 {
      return 0, 0, false
    }
    return count, i, true
  }
  return 0, 0, false
}

func hasNonEmptyLinesAfter(lines []string, count int) bool {
  seen := 0
  for _, line := range lines {
    if strings.TrimSpace(line) == "" {
      continue
    }
    seen++
    if seen > count {
      return true
    }
  }
  return false
}

// hasBodyAfterHeader checks whether there are non-empty lines after
// the "Finding count:" line. Commentary before the recommendation header
// (e.g. from aider's ask mode) should not count as body content.
func hasBodyAfterHeader(lines []string) bool {
  const prefix = "finding count:"
  for i, line := range lines {
    if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), prefix) {
      return hasBodyAfterIndex(lines, i)
    }
  }
  return false
}

func hasBodyAfterIndex(lines []string, index int) bool {
  for i := index + 1; i < len(lines); i++ {
    if strings.TrimSpace(lines[i]) == "" {
      continue
    }
    return true
  }
  return false
}

func noFindingsSummary(s string) bool {
  normalized := strings.ToLower(strings.TrimSpace(s))
  normalized = strings.TrimRight(normalized, ".!")
  switch normalized {
  case "", "no issues found", "no issue found", "no findings", "no actionable findings", "no actionable issues", "issue count: 0", "finding count: 0":
    return true
  default:
    return false
  }
}

func ensureForgeLabel(a adapter.Adapter) error {
  report := a.VerifyLabel()
  if report.OK || report.Exists {
    return nil
  }
  if !report.RepoPresent {
    return cli.FatalMissing.With("repo")
  }
  if err := a.CreateLabel(); err != nil {
    return err
  }
  return nil
}

func lastPathSegment(raw string) string {
  raw = strings.TrimSuffix(raw, "/")
  if idx := strings.LastIndexByte(raw, '/'); idx >= 0 && idx+1 < len(raw) {
    return raw[idx+1:]
  }
  return raw
}
