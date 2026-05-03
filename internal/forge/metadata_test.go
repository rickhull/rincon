package forge

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedMetadataLookup(t *testing.T) {
	item, ok, err := Lookup("github")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("github metadata missing")
	}
	if item.Hostname != "github.com" || item.CLI != "gh" {
		t.Fatalf("github metadata = %+v", item)
	}
}

func TestCodebergUsesForgejoCLI(t *testing.T) {
	item, ok, err := Lookup("codeberg")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("codeberg metadata missing")
	}
	if item.Hostname != "codeberg.org" || item.CLI != "fj" {
		t.Fatalf("codeberg metadata = %+v", item)
	}
}

func TestRunList(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"list"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "github: github.com (gh)") {
		t.Fatalf("missing github list row: %s", stdout.String())
	}
}

func TestRunDottedField(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"github.cli"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "gh" {
		t.Fatalf("stdout=%q, want gh", stdout.String())
	}
}

func TestRunKeysByField(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"keys.hostname=github.com"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "github" {
		t.Fatalf("stdout=%q, want github", stdout.String())
	}
}

func TestEnableDisable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RINCON_CONFIG", filepath.Join(dir, "rincon.config"))

	if err := Enable("github.com"); err != nil {
		t.Fatal(err)
	}
	ok, err := Allowed("github")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("github should be allowed after enable")
	}

	data, err := os.ReadFile(filepath.Join(dir, "rincon.config"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `RINCON_FORGES_ENABLED="github"`) {
		t.Fatalf("unexpected config: %s", data)
	}

	if err := Disable("github"); err != nil {
		t.Fatal(err)
	}
	ok, err = Allowed("github")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("github should not be allowed after disable")
	}
}
