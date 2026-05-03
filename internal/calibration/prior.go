package calibration

import (
  "github.com/rickhull/rincon/internal/capabilities"
)

// PriorTokens returns a heuristic total-token prior for a capability and
// input kind. Used as a cold-start prediction when no local samples exist.
//
// The prior is keyed on the two strongest cost axes (Tier and InputKind)
// rather than per-capability — fewer dials to maintain, and capabilities
// within a tier behave roughly the same. Numbers are deliberately
// conservative: they are bootstrap floors, replaced by local observations
// once samples accumulate.
//
// See docs/planning/TOKEN_PREDICTION.md.
func PriorTokens(entry capabilities.Entry) int {
  return tierBase(entry.Tier) + inputAdder(entry.Input)
}

// PriorContextRequired returns the band label a fresh prediction should
// declare for the `context_required` field — what the route needs to
// fit, before output headroom.
func PriorContextRequired(entry capabilities.Entry) string {
  return HardBandLabel(PriorTokens(entry))
}

func tierBase(t capabilities.Tier) int {
  switch t {
  case capabilities.TierA:
    return 2_000 // bounded text transforms
  case capabilities.TierB:
    return 8_000 // repo-aware, multi-step
  case capabilities.TierC:
    return 12_000 // cross-artifact aggregation
  }
  return 4_000
}

func inputAdder(k capabilities.InputKind) int {
  switch k {
  case capabilities.InputNone:
    return 0
  case capabilities.InputArtifact:
    return 1_500 // one issue/PR body
  case capabilities.InputFile:
    return 4_000 // one source file
  case capabilities.InputDiff:
    return 6_000 // a focused diff
  case capabilities.InputFiles:
    return 15_000 // multi-file evidence pack
  }
  return 2_000
}

// BucketKey is the calibration partition for samples. Two runs with the
// same key are pooled. Keep coarse — splitting buckets earns precision
// only when the discriminator actually explains demand variance.
func BucketKey(capability, harness, inputKind, scopeBand string) string {
  return capability + "|" + harness + "|" + inputKind + "|" + scopeBand
}

// EstimateUSD returns the predicted dollar cost given a token total and
// per-Mtok prompt/output rates. A conservative 50/50 split between
// prompt and output is assumed when only the total is known. Returns 0
// when both rates are 0 (free tier or unknown pricing).
func EstimateUSD(totalTokens int, promptUSDPerMTok, outputUSDPerMTok float64) float64 {
  if totalTokens <= 0 || (promptUSDPerMTok == 0 && outputUSDPerMTok == 0) {
    return 0
  }
  half := float64(totalTokens) / 2.0
  return (half*promptUSDPerMTok + half*outputUSDPerMTok) / 1e6
}
