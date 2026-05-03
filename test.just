# Test profiles for Rincon.
# Call with: just test::<profile>
# Profiles run fastest to slowest.

# Run all non-integration tests.
default:
  go test -skip TestReachabilityRouteFacts -skip TestReachabilityAuthLevel ./... -count=1

# Run quick unit tests (all sub-0.2s suites, excludes integration tests).
# Times from latest run: calibration 0.009s, capabilities 0.008s, cli 0.006s,
# config (none), forge 0.007s, git 0.089s, project 0.019s, provider 0.006s,
# queue 0.007s, readiness 0.004s, route 0.006s, secrets 0.003s, state 0.005s.
# Note: diagnostics is excluded here (see `integration` recipe for its -tags=integration tests).
smoke:
  go test ./internal/calibration/ ./internal/capabilities/ ./internal/cli/ ./internal/forge/ ./internal/git/ ./internal/project/ ./internal/provider/ ./internal/queue/ ./internal/readiness/ ./internal/route/ ./internal/secrets/ ./internal/state/ -count=1

# Run integration-tagged tests (reachability probing, subprocess client).
integration:
  go test -tags=integration -count=1 ./internal/diagnostics/ ./internal/rincon/

# Run everything, fastest to slowest.
ci: default integration

# Run provider probe tests (hits real APIs, costs tokens, requires env keys).
# Skips providers whose keys are absent. Run with: just test::provider
provider:
  go test -tags=provider -count=1 -timeout 120s ./internal/provider/
