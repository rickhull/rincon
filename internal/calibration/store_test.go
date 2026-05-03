package calibration

import (
  "testing"
)

func TestPredictNoSamples(t *testing.T) {
  s := &Store{Buckets: map[string]*Bucket{}}
  p := s.Predict("k", 5_000)
  if p.Confidence != ConfidencePrior || p.Value != 5_000 || p.SampleCount != 0 {
    t.Errorf("no-sample predict = %+v", p)
  }
  if p.ContextRequired != "10k" {
    t.Errorf("ContextRequired = %q, want 10k", p.ContextRequired)
  }
}

func TestPredictLocalSamples(t *testing.T) {
  s := &Store{Buckets: map[string]*Bucket{}}
  for _, v := range []int{4_000, 5_000, 6_000, 7_000, 8_000} {
    s.Append("k", v)
  }
  p := s.Predict("k", 1_000)
  if p.Confidence != ConfidenceLocalObserved || p.SampleCount != 5 {
    t.Errorf("local predict = %+v", p)
  }
  // Upper bound should at least exceed the median.
  if p.Value < 6_000 {
    t.Errorf("Value = %d, expected > median 6000", p.Value)
  }
}

func TestAppendCaps(t *testing.T) {
  s := &Store{Buckets: map[string]*Bucket{}}
  for i := 0; i < MaxSamplesPerBucket+10; i++ {
    s.Append("k", 1000+i)
  }
  if got := len(s.Buckets["k"].Samples); got != MaxSamplesPerBucket {
    t.Errorf("bucket size = %d, want %d", got, MaxSamplesPerBucket)
  }
  // Oldest samples should have rolled off.
  if s.Buckets["k"].Samples[0] == 1000 {
    t.Errorf("oldest sample not rolled off")
  }
}

func TestRoundTrip(t *testing.T) {
  dir := t.TempDir()
  s, _ := LoadStore(dir)
  s.Append("cap|pi|file|10k", 4321)
  if err := s.Save(dir); err != nil {
    t.Fatalf("save: %v", err)
  }
  s2, err := LoadStore(dir)
  if err != nil {
    t.Fatalf("load: %v", err)
  }
  b := s2.Buckets["cap|pi|file|10k"]
  if b == nil || len(b.Samples) != 1 || b.Samples[0] != 4321 {
    t.Errorf("round-trip failed: %+v", s2)
  }
}
