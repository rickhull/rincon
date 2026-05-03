package calibration

import (
  "math"
  "testing"
)

func TestHardBand(t *testing.T) {
  cases := []struct {
    tokens int
    want   int
  }{
    {0, 0},
    {5_000, 0},
    {10_000, 0},
    {10_001, 1},
    {25_000, 1},
    {50_001, 3},
    {100_000, 3},
    {150_000, 4},
    {200_000, 4},
    {300_000, 5},
  }
  for _, c := range cases {
    if got := HardBand(c.tokens); got != c.want {
      t.Errorf("HardBand(%d) = %d, want %d", c.tokens, got, c.want)
    }
  }
  if got := HardBandLabel(300_000); got != "200k+" {
    t.Errorf("HardBandLabel(300000) = %q, want 200k+", got)
  }
  if got := HardBandLabel(40_000); got != "50k" {
    t.Errorf("HardBandLabel(40000) = %q, want 50k", got)
  }
}

func TestFuzzyWeightsSumToOne(t *testing.T) {
  for _, n := range []int{1, 5_000, 17_000, 70_000, 175_000, 500_000} {
    w := FuzzyWeights(n)
    var sum float64
    for _, x := range w {
      sum += x
      if x < 0 {
        t.Errorf("FuzzyWeights(%d) negative weight: %v", n, w)
      }
    }
    if math.Abs(sum-1.0) > 1e-9 {
      t.Errorf("FuzzyWeights(%d) sum = %f, want 1.0", n, sum)
    }
  }
}

func TestFuzzyWeightsAtAnchor(t *testing.T) {
  w := FuzzyWeights(50_000)
  if w[2] != 1 {
    t.Errorf("FuzzyWeights(50k)[2] = %f, want 1.0; full=%v", w[2], w)
  }
}

func TestFuzzyWeightsBetween(t *testing.T) {
  // 70k is between 50k (idx 2) and 100k (idx 3) in log2 space.
  w := FuzzyWeights(70_000)
  if w[2] <= 0 || w[3] <= 0 {
    t.Errorf("FuzzyWeights(70k) should split between 2 and 3, got %v", w)
  }
  for i, x := range w {
    if i != 2 && i != 3 && x != 0 {
      t.Errorf("FuzzyWeights(70k)[%d] = %f, want 0", i, x)
    }
  }
}

func TestNewStatsEmpty(t *testing.T) {
  s := NewStats(nil)
  if s.Count != 0 || s.UpperBound() != 0 {
    t.Errorf("empty stats not zero: %+v", s)
  }
}

func TestNewStatsBasic(t *testing.T) {
  s := NewStats([]int{1024, 2048, 4096, 8192, 16384})
  if s.Count != 5 || s.Min != 1024 || s.Max != 16384 {
    t.Errorf("unexpected stats: %+v", s)
  }
  // log2 of 2^10..2^14 → mean of logs = 12.
  if math.Abs(s.LogMean-12.0) > 1e-9 {
    t.Errorf("LogMean = %f, want 12.0", s.LogMean)
  }
}

func TestUpperBoundSmallSample(t *testing.T) {
  s := NewStats([]int{1000, 5000})
  if s.UpperBound() != 5000 {
    t.Errorf("small-sample UpperBound = %d, want max=5000", s.UpperBound())
  }
}

func TestUpperBoundDropsZeros(t *testing.T) {
  s := NewStats([]int{0, -1, 1000})
  if s.Count != 1 {
    t.Errorf("Count = %d, want 1 (zeros/negatives dropped)", s.Count)
  }
}
