// Package queue selects the next work item for Rincon's wake/run/sleep loop.
package queue

import (
	"math/rand"

	"github.com/rickhull/rincon/internal/adapter"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/git"
	"github.com/rickhull/rincon/internal/state"
)

const (
	SelectorOldestLabeled = "oldest-labeled"
	SourceForgeIssue      = "forge_issue"
	SourceRandomFile      = "random_file"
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

// SelectNext selects one configured work item, skipping any already in the
// processed map. The only implemented source is currently oldest open forge
// issue with the configured label.
func SelectNext(cfg *cli.Config, processed map[string]string) (*WorkItem, error) {
	selector := cfg.QueueSelector
	if selector == "" {
		selector = SelectorOldestLabeled
	}
	switch selector {
	case SelectorOldestLabeled:
		return selectOldestLabeledIssue(cfg, processed)
	default:
		return nil, cli.FatalUnsupported.With("selector=" + selector)
	}
}

func selectOldestLabeledIssue(cfg *cli.Config, processed map[string]string) (*WorkItem, error) {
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
	return SelectOldestLabeled(a, cfg, processed)
}

// SelectRandomFile picks a random tracked file that hasn't been processed
// recently (per reprocessAfter). Returns nil when all files are filtered out.
// reprocessAfter defaults to 168h (7 days) when empty.
func SelectRandomFile(repoPath string, st *state.State, reprocessAfter string) (*WorkItem, error) {
	if reprocessAfter == "" {
		reprocessAfter = "168h"
	}
	files, err := git.TrackedFiles(repoPath)
	if err != nil {
		return nil, err
	}
	var candidates []string
	for _, f := range files {
		if !st.IsFileProcessed(f, reprocessAfter) {
			candidates = append(candidates, f)
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	pick := candidates[rand.Intn(len(candidates))]
	return &WorkItem{
		Source: SourceRandomFile,
		ID:     pick,
		Repo:   repoPath,
	}, nil
}

// SelectOldestLabeled converts the adapter's selected artifact into a
// normalized work item. Adapter.Select owns the forge-specific listing and
// oldest-item ordering.
func SelectOldestLabeled(sel artifactSelector, cfg *cli.Config, processed map[string]string) (*WorkItem, error) {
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
	if processed != nil {
		if _, ok := processed[SourceForgeIssue+":"+id]; ok {
			return nil, nil
		}
	}
	return &WorkItem{
		Source:   SourceForgeIssue,
		Artifact: cli.ArtifactIssue,
		ID:       id,
		URL:      art.URL,
		Title:    art.Title,
		Body:     art.Body,
		Repo:     art.Repo,
		Labels:   append([]string(nil), art.Labels...),
	}, nil
}
