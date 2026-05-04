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

// DefaultBranch returns the repo's best-known default branch name.
//
// Resolution order:
// 1. origin/HEAD symbolic ref
// 2. local "main"
// 3. local "master"
// 4. current branch
func DefaultBranch(repoPath string) (string, error) {
	if ref, err := gitOutput(repoPath, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD"); err == nil {
		ref = strings.TrimSpace(ref)
		const prefix = "refs/remotes/origin/"
		if strings.HasPrefix(ref, prefix) {
			name := strings.TrimPrefix(ref, prefix)
			if name != "" {
				return name, nil
			}
		}
	}

	for _, name := range []string{"main", "master"} {
		if gitRefExists(repoPath, "refs/heads/"+name) {
			return name, nil
		}
	}

	current, err := gitOutput(repoPath, "branch", "--show-current")
	if err != nil {
		return "", err
	}
	current = strings.TrimSpace(current)
	if current == "" {
		return "", fmt.Errorf("could not determine default branch")
	}
	return current, nil
}

func gitRefExists(repoPath, ref string) bool {
	cmd := exec.Command("git", "-C", repoPath, "show-ref", "--verify", "--quiet", ref)
	return cmd.Run() == nil
}

func gitOutput(repoPath string, args ...string) (string, error) {
	fullArgs := append([]string{"-C", repoPath}, args...)
	out, err := exec.Command("git", fullArgs...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

// TrackedFiles returns the list of files tracked by git in repoPath, using
// git ls-files --cached. Respects .gitignore automatically. Returns relative
// paths.
func TrackedFiles(repoPath string) ([]string, error) {
	out, err := gitOutput(repoPath, "ls-files", "--cached")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}
