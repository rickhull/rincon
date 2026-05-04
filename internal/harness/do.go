package harness

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rickhull/rincon/internal/adapter"
	"github.com/rickhull/rincon/internal/calibration"
	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/forge"
	"github.com/rickhull/rincon/internal/harness/input"
	"github.com/rickhull/rincon/internal/harness/output"
	"github.com/rickhull/rincon/internal/harness/validate"
)

func summarizeForError(text string, max int) string {
	s := strings.TrimSpace(text)
	if s == "" {
		return ""
	}
	if len(s) <= max {
		return s
	}
	return s[len(s)-max:]
}

func harnessArgsContainToken(args []string, token string) bool {
	needle := "{" + token + "}"
	for _, arg := range args {
		if strings.Contains(arg, needle) {
			return true
		}
	}
	return false
}

func validateCapabilityInputPreflight(entry capabilities.Entry, cfg *cli.Config) error {
	if entry.Name != "explain_test_failure" {
		return nil
	}
	paths := strings.Split(cfg.Files, ",")
	if len(paths) < 2 {
		return cli.FatalBadArg.With("explain_test_failure requires files=test_file,log_file")
	}
	logPath := strings.TrimSpace(paths[1])
	if logPath == "" {
		return cli.FatalBadArg.With("explain_test_failure requires files=test_file,log_file")
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		return nil
	}
	text := strings.ToLower(string(data))
	signals := []string{"fail", "error", "panic", "traceback", "assert", "--- fail:", "exception"}
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			return nil
		}
	}
	return cli.FatalBadArg.With(
		fmt.Sprintf("explain_test_failure expects second file to be a failure log: file=%s", logPath),
	)
}

// RunDo is the prediction-free entry point. It runs the capability and
// drops outcome.json without populating Prediction or OutcomeSummary.
func RunDo(cfg *cli.Config, outWriter io.Writer) error {
	_, err := RunDoCalibrated(cfg, outWriter, nil)
	return err
}

