package calibration

import (
  "testing"

  "github.com/rickhull/rincon/internal/capabilities"
)

func TestPriorTokensBands(t *testing.T) {
  // Tier A on bounded input should land in the smallest band.
  reviewFile := capabilities.Entry{Tier: capabilities.TierA, Input: capabilities.InputFile}
  if got := PriorContextRequired(reviewFile); got != "10k" {
    t.Errorf("review_file prior band = %q, want 10k (got %d tokens)", got, PriorTokens(reviewFile))
  }
  // Tier B with multi-file input should reach a larger band.
  multiFile := capabilities.Entry{Tier: capabilities.TierB, Input: capabilities.InputFiles}
  if PriorTokens(multiFile) <= PriorTokens(reviewFile) {
    t.Errorf("multi-file prior should exceed single-file: %d vs %d",
      PriorTokens(multiFile), PriorTokens(reviewFile))
  }
}

func TestEstimateUSD(t *testing.T) {
  // Free tier: no rates → no cost.
  if got := EstimateUSD(10_000, 0, 0); got != 0 {
    t.Errorf("free tier USD = %f, want 0", got)
  }
  // Opus 4.1 ballpark: $15 prompt, $75 output per Mtok, 10k tokens 50/50.
  // = (5000*15 + 5000*75) / 1e6 = $0.45
  got := EstimateUSD(10_000, 15, 75)
  if got < 0.44 || got > 0.46 {
    t.Errorf("opus 10k USD = %f, want ~0.45", got)
  }
}

func TestBucketKeyStable(t *testing.T) {
  a := BucketKey("triage_issue", "pi", "artifact", "issue-short")
  b := BucketKey("triage_issue", "pi", "artifact", "issue-short")
  if a != b {
    t.Errorf("bucket key not stable: %q vs %q", a, b)
  }
}
