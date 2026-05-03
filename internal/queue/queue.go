// Package queue selects the next work item for Rincon's wake/run/sleep loop.
package queue

import (
  "github.com/rickhull/rincon/internal/adapter"
  "github.com/rickhull/rincon/internal/cli"
)

const (
  SelectorOldestLabeled = "oldest-labeled"
  SourceForgeIssue      = "forge_issue"
)

// WorkItem is the normalized queue item passed from selection into tick
// execution.
type WorkItem struct {
  Source     string
  Capability string
  Artifact   cli.ArtifactKind
  ID         string
  URL        string
  Title      string
  Body       string
  Repo       string
  Labels     []string
}

type artifactSelector interface {
  Select() (*adapter.Artifact, error)
}

// SelectNext selects one configured work item. The only implemented source is
// currently oldest open forge issue with the configured label.
func SelectNext(cfg *cli.Config) (*WorkItem, error) {
  selector := cfg.QueueSelector
  if selector == "" {
    selector = SelectorOldestLabeled
  }
  switch selector {
  case SelectorOldestLabeled:
    return selectOldestLabeledIssue(cfg)
  default:
    return nil, cli.FatalUnsupported.With("selector=" + selector)
  }
}

func selectOldestLabeledIssue(cfg *cli.Config) (*WorkItem, error) {
  cfg.Artifact = cli.ArtifactIssue
  if cfg.State == "" {
    cfg.State = cli.StateOpen
  }
  if cfg.Limit <= 0 {
    cfg.Limit = 20
  }
  a, err := adapter.NewAdapter(cfg, nil)
  if err != nil {
    return nil, err
  }
  return SelectOldestLabeled(a, cfg)
}

// SelectOldestLabeled converts the adapter's selected artifact into a
// normalized work item. Adapter.Select owns the forge-specific listing and
// oldest-item ordering.
func SelectOldestLabeled(sel artifactSelector, cfg *cli.Config) (*WorkItem, error) {
  art, err := sel.Select()
  if err != nil {
    return nil, err
  }
  if art == nil {
    return nil, nil
  }
  id := art.Number
  if id == "" {
    id = art.ID
  }
  return &WorkItem{
    Source:     SourceForgeIssue,
    Capability: "triage_issue",
    Artifact:   cli.ArtifactIssue,
    ID:         id,
    URL:        art.URL,
    Title:      art.Title,
    Body:       art.Body,
    Repo:       art.Repo,
    Labels:     append([]string(nil), art.Labels...),
  }, nil
}
