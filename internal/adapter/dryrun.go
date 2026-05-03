package adapter

import "github.com/rickhull/rincon/internal/cli"

// DryRunCreate returns the JSON that would be used to create an artifact.
func (a *GHAdapter) DryRunCreate() map[string]any {
  cfg := a.Config
  body := a.BodyWithMarker()

  switch cfg.Artifact {
  case cli.ArtifactPullRequest:
    return map[string]any{
      "forge":       cfg.Forge.String(),
      "host":        cfg.Host,
      "cli":         cfg.CLI.String(),
      "artifact":    cfg.Artifact.String(),
      "action":      "create",
      "dry_run":     true,
      "repo":        cfg.Repo,
      "base_branch": cfg.BaseBranch,
      "head_branch": cfg.HeadBranch,
      "title":       cfg.Title,
      "body":        body,
      "label":       cfg.Label,
    }
  default:
    return map[string]any{
      "forge":    cfg.Forge.String(),
      "host":     cfg.Host,
      "cli":      cfg.CLI.String(),
      "artifact": cfg.Artifact.String(),
      "action":   "create",
      "dry_run":  true,
      "repo":     cfg.Repo,
      "title":    cfg.Title,
      "body":     body,
      "label":    cfg.Label,
    }
  }
}
