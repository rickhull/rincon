# Build profiles for the Rincon binary.
# Call with: just build::<profile>
# All profiles build to bin/rincon but differ in flags.

# Fast compilation, no extra flags.
default:
  go build -o bin/rincon ./cmd/rincon/

# Strip debug info and local paths for a lean binary.
release:
  go build -trimpath -ldflags="-s -w" -o bin/rincon ./cmd/rincon/

# Debugger-friendly — no inlining or optimization.
debug:
  go build -gcflags="all=-N -l" -o bin/rincon ./cmd/rincon/

# Remove build artifacts.
clean:
  rm -rf bin/

# Reformat all .go files to Go standard (tabs). Run before commits/exports.
gofmt:
  gofmt -w cmd internal
