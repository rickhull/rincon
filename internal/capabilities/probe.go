package capabilities

import (
	"sort"

	"github.com/rickhull/rincon/internal/diagnostics"
)

// HarnessStatus is the per-harness probe result. Notes is reserved for
// future per-harness qualifications (e.g. ".claude/settings.json present").
// In v1 it stays empty for every harness.
type HarnessStatus struct {
	Name      string
	Available bool
	Path      string
	Notes     []string
}

// HarnessNames is the set of harnesses Rincon knows how to drive.
// Resolution order for each capability comes from Entry.Priority, not
// this list.
var HarnessNames = []string{
	"claude", "codex", "gemini", "llm", "opencode", "pi",
}

// Probe walks HarnessNames and resolves each binary on PATH using the
// existing diagnostics.CmdPath helper.
func Probe() map[string]HarnessStatus {
	out := make(map[string]HarnessStatus, len(HarnessNames))
	for _, name := range HarnessNames {
		path := diagnostics.CmdPath(name)
		out[name] = HarnessStatus{
			Name:      name,
			Available: path != "",
			Path:      path,
		}
	}
	return out
}

// ResolveEntry intersects an Entry's priority list with the probed
// harness status, returning the available harnesses (in priority order),
// the unavailable ones (in priority order), and the preferred name
// (highest-priority available, or "" if none).
func ResolveEntry(e Entry, status map[string]HarnessStatus) (available, unavailable []string, preferred string) {
	for _, h := range e.Priority {
		s, ok := status[h]
		if ok && s.Available {
			available = append(available, h)
			if preferred == "" {
				preferred = h
			}
		} else {
			unavailable = append(unavailable, h)
		}
	}
	return available, unavailable, preferred
}

// SortedHarnessNames returns HarnessNames in deterministic order for
// reporting. The returned slice is a copy.
func SortedHarnessNames() []string {
	out := append([]string(nil), HarnessNames...)
	sort.Strings(out)
	return out
}
