package capabilities

import (
  "strings"
  "sync"
)

var (
  catalogIndex map[string]Entry
  indexOnce    sync.Once
)

// initIndex builds the catalog index once on first use.
func initIndex() {
  indexOnce.Do(func() {
    catalogIndex = make(map[string]Entry, len(Catalog))
    for _, e := range Catalog {
      catalogIndex[e.Name] = e
    }
  })
}

// FindEntry returns the catalog entry with the given name and true if found.
// Uses a lazy-initialized index for O(1) lookup.
func FindEntry(name string) (Entry, bool) {
  initIndex()
  e, ok := catalogIndex[name]
  return e, ok
}

// ByTier returns all catalog entries at the specified tier.
func ByTier(t Tier) []Entry {
  var result []Entry
  for _, e := range Catalog {
    if e.Tier == t {
      result = append(result, e)
    }
  }
  return result
}

// ByInput returns all catalog entries that accept the specified input kind.
func ByInput(k InputKind) []Entry {
  var result []Entry
  for _, e := range Catalog {
    if e.Input == k {
      result = append(result, e)
    }
  }
  return result
}

// ByOutput returns all catalog entries that produce the specified output kind.
func ByOutput(k OutputKind) []Entry {
  var result []Entry
  for _, e := range Catalog {
    if e.Output == k {
      result = append(result, e)
    }
  }
  return result
}

// Executable returns all catalog entries that can be run (Tier A and B).
func Executable() []Entry {
  var result []Entry
  for _, e := range Catalog {
    if IsExecutable(e) {
      result = append(result, e)
    }
  }
  return result
}

// Named returns all catalog entries whose name matches the glob pattern.
// Patterns may include '*' to match any sequence. Exact match if no '*'.
func Named(pattern string) []Entry {
  var result []Entry
  for _, e := range Catalog {
    if matchPattern(pattern, e.Name) {
      result = append(result, e)
    }
  }
  return result
}

// matchPattern returns true if name matches pattern.
// '*' in pattern matches any sequence of characters.
// Supports patterns like "prefix*", "*suffix", "prefix*suffix", "*middle*", etc.
func matchPattern(pattern, name string) bool {
  if pattern == "*" {
    return true
  }
  if !strings.Contains(pattern, "*") {
    return pattern == name
  }

  // Split pattern into parts around '*' tokens
  parts := strings.Split(pattern, "*")
  pos := 0

  for i, part := range parts {
    if part == "" {
      // Leading *, trailing *, or consecutive ** — handled by next part
      continue
    }

    if i == 0 {
      // First part must match at position 0 (no leading *)
      if !strings.HasPrefix(name, part) {
        return false
      }
      pos = len(part)
    } else if i == len(parts)-1 {
      // Last part must match at the end (no trailing *)
      if !strings.HasSuffix(name, part) {
        return false
      }
      // Also verify it appears after the last position
      idx := strings.LastIndex(name, part)
      if idx < pos {
        return false
      }
    } else {
      // Middle part must appear somewhere after the last position
      idx := strings.Index(name[pos:], part)
      if idx < 0 {
        return false
      }
      pos += idx + len(part)
    }
  }

  return true
}

// Filter represents a filtering predicate on catalog entries.
type Filter func(Entry) bool

// Query builds a filtered subset of the catalog using chained predicates.
type Query struct {
  filters []Filter
}

// NewQuery creates a new query over the full catalog.
func NewQuery() *Query {
  return &Query{filters: []Filter{}}
}

// Where adds a filter predicate to the query.
func (q *Query) Where(f Filter) *Query {
  q.filters = append(q.filters, f)
  return q
}

// WithTier filters to entries at the specified tier.
func (q *Query) WithTier(t Tier) *Query {
  return q.Where(func(e Entry) bool { return e.Tier == t })
}

// WithInput filters to entries accepting the specified input kind.
func (q *Query) WithInput(k InputKind) *Query {
  return q.Where(func(e Entry) bool { return e.Input == k })
}

// WithOutput filters to entries producing the specified output kind.
func (q *Query) WithOutput(k OutputKind) *Query {
  return q.Where(func(e Entry) bool { return e.Output == k })
}

// WithName filters to entries matching the pattern (supports '*' glob).
func (q *Query) WithName(pattern string) *Query {
  return q.Where(func(e Entry) bool { return matchPattern(pattern, e.Name) })
}

// WithState filters to entries in the specified execution state.
func (q *Query) WithState(state ExecutionState, status map[string]HarnessStatus) *Query {
  return q.Where(func(e Entry) bool {
    return ExecutionStateOf(e, status) == state
  })
}

// WithExecutable filters to entries that can be run (Tier A and B).
func (q *Query) WithExecutable() *Query {
  return q.Where(func(e Entry) bool { return IsExecutable(e) })
}

// Results returns the entries matching all filters in the query.
func (q *Query) Results() []Entry {
  var result []Entry
  for _, e := range Catalog {
    match := true
    for _, f := range q.filters {
      if !f(e) {
        match = false
        break
      }
    }
    if match {
      result = append(result, e)
    }
  }
  return result
}