// RunDoCalibrated executes a single capability end-to-end and returns the
// outcome it wrote. When pred is non-nil it is embedded in the outcome
// alongside an estimated OutcomeSummary derived from prompt + stdout
// byte counts.
func RunDoCalibrated(cfg *cli.Config, outWriter io.Writer, pred *calibration.Prediction) (*Outcome, error) {
	if cfg.Capability == "" {
		return nil, cli.FatalMissing.With("name=CAPABILITY")
	}

	entry, ok := capabilities.FindEntry(cfg.Capability)
	if !ok {
		return nil, cli.FatalNotFound.With(fmt.Sprintf("capability=%s", cfg.Capability))
	}
	if !capabilities.IsExecutable(entry) {
		return nil, cli.FatalUnsupported.With(
			fmt.Sprintf("capability=%s is %s and not executable yet", entry.Name, entry.Tier))
	}
	if err := validateCapabilityInputPreflight(entry, cfg); err != nil {
		return nil, err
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
			return nil, cli.FatalUnavailable.With(
				fmt.Sprintf("no harness available for %s; install one of %s",
					entry.Name, strings.Join(entry.Priority, ", ")))
		}
	}

	hc, err := ResolveHarness(preferred, repoPath)
	if err != nil {
		return nil, err
	}

	prompt, err := capabilities.LoadPrompt(entry.Name)
	if err != nil {
		return nil, err
	}

	inp, err := input.Prepare(entry.Input, cfg, repoPath)
	if err != nil {
		return nil, err
	}

	composed := prompt
	if inp.Body != "" {
		composed += inp.Body
	}

	route := ResolveRoute(hc, cfg)
	if harnessArgsContainToken(hc.Args, "provider") && route.Provider == "" {
		return nil, cli.FatalMissing.With("provider=KEY")
	}
	if harnessArgsContainToken(hc.Args, "model") && route.Model == "" {
		return nil, cli.FatalMissing.With("model=NAME")
	}

	tokens := CapabilityTokens(entry, hc, cfg)

	res, err := execHarness(hc, composed, repoPath, tokens, input.ResolveTimeout(entry.TimeoutSeconds, hc, cfg.Timeout))
	if err != nil {
		return nil, err
	}

	if outWriter != nil && res.Stdout != "" {
		fmt.Fprint(outWriter, res.Stdout)
		if !strings.HasSuffix(res.Stdout, "\n") {
			fmt.Fprintln(outWriter)
		}
	}

	stderrStr := res.Stderr
	if stderrStr != "" && !strings.HasSuffix(stderrStr, "\n") {
		stderrStr += "\n"
	}

	outcome := Outcome{
		Status:          res.Status,
		WorkItemID:      cfg.WorkItemID,
		Harness:         preferred,
		Command:         hc.Command,
		Model:           route.Model,
		Repo:            cfg.Repo,
		Task:            entry.Name,
		Capability:      entry.Name,
		Output:          entry.Output,
		Summary:         res.Stdout,
		Stderr:          stderrStr,
		InputKind:       inp.Kind,
		InputRef:        inp.Ref,
		InputHash:       inp.Hash,
		DurationSeconds: res.DurationSeconds,
		StdoutBytes:     res.StdoutBytes,
		ExitCode:        res.ExitCode,
		TimedOut:        res.TimedOut,
		GitStatus:       res.GitStatus,
		FailureClass:    res.FailureClass,
		Route:           route,
		Prediction:      pred,
	}

	if pred != nil {
		outcome.OutcomeSummary = buildOutcomeSummary(pred, len(composed), res.StdoutBytes, res.Usage)
	}

	if res.Status == OutcomeSuccess && strings.TrimSpace(outcome.Summary) == "" {
		outcome.Status = OutcomeRetryableFailure
		outcome.FailureClass = FailureInvocation
		outcomePath, err := WriteOutcome(cfg.OutcomeDir, outcome)
		if err != nil {
			return &outcome, err
		}
		msg := fmt.Sprintf(
			"harness %s returned empty output for %s (failure_class=%s, outcome=%s, provider=%s, model=%s, duration=%.2fs, exit_code=%d)",
			hc.Command, entry.Name, outcome.FailureClass, outcomePath, route.Provider, route.Model, outcome.DurationSeconds, outcome.ExitCode,
		)
		if stderrStr != "" {
			msg += "\nstderr tail:\n" + summarizeForError(stderrStr, 1200)
		} else {
			msg += "\nstderr tail:\n(none)"
		}
		if strings.TrimSpace(outcome.Summary) == "" {
			msg += "\nstdout tail:\n(none)"
		}
		msg += "\nhint: provider/model route may be unsupported for this account tier or harness API path even when the harness exits 0"
		return &outcome, cli.FatalEmptyOutput.With(msg)
	}

	if res.Status == OutcomeSuccess {
		if fc := validate.CapabilityOutput(entry, outcome.Summary); fc != "" {
			outcome.Status = OutcomeRetryableFailure
			outcome.FailureClass = FailureClass(fc)
			outcomePath, err := WriteOutcome(cfg.OutcomeDir, outcome)
			if err != nil {
				return &outcome, err
			}
			stdoutTail := summarizeForError(outcome.Summary, 1200)
			return &outcome, cli.FatalUnavailable.With(
				fmt.Sprintf(
					"harness %s output failed %s contract (failure_class=%s, outcome=%s)\nexpected headers: `Recommendation:` and `Finding count:`\nstdout tail:\n%s",
					hc.Command, entry.Name, outcome.FailureClass, outcomePath, stdoutTail,
				))
		}
	}

	if res.Status != OutcomeSuccess {
		outcomePath, err := WriteOutcome(cfg.OutcomeDir, outcome)
		if err != nil {
			return &outcome, err
		}
		msg := fmt.Sprintf(
			"harness %s exited %d (status=%s, failure_class=%s, outcome=%s)",
			hc.Command, res.ExitCode, res.Status, outcome.FailureClass, outcomePath,
		)
		if stderrStr != "" {
			msg += "\nstderr tail:\n" + summarizeForError(stderrStr, 1200)
		}
		if out := summarizeForError(outcome.Summary, 1200); out != "" {
			msg += "\nstdout tail:\n" + out
		}
		return &outcome, cli.FatalUnavailable.With(msg)
	}
	if err := maybeWriteForgeOutput(cfg, repoPath, entry, &outcome, outWriter); err != nil {
		return &outcome, err
	}
	if _, err := WriteOutcome(cfg.OutcomeDir, outcome); err != nil {
		return &outcome, err
	}
	return &outcome, nil
}

// buildOutcomeSummary produces a token-observation summary. When usage
// is available from the harness (e.g. pi --mode json), it uses the
// reported counts directly. Otherwise it falls back to a byte estimate.
func buildOutcomeSummary(pred *calibration.Prediction, promptBytes, stdoutBytes int, usage *PiUsage) *calibration.OutcomeSummary {
	if usage != nil && usage.TotalTokens > 0 {
		fit := "fit"
		if pred.Value > 0 && usage.TotalTokens > pred.Value {
			fit = "tight"
		}
		return &calibration.OutcomeSummary{
			Metric:      pred.Metric,
			Predicted:   pred.Value,
			Observed:    usage.TotalTokens,
			Measurement: calibration.MeasurementReported,
			Fit:         fit,
			ObservedUSD: usage.CostTotal,
		}
	}
	observed := (promptBytes + stdoutBytes) / 4
	fit := "fit"
	if pred.Value > 0 && observed > pred.Value {
		fit = "tight"
	}
	return &calibration.OutcomeSummary{
		Metric:      pred.Metric,
		Predicted:   pred.Value,
		Observed:    observed,
		Measurement: calibration.MeasurementEstimated,
		Fit:         fit,
	}
}

func maybeWriteForgeOutput(cfg *cli.Config, repoPath string, entry capabilities.Entry, outcome *Outcome, outWriter io.Writer) error {
	if outcome.Status != OutcomeSuccess {
		return nil
	}
	switch entry.Output {
	case capabilities.OutputIssue:
		return writeForgeIssue(cfg, repoPath, entry, outcome, outWriter)
	case capabilities.OutputComment:
		return writeForgeComment(cfg, repoPath, entry, outcome, outWriter)
	default:
		return nil
	}
}

