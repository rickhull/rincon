package adapter

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/rickhull/rincon/internal/diagnostics"
)

func (a *FJAdapter) capture(name string, args ...string) (int, string, string) {
	res, err := a.Runner.Run(context.Background(), name, args...)
	if err != nil {
		return -1, res.Stdout, res.Stderr
	}
	return res.ExitCode, res.Stdout, res.Stderr
}

func (a *FJAdapter) StatusBase() map[string]any {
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

func (a *FJAdapter) StatusTools() map[string]any {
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
		info["status"] = exitCode
		info["version"] = strings.Split(out, "\n")[0]
		info["stderr"] = strings.TrimRight(errStr, "\n")
		return info
	}

	return map[string]any{
		"fj":  toolInfo("fj"),
		"git": toolInfo("git"),
	}
}

func (a *FJAdapter) VerifyAuth() map[string]any {
	host := strings.TrimRight(strings.TrimPrefix(strings.TrimPrefix(a.Config.Host, "https://"), "http://"), "/")
	if host == "" {
		host = "codeberg.org"
	}

	if token := a.authToken(); token == "" {
		return map[string]any{
			"host":   host,
			"ok":     false,
			"status": 1,
			"error":  "no fj key for host; run fj auth login -H <host> or fj auth add-key -H <host>",
		}
	}

	var user map[string]any
	status, body, err := a.api(http.MethodGet, "/user", nil, nil, &user)
	if err != nil {
		return map[string]any{
			"host":   host,
			"ok":     false,
			"status": status,
			"stderr": body,
			"error":  err.Error(),
		}
	}
	return map[string]any{
		"host":   host,
		"ok":     true,
		"status": status,
		"user":   user,
	}
}

func (a *FJAdapter) VerifyGit() map[string]any {
	gitPath := diagnostics.CmdPath("git")
	if gitPath == "" {
		return map[string]any{
			"found":  false,
			"status": 127,
			"error":  "git not found",
		}
	}

	insideStatus, insideOut, insideErr := a.capture("git", "rev-parse", "--is-inside-work-tree")
	branchStatus, branchOut, branchErr := a.capture("git", "branch", "--show-current")
	originStatus, originOut, originErr := a.capture("git", "remote", "get-url", "origin")
	insideStr := strings.Split(insideOut, "\n")[0]

	return map[string]any{
		"found":            true,
		"inside_work_tree": insideStatus == 0 && insideStr == "true",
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

func (a *FJAdapter) VerifyRepo() map[string]any {
	if a.Config.Repo == "" {
		return map[string]any{
			"repo_present": false,
			"ok":           false,
			"error":        "repo not provided",
		}
	}
	path, err := a.repoPath("")
	if err != nil {
		return map[string]any{"repo_present": true, "ok": false, "error": err.Error()}
	}
	var repoJSON map[string]any
	status, body, err := a.api(http.MethodGet, path, nil, nil, &repoJSON)
	if err != nil {
		return map[string]any{
			"repo_present":  true,
			"ok":            false,
			"repo_selector": a.RepoSelector(),
			"status":        status,
			"stderr":        body,
		}
	}
	return map[string]any{
		"repo_present":  true,
		"ok":            true,
		"repo_selector": a.RepoSelector(),
		"repo":          repoJSON,
	}
}

func (a *FJAdapter) VerifyLabel() map[string]any {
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
	path, err := a.repoPath("/labels")
	if err != nil {
		return map[string]any{"repo_present": true, "configured": true, "ok": false, "error": err.Error()}
	}
	var labels []map[string]any
	status, body, err := a.api(http.MethodGet, path, nil, nil, &labels)
	if err != nil {
		return map[string]any{
			"repo_present": true,
			"configured":   true,
			"ok":           false,
			"status":       status,
			"label":        a.Config.Label,
			"stderr":       body,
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

func (a *FJAdapter) VerifyAll() map[string]any {
	return map[string]any{
		"base":  a.StatusBase(),
		"tools": a.StatusTools(),
		"auth":  a.VerifyAuth(),
		"git":   a.VerifyGit(),
		"repo":  a.VerifyRepo(),
		"label": a.VerifyLabel(),
	}
}

func (a *FJAdapter) ListRepos() ([]string, error) {
	var repos []map[string]any
	_, _, err := a.api(http.MethodGet, "/user/repos", nil, nil, &repos)
	if err != nil {
		return nil, fmt.Errorf("forgejo user repos: %w", err)
	}
	names := make([]string, 0, len(repos))
	for _, repo := range repos {
		if fullName, ok := repo["full_name"].(string); ok {
			names = append(names, fullName)
		}
	}
	return names, nil
}
