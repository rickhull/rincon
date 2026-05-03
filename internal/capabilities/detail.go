package capabilities

import (
  "fmt"
  "io"
  "strings"
  "text/tabwriter"
)

// DetailFormat writes detailed information about matching capabilities to w.
// If pattern is empty, returns false and writes nothing.
// Returns true if any capabilities matched.
func DetailFormat(w io.Writer, pattern string, status map[string]HarnessStatus) bool {
  if pattern == "" {
    return false
  }

  entries := Named(pattern)
  if len(entries) == 0 {
    return false
  }

  // Pre-compute execution states
  cache := &ExecutionStateCache{cache: make(map[string]ExecutionState, len(entries))}
  for _, e := range entries {
    cache.Get(e, status)
  }

  tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

  for i, e := range entries {
    if i > 0 {
      fmt.Fprintln(tw)
    }

    // Header
    fmt.Fprintf(tw, "[%s]\n", e.Name)
    fmt.Fprintf(tw, "Tier:\t%s\n", e.Tier)
    fmt.Fprintf(tw, "Input:\t%s\n", e.Input)
    fmt.Fprintf(tw, "Output:\t%s\n", e.Output)
    fmt.Fprintf(tw, "Summary:\t%s\n", e.Summary)

    // Execution state
    state := cache.Get(e, status)
    fmt.Fprintf(tw, "State:\t%s\n", state)

    // Available and unavailable harnesses
    avail, unavail, preferred := ResolveEntry(e, status)
    if preferred != "" {
      fmt.Fprintf(tw, "Preferred:\t%s\n", preferred)
    }

    if len(avail) > 0 {
      fmt.Fprintln(tw)
      fmt.Fprintf(tw, "Available Harnesses:\n")
      for _, h := range avail {
        s := status[h]
        fmt.Fprintf(tw, "  %s:\t%s\n", h, s.Path)
      }
    }

    if len(unavail) > 0 {
      fmt.Fprintln(tw)
      fmt.Fprintf(tw, "Unavailable Harnesses:\n")
      for _, h := range unavail {
        s := status[h]
        reason := "not installed"
        if s.Name != "" {
          reason = "not in priority list"
        }
        fmt.Fprintf(tw, "  %s:\t%s\n", h, reason)
      }
    }

    // Prompt preview
    if prompt, err := LoadPrompt(e.Name); err == nil {
      fmt.Fprintln(tw)
      fmt.Fprintln(tw, "Prompt Preview:")
      preview := prompt
      if len(preview) > 200 {
        preview = preview[:200] + "..."
      }
      // Indent preview lines
      for _, line := range strings.Split(preview, "\n") {
        fmt.Fprintf(tw, "  %s\n", line)
      }
    }
  }

  tw.Flush()
  return true
}