func writeForgeIssue(cfg *cli.Config, repoPath string, entry capabilities.Entry, outcome *Outcome, outWriter io.Writer) error {
	if validate.ShouldSkipIssue(outcome.Summary) {
		if outWriter != nil {
			fmt.Fprintln(outWriter, "\n[rincon] no issue created: no findings")
		}
		return nil
	}
	if err := input.ApplyRepoForgeConfig(cfg, repoPath); err != nil {
		return err
	}
	if err := forge.ResolveDefaults(cfg); err != nil {
		return err
	}

	cfg.Artifact = cli.ArtifactIssue
	cfg.State = cli.StateOpen
	if cfg.Limit <= 0 {
		cfg.Limit = 100
	}
	cfg.Title = output.IssueTitle(entry.Name, outcome.InputRef, repoPath)
	cfg.Marker = output.IssueMarker(output.Body{
		Capability: outcome.Capability,
		InputHash:  outcome.InputHash,
	})

	a, err := adapter.NewAdapter(cfg, nil)
	if err != nil {
		return err
	}
	if err := output.EnsureForgeLabel(a); err != nil {
		return err
	}
	if existing, err := a.Select(); err != nil {
		return err
	} else if existing != nil {
		cfg.ID = output.FirstNonEmpty(existing.Number, existing.ID)
		if cfg.ID == "" {
			return cli.FatalUnavailable.With("matched issue missing number/id")
		}
		cfg.Body = output.UpdateIssueBody(existing.Body, output.Body{
			Capability: outcome.Capability,
			InputRef:   outcome.InputRef,
			Harness:    outcome.Harness,
			Summary:    outcome.Summary,
			InputHash:  outcome.InputHash,
		}, cfg.Marker)
		if err := a.Update(); err != nil {
			return err
		}
		outcome.ArtifactID = cfg.ID
		outcome.ArtifactURL = existing.URL
		if outWriter != nil {
			fmt.Fprintf(outWriter, "\n[rincon] updated issue #%s (matched rincon marker; replaced managed body)", cfg.ID)
			if existing.URL != "" {
				fmt.Fprintf(outWriter, ": %s", existing.URL)
			}
			fmt.Fprintln(outWriter)
		}
		return nil
	}

	cfg.Body = output.ManagedIssueBody(output.Body{
		Capability: outcome.Capability,
		InputRef:   outcome.InputRef,
		Harness:    outcome.Harness,
		Summary:    outcome.Summary,
		InputHash:  outcome.InputHash,
	})
	url, err := a.Create()
	if err != nil {
		return err
	}
	outcome.ArtifactURL = url
	outcome.ArtifactID = output.LastPathSegment(url)
	if outWriter != nil && url != "" {
		fmt.Fprintf(outWriter, "\n[rincon] created issue: %s\n", url)
	}
	return nil
}

// writeForgeComment posts the harness summary as a comment on the artifact
// identified by cfg.ID. For capabilities with InputArtifact, input.Prepare
// has already populated cfg.ID and cfg.Artifact. For others (review_diff
// and Tier C), the user must supply id= and the artifact kind defaults
// from cfg.Artifact (ArtifactPullRequest by default; override with
// artifact=issue|pull_request).
//
// v1 has no dedup: every successful run appends a new comment. The body
// includes a hidden marker so a future stair can implement update-in-place
// once adapters grow ListComments / UpdateComment.
func writeForgeComment(cfg *cli.Config, repoPath string, entry capabilities.Entry, outcome *Outcome, outWriter io.Writer) error {
	if cfg.ID == "" {
		return cli.FatalMissing.With("id=NUMBER (target artifact for comment output)")
	}
	if err := input.ApplyRepoForgeConfig(cfg, repoPath); err != nil {
		return err
	}
	if err := forge.ResolveDefaults(cfg); err != nil {
		return err
	}
	if cfg.Artifact == "" {
		cfg.Artifact = cli.ArtifactPullRequest
	}
	cfg.CommentBody = output.CommentBody(output.Body{
		Capability: outcome.Capability,
		InputRef:   outcome.InputRef,
		Harness:    outcome.Harness,
		Summary:    outcome.Summary,
		InputHash:  outcome.InputHash,
	})
	cfg.Marker = output.IssueMarker(output.Body{
		Capability: outcome.Capability,
		InputHash:  outcome.InputHash,
	})

	a, err := adapter.NewAdapter(cfg, nil)
	if err != nil {
		return err
	}
	url, err := a.Comment()
	if err != nil {
		return err
	}
	outcome.ArtifactID = cfg.ID
	if url != "" {
		outcome.ArtifactURL = url
	}
	if outWriter != nil {
		fmt.Fprintf(outWriter, "\n[rincon] posted comment on %s #%s", cfg.Artifact, cfg.ID)
		if url != "" {
			fmt.Fprintf(outWriter, ": %s", url)
		}
		fmt.Fprintln(outWriter)
	}
	return nil
}
