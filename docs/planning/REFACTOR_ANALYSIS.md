# Refactor Analysis

## Primary Refactor Opportunity (STAIRCASE.md S6 Note)

**Extract shared route/harness resolution logic into a lower-level package.**

Currently, route resolution and harness config merging logic exists in:
- `internal/harness/tokens.go` → `ResolveRoute()` (line 45)
- `internal/harness/harness.go` → `MergedHarnesses()` (line 212), `ResolveHarness()` (line 230)
- `internal/diagnostics/reachability.go` → `harnessSpecs()`, `normalizeReachabilityHarness()`, `cloneHarnessConfig()`

**Problem**: These three packages need the same route resolution logic, creating cross-package coupling and duplicated helper functions.

**Proposed Solution**: Extract to `internal/route` package (or similar):
- Move `ResolveRoute()` from harness/tokens.go
- Move `RouteResolution` type from harness/harness.go
- Move `resolveProviderKey()` helper
- Move `MergedHarnesses()` and merge logic
- Optionally move `cloneHarnessConfig()` (currently in reachability.go as local utility)

**Benefits**:
- Single source of truth for route resolution
- Remove imports of `internal/harness` from `internal/diagnostics`
- Enable `internal/reachability` to exist as standalone package
- Prepare for Stair 4 context-budget routing logic to be centralized

**Estimated impact**: ~150 lines moved, 3 files simplified, 1 new package created

---

## Code Reduction & Simplification Opportunities

### 1. Unnecessary Wrapper Functions (HIGH - Easy win)

**Location**: `internal/harness/harness.go:519-528`

```go
func routeResolution(hc *config.HarnessConfig, cfg *cli.Config) RouteResolution {
  return ResolveRoute(hc, cfg)
}

func outcomeModel(route RouteResolution) string {
  if m := route.QualifiedModel(); m != "" {
    return m
  }
  return route.RequestedModel
}
```

**Issues**:
- `routeResolution()` is a passthrough wrapper with no added value
- `outcomeModel()` is only used once in `internal/harness/do.go:110`
- Both are defined far from their sole call sites

**Action**: 
- Remove `routeResolution()`, change `do.go:104` to call `ResolveRoute()` directly
- Inline `outcomeModel()` logic at line 110 or make it a tiny private func in do.go

**Code saved**: ~10 lines, improved clarity

---

### 2. Harness Config Cloning (MEDIUM - Duplication)

**Locations**: 
- `internal/diagnostics/reachability.go:783-791` - `cloneHarnessConfig()`
- Used 2+ times in reachability, likely needed after refactor move to new package

**Action**: After extracting to `internal/route`, move `cloneHarnessConfig()` there too since it's a config manipulation utility

**Code saved**: ~10 lines, single home for config cloning logic

---

### 3. Dedup Logic Pattern (MEDIUM - Extractable)

**Location**: `internal/diagnostics/reachability.go:793-805`

```go
func dedupeReachabilitySpecs(specs []reachabilitySpec) []reachabilitySpec {
  seen := map[string]bool{}
  out := make([]reachabilitySpec, 0, len(specs))
  for _, spec := range specs {
    key := string(spec.Kind) + "|" + spec.Name + "|" + spec.Harness + "|" + spec.APIBase
    if seen[key] {
      continue
    }
    seen[key] = true
    out = append(out, spec)
  }
  return out
}
```

**Pattern**: This is a hand-rolled dedup using a map. Equivalent pattern exists in 2-3 other files (provider metadata, etc.). Consider:
- Extract generic dedup helper: `func Dedup[T comparable](items []T, keyFn func(T) string) []T`
- Or use a small utility helper package for these patterns

**Code saved**: ~20-30 lines across codebase, improves maintainability

---

### 4. Provider Resolution Duplication (MEDIUM - Already using catalog)

**Locations**: Multiple places resolve provider keys similarly:
- `harness/tokens.go:95-100` - `resolveProviderKey()`
- `diagnostics/reachability.go:729-741` - inline in `harnessSpec()`

**Current state**: Both already delegate to `provider.ResolveKey()`, so duplication is minimal. No action needed.

---

## Go Idiom Improvements

### 1. Use Go 1.21+ `maps`/`slices` More Consistently (LOW priority - already partially done)

**Current usage**: `harness/harness.go` uses `maps.Keys()` and `slices.Sorted()` already (lines 244, 244).

**Check for opportunities**: 
- `diagnostics/reachability.go:794-804` - dedup loop could use `maps` helper
- Few other spots with manual key extraction that could use `maps.Keys()`

**Effort**: Low, improves readability

---

### 2. Functional Options Pattern for Adapter Creation (LOW - Not urgent)

Currently adapters are created with `NewGHAdapter(cfg, runner)`. No builder pattern.

**Not recommended now** because:
- Adapter interface is stable
- Config struct is the right way
- Premature abstraction

---

### 3. Error Wrapping Consistency (LOW - Working well)

**Current state**: Codebase uses `cli.FatalXxx.With()` pattern consistently. Good.

**Minor observation**: 332 `if err != nil` statements across codebase. This is normal for Go. No refactor needed.

---

## Test Code Simplification

**File**: 35 test files across internal package

**Observation**: Tests use table-driven tests where appropriate. Good patterns in place.

**Opportunity**: Some test fixtures in `internal/adapter/testutil_test.go` could be consolidated further, but tests are already well-structured.

---

## Summary Table

| Opportunity | Location | Priority | Effort | Savings | Blocks |
|---|---|---|---|---|---|
| Extract route/harness to package | harness/tokens, harness.go, diagnostics | HIGH | Medium | ~150 lines + clarity | Stair 4 work |
| Remove routeResolution() wrapper | harness.go:519 | HIGH | Low | ~3 lines | - |
| Inline outcomeModel() | do.go + harness.go:523 | MEDIUM | Low | ~5 lines | - |
| Move cloneHarnessConfig() | After route package extraction | MEDIUM | Low | Consolidation | Route refactor |
| Extract dedup pattern | reachability.go + others | MEDIUM | Low | ~30 lines across files | Optional |
| Use maps/slices idioms | Various | LOW | Low | ~5 lines | - |

---

## Recommended Approach

1. **Start with quick wins** (2-3 hours):
   - Remove `routeResolution()` wrapper
   - Inline `outcomeModel()`
   - These unblock clarity without structural changes

2. **Then the main refactor** (4-6 hours):
   - Extract `internal/route` package
   - Move `ResolveRoute()`, `MergedHarnesses()`, route resolution types
   - Move `cloneHarnessConfig()` 
   - Update imports in harness, diagnostics, do.go
   - Tests should still pass (mainly in harness_test.go, may add route_test.go)

3. **Polish** (1-2 hours):
   - Consider dedup pattern extraction if high value elsewhere
   - Add/update documentation in new route package

**Total estimated effort**: 7-11 hours for full refactor

---

## Notes

- Sideways S6 (embedded provider catalog) is mostly complete; this refactor unblocks the next phase
- Stair 1 (idempotent forge sync) doesn't depend on this refactor; they can proceed in parallel
- After this refactor, reachability and diagnostics can be further decoupled/tested independently
