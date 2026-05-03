package adapter

// DryRunCreate returns the JSON that would be used to create an artifact,
// matching the shell's dry_run_pr/dry_run_issue output from lib/artifact/create.sh.
func (a *GHAdapter) DryRunCreate() map[string]any {
	cfg := a.Config
	body := a.BodyWithMarker()

	switch cfg.Artifact {
	case "pull_request":
		return map[string]any{
			"forge":        cfg.Forge,
			"host":         cfg.Host,
			"cli":          cfg.CLI,
			"artifact":     "pull_request",
			"action":       "create",
			"dry_run":      true,
			"repo":         cfg.Repo,
			"base_branch":  cfg.BaseBranch,
			"head_branch":  cfg.HeadBranch,
			"title":        cfg.Title,
			"body":         body,
			"label":        cfg.Label,
		}
	default:
		return map[string]any{
			"forge":    cfg.Forge,
			"host":     cfg.Host,
			"cli":      cfg.CLI,
			"artifact": "issue",
			"action":   "create",
			"dry_run":  true,
			"repo":     cfg.Repo,
			"title":    cfg.Title,
			"body":     body,
			"label":    cfg.Label,
		}
	}
}

// DryRunComment returns the JSON that would be used to comment on an artifact.
func (a *GHAdapter) DryRunComment() map[string]any {
	cfg := a.Config
	return map[string]any{
		"forge":    cfg.Forge,
		"host":     cfg.Host,
		"cli":      cfg.CLI,
		"artifact": cfg.Artifact,
		"action":   "comment",
		"dry_run":  true,
		"repo":     cfg.Repo,
		"id":       cfg.ID,
		"body":     cfg.CommentBody,
	}
}
