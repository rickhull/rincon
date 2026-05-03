package secrets

import "testing"

func TestIsSet(t *testing.T) {
  t.Setenv("RINCON_TEST_PRESENT", "some-value")
  t.Setenv("RINCON_TEST_EMPTY", "")

  if !IsSet("RINCON_TEST_PRESENT") {
    t.Error("IsSet(present) = false, want true")
  }
  if !IsSet("RINCON_TEST_EMPTY") {
    t.Error("IsSet(empty) = false, want true (empty counts as set)")
  }
  if IsSet("RINCON_TEST_DEFINITELY_UNSET_XYZ") {
    t.Error("IsSet(unset) = true, want false")
  }
}

func TestIsNonEmpty(t *testing.T) {
  t.Setenv("RINCON_TEST_PRESENT", "some-value")
  t.Setenv("RINCON_TEST_EMPTY", "")

  if !IsNonEmpty("RINCON_TEST_PRESENT") {
    t.Error("IsNonEmpty(present) = false, want true")
  }
  if IsNonEmpty("RINCON_TEST_EMPTY") {
    t.Error("IsNonEmpty(empty) = true, want false")
  }
  if IsNonEmpty("RINCON_TEST_DEFINITELY_UNSET_XYZ") {
    t.Error("IsNonEmpty(unset) = true, want false")
  }
}

// TestNoSecretLeak documents the package invariant: an attacker who
// can read everything this package returns from a fixed input must
// not be able to reconstruct the secret value.
//
// This is enforced by API design — the package's two public functions
// both return bool. The test exercises both on a known-secret value
// and asserts that the returned booleans carry no information beyond
// presence/non-emptiness.
func TestNoSecretLeak(t *testing.T) {
  const secret = "sk-ant-this-is-a-fake-key-with-distinctive-bytes"
  t.Setenv("RINCON_TEST_SECRET", secret)

  got1 := IsSet("RINCON_TEST_SECRET")
  got2 := IsNonEmpty("RINCON_TEST_SECRET")

  if got1 != true || got2 != true {
    t.Fatalf("IsSet=%v IsNonEmpty=%v, want both true", got1, got2)
  }

  // Both returns are bool; there is no string surface through which
  // the secret could escape. If a future edit adds a string-returning
  // function to this package, this test should be revisited and the
  // package doc-comment invariant re-evaluated.
}
