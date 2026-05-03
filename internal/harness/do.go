package harness

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
)

// RunDo executes a single capability end-to-end: catalog lookup → harness
// resolution → input preparation → prompt composition → exec → outcome.json.
// Output is written to outWriter and an outcome.json is dropped in
// cfg.OutcomeDir.
func RunDo(cfg *cli.Config, outWriter io.Writer) error {
	if cfg.Capability == "" {
		return cli.FatalMissing.With("name=CAPABILITY")
	}

	entry, ok := capabilities.FindEntry(cfg.Capability)
	if !ok {
		return cli.FatalNotFound.With(fmt.Sprintf("capability=%s", cfg.Capability))
	}

	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}

	preferred := cfg.Harness
	if preferred == "" {
		status := capabilities.Probe()
		_, _, preferred = capabilities.ResolveEntry(entry, status)
		if preferred == "" {
			return cli.FatalUnavailable.With(
				fmt.Sprintf("no harness available for %s; install one of %s",
					entry.Name, strings.Join(entry.Priority, ", ")))
		}
	}

	hc, err := ResolveHarness(preferred, repoPath)
	if err != nil {
		return err
	}

	prompt, err := capabilities.LoadPrompt(entry.Name)
	if err != nil {
		return err
	}

	input, err := prepareInput(entry.Input, cfg, repoPath)
	if err != nil {
		return err
	}

	composed := prompt
	if input != "" {
		composed += input
	}

	tokens := CapabilityTokens(entry, hc, cfg)

	res, err := execHarness(hc, composed, repoPath, tokens, cfg.Timeout)
	if err != nil {
		return err
	}

	if outWriter != nil && res.Output != "" {
		fmt.Fprint(outWriter, res.Output)
		if !strings.HasSuffix(res.Output, "\n") {
			fmt.Fprintln(outWriter)
		}
	}

	outcome := Outcome{
		Status:     string(res.Status),
		WorkItemID: cfg.WorkItemID,
		Command:    hc.Command,
		Model:      cfg.Model,
		Repo:       cfg.Repo,
		Task:       entry.Name,
		Capability: entry.Name,
		Summary:    res.Output,
		ExitCode:   res.ExitCode,
		TimedOut:   res.TimedOut,
		GitStatus:  res.GitStatus,
	}

	if err := WriteOutcome(cfg.OutcomeDir, outcome); err != nil {
		return err
	}

	if res.Status != OutcomeSuccess {
		return cli.FatalUnavailable.With(
			fmt.Sprintf("harness %s exited %d (status=%s)", hc.Command, res.ExitCode, res.Status))
	}
	return nil
}

// prepareInput dispatches on the capability's declared input shape.
func prepareInput(kind string, cfg *cli.Config, repoPath string) (string, error) {
	switch kind {
	case "none":
		return "", nil
	case "file":
		if cfg.File == "" {
			return "", cli.FatalMissing.With("file=PATH")
		}
		data, err := os.ReadFile(cfg.File)
		if err != nil {
			return "", cli.FatalNotFound.With(fmt.Sprintf("file=%s: %v", cfg.File, err))
		}
		return string(data), nil
	case "files":
		if cfg.Files == "" {
			return "", cli.FatalMissing.With("files=PATH,PATH")
		}
		paths := strings.Split(cfg.Files, ",")
		var b strings.Builder
		for _, p := range paths {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return "", cli.FatalNotFound.With(fmt.Sprintf("file=%s: %v", p, err))
			}
			fmt.Fprintf(&b, "--- file: %s ---\n", p)
			b.Write(data)
			if len(data) > 0 && data[len(data)-1] != '\n' {
				b.WriteByte('\n')
			}
		}
		return b.String(), nil
	case "diff":
		base := cfg.DiffBase
		if base == "" {
			base = "main"
		}
		head := cfg.DiffHead
		if head == "" {
			head = "HEAD"
		}
		out, err := exec.Command("git", "-C", repoPath, "diff", base+"..."+head).Output()
		if err != nil {
			return "", cli.FatalBadArg.With(fmt.Sprintf("git diff %s...%s: %v", base, head, err))
		}
		return string(out), nil
	case "artifact":
		return "", cli.FatalUnsupported.With("artifact input not supported in MVP")
	default:
		return "", cli.FatalUnsupported.With(fmt.Sprintf("input=%s", kind))
	}
}
