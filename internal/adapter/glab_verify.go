package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rickhull/rincon/internal/diagnostics"
)

func (a *GLabAdapter) capture(name string, args ...string) (int, string, string) {
	res, err := a.Runner.Run(context.Background(), name, args...)
	if err != nil {
		return -1, res.Stdout, res.Stderr
	}
	return res.ExitCode, res.Stdout, res.Stderr
}

func (a *GLabAdapter) StatusBase() map[string]any {
	repoPresent := a.Config.Repo != ""
	repoSel := ""
	if repoPresent {
		repoSel = a.RepoSelector()
	}
	return map[string]any{
		"forge":         a.Config.Forge,
		"host":          a.Config.Host,
		"cli":           a.Config.CLI,
		"artifact":      a.Config.Artifact,
		"action":        "",
		"repo":          a.Config.Repo,
		"repo_selector": repoSel,
		"label":         a.Config.Label,
		"marker":        a.MarkerText(),
		"repo_present":  repoPresent,
	}
}

func (a *GLabAdapter) StatusTools() map[string]any {
	toolInfo := func(name string) map[string]any {
		p := diagnostics.CmdPath(name)
		found := p != ""
		info := map[string]any{
			"found": found,
			"path":  p,
		}
		if !found {
			info["status"] = 127
			return info
		}
		exitCode, out, errStr := a.capture(name, "--version")
		version := strings.Split(out, "\n")[0]
		info["status"] = exitCode
		info["version"] = version
		info["stderr"] = strings.TrimRight(errStr, "\n")
		return info
	}

	return map[string]any{
		"glab": toolInfo("glab"),
		"jq":   toolInfo("jq"),
		"git":  toolInfo("git"),
	}
}

func (a *GLabAdapter) VerifyAuth() map[string]any {
	host := a.Config.Host
	if host == "" {
		host = "gitlab.com"
	}

	glabPath := diagnostics.CmdPath("glab")
	if glabPath == "" {
		return map[string]any{
			"host":   host,
			"ok":     false,
			"status": 127,
			"error":  "glab not found",
		}
	}

	exitCode, out, errStr := a.capture("glab", "auth", "status")

	return map[string]any{
		"host":   host,
		"ok":     exitCode == 0,
		"status": exitCode,
		"stdout": strings.TrimRight(out, "\n"),
		"stderr": strings.TrimRight(errStr, "\n"),
	}
}

func (a *GLabAdapter) VerifyGit() map[string]any {
	gitPath := diagnostics.CmdPath("git")
	if gitPath == "" {
		return map[string]any{
			"found":  false,
			"status": 127,
			"error":  "git not found",
		}
	}

	insideStatus, insideOut, insideErr := a.capture("git", "rev-parse", "--is-inside-work-tree")
	insideStr := strings.Split(insideOut, "\n")[0]

	branchStatus, branchOut, branchErr := a.capture("git", "branch", "--show-current")
	originStatus, originOut, originErr := a.capture("git", "remote", "get-url", "origin")

	insideWorkTree := insideStatus == 0 && insideStr == "true"

	return map[string]any{
		"found":            true,
		"inside_work_tree": insideWorkTree,
		"inside_status":    insideStatus,
		"branch_status":    branchStatus,
		"origin_status":    originStatus,
		"branch":           strings.Split(branchOut, "\n")[0],
		"origin":           strings.Split(originOut, "\n")[0],
		"stderr": map[string]string{
			"inside": strings.TrimRight(insideErr, "\n"),
			"branch": strings.TrimRight(branchErr, "\n"),
			"origin": strings.TrimRight(originErr, "\n"),
		},
	}
}

func (a *GLabAdapter) VerifyRepo() map[string]any {
	if a.Config.Repo == "" {
		return map[string]any{
			"repo_present": false,
			"ok":           false,
			"error":        "repo not provided",
		}
	}

	if diagnostics.CmdPath("glab") == "" {
		return map[string]any{
			"repo_present": true,
			"repo":         a.Config.Repo,
			"ok":           false,
			"status":       127,
			"error":        "glab not found",
		}
	}

	repoArg := a.RepoSelector()
	out, err := a.glab("repo", "view", repoArg, "--output", "json")

	if err == nil {
		var repoJSON map[string]any
		if jsonErr := json.Unmarshal([]byte(out), &repoJSON); jsonErr == nil {
			return map[string]any{
				"repo_present":  true,
				"ok":            true,
				"repo_selector": repoArg,
				"repo":          repoJSON,
			}
		}
		return map[string]any{
			"repo_present":  true,
			"ok":            true,
			"repo_selector": repoArg,
		}
	}

	return map[string]any{
		"repo_present":  true,
		"ok":           false,
		"repo_selector": repoArg,
		"stderr":        out,
	}
}

func (a *GLabAdapter) VerifyLabel() map[string]any {
	if a.Config.Repo == "" {
		return map[string]any{
			"repo_present": false,
			"label":        a.Config.Label,
			"ok":           false,
			"error":        "repo not provided",
		}
	}

	if a.Config.Label == "" {
		return map[string]any{
			"repo_present": true,
			"configured":   false,
			"ok":           false,
			"error":        "label not configured",
		}
	}

	repoArg := a.RepoSelector()
	out, err := a.glab("label", "list", "--repo", repoArg, "--output", "json")

	if err != nil {
		return map[string]any{
			"repo_present": true,
			"configured":   true,
			"ok":           false,
			"label":        a.Config.Label,
			"stderr":       out,
		}
	}

	if out == "" {
		out = "[]"
	}

	var labels []map[string]any
	if jsonErr := json.Unmarshal([]byte(out), &labels); jsonErr != nil {
		return map[string]any{
			"repo_present": true,
			"configured":   true,
			"ok":           false,
			"label":        a.Config.Label,
			"error":        jsonErr.Error(),
		}
	}

	exists := false
	for _, l := range labels {
		if name, ok := l["name"].(string); ok && name == a.Config.Label {
			exists = true
		}
	}

	return map[string]any{
		"repo_present": true,
		"configured":   true,
		"ok":           true,
		"label":        a.Config.Label,
		"exists":       exists,
		"labels":       labels,
	}
}

func (a *GLabAdapter) VerifyAll() map[string]any {
	return map[string]any{
		"base":  a.StatusBase(),
		"tools": a.StatusTools(),
		"auth":  a.VerifyAuth(),
		"git":   a.VerifyGit(),
		"repo":  a.VerifyRepo(),
		"label": a.VerifyLabel(),
	}
}

func (a *GLabAdapter) ListRepos() ([]string, error) {
	out, err := a.glab("api", "/projects?membership=true&per_page=100")
	if err != nil {
		return nil, fmt.Errorf("glab api /projects: %w", err)
	}
	if out == "" {
		return nil, nil
	}
	var projects []map[string]any
	if err := json.Unmarshal([]byte(out), &projects); err != nil {
		return nil, fmt.Errorf("json parse: %w", err)
	}
	names := make([]string, 0, len(projects))
	for _, p := range projects {
		if path, ok := p["path_with_namespace"].(string); ok {
			names = append(names, path)
		}
	}
	return names, nil
}
