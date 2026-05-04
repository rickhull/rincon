package git

import (
	"os"
	"os/exec"
	"testing"
)

func TestParseRemoteURL(t *testing.T) {
	tests := []struct {
		input    string
		wantHost string
		wantRepo string
	}{
		// SCP-style SSH
		{"git@github.com:owner/repo.git", "github.com", "owner/repo"},
		{"git@github.com:owner/repo", "github.com", "owner/repo"},
		{"git@gitlab.com:org/sub/repo.git", "gitlab.com", "org/sub/repo"},

		// HTTPS
		{"https://github.com/owner/repo.git", "github.com", "owner/repo"},
		{"https://github.com/owner/repo", "github.com", "owner/repo"},
		{"https://gitlab.example.com/org/repo.git", "gitlab.example.com", "org/repo"},

		// SSH with scheme
		{"ssh://git@github.com/owner/repo.git", "github.com", "owner/repo"},
		{"ssh://git@github.com:22/owner/repo.git", "github.com", "owner/repo"},

		// Unrecognised
		{"", "", ""},
		{"not-a-url", "", ""},
	}

	for _, tc := range tests {
		host, repo := ParseRemoteURL(tc.input)
		if host != tc.wantHost || repo != tc.wantRepo {
			t.Errorf("ParseRemoteURL(%q) = (%q, %q), want (%q, %q)",
				tc.input, host, repo, tc.wantHost, tc.wantRepo)
		}
	}
}

// initGitRepo creates a temporary git repository with the given remote URL
// and changes the working directory to it for the duration of the test.
func initGitRepo(t *testing.T, remote, url string) {
	t.Helper()
	dir := t.TempDir()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}

	run("git", "init")
	run("git", "remote", "add", remote, url)

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(orig) })
}

func TestRemoteURL(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	want := "https://github.com/owner/repo.git"
	initGitRepo(t, "origin", want)

	got, err := RemoteURL("origin")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("RemoteURL(%q) = %q, want %q", "origin", got, want)
	}
}

func TestRemoteURLMissing(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	if err := exec.Command("git", "init", dir).Run(); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.Getwd()
	os.Chdir(dir)
	t.Cleanup(func() { os.Chdir(orig) })

	_, err := RemoteURL("origin")
	if err == nil {
		t.Fatal("expected error for missing remote, got nil")
	}
}

func TestRemotesNone(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	if err := exec.Command("git", "init", dir).Run(); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.Getwd()
	os.Chdir(dir)
	t.Cleanup(func() { os.Chdir(orig) })

	names, err := Remotes()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Errorf("expected no remotes, got %v", names)
	}
}

func TestRemotesMultiple(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("git", "init")
	run("git", "remote", "add", "origin", "https://github.com/owner/repo.git")
	run("git", "remote", "add", "upstream", "https://github.com/upstream/repo.git")

	orig, _ := os.Getwd()
	os.Chdir(dir)
	t.Cleanup(func() { os.Chdir(orig) })

	names, err := Remotes()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Fatalf("expected 2 remotes, got %v", names)
	}
	want := map[string]bool{"origin": true, "upstream": true}
	for _, n := range names {
		if !want[n] {
			t.Errorf("unexpected remote %q", n)
		}
	}
}

func TestRemoteURLRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	cases := []struct {
		remoteURL string
		wantHost  string
		wantRepo  string
	}{
		{"git@github.com:owner/repo.git", "github.com", "owner/repo"},
		{"https://gitlab.com/org/project.git", "gitlab.com", "org/project"},
	}

	for _, tc := range cases {
		t.Run(tc.remoteURL, func(t *testing.T) {
			initGitRepo(t, "origin", tc.remoteURL)

			raw, err := RemoteURL("origin")
			if err != nil {
				t.Fatal(err)
			}
			host, repo := ParseRemoteURL(raw)
			if host != tc.wantHost {
				t.Errorf("hostname = %q, want %q", host, tc.wantHost)
			}
			if repo != tc.wantRepo {
				t.Errorf("repo = %q, want %q", repo, tc.wantRepo)
			}
		})
	}
}

func TestDefaultBranchFallsBackToMaster(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}

	run("git", "init", "-b", "master")
	run("git", "config", "user.name", "Test User")
	run("git", "config", "user.email", "test@example.com")
	run("git", "commit", "--allow-empty", "-m", "base")
	run("git", "switch", "-c", "feature")

	got, err := DefaultBranch(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != "master" {
		t.Fatalf("DefaultBranch() = %q, want master", got)
	}
}

func TestTrackedFiles(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}

	run("git", "init")
	run("git", "config", "user.name", "Test User")
	run("git", "config", "user.email", "test@example.com")

	os.WriteFile(dir+"/a.go", []byte("package main"), 0644)
	os.WriteFile(dir+"/b.go", []byte("package main"), 0644)
	os.MkdirAll(dir+"/sub", 0755)
	os.WriteFile(dir+"/sub/c.go", []byte("package sub"), 0644)
	os.WriteFile(dir+"/ignored.txt", []byte("ignored"), 0644)

	run("git", "add", "a.go", "b.go", "sub/c.go")
	run("git", "commit", "-m", "initial")

	files, err := TrackedFiles(dir)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{}
	for _, f := range files {
		got[f] = true
	}
	for _, want := range []string{"a.go", "b.go", "sub/c.go"} {
		if !got[want] {
			t.Errorf("missing tracked file %q in %v", want, files)
		}
	}
	if got["ignored.txt"] {
		t.Error("ignored.txt should not appear in tracked files")
	}
}

func TestTrackedFilesEmpty(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}

	dir := t.TempDir()
	cmd := exec.Command("git", "init", dir)
	if cmd.Run() != nil {
		t.Fatal("git init failed")
	}

	files, err := TrackedFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("expected no files, got %v", files)
	}
}
