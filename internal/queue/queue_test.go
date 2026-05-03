package queue

import (
  "testing"

  "github.com/rickhull/rincon/internal/adapter"
  "github.com/rickhull/rincon/internal/cli"
)

type fakeSelector struct {
  art *adapter.Artifact
  err error
}

func (f fakeSelector) Select() (*adapter.Artifact, error) {
  return f.art, f.err
}

func TestSelectOldestLabeled(t *testing.T) {
  cfg := cli.DefaultConfig()
  item, err := SelectOldestLabeled(fakeSelector{art: &adapter.Artifact{
    Number: "42",
    URL:    "https://example.test/issues/42",
    Title:  "Fix the thing",
    Body:   "body",
    Repo:   "owner/repo",
    Labels: []string{"rincon"},
  }}, &cfg)
  if err != nil {
    t.Fatal(err)
  }
  if item == nil {
    t.Fatal("item=nil")
  }
  if item.Source != SourceForgeIssue {
    t.Fatalf("Source=%q, want %q", item.Source, SourceForgeIssue)
  }
  if item.Capability != "triage_issue" {
    t.Fatalf("Capability=%q, want triage_issue", item.Capability)
  }
  if item.ID != "42" {
    t.Fatalf("ID=%q, want 42", item.ID)
  }
  if item.Artifact != cli.ArtifactIssue {
    t.Fatalf("Artifact=%q, want issue", item.Artifact)
  }
}

func TestSelectOldestLabeledNoItem(t *testing.T) {
  cfg := cli.DefaultConfig()
  item, err := SelectOldestLabeled(fakeSelector{}, &cfg)
  if err != nil {
    t.Fatal(err)
  }
  if item != nil {
    t.Fatalf("item=%+v, want nil", item)
  }
}
