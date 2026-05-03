// Package output handles forge output formatting for capability results.
package output

import (
  "fmt"
  "path/filepath"
  "strings"

  "github.com/rickhull/rincon/internal/adapter"
  "github.com/rickhull/rincon/internal/cli"
)

// Body contains the essential data for formatting output.
type Body struct {
  Capability string
  InputRef   string
  Harness    string
  Summary    string
  InputHash  string
}

// IssueMarker returns the hidden comment marker for deduplication.
func IssueMarker(b Body) string {
  return fmt.Sprintf("<!-- rincon: capability=%s input_hash=%s output=%s -->",
    b.Capability, b.InputHash, "issue")
}

// IssueTitle generates a title for capability findings.
func IssueTitle(capabilityName string, inputRef string, repoPath string) string {
  ref := IssueTitleRef(inputRef, repoPath)
  title := fmt.Sprintf("rincon: %s findings in %s", capabilityName, ref)
  const maxTitleLen = 100
  if len(title) <= maxTitleLen {
    return title
  }
  prefix := fmt.Sprintf("rincon: %s findings in ", capabilityName)
  keep := maxTitleLen - len(prefix) - len("...")
  if keep <= 0 {
    return title[:maxTitleLen]
  }
  if keep > len(ref) {
    keep = len(ref)
  }
  return prefix + "..." + ref[len(ref)-keep:]
}

// IssueTitleRef normalizes input references for issue titles.
func IssueTitleRef(ref string, repoPath string) string {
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
  ManagedIssueStart = "<!-- rincon-managed:start -->"
  ManagedIssueEnd   = "<!-- rincon-managed:end -->"
)

// ManagedIssueBody wraps capability output with managed markers.
func ManagedIssueBody(b Body) string {
  return ManagedIssueStart + "\n" + IssueBody(b, false) + ManagedIssueEnd
}

// UpdateIssueBody replaces the managed section of an existing issue body.
func UpdateIssueBody(existingBody string, newBody Body, marker string) string {
  next := ManagedIssueBody(newBody)
  existingBody = strings.ReplaceAll(existingBody, marker, "")
  start := strings.Index(existingBody, ManagedIssueStart)
  end := strings.Index(existingBody, ManagedIssueEnd)
  if start >= 0 && end >= start {
    end += len(ManagedIssueEnd)
    body := existingBody[:start] + next + existingBody[end:]
    return strings.TrimSpace(body)
  }
  return next
}

// IssueBody formats capability output as an issue body.
func IssueBody(b Body, includeMarker bool) string {
  var sb strings.Builder
  fmt.Fprintf(&sb, "Capability: %s\n", b.Capability)
  fmt.Fprintf(&sb, "Input: %s\n", b.InputRef)
  if b.Harness != "" {
    fmt.Fprintf(&sb, "Harness: %s\n", b.Harness)
  }
  sb.WriteString("\n")
  sb.WriteString(b.Summary)
  if b.Summary != "" && !strings.HasSuffix(b.Summary, "\n") {
    sb.WriteString("\n")
  }
  if includeMarker {
    sb.WriteString("\n")
    sb.WriteString(IssueMarker(b))
  }
  return sb.String()
}

// CommentBody formats capability output as a comment.
func CommentBody(b Body) string {
  var sb strings.Builder
  fmt.Fprintf(&sb, "Capability: %s\n", b.Capability)
  if b.InputRef != "" && b.InputRef != "-" {
    fmt.Fprintf(&sb, "Input: %s\n", b.InputRef)
  }
  if b.Harness != "" {
    fmt.Fprintf(&sb, "Harness: %s\n", b.Harness)
  }
  sb.WriteString("\n")
  sb.WriteString(b.Summary)
  if b.Summary != "" && !strings.HasSuffix(b.Summary, "\n") {
    sb.WriteString("\n")
  }
  sb.WriteString("\n")
  sb.WriteString(IssueMarker(b))
  return sb.String()
}

// FirstNonEmpty returns the first non-empty string from the given values.
func FirstNonEmpty(values ...string) string {
  for _, v := range values {
    if v != "" {
      return v
    }
  }
  return ""
}

// EnsureForgeLabel verifies or creates the forge label for categorization.
func EnsureForgeLabel(a adapter.Adapter) error {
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

// LastPathSegment extracts the final segment from a URL path.
func LastPathSegment(raw string) string {
  raw = strings.TrimSuffix(raw, "/")
  if idx := strings.LastIndexByte(raw, '/'); idx >= 0 && idx+1 < len(raw) {
    return raw[idx+1:]
  }
  return raw
}
