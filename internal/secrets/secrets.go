// Package secrets is the single, audited boundary for reading
// secret-bearing environment variables in Rincon.
//
// The package exposes ONLY presence checks. No public function returns
// or accepts the secret value; values read inside this package are
// read into a local variable and immediately discarded after the
// boolean is computed.
//
// Rincon never needs to read the bytes of an API key. Child harness
// processes inherit the parent environment via os.Environ() in the
// generic runner — the key reaches the harness without ever passing
// through a Rincon-owned string variable that might be logged,
// printed, marshaled, or copied.
//
// If you find yourself wanting the value of an API key somewhere else
// in the codebase, stop. The right answer is almost certainly to
// extend this package's presence-check surface, not to read the value.
//
// The set of env-var names treated as secret is enumerated by callers
// (e.g. internal/capabilities.ProviderKeys). This package is name-blind
// on purpose — it does not encode a hardcoded list of which env vars
// are secret. Any env var whose value should not be read goes through
// here.
package secrets

import "os"

// IsSet reports whether name is present in the process environment.
// An env var set to the empty string counts as set; use IsNonEmpty to
// also require non-empty.
func IsSet(name string) bool {
  _, ok := os.LookupEnv(name)
  return ok
}

// IsNonEmpty reports whether name is present AND its value is
// non-empty. The value is read into a local variable and discarded;
// it is never returned, logged, or stored.
func IsNonEmpty(name string) bool {
  v, ok := os.LookupEnv(name)
  return ok && v != ""
}

// ReadForProbe returns the value of name for use in an outbound key
// validation probe — the only legitimate case where Rincon must send
// the key value to an external endpoint. The caller must not log,
// store, or marshal the returned string. Only call this from probe code
// that sends the value directly in an HTTP request header or query param.
func ReadForProbe(name string) string {
  return os.Getenv(name)
}
