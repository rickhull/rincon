package calibration

import (
  "encoding/json"
  "math"
  "os"
  "path/filepath"
  "time"
)

const (
  // FileName is the calibration file under .rincon/.
  FileName = "calibration.json"
  // MaxSamplesPerBucket caps stored history per bucket. Older samples
  // drop off — calibration favors recent behavior.
  MaxSamplesPerBucket = 50
)

// Bucket holds the rolling sample window for one (capability, route, …)
// partition.
type Bucket struct {
  Samples     []int  `json:"samples"`
  LastUpdated string `json:"last_updated,omitempty"`
}

// Store is the on-disk calibration data.
type Store struct {
  Buckets map[string]*Bucket `json:"buckets"`
}

// Prediction is the pre-run estimate written into outcome metadata.
// See docs/planning/TOKEN_PREDICTION.md.
type Prediction struct {
  Metric          string  `json:"metric"` // total_tokens, prompt_tokens, output_tokens
  Value           int     `json:"value"`
  IntervalLow     int     `json:"interval_low,omitempty"`
  IntervalHi      int     `json:"interval_hi,omitempty"`
  Confidence      string  `json:"confidence,omitempty"` // prior, local_observed
  Source          string  `json:"source,omitempty"`     // e.g. "prior", "max", "log_p95"
  SampleCount     int     `json:"sample_count,omitempty"`
  ContextRequired string  `json:"context_required,omitempty"` // band label
  EstimatedUSD    float64 `json:"estimated_usd,omitempty"`
  ContextWindow   int     `json:"context_window,omitempty"` // from embedded catalog
}

// OutcomeSummary is the post-run observation paired with Prediction.
type OutcomeSummary struct {
  Metric          string  `json:"metric"`
  Predicted       int     `json:"predicted,omitempty"`
  Observed        int     `json:"observed,omitempty"`
  Measurement     string  `json:"measurement,omitempty"` // reported, estimated, partial, missing
  Fit             string  `json:"fit,omitempty"`         // fit, tight, overflow
  ContextOverflow bool    `json:"context_overflow,omitempty"`
  ObservedUSD     float64 `json:"observed_usd,omitempty"`
}

// Confidence values.
const (
  ConfidencePrior         = "prior"
  ConfidenceLocalObserved = "local_observed"
)

// Measurement values.
const (
  MeasurementReported  = "reported"
  MeasurementEstimated = "estimated"
  MeasurementPartial   = "partial"
  MeasurementMissing   = "missing"
)

// LoadStore reads .rincon/calibration.json under root, returning an
// empty Store if no file exists yet.
func LoadStore(root string) (*Store, error) {
  path := filepath.Join(root, ".rincon", FileName)
  data, err := os.ReadFile(path)
  if err != nil {
    if os.IsNotExist(err) {
      return &Store{Buckets: map[string]*Bucket{}}, nil
    }
    return nil, err
  }
  var s Store
  if err := json.Unmarshal(data, &s); err != nil {
    return nil, err
  }
  if s.Buckets == nil {
    s.Buckets = map[string]*Bucket{}
  }
  return &s, nil
}

// Save writes the store atomically to .rincon/calibration.json under root.
func (s *Store) Save(root string) error {
  dir := filepath.Join(root, ".rincon")
  if err := os.MkdirAll(dir, 0o755); err != nil {
    return err
  }
  data, err := json.MarshalIndent(s, "", "  ")
  if err != nil {
    return err
  }
  data = append(data, '\n')
  tmp, err := os.CreateTemp(dir, FileName+".tmp-*")
  if err != nil {
    return err
  }
  if _, err := tmp.Write(data); err != nil {
    tmp.Close()
    os.Remove(tmp.Name())
    return err
  }
  if err := tmp.Close(); err != nil {
    os.Remove(tmp.Name())
    return err
  }
  return os.Rename(tmp.Name(), filepath.Join(dir, FileName))
}

// Append records observed in the bucket, capping at MaxSamplesPerBucket.
func (s *Store) Append(key string, observed int) {
  if observed <= 0 {
    return
  }
  b, ok := s.Buckets[key]
  if !ok {
    b = &Bucket{}
    s.Buckets[key] = b
  }
  b.Samples = append(b.Samples, observed)
  if len(b.Samples) > MaxSamplesPerBucket {
    b.Samples = b.Samples[len(b.Samples)-MaxSamplesPerBucket:]
  }
  b.LastUpdated = time.Now().UTC().Format(time.RFC3339)
}

// Predict returns a token-demand prediction for the given bucket. With
// no samples it falls back to prior. With local samples it uses the
// log-space upper bound from Stats.UpperBound().
func (s *Store) Predict(key string, prior int) Prediction {
  b := s.Buckets[key]
  if b == nil || len(b.Samples) == 0 {
    return Prediction{
      Metric:          "total_tokens",
      Value:           prior,
      Confidence:      ConfidencePrior,
      Source:          "prior",
      SampleCount:     0,
      ContextRequired: HardBandLabel(prior),
    }
  }
  st := NewStats(b.Samples)
  bound := st.UpperBound()
  // Never undercut the prior — the heuristic floor is a sanity guard
  // against a few low samples convincing us the route is tiny.
  if bound < prior {
    bound = prior
  }
  source := "log_p95"
  if st.Count < 3 {
    source = "max"
  }
  return Prediction{
    Metric:          "total_tokens",
    Value:           bound,
    IntervalLow:     st.P50,
    IntervalHi:      int(math.Exp2(st.LogMean + 2*st.LogStdDev)),
    Confidence:      ConfidenceLocalObserved,
    Source:          source,
    SampleCount:     st.Count,
    ContextRequired: HardBandLabel(bound),
  }
}
