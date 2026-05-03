package diagnostics

import (
	"strings"
	"testing"

	"github.com/rickhull/rincon/internal/cli"
)

func testConfig() *cli.Config {
	cfg := cli.DefaultConfig()
	cfg.Forge = "github"
	cfg.Host = "github.com"
	cfg.CLI = "gh"
	return &cfg
}

func TestCmdPath(t *testing.T) {
	p := CmdPath("go")
	if p == "" {
		t.Error("CmdPath(go) should not be empty")
	}
	p = CmdPath("nonexistent_tool_xyz")
	if p != "" {
		t.Errorf("CmdPath(nonexistent) = %q, want empty", p)
	}
}

func TestPrintTools(t *testing.T) {
	var buf strings.Builder
	PrintTools(&buf)
	output := buf.String()
	if !strings.Contains(output, "gh:") {
		t.Errorf("expected 'gh:' in tools output, got: %s", output)
	}
	if !strings.Contains(output, "go:") {
		t.Errorf("expected 'go:' in tools output, got: %s", output)
	}
}

func TestPrintDiagnostics(t *testing.T) {
	cfg := testConfig()
	var buf strings.Builder
	PrintDiagnostics(&buf, cfg)
	output := buf.String()

	for _, section := range []string{"[paths]", "[tools]", "[systemd-user]", "[adapter]"} {
		if !strings.Contains(output, section) {
			t.Errorf("expected %s in diagnostics output", section)
		}
	}
	if !strings.Contains(output, "Rincon Diagnostics") {
		t.Error("expected header in diagnostics output")
	}
	if !strings.Contains(output, "forge: github") {
		t.Error("expected forge: github in diagnostics output")
	}
}

func TestYesNo(t *testing.T) {
	if yesNo(true) != "yes" {
		t.Error("yesNo(true) should be yes")
	}
	if yesNo(false) != "no" {
		t.Error("yesNo(false) should be no")
	}
}
