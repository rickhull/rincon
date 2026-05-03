# Test profiles for Rincon.
# Call with: just test::<profile>
# Profiles run fastest to slowest.

# Run all non-integration tests.
default:
  go test ./... -count=1

# Run quick unit tests (excludes test-double and integration).
smoke:
  go test ./internal/cli/ ./internal/diagnostics/ ./internal/forge/ ./internal/harness/ ./internal/auth/ -count=1

# Run integration-tagged tests for the rincon subprocess client.
integration:
  go test -tags=integration -count=1 ./internal/rincon/

# Run everything, fastest to slowest.
ci: default integration
