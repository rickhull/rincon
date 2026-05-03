package capabilities

import (
  "fmt"
  "io"
  "strings"
  "text/tabwriter"
)

type ExecutionState string

const (
  StateRunnable  ExecutionState = "runnable"
  StateNoHarness ExecutionState = "no_harness"
  StatePlanned   ExecutionState = "planned"
  StateBroken    ExecutionState = "broken"
)

// ExecutionStateOf returns the execution state for a single catalog entry
// given a probed harness map. Exported wrapper around the internal
// executionState used by PrintReport, for callers like `rincon status`
// that need per-entry state without rendering the full table.
func ExecutionStateOf(e Entry, status map[string]HarnessStatus) ExecutionState {
  return executionState(e, status)
}

func executionState(e Entry, status map[string]HarnessStatus) ExecutionState {
  if !IsExecutable(e) {
    return StatePlanned
  }
  if _, err := LoadPrompt(e.Name); err != nil {
    return StateBroken
  }
  avail, _, _ := ResolveEntry(e, status)
  if len(avail) == 0 {
    return StateNoHarness
  }
  return StateRunnable
}

// IsExecutable reports whether rincon do supports running this capability.
// Tier A and Tier B entries are executable. Missing prompts surface as
// StateBroken in the capabilities report.
func IsExecutable(e Entry) bool {
  return e.Tier == TierA || e.Tier == TierB
}

// PrintReport writes a human-readable capabilities report to w. Format
// mirrors diagnostics.PrintDiagnostics: bracketed sections, plain text,
// no JSON.
func PrintReport(w io.Writer, status map[string]HarnessStatus) {
  fmt.Fprintln(w, "Rincon Capabilities")
  fmt.Fprintln(w)

  fmt.Fprintln(w, "[harnesses]")
  htw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
  for _, name := range SortedHarnessNames() {
    s := status[name]
    if s.Available {
      fmt.Fprintf(htw, "%s:\t%s\n", name, s.Path)
    } else {
      fmt.Fprintf(htw, "%s:\tmissing\n", name)
    }
  }
  htw.Flush()
  fmt.Fprintln(w)

  // [provider keys] — presence-only check via internal/secrets.
  // Rincon never reads these values.
  fmt.Fprintln(w, "[provider keys]  (presence-only; values never read)")
  keys := ProbeKeys()
  ktw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
  for _, name := range ProviderKeys {
    k := keys[name]
    if k.Present {
      fmt.Fprintf(ktw, "%s:\tset\n", name)
    } else {
      fmt.Fprintf(ktw, "%s:\tmissing\n", name)
    }
  }
  ktw.Flush()
  fmt.Fprintln(w)

  fmt.Fprintln(w, "[capabilities]")
  ctw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
  fmt.Fprintln(ctw, "CAPABILITY\tTIER\tSTATE\tAVAIL\tPREFERRED\tHARNESSES")
  for _, e := range Catalog {
    state := executionState(e, status)
    avail, _, preferred := ResolveEntry(e, status)
    if preferred == "" {
      preferred = "-"
    }
    harnesses := "-"
    if len(avail) > 0 {
      harnesses = strings.Join(avail, ", ")
    }
    fmt.Fprintf(ctw, "%s\t%s\t%s\t%d/%d\t%s\t%s\n",
      e.Name, e.Tier, state, len(avail), len(e.Priority), preferred, harnesses)
  }
  ctw.Flush()
}
