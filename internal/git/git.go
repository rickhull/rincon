// Package git provides utilities for inspecting local git repositories.
package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// ParseRemoteURL extracts the hostname and repo path from a git remote URL.
//
// Supported forms:
//
//	git@github.com:owner/repo.git      → github.com, owner/repo
//	https://github.com/owner/repo.git  → github.com, owner/repo
//	ssh://git@github.com/owner/repo    → github.com, owner/repo
//
// The .git suffix is always stripped. Returns empty strings if the URL
// cannot be parsed.
func ParseRemoteURL(rawURL string) (hostname, repo string) {
	rawURL = strings.TrimSuffix(rawURL, ".git")

	if strings.HasPrefix(rawURL, "git@") {
		// git@host:path
		rest := strings.TrimPrefix(rawURL, "git@")
		if i := strings.IndexByte(rest, ':'); i >= 0 {
			return rest[:i], rest[i+1:]
		}
		return rest, ""
	}

	if i := strings.Index(rawURL, "://"); i >= 0 {
		// scheme://[userinfo@]host[:port]/path
		rest := rawURL[i+3:]
		if j := strings.IndexByte(rest, '/'); j >= 0 {
			host := rest[:j]
			if k := strings.IndexByte(host, '@'); k >= 0 {
				host = host[k+1:]
			}
			if k := strings.LastIndexByte(host, ':'); k >= 0 {
				host = host[:k]
			}
			return host, strings.TrimPrefix(rest[j+1:], "/")
		}
	}

	return "", ""
}

// RemoteURL returns the fetch URL for the named remote in the current
// working directory. Returns an error if git is unavailable or the
// remote does not exist.
func RemoteURL(name string) (string, error) {
	out, err := exec.Command("git", "remote", "get-url", name).Output()
	if err != nil {
		return "", fmt.Errorf("git remote get-url %s: %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Remotes returns the names of all configured remotes in the current working
// directory. Returns an empty slice (not an error) when no remotes exist.
func Remotes() ([]string, error) {
	out, err := exec.Command("git", "remote").Output()
	if err != nil {
		return nil, fmt.Errorf("git remote: %w", err)
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}
