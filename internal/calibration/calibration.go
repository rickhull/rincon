// Package calibration provides log-space summaries and routing-band
// helpers over observed token counts. See docs/planning/TOKEN_PREDICTION.md
// and docs/planning/CONTEXT_BUDGET.md.
//
// Storage is raw observed token counts. Summaries are derived on demand:
// linear quantiles for human-readable distribution shape, log-space mean
// and stddev for routing math, and band labels (hard or fuzzy) for
// presentation.
package calibration

import (
  "math"
  "sort"
)

// Bands are the routing-band anchors from CONTEXT_BUDGET.md, in tokens.
// Roughly doubling, so log2-uniform.
var Bands = []int{10_000, 25_000, 50_000, 100_000, 200_000}

// BandLabels mirror Bands, suitable for display and for the
// `context_required` field in the prediction slot.
var BandLabels = []string{"10k", "25k", "50k", "100k", "200k"}

// HardBand returns the index of the smallest band that contains tokens.
// A value above the largest band returns len(Bands) — the "200k+" class.
func HardBand(tokens int) int {
  for i, b := range Bands {
    if tokens <= b {
      return i
    }
  }
  return len(Bands)
}

// HardBandLabel returns the display label for HardBand(tokens).
func HardBandLabel(tokens int) string {
  i := HardBand(tokens)
  if i >= len(BandLabels) {
    return "200k+"
  }
  return BandLabels[i]
}

// FuzzyWeights returns weights of length len(Bands) that sum to 1, with
// weight distributed across the two adjacent bands in log2 space. A
// sample exactly at a band gets all its weight at that band. Samples
// below Bands[0] go entirely to band 0; samples above Bands[last] go
// entirely to the last band (the "200k+" tail is collapsed onto 200k for
// rendering).
func FuzzyWeights(tokens int) []float64 {
  w := make([]float64, len(Bands))
  if tokens <= 0 {
    w[0] = 1
    return w
  }
  if tokens <= Bands[0] {
    w[0] = 1
    return w
  }
  last := len(Bands) - 1
  if tokens >= Bands[last] {
    w[last] = 1
    return w
  }
  lt := math.Log2(float64(tokens))
  for i := 0; i < last; i++ {
    lo, hi := math.Log2(float64(Bands[i])), math.Log2(float64(Bands[i+1]))
    if lt >= lo && lt <= hi {
      frac := (lt - lo) / (hi - lo)
      w[i] = 1 - frac
      w[i+1] = frac
      return w
    }
  }
  w[last] = 1
  return w
}

// Stats summarizes a sample of observed token counts. Linear quantiles
// are reported as-is; log-space mean and stddev are computed over
// log2(samples) for routing math.
type Stats struct {
  Count     int
  Min       int
  Max       int
  P50       int
  P90       int
  P95       int
  Mean      float64
  LogMean   float64 // mean of log2(samples)
  LogStdDev float64 // population stddev of log2(samples)
}

// NewStats computes summaries over a copy of samples. Non-positive
// samples are dropped (log2 is undefined). Returns a zero Stats when
// the filtered sample is empty.
func NewStats(samples []int) Stats {
  filtered := make([]int, 0, len(samples))
  for _, s := range samples {
    if s > 0 {
      filtered = append(filtered, s)
    }
  }
  if len(filtered) == 0 {
    return Stats{}
  }
  sort.Ints(filtered)
  n := len(filtered)
  var sum, logSum float64
  logs := make([]float64, n)
  for i, v := range filtered {
    sum += float64(v)
    logs[i] = math.Log2(float64(v))
    logSum += logs[i]
  }
  logMean := logSum / float64(n)
  var logVar float64
  for _, l := range logs {
    d := l - logMean
    logVar += d * d
  }
  logVar /= float64(n)
  return Stats{
    Count:     n,
    Min:       filtered[0],
    Max:       filtered[n-1],
    P50:       quantile(filtered, 0.50),
    P90:       quantile(filtered, 0.90),
    P95:       quantile(filtered, 0.95),
    Mean:      sum / float64(n),
    LogMean:   logMean,
    LogStdDev: math.Sqrt(logVar),
  }
}

// UpperBound returns a conservative routing bound in tokens. With
// fewer than 3 samples it returns Max — small samples cannot honestly
// support a quantile. Otherwise it returns P95 of log2(samples)
// exponentiated, which is well-behaved for heavy-tailed mixtures.
func (s Stats) UpperBound() int {
  if s.Count == 0 {
    return 0
  }
  if s.Count < 3 {
    return s.Max
  }
  return int(math.Exp2(s.LogMean + 1.645*s.LogStdDev))
}

// quantile returns the value at the given fraction (0..1) using
// nearest-rank on a sorted slice. Caller must pass sorted input.
func quantile(sorted []int, q float64) int {
  if len(sorted) == 0 {
    return 0
  }
  if q <= 0 {
    return sorted[0]
  }
  if q >= 1 {
    return sorted[len(sorted)-1]
  }
  rank := int(math.Ceil(q*float64(len(sorted)))) - 1
  if rank < 0 {
    rank = 0
  }
  return sorted[rank]
}
